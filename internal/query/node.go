package query

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/realpath"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// resolveSourcePath resolves relPath against the Engine's repo root and
// confines it there (T-03-06-Path, V5): an absolute path, an empty path,
// or any path that filepath.Clean/filepath.Rel resolves outside repoRoot
// is rejected before any filesystem call is made. This is the single path
// safety gate Node (file mode) and Explore share.
//
// The string-level Clean/Rel check alone is not sufficient (WR-03): if
// relPath or an intermediate directory is a symlink pointing outside
// repoRoot, the string-level check sees only the in-repo path text and
// would let it through, while os.ReadFile silently follows the symlink to
// wherever it actually points. After the string-level check passes,
// filepath.EvalSymlinks resolves both the repo root and the candidate
// path to their real, symlink-free form and re-verifies confinement
// against those resolved paths (comparing resolved-to-resolved, not
// resolved-to-unresolved, since the repo root itself may sit under a
// symlinked path — e.g. macOS's /tmp -> /private/tmp).
func (e *Engine) resolveSourcePath(relPath string) (string, error) {
	if e.repoRoot == "" {
		return "", fmt.Errorf("query: engine has no repo root configured for source reads")
	}
	if relPath == "" {
		return "", invalidArgumentf("query: empty file path")
	}
	if filepath.IsAbs(relPath) {
		return "", invalidArgumentf("query: absolute path %q is not allowed", relPath)
	}

	cleaned := filepath.Clean(relPath)
	if cleaned == ".." || strings.HasPrefix(cleaned, ".."+string(filepath.Separator)) {
		return "", invalidArgumentf("query: path %q escapes the repo root", relPath)
	}

	root, err := filepath.Abs(e.repoRoot)
	if err != nil {
		return "", err
	}
	abs := filepath.Join(root, cleaned)

	if !realpath.Within(root, abs) {
		return "", invalidArgumentf("query: path %q escapes the repo root", relPath)
	}

	// WR-03: re-verify confinement after resolving symlinks, so a
	// symlink inside the repo cannot point outside repoRoot.
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	resolvedAbs, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", err
	}
	if !realpath.Within(resolvedRoot, resolvedAbs) {
		return "", invalidArgumentf("query: path %q escapes the repo root", relPath)
	}

	return abs, nil
}

// ValidateRepoRelativePath exposes resolveSourcePath's confinement gate to
// callers outside this package, for validation only — it returns just the
// error, discarding the resolved absolute path resolveSourcePath computes
// as a byproduct. This is the same "wrapper over the existing confinement
// gate, not a second read path" pattern SourceFor already documents:
// GetPermalink (plan 03-05, SRV-05) needs to confirm a caller-supplied
// path is safe without reading the file it names, and this wrapper lets
// it do so through the ONE gate GetNodeDetail, Explore and the MCP path
// all already share, rather than duplicating any of resolveSourcePath's
// logic.
func (e *Engine) ValidateRepoRelativePath(relPath string) error {
	_, err := e.resolveSourcePath(relPath)
	return err
}

// readSourceFile reads relPath fresh from disk, confined to the repo root
// (resolveSourcePath) — the shared "read fresh from disk" primitive Node
// (file mode) and Explore both use (D-05a).
func (e *Engine) readSourceFile(relPath string) ([]byte, error) {
	abs, err := e.resolveSourcePath(relPath)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(abs)
}

// generatedFilePatterns is the documented GENERATED_PATTERNS list,
// captured as a constant list (D-07, RESEARCH §7,
// extraction/generated-detection.js:27-82) — the primary sort key for
// NODE-01's multi-def enumeration (generated files last). Do not
// reorder, add, or drop entries without re-verifying against the frozen
// RESEARCH capture; this is a byte-for-byte transcription of the regex
// set, not an approximation.
var generatedFilePatterns = []*regexp.Regexp{
	regexp.MustCompile(`\.pb\.go$`),
	regexp.MustCompile(`\.pulsar\.go$`),
	regexp.MustCompile(`_grpc\.pb\.go$`),
	regexp.MustCompile(`_mock\.go$`),
	regexp.MustCompile(`_mocks\.go$`),
	regexp.MustCompile(`^mock_[^/]+\.go$`),
	regexp.MustCompile(`\.generated\.[jt]sx?$`),
	regexp.MustCompile(`\.gen\.[jt]sx?$`),
	regexp.MustCompile(`\.pb\.[jt]s$`),
	regexp.MustCompile(`_pb\.[jt]s$`),
	regexp.MustCompile(`_grpc_pb\.[jt]s$`),
	regexp.MustCompile(`\.min\.m?js$`),
	regexp.MustCompile(`_pb2(_grpc)?\.py$`),
	regexp.MustCompile(`_pb2\.pyi$`),
	regexp.MustCompile(`\.pb\.(cc|h)$`),
	regexp.MustCompile(`\.g\.cs$`),
	regexp.MustCompile(`Grpc\.cs$`),
	regexp.MustCompile(`OuterClass\.java$`),
	regexp.MustCompile(`Grpc\.java$`),
	regexp.MustCompile(`\.pb\.swift$`),
	regexp.MustCompile(`\.g\.dart$`),
	regexp.MustCompile(`\.freezed\.dart$`),
	regexp.MustCompile(`\.pb\.dart$`),
	regexp.MustCompile(`\.pbgrpc\.dart$`),
	regexp.MustCompile(`\.chopper\.dart$`),
	regexp.MustCompile(`\.generated\.rs$`),
}

// isGeneratedFile reports whether filePath matches the documented
// generated-file predicate (D-07) — used as NODE-01's multi-def sort's primary key so
// hand-written definitions surface before generated/vendored duplicates
// sharing the same symbol name.
func isGeneratedFile(filePath string) bool {
	for _, p := range generatedFilePatterns {
		if p.MatchString(filePath) {
			return true
		}
	}
	return false
}

// nodesNamed returns every node whose Name equals symbol, overload_set
// nodes included. Each query that resolves a bare name makes this one
// full IterateNodes scan, because no index by name exists (D-03).
func (e *Engine) nodesNamed(symbol string) ([]*schema.Node, error) {
	it, err := e.reader.IterateNodes()
	if err != nil {
		return nil, err
	}
	defer it.Close()

	var matches []*schema.Node
	for it.Next() {
		if n := it.Node(); n.Name == symbol {
			matches = append(matches, n)
		}
	}
	return matches, it.Err()
}

// enumerateSymbolDefs returns EVERY definition named symbol instead of
// one winner (NODE-01), in the order of definitionsOf.
func (e *Engine) enumerateSymbolDefs(symbol string) ([]*schema.Node, error) {
	named, err := e.nodesNamed(symbol)
	if err != nil {
		return nil, err
	}
	return definitionsOf(named), nil
}

// definitionsOf keeps the nodes of named that are definitions: an
// overload set is not a definition, its overloads are. The result is
// sorted generated files last, then by lowest Id, so repeated calls give
// the same order.
func definitionsOf(named []*schema.Node) []*schema.Node {
	var defs []*schema.Node
	for _, n := range named {
		if n.Kind != goextract.KindOverloadSet {
			defs = append(defs, n)
		}
	}
	sort.SliceStable(defs, func(i, j int) bool {
		gi, gj := isGeneratedFile(defs[i].FilePath), isGeneratedFile(defs[j].FilePath)
		if gi != gj {
			return !gi // non-generated first
		}
		return defs[i].Id < defs[j].Id
	})
	return defs
}

// normalizeNarrowPath canonicalizes a path for narrowNodeMatches's
// fileHint comparison (RESEARCH §9): backslash->slash, then lowercased,
// so a hint typed with the "wrong" separator or casing still matches.
func normalizeNarrowPath(p string) string {
	return strings.ToLower(strings.ReplaceAll(p, "\\", "/"))
}

// filterByFile keeps the nodes whose normalized path contains the
// normalized hint. A node with no file never matches. `node --file` uses
// the result as a preference, and callers, callees and impact use it as
// a hard filter.
func filterByFile(nodes []*schema.Node, hint string) []*schema.Node {
	fh := normalizeNarrowPath(hint)
	var kept []*schema.Node
	for _, n := range nodes {
		if n.FilePath != "" && strings.Contains(normalizeNarrowPath(n.FilePath), fh) {
			kept = append(kept, n)
		}
	}
	return kept
}

// absInt32 returns the absolute value of n.
func absInt32(n int32) int32 {
	if n < 0 {
		return -n
	}
	return n
}

// narrowBySignature keeps the matches whose parameter types are the
// types in signature. When none matches, the error lists the signatures
// the symbol has.
func narrowBySignature(symbol string, matches []*schema.Node, signature string) ([]*schema.Node, error) {
	var kept []*schema.Node
	var signatures []string
	for _, n := range matches {
		if n.Kind != goextract.KindFunction && n.Kind != goextract.KindMethod {
			continue
		}
		signatures = append(signatures, compactSignature(n.Signature))
		if matchesSignature(n, signature) {
			kept = append(kept, n)
		}
	}
	if len(kept) > 0 {
		return kept, nil
	}
	sort.Strings(signatures)
	signatures = slices.Compact(signatures)
	if len(signatures) == 0 {
		return nil, notFoundf("query: no overload of %q has the signature %q: %q is not a function or method", symbol, signature, symbol)
	}
	return nil, notFoundf("query: no overload of %q has the signature %q; the signatures are %s", symbol, signature, strings.Join(signatures, ", "))
}

// narrowNodeMatches filters matches by an optional fileHint and/or
// lineHint (NODE-03, RESEARCH §9) — a PURE in-memory filter over the
// already-enumerated slice: it opens no file handle and performs no
// fresh disk read keyed on the raw hint (T-01-06 — the file-READ path
// stays behind resolveSourcePath/readSourceFile). fileHint matches when
// the normalized node path ends with or contains the normalized hint;
// the working set is only replaced when the filtered result is
// non-empty. lineHint first prefers a def whose [StartLine,EndLine]
// contains it, falling back to the single nearest def by
// |StartLine-lineHint| when none contains it. The final result is never
// empty as long as matches was non-empty — every stage is a
// best-effort narrowing, never a hard filter that can zero out the set.
func narrowNodeMatches(matches []*schema.Node, fileHint string, lineHint *int) []*schema.Node {
	if len(matches) <= 1 {
		return matches
	}
	if fileHint == "" && lineHint == nil {
		return matches
	}

	narrowed := matches
	if fileHint != "" {
		if byFile := filterByFile(narrowed, fileHint); len(byFile) > 0 {
			narrowed = byFile // only replace if non-empty
		}
	}

	if lineHint != nil && len(narrowed) > 1 {
		line := int32(*lineHint)
		var containing []*schema.Node
		for _, n := range narrowed {
			end := n.EndLine
			if end == 0 {
				end = n.StartLine
			}
			if n.StartLine <= line && end >= line {
				containing = append(containing, n)
			}
		}
		if len(containing) > 0 {
			narrowed = containing
		} else {
			nearest := narrowed[0]
			best := absInt32(nearest.StartLine - line)
			for _, n := range narrowed[1:] {
				if d := absInt32(n.StartLine - line); d < best {
					nearest, best = n, d
				}
			}
			narrowed = []*schema.Node{nearest}
		}
	}

	if len(narrowed) > 0 {
		return narrowed // final guard: never assign an empty working set
	}
	return matches
}

// resolveNodeForDetail resolves symbol in file to a concrete node for
// Node's symbol-detail mode (the CLI's `-f` disambiguation flag, matching
// the golden `node "mergeStyle" -f internal/cli/finish.go` command). It
// scans for nodes matching both name and file exactly, and picks the
// lexicographically lowest Id among ties, so repeated calls agree.
func (e *Engine) resolveNodeForDetail(symbol, file string) (*schema.Node, error) {
	it, err := e.reader.IterateNodes()
	if err != nil {
		return nil, err
	}
	defer it.Close()

	var candidates []*schema.Node
	for it.Next() {
		n := it.Node()
		if n.Name == symbol && n.FilePath == file {
			candidates = append(candidates, n)
		}
	}
	if err := it.Err(); err != nil {
		return nil, err
	}
	if len(candidates) == 0 {
		// WR-08: classified, like every sibling rejection in this
		// package, so mapEngineError can answer CodeNotFound by
		// errors.Is rather than by message text. The message bytes are
		// unchanged — classifiedError.Error() returns msg verbatim — so
		// no golden or CLI output moves. This error is currently
		// swallowed by buildNodeDetail's fast path, which is exactly why
		// it was easy to miss: the moment anything calls this directly,
		// or the fast path starts propagating, an unmistakable not-found
		// would surface as CodeInternal with a message that reads
		// perfectly correct.
		return nil, notFoundf("query: symbol %q not found in file %q", symbol, file)
	}

	// A declaration outside every inline module comes first, so a test
	// function does not take the place of the function that it tests.
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if (a.Module == "") != (b.Module == "") {
			return a.Module == ""
		}
		return a.Id < b.Id
	})
	return candidates[0], nil
}

// Node renders symbol detail (QRY-02, D-05b) when symbol is non-empty, or
// a line-numbered verbatim file read when symbol is empty and file is
// given. file additionally disambiguates symbol when both are supplied.
// line is an optional NODE-03 narrowing hint (RESEARCH §9).
//
// Node is a THIN WRAPPER over buildNodeDetail (D-01, ENG-01): it gathers
// exactly once via the single shared builder — the same one
// (*Engine).NodeDetail calls — then switches on the returned Mode and
// calls the matching existing PURE render function
// (renderNumberedSource / RenderNode / RenderNodeMultiDef through a thin
// adapter closure over the already-built MultiDefDetail). Node never
// gathers a second time and never diverges from what NodeDetail would
// return for the same arguments — CLI, MCP and UI cannot disagree about
// what a node is.
func (e *Engine) Node(symbol, file string, line *int) (string, error) {
	return e.NodeSelected(Selector{Symbol: symbol}, file, line)
}

// NodeSelected is Node with sel.Signature selecting one overload, as
// `--signature` does.
func (e *Engine) NodeSelected(sel Selector, file string, line *int) (string, error) {
	d, err := e.buildNodeDetail(sel.Symbol, file, line, sel.Signature)
	if err != nil {
		return "", err
	}

	switch d.Mode {
	case NodeDetailModeFile:
		return renderNumberedSource(d.File.Source), nil
	case NodeDetailModeSingleDef:
		return RenderNode(d.Definition), nil
	default:
		return RenderNodeMultiDef(d.Multi.Symbol, d.Multi.Matches, d.Multi.Definition)
	}
}

// fetchCalls resolves node's forward "calls" edges into their target
// nodes, skipping a dangling target rather than aborting the render
// (WR-04) — shared by the single-def and multi-def render paths so the
// edge-read logic exists in exactly one place.
func (e *Engine) fetchCalls(node *schema.Node) ([]*schema.Node, error) {
	return e.fetchTargets(node, func(edge *schema.Edge) bool { return edge.Kind == goextract.RefKindCalls })
}

// fetchTargets resolves the targets of node's outgoing edges that keep
// accepts, in edge order, and skips a dangling target (WR-04).
func (e *Engine) fetchTargets(node *schema.Node, keep func(*schema.Edge) bool) ([]*schema.Node, error) {
	it, err := e.reader.IterateEdges(node.Id)
	if err != nil {
		return nil, err
	}
	defer it.Close()

	var targets []*schema.Node
	for it.Next() {
		edge := it.Edge()
		if !keep(edge) {
			continue
		}
		target, err := e.reader.GetNode(edge.Target)
		if err != nil {
			// WR-04: a dangling target is skipped rather than aborting
			// the whole node detail render.
			if errors.Is(err, graphstore.ErrNotFound) {
				continue
			}
			return nil, err
		}
		targets = append(targets, target)
	}
	if err := it.Err(); err != nil {
		return nil, err
	}
	return targets, nil
}

// sourceEdge is one source node of a reverse index entry, with its edge.
type sourceEdge struct {
	Node *schema.Node
	Edge *schema.Edge
}

// fetchSources resolves the sources of node's edges in a pre-built
// reverse index (BuildReverseAdjacency or buildAccessIndex), in index
// order, skipping a dangling source rather than aborting the render
// (WR-04). idx is passed in (rather than rebuilt per call) so the
// multi-def path, which fetches trails for up to HARD_CAP candidates,
// builds it once and shares it, instead of paying its O(edges) cost once
// per candidate.
func (e *Engine) fetchSources(node *schema.Node, idx map[string][]*schema.Edge) ([]sourceEdge, error) {
	var sources []sourceEdge
	for _, edge := range idx[node.Id] {
		src, err := e.reader.GetNode(edge.Source)
		if err != nil {
			// WR-04: skip a dangling reverse-edge source.
			if errors.Is(err, graphstore.ErrNotFound) {
				continue
			}
			return nil, err
		}
		sources = append(sources, sourceEdge{Node: src, Edge: edge})
	}
	return sources, nil
}

// sourceNodes returns the nodes of sources in order, and nil for none.
func sourceNodes(sources []sourceEdge) []*schema.Node {
	var nodes []*schema.Node
	for _, s := range sources {
		nodes = append(nodes, s.Node)
	}
	return nodes
}
