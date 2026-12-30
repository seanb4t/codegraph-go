package extract

import (
	"errors"
	"fmt"
	"sort"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/indexer/nodeid"
	"github.com/seanb4t/codegraph-go/internal/parser"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// ProjectDescriptor resolves a repo's per-language module/namespace
// identity (go.mod, pom.xml, *.csproj, package.json+tsconfig.json,
// pyproject.toml, Cargo.toml, ...), with one descriptor per repo root
// (D-03). Go's existing
// go.mod path resolution (languages_go.go) is the first implementation of
// this hook; Wave 2 (discover.go's generalization) adds the remaining
// per-language descriptor parsers behind this same interface.
type ProjectDescriptor interface {
	// ModulePath returns the descriptor's resolved base identity — a Go
	// module path today; a Java/C# root package/namespace, a Python
	// project root, or a TS/JS resolved package name for later languages.
	ModulePath() string
}

// LanguageSpec is the single source of truth for one language's
// parser+extractor+ModuleKey selection (D-01). Every subsequent wave
// (discovery, extract, resolve, per-language extractors, dispatch,
// routing) reads this registry — nothing else can land before it.
type LanguageSpec struct {
	// ID is the language's stable registry key ("go", "java", "csharp",
	// "python", "typescript", ...).
	ID string

	// Extensions are the file extensions (including the leading ".") this
	// language claims during discovery.
	Extensions []string

	// NewParser constructs a fresh parser.Parser for this language, routed
	// through the parser.Parser seam (and, for the CGo backend, the
	// MaxSourceBytes ceiling in newCGoParser/Parse — Security Domain V5).
	NewParser func() (parser.Parser, error)

	// Extract walks one file's already-parsed syntax tree into a
	// goextract.FileResult. moduleKey is this language's cross-file
	// symbol-index key for the file (Go's importPath is the first
	// instance of this concept; other languages compute a structurally
	// different key via ModuleKey below).
	Extract func(p parser.Parser, moduleKey, relPath string, src []byte) (goextract.FileResult, error)

	// ModuleKey computes this language's cross-file symbol-index key for a
	// discovered file, given the repo's resolved ProjectDescriptor (which
	// may be nil if this language's descriptor could not be resolved — a
	// file whose language has no descriptor still gets extracted with
	// path-based identity per D-03, so implementations must tolerate a
	// nil descriptor rather than panicking).
	ModuleKey func(descriptor ProjectDescriptor, relPath string) string

	// Descriptor parses this language's manifest (go.mod, pom.xml,
	// *.csproj, pyproject.toml, package.json+tsconfig.json, ...) once per
	// repo root to resolve module/namespace identity for the whole repo. A
	// language with a manifest per package, as Rust, returns a descriptor
	// that reads each manifest when ModuleKey first needs it.
	Descriptor func(root string) (ProjectDescriptor, error)

	// DefaultVisibility is the visibility that the language gives a type
	// with no access modifier, or "" for a language without such a rule.
	// When several files emit one node id, the merged node takes the first
	// visibility that differs from it (symbols.Declarations).
	DefaultVisibility string
}

// registry and extToLang are package-level, looked up by a stable string
// ID (or extension), never rebuilt per call — the same "registry-keyed-by-
// ID" shape already established by parser/cgo's per-language constructors
// and symbolindex.go's map-based indexing (PATTERNS.md §Registry-keyed-by-ID).
var (
	registry  = map[string]LanguageSpec{}
	extToLang = map[string]string{}
)

// registerLanguage indexes spec by its ID and by each of its Extensions.
// Called from each language's own init() (see languages_go.go).
func Register(spec LanguageSpec) {
	registry[spec.ID] = spec
	for _, ext := range spec.Extensions {
		extToLang[ext] = spec.ID
	}
}

// ByID returns the registered LanguageSpec for id, if any.
func ByID(id string) (LanguageSpec, bool) {
	spec, ok := registry[id]
	return spec, ok
}

// ByExt returns the registered LanguageSpec whose Extensions
// includes ext (including the leading "."), if any.
func ByExt(ext string) (LanguageSpec, bool) {
	id, ok := extToLang[ext]
	if !ok {
		return LanguageSpec{}, false
	}
	return ByID(id)
}

// RegisteredLanguageIDs returns every language ID currently registered in
// the LanguageSpec registry (D-01), sorted ascending. This is the D-11
// capability matrix's source of truth for "which languages must the
// human-/machine-readable coverage matrix cover" —
// internal/indexer/capability/matrix_test.go consumes this to assert the
// matrix descriptor covers exactly the registered languages, no missing,
// no extra.
func RegisteredLanguageIDs() []string {
	ids := make([]string, 0, len(registry))
	for id := range registry {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// RegisteredLanguageExtensions returns a copy of the extension -> language
// ID map built from every registered LanguageSpec's Extensions (WR-02).
// This is the disk-backed source of truth for "which file extension maps
// to which language" — web/highlight_extension_coverage_test.go binds
// web/src/lib/highlight.ts's hand-transcribed EXTENSION_LANGUAGE map back
// to this registry so a new or changed extension in a LanguageSpec cannot
// silently narrow the SPA's population the way memory-v4zqxrz6b3 names:
// a subject added here without a corresponding change on the TS side
// would otherwise pass by being absent from both sides at once.
func RegisteredLanguageExtensions() map[string]string {
	out := make(map[string]string, len(extToLang))
	for ext, id := range extToLang {
		out[ext] = id
	}
	return out
}

// File extracts one file's source with spec and the parser p. moduleKey is
// the file's cross-file symbol-index key. A per-file problem is recorded on
// the result's Err, and a non-nil error means the batch cannot go on. A file
// whose text passes nodeid.MaxText gets a new result with no symbols, so
// nothing of the text stays.
func File(spec LanguageSpec, p parser.Parser, moduleKey, relPath string, src []byte) (goextract.FileResult, error) {
	var r goextract.FileResult
	err := nodeid.Bounded(func() (err error) {
		r, err = spec.Extract(p, moduleKey, relPath, src)
		return err
	})
	if errors.Is(err, nodeid.ErrTooMuchText) {
		r = goextract.NewFileResult(spec.ID, moduleKey, relPath, src)
		r.Err = err
		return r, nil
	}
	if err != nil {
		return goextract.FileResult{}, fmt.Errorf("indexer: extracting %s: %w", relPath, err)
	}
	for _, en := range r.Nodes {
		en.Node.InterfaceMethods = schemaMethodSpecs(r.InterfaceMethods[en.Node.Id])
	}
	return r, nil
}

// schemaMethodSpecs converts an interface's extracted method specs to
// their stored form, or nil when there are none.
func schemaMethodSpecs(specs []goextract.MethodSpec) []*schema.MethodSpec {
	if len(specs) == 0 {
		return nil
	}
	out := make([]*schema.MethodSpec, len(specs))
	for i, s := range specs {
		out[i] = &schema.MethodSpec{Name: s.Name, Arity: s.Arity}
	}
	return out
}
