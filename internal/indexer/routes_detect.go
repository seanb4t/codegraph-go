package indexer

import (
	"cmp"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/seanb4t/codegraph-go/internal/indexer/discover"
	"github.com/seanb4t/codegraph-go/internal/indexer/gobuild"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/indexer/nodeid"
	"github.com/seanb4t/codegraph-go/internal/indexer/routes"
	"github.com/seanb4t/codegraph-go/internal/indexer/symbols"
	"github.com/seanb4t/codegraph-go/internal/parser"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// detectRoutesInFile re-parses one file (via its own extract.LanguageSpec's
// NewParser — the SAME grammar Pass 1 already used, Pitfall 1's per-
// language selection discipline) and runs every already-fired detector
// for that language's Walk over the resulting root node exactly once,
// converting each resolved routes.Route into a schema.Node/schema.Edge
// pair.
func detectRoutesInFile(p parser.Parser, f discover.DiscoveredFile, src []byte, res *goextract.FileResult, handlers *globalHandlers, dets []routes.Detector) ([]*schema.Node, []*schema.Edge, error) {
	tree, err := p.Parse(src, nil)
	if err != nil {
		// A parse failure here mirrors every extractor's own skip
		// contract — Pass 1 already recorded (or will record) this
		// file's own extraction outcome; route detection simply
		// contributes nothing for it.
		return nil, nil, nil
	}
	defer tree.Close()

	native, ok := tree.Inner().(*tree_sitter.Tree)
	if !ok || native == nil {
		return nil, nil, nil
	}
	root := native.RootNode()
	if root == nil {
		return nil, nil, nil
	}

	resolver := newFileHandlerIndex(res, handlers)

	var nodes []*schema.Node
	var edges []*schema.Edge
	for _, d := range dets {
		for _, rt := range d.Walk(root, src, resolver) {
			if rt.HandlerID == "" {
				// D-06a: HandlerResolver's own contract already filters
				// this in every Detector's own Walk, but a defensive
				// second check here means a future detector's bug can
				// never produce a dangling edge past this point.
				continue
			}
			name := rt.HTTPMethod + " " + rt.Path
			qualifiedName := f.RelPath + "::route:" + rt.HTTPMethod + " " + rt.Path
			id := nodeid.NodeID(goextract.KindRoute, qualifiedName, f.RelPath)
			nodes = append(nodes, &schema.Node{
				Id:            id,
				Kind:          goextract.KindRoute,
				Name:          name,
				QualifiedName: qualifiedName,
				FilePath:      f.RelPath,
				Language:      f.Language,
				StartLine:     rt.Line,
				EndLine:       rt.Line,
				StartCol:      rt.Col,
			})
			edges = append(edges, &schema.Edge{
				Source:     id,
				Target:     rt.HandlerID,
				Kind:       goextract.RefKindCalls,
				Line:       rt.Line,
				Col:        rt.Col,
				Provenance: "heuristic",
				Metadata: map[string]string{
					"synthesizedBy": d.ID,
					"httpMethod":    rt.HTTPMethod,
					"routePath":     rt.Path,
				},
			})
		}
	}
	return nodes, edges, nil
}

// routeResultFrom wraps detectRoutes' plain node/edge slices into a
// single synthetic goextract.FileResult with RelPath left empty.
// resolve.Types makes no schema.File record for a result without a path,
// and resolve.Global.Assemble treats its edges as the route unit. Its
// nodes and edges go through the same passes, the same collapse and the
// same writer as those of every other result.
func routeResultFrom(nodes []*schema.Node, edges []*schema.Edge) goextract.FileResult {
	extractedNodes := make([]goextract.ExtractedNode, len(nodes))
	for i, n := range nodes {
		extractedNodes[i] = goextract.ExtractedNode{Node: n}
	}
	intraEdges := make([]goextract.IntraEdge, len(edges))
	for i, e := range edges {
		intraEdges[i] = goextract.IntraEdge{Edge: e}
	}
	return goextract.FileResult{
		Nodes:      extractedNodes,
		IntraEdges: intraEdges,
	}
}

// fileHandlerIndex implements routes.HandlerResolver against one file's
// own already-extracted function/method nodes (byLine/byName), falling
// back to globalHandlers for a handler declared in a DIFFERENT file —
// the common case for Django's `path("x", views.some_view)` and any
// framework whose route-registration file is split from its handler
// module.
type fileHandlerIndex struct {
	res    *goextract.FileResult
	build  *gobuild.FileBuild
	byLine map[int32]string
	byName map[string]string
	global *globalHandlers
}

func newFileHandlerIndex(res *goextract.FileResult, global *globalHandlers) *fileHandlerIndex {
	idx := &fileHandlerIndex{
		res:    res,
		build:  global.builds.In(res.BuildConstraint),
		byLine: make(map[int32]string),
		byName: make(map[string]string),
		global: global,
	}
	for _, en := range res.Nodes {
		if en.Node.Kind != goextract.KindFunction && en.Node.Kind != goextract.KindMethod {
			continue
		}
		idx.byLine[en.Node.StartLine] = en.Node.Id
		if existing, ok := idx.byName[en.Node.Name]; !ok || en.Node.Id < existing {
			idx.byName[en.Node.Name] = en.Node.Id
		}
	}
	return idx
}

func (h *fileHandlerIndex) ResolveByName(name string) (string, bool) {
	if id, ok := h.byName[name]; ok {
		return id, true
	}
	return h.global.find(h.res.Language, name, h.build)
}

func (h *fileHandlerIndex) ResolveByLine(line int32) (string, bool) {
	id, ok := h.byLine[line]
	return id, ok
}

// globalHandlers is the cross-file fallback of
// fileHandlerIndex.ResolveByName: the functions and methods that the
// results of the languages with routes declare, by language and name, with
// the lowest id of each build constraint. It does not change after
// newGlobalHandlers.
type globalHandlers struct {
	byName map[string]map[string][]globalHandler
	builds *gobuild.Builds
}

// globalHandler is the id of a function or method, and the build constraint
// of its file.
type globalHandler struct{ id, constraint string }

// newGlobalHandlers indexes the declarations of each language of active.
func newGlobalHandlers(decls []symbols.Declarations, active map[string][]routes.Detector, builds *gobuild.Builds) *globalHandlers {
	g := &globalHandlers{byName: make(map[string]map[string][]globalHandler, len(active)), builds: builds}
	for lang := range active {
		g.byName[lang] = make(map[string][]globalHandler)
	}
	for _, d := range decls {
		names := g.byName[d.Language]
		if d.Err != nil || names == nil {
			continue
		}
		for _, n := range d.Nodes {
			if n.Kind == goextract.KindFunction || n.Kind == goextract.KindMethod {
				names[n.Name] = append(names[n.Name], globalHandler{n.Id, d.BuildConstraint})
			}
		}
	}
	for _, names := range g.byName {
		for name, handlers := range names {
			slices.SortFunc(handlers, func(a, b globalHandler) int {
				return cmp.Or(cmp.Compare(a.constraint, b.constraint), cmp.Compare(a.id, b.id))
			})
			names[name] = slices.CompactFunc(handlers, func(a, b globalHandler) bool { return a.constraint == b.constraint })
		}
	}
	return g
}

// find returns the handler name for a route in a file of language with
// build: of the handlers in the build, the one with the lowest id. So the
// answer does not depend on the order of the files, as with symbols.Pick.
func (g *globalHandlers) find(language, name string, build *gobuild.FileBuild) (id string, ok bool) {
	for _, h := range g.byName[language][name] {
		if (!ok || h.id < id) && build.Sees(h.constraint) {
			id, ok = h.id, true
		}
	}
	return id, ok
}

// routeManifestText reads language's own manifest file(s) at repoRoot,
// concatenated raw (never parsed) — exactly what every registered
// Detector.Signature for that language needs (D-09's opt-in gate) and
// nothing more. A missing/unreadable manifest degrades to an empty
// string, never an error (T-05-Manifest: accept, no crash — the same
// "descriptor absent" tolerance every languages_*.go descriptor reader
// already follows), which simply means no detector for that language
// fires.
func routeManifestText(language, root string) string {
	switch language {
	case "go":
		return readFileOrEmpty(filepath.Join(root, "go.mod"))
	case "java":
		return readFileOrEmpty(filepath.Join(root, "pom.xml")) +
			readFileOrEmpty(filepath.Join(root, "build.gradle")) +
			readFileOrEmpty(filepath.Join(root, "build.gradle.kts"))
	case "csharp":
		return csprojManifestText(root)
	case "python":
		return readFileOrEmpty(filepath.Join(root, "pyproject.toml")) +
			readFileOrEmpty(filepath.Join(root, "requirements.txt")) +
			readFileOrEmpty(filepath.Join(root, "Pipfile"))
	case "typescript", "tsx", "javascript":
		return readFileOrEmpty(filepath.Join(root, "package.json"))
	default:
		return ""
	}
}

func readFileOrEmpty(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(data)
}

// csprojManifestText concatenates every *.csproj file under root (a C#
// project's csproj is commonly nested one or more directories below the
// repo root, unlike go.mod/package.json — languages_csharp.go's own
// readCSharpDescriptor only reads a root-level *.csproj for module
// identity, but a dependency signature like Microsoft.AspNetCore can live
// in ANY csproj in the tree, so this walk is intentionally broader). It
// skips the directories that the DirFilter of root skips, as Discover
// does.
func csprojManifestText(root string) string {
	var sb strings.Builder
	// A filter that cannot resolve the index is the zero DirFilter, which
	// skips by name only: this scan is best effort.
	filter, _ := discover.NewDirFilter(root)
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil //nolint:nilerr // best-effort manifest scan, never fails the caller
		}
		if d.IsDir() {
			if p != root && filter.SkipDir(p) {
				return fs.SkipDir
			}
			return nil
		}
		if strings.EqualFold(filepath.Ext(d.Name()), ".csproj") {
			if data, err := os.ReadFile(p); err == nil {
				sb.Write(data)
				sb.WriteByte('\n')
			}
		}
		return nil
	})
	return sb.String()
}
