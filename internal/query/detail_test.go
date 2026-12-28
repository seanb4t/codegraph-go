package query

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/schema"
	"github.com/seanb4t/codegraph-go/internal/testtree"
	"pgregory.net/rapid"
)

// newDetailFixtureEngine builds a small, fully-controlled Engine over an
// in-repo t.TempDir() fixture — not a fetched corpus (the corpus-scale
// proof is plan 01-02's TestGoldensMatchLiveEngineOutput oracle; this
// file's job is the NodeDetail shape contract). It follows node_test.go's
// existing traverseFakeReader pattern (see traverse_test.go), paired with
// NewWithRoot over a real temp directory so readSourceFile's on-disk
// reads exercise real files, not a mock.
//
// Node/edge shape:
//   - Alpha:  1 match,  Calls=[Beta],  CalledBy=[Gamma]  (single-def, non-trivial)
//   - Beta:   not queried directly; exists only as Alpha/Multi1's call target
//   - Gamma:  1 match,  Calls=[Alpha], CalledBy=nil
//   - Solo:   1 match,  Calls=nil,     CalledBy=nil       (nilness-preservation case)
//   - Multi:  2 matches (multi01 Calls=[Beta], multi02 Calls=nil) — proves
//     each multi-def candidate's Definition returns THAT candidate's own
//     source/calls/calledBy, not a shared or collapsed value.
func newDetailFixtureEngine(t *testing.T) *Engine {
	t.Helper()
	dir := t.TempDir()

	nodes := map[string]*schema.Node{
		"alpha1":  {Id: "alpha1", Name: "Alpha", Kind: "function", FilePath: "alpha.go", StartLine: 1, EndLine: 3, Signature: "func Alpha()"},
		"beta1":   {Id: "beta1", Name: "Beta", Kind: "function", FilePath: "beta.go", StartLine: 1, EndLine: 3, Signature: "func Beta()"},
		"gamma1":  {Id: "gamma1", Name: "Gamma", Kind: "function", FilePath: "gamma.go", StartLine: 1, EndLine: 3, Signature: "func Gamma()"},
		"solo1":   {Id: "solo1", Name: "Solo", Kind: "function", FilePath: "solo.go", StartLine: 1, EndLine: 3, Signature: "func Solo()"},
		"multi01": {Id: "multi01", Name: "Multi", Kind: "function", FilePath: "multi1.go", StartLine: 1, EndLine: 3, Signature: "func Multi() // 1"},
		"multi02": {Id: "multi02", Name: "Multi", Kind: "function", FilePath: "multi2.go", StartLine: 1, EndLine: 3, Signature: "func Multi() // 2"},
	}
	edges := []*schema.Edge{
		{Source: "alpha1", Target: "beta1", Kind: goextract.RefKindCalls},
		{Source: "gamma1", Target: "alpha1", Kind: goextract.RefKindCalls},
		{Source: "multi01", Target: "beta1", Kind: goextract.RefKindCalls},
	}

	files := map[string]string{
		"alpha.go":   "package p\n\nfunc Alpha() {}\n",
		"beta.go":    "package p\n\nfunc Beta() {}\n",
		"gamma.go":   "package p\n\nfunc Gamma() {}\n",
		"solo.go":    "package p\n\nfunc Solo() {}\n",
		"multi1.go":  "package p\n\nfunc Multi() {} // 1\n",
		"multi2.go":  "package p\n\nfunc Multi() {} // 2\n",
		"readme.txt": "hello\nworld\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatalf("write fixture file %s: %v", name, err)
		}
	}

	return NewWithRoot(&traverseFakeReader{nodes: nodes, edges: edges}, dir)
}

// TestNodeDetailCoversAllThreeShapes pins D-02: NodeDetail covers all
// three shapes Node() can return, with exactly one of File, Definition
// and Multi populated per mode.
func TestNodeDetailCoversAllThreeShapes(t *testing.T) {
	e := newDetailFixtureEngine(t)

	t.Run("file", func(t *testing.T) {
		d, err := e.NodeDetail("", "readme.txt", nil)
		if err != nil {
			t.Fatalf("NodeDetail(file): unexpected error: %v", err)
		}
		if d.Mode != NodeDetailModeFile {
			t.Fatalf("NodeDetail(file): got Mode %v, want NodeDetailModeFile", d.Mode)
		}
		if d.File == nil || d.Definition != nil || d.Multi != nil {
			t.Fatalf("NodeDetail(file): got File=%v Definition=%v Multi=%v, want ONLY File non-nil", d.File, d.Definition, d.Multi)
		}
		want, err := os.ReadFile(filepath.Join(e.repoRoot, "readme.txt"))
		if err != nil {
			t.Fatalf("read fixture file: %v", err)
		}
		if !bytes.Equal(d.File.Source, want) {
			t.Fatalf("NodeDetail(file): Source = %q, want %q", d.File.Source, want)
		}
	})

	t.Run("single-def", func(t *testing.T) {
		d, err := e.NodeDetail("Alpha", "", nil)
		if err != nil {
			t.Fatalf("NodeDetail(Alpha): unexpected error: %v", err)
		}
		if d.Mode != NodeDetailModeSingleDef {
			t.Fatalf("NodeDetail(Alpha): got Mode %v, want NodeDetailModeSingleDef", d.Mode)
		}
		if d.Definition == nil || d.File != nil || d.Multi != nil {
			t.Fatalf("NodeDetail(Alpha): got File=%v Definition=%v Multi=%v, want ONLY Definition non-nil", d.File, d.Definition, d.Multi)
		}
		got, err := e.Node("Alpha", "", nil)
		if err != nil {
			t.Fatalf("Node(Alpha): unexpected error: %v", err)
		}
		want := RenderNode(d.Definition)
		if got != want {
			t.Fatalf("Node(Alpha) = %q, want RenderNode(d.Definition) = %q", got, want)
		}
	})

	t.Run("multi-def", func(t *testing.T) {
		d, err := e.NodeDetail("Multi", "", nil)
		if err != nil {
			t.Fatalf("NodeDetail(Multi): unexpected error: %v", err)
		}
		if d.Mode != NodeDetailModeMultiDef {
			t.Fatalf("NodeDetail(Multi): got Mode %v, want NodeDetailModeMultiDef", d.Mode)
		}
		if d.Multi == nil || d.File != nil || d.Definition != nil {
			t.Fatalf("NodeDetail(Multi): got File=%v Definition=%v Multi=%v, want ONLY Multi non-nil", d.File, d.Definition, d.Multi)
		}
		if d.Multi.Symbol != "Multi" {
			t.Fatalf("NodeDetail(Multi): Multi.Symbol = %q, want %q", d.Multi.Symbol, "Multi")
		}
		if len(d.Multi.Matches) != 2 {
			t.Fatalf("NodeDetail(Multi): got %d matches, want 2", len(d.Multi.Matches))
		}

		// Each candidate's Definition must return THAT candidate's own
		// source, calls and called-by — not a shared or collapsed value.
		for _, m := range d.Multi.Matches {
			dd, err := d.Multi.Definition(m)
			if err != nil {
				t.Fatalf("Multi.Definition(%s): unexpected error: %v", m.Id, err)
			}
			if dd.Node != m {
				t.Fatalf("Multi.Definition(%s): Node = %v, want the same match pointer %v", m.Id, dd.Node, m)
			}
			wantSource, err := os.ReadFile(filepath.Join(e.repoRoot, m.FilePath))
			if err != nil {
				t.Fatalf("read fixture file %s: %v", m.FilePath, err)
			}
			if !bytes.Equal(dd.Source, wantSource) {
				t.Fatalf("Multi.Definition(%s): Source = %q, want %q", m.Id, dd.Source, wantSource)
			}
			switch m.Id {
			case "multi01":
				if len(dd.Calls) != 1 || dd.Calls[0].Id != "beta1" {
					t.Fatalf("Multi.Definition(multi01): Calls = %v, want exactly [beta1]", dd.Calls)
				}
			case "multi02":
				if dd.Calls != nil {
					t.Fatalf("Multi.Definition(multi02): Calls = %v, want nil (multi02 calls nothing)", dd.Calls)
				}
			default:
				t.Fatalf("unexpected match id %q in Multi.Matches", m.Id)
			}
		}
	})
}

// TestNodeDetailSingleVsMultiBoundary pins that the single/multi split is
// at the COUNT of narrowed matches — exactly one versus exactly two —
// never a heuristic.
func TestNodeDetailSingleVsMultiBoundary(t *testing.T) {
	e := newDetailFixtureEngine(t)

	t.Run("exactly-one-match", func(t *testing.T) {
		d, err := e.NodeDetail("Alpha", "", nil)
		if err != nil {
			t.Fatalf("NodeDetail(Alpha): unexpected error: %v", err)
		}
		if d.Mode != NodeDetailModeSingleDef {
			t.Fatalf("NodeDetail(Alpha): got Mode %v, want NodeDetailModeSingleDef for a symbol narrowing to exactly one match", d.Mode)
		}
	})

	t.Run("exactly-two-matches", func(t *testing.T) {
		d, err := e.NodeDetail("Multi", "", nil)
		if err != nil {
			t.Fatalf("NodeDetail(Multi): unexpected error: %v", err)
		}
		if d.Mode != NodeDetailModeMultiDef {
			t.Fatalf("NodeDetail(Multi): got Mode %v, want NodeDetailModeMultiDef for a symbol narrowing to exactly two matches", d.Mode)
		}
		if len(d.Multi.Matches) != 2 {
			t.Fatalf("NodeDetail(Multi): got %d matches, want exactly 2", len(d.Multi.Matches))
		}
	})
}

// TestNodeDetailPreservesFetcherNilness pins ENG-01's "the builders do
// not normalise" property: for a symbol with no callers and no callees,
// the gathered Calls/CalledBy are exactly what fetchCalls/fetchSources
// returned (nil, not an empty non-nil slice), and Node()'s rendered bytes
// are unchanged from what RenderNode produces over that exact detail.
// This asserts the extraction does not normalise; it makes no claim
// about how the renderer itself treats a nil slice.
func TestNodeDetailPreservesFetcherNilness(t *testing.T) {
	e := newDetailFixtureEngine(t)

	d, err := e.NodeDetail("Solo", "", nil)
	if err != nil {
		t.Fatalf("NodeDetail(Solo): unexpected error: %v", err)
	}
	if d.Mode != NodeDetailModeSingleDef || d.Definition == nil {
		t.Fatalf("NodeDetail(Solo): got Mode %v Definition %v, want NodeDetailModeSingleDef with a non-nil Definition", d.Mode, d.Definition)
	}
	if d.Definition.Calls != nil {
		t.Fatalf("NodeDetail(Solo): Definition.Calls = %#v, want exactly nil (fetchCalls returned nil; must not be normalised to an empty slice)", d.Definition.Calls)
	}
	if d.Definition.CalledBy != nil {
		t.Fatalf("NodeDetail(Solo): Definition.CalledBy = %#v, want exactly nil (fetchSources returned nil; must not be normalised to an empty slice)", d.Definition.CalledBy)
	}

	got, err := e.Node("Solo", "", nil)
	if err != nil {
		t.Fatalf("Node(Solo): unexpected error: %v", err)
	}
	want := RenderNode(d.Definition)
	if got != want {
		t.Fatalf("Node(Solo) = %q, want RenderNode over the preserved-nil detail = %q", got, want)
	}
}

// TestNodeDetailErrorsMatchNode pins that Node() and (*Engine).NodeDetail
// return byte-identical errors for the same three failure inputs: the
// missing-arguments error, the symbol-not-found error, and
// resolveSourcePath's repo-root confinement refusal reached through the
// file-only branch. Literals captured from internal/query/node.go's
// pre-extraction source (read in full this session): the argument error
// at Node()'s empty-symbol/empty-file branch, the not-found error after
// enumerateSymbolDefs yields nothing, and resolveSourcePath's ".."-prefix
// escape check.
func TestNodeDetailErrorsMatchNode(t *testing.T) {
	e := newDetailFixtureEngine(t)

	t.Run("empty-arguments", func(t *testing.T) {
		_, nodeErr := e.Node("", "", nil)
		_, detailErr := e.NodeDetail("", "", nil)
		if nodeErr == nil || detailErr == nil {
			t.Fatalf(`Node/NodeDetail("","",nil): got nodeErr=%v detailErr=%v, want both non-nil`, nodeErr, detailErr)
		}
		if nodeErr.Error() != detailErr.Error() {
			t.Fatalf(`Node/NodeDetail("","",nil): error strings differ: Node=%q NodeDetail=%q`, nodeErr.Error(), detailErr.Error())
		}
		const want = "query: node requires a symbol name or a file path"
		if nodeErr.Error() != want {
			t.Fatalf(`Node("","",nil) error = %q, want recorded literal %q`, nodeErr.Error(), want)
		}
	})

	t.Run("symbol-not-found", func(t *testing.T) {
		_, nodeErr := e.Node("nosuchsymbol", "", nil)
		_, detailErr := e.NodeDetail("nosuchsymbol", "", nil)
		if nodeErr == nil || detailErr == nil {
			t.Fatalf("Node/NodeDetail(nosuchsymbol): got nodeErr=%v detailErr=%v, want both non-nil", nodeErr, detailErr)
		}
		if nodeErr.Error() != detailErr.Error() {
			t.Fatalf("Node/NodeDetail(nosuchsymbol): error strings differ: Node=%q NodeDetail=%q", nodeErr.Error(), detailErr.Error())
		}
		const want = `query: symbol "nosuchsymbol" not found`
		if nodeErr.Error() != want {
			t.Fatalf("Node(nosuchsymbol) error = %q, want recorded literal %q", nodeErr.Error(), want)
		}
	})

	t.Run("path-escapes-repo-root", func(t *testing.T) {
		_, nodeErr := e.Node("", "../outside.txt", nil)
		_, detailErr := e.NodeDetail("", "../outside.txt", nil)
		if nodeErr == nil || detailErr == nil {
			t.Fatalf("Node/NodeDetail(escaping path): got nodeErr=%v detailErr=%v, want both non-nil", nodeErr, detailErr)
		}
		if nodeErr.Error() != detailErr.Error() {
			t.Fatalf("Node/NodeDetail(escaping path): error strings differ: Node=%q NodeDetail=%q", nodeErr.Error(), detailErr.Error())
		}
		const want = `query: path "../outside.txt" escapes the repo root`
		if nodeErr.Error() != want {
			t.Fatalf("Node(escaping path) error = %q, want recorded literal %q", nodeErr.Error(), want)
		}
	})
}

// TestNodeDetailMultiDefDoesNotReadSourceForUnrenderedCandidates proves
// the multi-definition laziness is real, not incidental: a fixture
// declares one more definition of "Big" than nodeMultiDefHardCap, with
// the LAST candidate (the one RenderNodeMultiDef's hard-cap early-
// continue never fetches) backed by a DIRECTORY rather than a regular
// file. os.ReadFile on a directory reliably fails with "is a directory"
// regardless of the running user's privileges — unlike a permission-bit
// approach, which a root-run test process would not observe — so this
// deterministically proves unreadability without a skip-if-root escape
// hatch. Both Node and NodeDetail must succeed (neither reads that
// candidate); asking the multi-definition value for that candidate
// explicitly must return the read error, proving the data is reachable
// on demand rather than silently swallowed.
func TestNodeDetailMultiDefDoesNotReadSourceForUnrenderedCandidates(t *testing.T) {
	dir := t.TempDir()
	const total = nodeMultiDefHardCap + 1 // one more definition than the hard cap ever fetches

	nodes := make(map[string]*schema.Node, total)
	var lastID string
	for i := 0; i < total; i++ {
		id := fmt.Sprintf("big%02d", i)
		filePath := fmt.Sprintf("big%02d.go", i)
		nodes[id] = &schema.Node{Id: id, Name: "Big", Kind: "function", FilePath: filePath, StartLine: 1, EndLine: 1, Signature: "func Big()"}

		if i == total-1 {
			if err := os.MkdirAll(filepath.Join(dir, filePath), 0o755); err != nil {
				t.Fatalf("mkdir unreadable candidate dir: %v", err)
			}
			lastID = id
			continue
		}
		content := fmt.Sprintf("package p\n\nfunc Big() {} // %d\n", i)
		if err := os.WriteFile(filepath.Join(dir, filePath), []byte(content), 0o644); err != nil {
			t.Fatalf("write fixture file %s: %v", filePath, err)
		}
	}

	e := NewWithRoot(&traverseFakeReader{nodes: nodes}, dir)

	if _, err := e.Node("Big", "", nil); err != nil {
		t.Fatalf("Node(Big): unexpected error — an out-of-cap unreadable candidate must never be read: %v", err)
	}

	d, err := e.NodeDetail("Big", "", nil)
	if err != nil {
		t.Fatalf("NodeDetail(Big): unexpected error — an out-of-cap unreadable candidate must never be read: %v", err)
	}
	if d.Mode != NodeDetailModeMultiDef {
		t.Fatalf("NodeDetail(Big): got Mode %v, want NodeDetailModeMultiDef", d.Mode)
	}

	var lastMatch *schema.Node
	for _, m := range d.Multi.Matches {
		if m.Id == lastID {
			lastMatch = m
		}
	}
	if lastMatch == nil {
		t.Fatalf("NodeDetail(Big): Matches does not include the last candidate %q", lastID)
	}

	if _, err := d.Multi.Definition(lastMatch); err == nil {
		t.Fatalf("Multi.Definition(%s): expected a read error for the directory-backed candidate, got nil — laziness is not real if this candidate was already read elsewhere", lastID)
	}
}

// TestMultiDefReverseAdjacencyBuiltOnce swaps the buildReverseAdjacency
// seam (internal/query/traverse.go) for a counting wrapper, restores it
// via t.Cleanup, and asserts the counter is exactly 1 after one
// NodeDetail call on a multi-definition symbol plus one Definition call
// per returned match — counting builds through the seam rather than
// asserting from the source.
func TestMultiDefReverseAdjacencyBuiltOnce(t *testing.T) {
	e := newDetailFixtureEngine(t)

	var buildCount int
	original := buildReverseAdjacency
	buildReverseAdjacency = func(r graphstore.Reader) (map[string][]*schema.Edge, error) {
		buildCount++
		return original(r)
	}
	t.Cleanup(func() { buildReverseAdjacency = original })

	d, err := e.NodeDetail("Multi", "", nil)
	if err != nil {
		t.Fatalf("NodeDetail(Multi): unexpected error: %v", err)
	}
	if d.Mode != NodeDetailModeMultiDef {
		t.Fatalf("NodeDetail(Multi): got Mode %v, want NodeDetailModeMultiDef", d.Mode)
	}
	for _, m := range d.Multi.Matches {
		if _, err := d.Multi.Definition(m); err != nil {
			t.Fatalf("Multi.Definition(%s): unexpected error: %v", m.Id, err)
		}
	}

	if buildCount != 1 {
		t.Fatalf("reverse-adjacency build count = %d after one NodeDetail call plus %d Definition calls, want exactly 1 (built once, shared across every candidate)", buildCount, len(d.Multi.Matches))
	}
}

// TestNodeErrorStringsAreUnchanged pins the three error strings
// Node/NodeDetail can produce — the argument error, the not-found error,
// and resolveSourcePath's repo-root confinement refusal — captured
// verbatim from internal/query/node.go's pre-extraction source (read in
// full this session; recorded in 01-04-SUMMARY.md), and asserts both
// entry points return them byte-identically for the same inputs.
func TestNodeErrorStringsAreUnchanged(t *testing.T) {
	e := newDetailFixtureEngine(t)

	cases := []struct {
		name         string
		symbol, file string
		line         *int
		want         string
	}{
		{"argument error", "", "", nil, "query: node requires a symbol name or a file path"},
		{"not-found error", "nosuchsymbol", "", nil, `query: symbol "nosuchsymbol" not found`},
		{"repo-root confinement refusal", "", "../outside.txt", nil, `query: path "../outside.txt" escapes the repo root`},
	}

	for _, c := range cases {
		_, nodeErr := e.Node(c.symbol, c.file, c.line)
		_, detailErr := e.NodeDetail(c.symbol, c.file, c.line)
		if nodeErr == nil || detailErr == nil {
			t.Fatalf("%s: got Node err=%v NodeDetail err=%v, want both non-nil", c.name, nodeErr, detailErr)
		}
		if nodeErr.Error() != c.want {
			t.Fatalf("%s: Node error = %q, want recorded literal %q", c.name, nodeErr.Error(), c.want)
		}
		if detailErr.Error() != c.want {
			t.Fatalf("%s: NodeDetail error = %q, want recorded literal %q", c.name, detailErr.Error(), c.want)
		}
	}
}

// zeroMetaFakeReader wraps traverseFakeReader with a GetMeta that returns
// graphstore.ErrNotFound rather than traverseFakeReader's own "not
// implemented" error — buildExploreResult's GetMeta call tolerates
// ErrNotFound (a pre-upgrade/never-synced graph) but treats any other
// error as fatal, so an explore-pipeline fixture needs this override
// where a node-only fixture (newDetailFixtureEngine) never did.
type zeroMetaFakeReader struct {
	*traverseFakeReader
}

func (f *zeroMetaFakeReader) GetMeta() (*schema.Meta, error) {
	return nil, graphstore.ErrNotFound
}

// TestExploreResultCarriesRenderInputsUnchanged pins D-01's "the view
// model is the argument tuple RenderExplore already takes": a populated
// ExploreDetail result, fed into RenderExplore in the exact argument order
// Explore() itself uses, must render byte-identically to Explore()'s own
// output for the identical query/maxFiles — proving buildExploreResult
// changed no render input. Also pins bullet 6: Stale, Sources and
// SkeletonFiles carry through, with Sources keyed by each group's Path.
//
// Uses the local, network-free behavioral corpus fixture (behavioralEngine,
// explore_test.go) rather than the plan's illustrative hugo/"page content"
// example: this in-package unit test must not depend on fetching the
// external hugo/guava/serilog/requests golden corpora over the network.
// The corpus-scale byte-identity proof over all four of those corpora
// already exists and is what this plan re-runs after every task —
// TestGoldensMatchLiveEngineOutput (testdata/golden/byte_identity_test.go,
// plan 01-02).
func TestExploreResultCarriesRenderInputsUnchanged(t *testing.T) {
	e := behavioralEngine(t)

	const query = "account balance"
	const maxFiles = 5

	r, err := e.ExploreDetail(query, maxFiles)
	if err != nil {
		t.Fatalf("ExploreDetail(%q, %d): unexpected error: %v", query, maxFiles, err)
	}
	if r.Empty {
		t.Fatalf("ExploreDetail(%q, %d): got Empty=true, want a populated result", query, maxFiles)
	}
	if len(r.Groups) == 0 {
		t.Fatalf("ExploreDetail(%q, %d): got 0 Groups, want >= 1", query, maxFiles)
	}

	want, err := e.Explore(query, maxFiles)
	if err != nil {
		t.Fatalf("Explore(%q, %d): unexpected error: %v", query, maxFiles, err)
	}
	got := RenderExplore(r.Query, len(r.Groups), r.SymbolCount, r.Groups, r.Blasts, r.Sources, r.Stale, r.SkeletonFiles)
	if got != want {
		t.Fatalf("RenderExplore over ExploreDetail's fields != Explore(%q, %d):\ngot:\n%s\nwant:\n%s", query, maxFiles, got, want)
	}

	if r.Sources == nil {
		t.Fatalf("ExploreDetail(%q, %d): Sources is nil, want a populated map keyed by group path", query, maxFiles)
	}
	for _, g := range r.Groups {
		if _, ok := r.Sources[g.Path]; !ok {
			t.Fatalf("ExploreDetail(%q, %d): Sources missing entry for group path %q — Sources must be keyed by ExploreFileGroup.Path", query, maxFiles, g.Path)
		}
	}
}

// TestExploreResultZeroMatchModeCoversEveryBranch pins D-02: every one of
// Explore()'s five early "no results" returns funnels through the SAME
// ExploreResult{Empty: true} representation rather than escaping as a
// pre-rendered string, and Explore()'s output for that input is
// byte-identical to exploreZeroResult(query, stale) for every branch that
// is reachable through the public API.
//
// The five branches, enumerated top to bottom in buildExploreResult
// (internal/query/detail.go, line numbers as of this commit): :360 (no
// gather candidates AND no named-symbol seeds), :424 (the full
// BFS/hierarchy/glue expansion surfaces no live node), :477 (H15's hard
// test/spec/icon/i18n exclusion empties fileScores entirely), :540 (H17's
// relevance gate empties fileOrder), :626 (groupMatchesByFile produces no
// file group).
//
// Branches 1-3 are driven through Explore()'s real public API (a real
// on-disk-indexed engine for branch 1, the local behavioral fixture with a
// temporarily inflated DefaultExploreBFSBounds.MinScore for branch 2, and
// a purpose-built isolated-test-file fixture for branch 3). Branches 4 and
// 5 are PROVEN UNREACHABLE given the current implementations of
// fileRelevanceGate/fiveTierFileSort (explore_gate.go) and
// groupMatchesByFile/clampMaxFiles (explore.go/validate.go): each of those
// functions is shown, by direct call in its corresponding subtest, to
// never turn a non-empty input into an empty output — so the non-empty
// fileScores branch 3 already requires can never produce an empty
// fileOrder or an empty groups downstream. This was reached by direct
// code-path tracing during this task's execution (recorded in
// 01-05-SUMMARY.md), not assumed without support, and those two subtests
// assert the invariant rather than driving Explore() through a state nothing
// can reach.
func TestExploreResultZeroMatchModeCoversEveryBranch(t *testing.T) {
	t.Run("no-candidates-no-seeds", func(t *testing.T) {
		dir := copyFixture(t)
		indexFixture(t, dir)
		e, closer, err := OpenAt(dir)
		if err != nil {
			t.Fatalf("OpenAt: unexpected error: %v", err)
		}
		defer closer.Close()

		const query = "zzzznonexistentqueryterm12345"
		r, err := e.ExploreDetail(query, 5)
		if err != nil {
			t.Fatalf("ExploreDetail(%q): unexpected error: %v", query, err)
		}
		if !r.Empty {
			t.Fatalf("ExploreDetail(%q): got Empty=false, want true (no gather candidates and no named-symbol seeds)", query)
		}

		got, err := e.Explore(query, 5)
		if err != nil {
			t.Fatalf("Explore(%q): unexpected error: %v", query, err)
		}
		want := exploreZeroResult(r.Query, r.Stale)
		if got != want {
			t.Fatalf("Explore(%q) = %q, want exploreZeroResult(...) = %q", query, got, want)
		}
	})

	t.Run("bfs-fully-pruned-no-final-nodes", func(t *testing.T) {
		e := behavioralEngine(t)
		orig := DefaultExploreBFSBounds
		DefaultExploreBFSBounds = ExpandBFSBounds{
			MinScore:       1e9, // prunes every real candidate's score below the BFS-root floor
			MaxNodes:       orig.MaxNodes,
			TraversalDepth: orig.TraversalDepth,
			SearchLimit:    orig.SearchLimit,
		}
		t.Cleanup(func() { DefaultExploreBFSBounds = orig })

		// "recovery_test" resolves real gather candidates (confirmed by
		// hand during this task's investigation: 4 candidates, 0 named
		// seeds) but zero named-symbol seeds, so with every candidate
		// pruned by the inflated MinScore, BFS/hierarchy/glue surface no
		// live node at all — finalNodeIDs is empty.
		const query = "recovery_test"
		r, err := e.ExploreDetail(query, 5)
		if err != nil {
			t.Fatalf("ExploreDetail(%q): unexpected error: %v", query, err)
		}
		if !r.Empty {
			t.Fatalf("ExploreDetail(%q): got Empty=false, want true (every gather candidate pruned below the inflated MinScore)", query)
		}

		got, err := e.Explore(query, 5)
		if err != nil {
			t.Fatalf("Explore(%q): unexpected error: %v", query, err)
		}
		want := exploreZeroResult(r.Query, r.Stale)
		if got != want {
			t.Fatalf("Explore(%q) = %q, want exploreZeroResult(...) = %q", query, got, want)
		}
	})

	t.Run("hard-test-exclusion-empties-file-scores", func(t *testing.T) {
		dir := t.TempDir()
		nodes := map[string]*schema.Node{
			"tf1": {Id: "tf1", Name: "IsolatedFunc", Kind: "function", FilePath: "pkg/handler_test.go", StartLine: 1, EndLine: 1, Signature: "func IsolatedFunc()"},
		}
		e := NewWithRoot(&zeroMetaFakeReader{&traverseFakeReader{nodes: nodes}}, dir)

		// IsolatedFunc's only definition lives in a _test.go file with no
		// edges to any other file. H15's hard exclusion drops it — it is
		// the ONLY file in fileScores, so the "query mentions test AND
		// >=2 non-low-value files remain" exemption cannot apply — emptying
		// fileScores entirely.
		const query = "IsolatedFunc"
		r, err := e.ExploreDetail(query, 5)
		if err != nil {
			t.Fatalf("ExploreDetail(%q): unexpected error: %v", query, err)
		}
		if !r.Empty {
			t.Fatalf("ExploreDetail(%q): got Empty=false, want true (H15 excludes the only surfaced file)", query)
		}

		got, err := e.Explore(query, 5)
		if err != nil {
			t.Fatalf("Explore(%q): unexpected error: %v", query, err)
		}
		want := exploreZeroResult(r.Query, r.Stale)
		if got != want {
			t.Fatalf("Explore(%q) = %q, want exploreZeroResult(...) = %q", query, got, want)
		}
	})

	t.Run("relevance-gate-never-empties-a-non-empty-input", func(t *testing.T) {
		// Branch 4 (detail.go:540, len(fileOrder)==0) is reached only when
		// fileRelevanceGate's return value is empty. fileRelevanceGate's
		// own documented "never prunes below 2 files" guard
		// (explore_gate.go) means it returns either the pre-gate paths
		// unchanged, or a >=2-file gated subset — never empty for a
		// non-empty input. fiveTierFileSort is a stable in-place sort: it
		// returns exactly len(input) elements, never fewer. Composed, a
		// non-empty candidatePaths — which branch 3 already requires,
		// since candidatePaths is built directly from the same fileScores
		// branch 3 checks — can never reach fileOrder==0. This subtest
		// drives both functions directly with an adversarial input
		// designed to fail every one of the gate's 5 clauses, and asserts
		// neither function ever returns fewer elements than it was given.
		paths := []string{"a.go", "b.go"}
		fileScores := map[string]float64{"a.go": 0, "b.go": 0}     // fails clause 3 (entry/named)
		fileGraphScore := map[string]float64{"a.go": 0, "b.go": 0} // maxGraph==0: gate short-circuits to "unchanged"
		centralFiles := map[string]bool{}                          // fails clause 2
		rescuedFiles := map[string]bool{}                          // fails clause 4
		fileTermHits := map[string]int{"a.go": 0, "b.go": 0}       // fails clause 5

		gated := fileRelevanceGate(paths, fileScores, fileGraphScore, centralFiles, rescuedFiles, fileTermHits)
		if len(gated) == 0 {
			t.Fatalf("fileRelevanceGate(%v, ...): got an empty result for a non-empty input — this WOULD make branch 4 reachable; investigate before trusting it dead", paths)
		}

		fileNodeCounts := map[string]int{"a.go": 1, "b.go": 1}
		order := fiveTierFileSort(gated, fileScores, fileGraphScore, centralFiles, fileTermHits, fileNodeCounts)
		if len(order) != len(gated) {
			t.Fatalf("fiveTierFileSort(%v, ...): returned %d elements, want exactly %d (a sort must never drop elements)", gated, len(order), len(gated))
		}
	})

	t.Run("group-assembly-never-empties-a-non-empty-ranked-set", func(t *testing.T) {
		// Branch 5 (detail.go:626, len(groups)==0) is reached only when
		// groupMatchesByFile(ranked, maxFiles) returns no groups despite a
		// non-empty ranked slice. groupMatchesByFile only skips a NEW file
		// once len(groups) >= maxFiles, and maxFiles is always >= 1 by the
		// time it reaches groupMatchesByFile (clampMaxFiles and
		// clampExploreBudget both floor it at 1) — so the FIRST ranked
		// node with a non-empty FilePath always seeds a group. This
		// subtest proves that directly: a single ranked node with
		// maxFiles=1 still produces exactly one group.
		n := &schema.Node{Id: "n1", Name: "N", Kind: "function", FilePath: "only.go"}
		groups, symbolCount := groupMatchesByFile([]rankedNode{{node: n}}, 1)
		if len(groups) == 0 {
			t.Fatal("groupMatchesByFile(single ranked node, maxFiles=1): got 0 groups, want 1 — this WOULD make branch 5 reachable; investigate before trusting it dead")
		}
		if symbolCount != 1 {
			t.Fatalf("groupMatchesByFile: symbolCount = %d, want 1", symbolCount)
		}
	})
}

// TestExploreResultMaxFilesBoundary asserts all three maxFiles boundary
// rows: maxFiles equal to the matched-file count includes every group;
// maxFiles one below it drops exactly one; and maxFiles == 0 produces the
// same result the pre-extraction code produces for the same input,
// computed independently in this test (from the files of the index, via
// getExploreOutputBudget/clampExploreBudget — the exact H21 formula
// buildExploreResult itself calls) rather than asserted as a hardcoded
// constant, so the "behaves exactly as it does today" claim has a failing
// input.
func TestExploreResultMaxFilesBoundary(t *testing.T) {
	e := behavioralEngine(t)
	const query = "account balance"

	// A generous maxFiles that cannot itself truncate establishes the full
	// untruncated group count.
	full, err := e.ExploreDetail(query, 20)
	if err != nil {
		t.Fatalf("ExploreDetail(%q, 20): unexpected error: %v", query, err)
	}
	if full.Empty {
		t.Fatalf("ExploreDetail(%q, 20): got Empty=true, want a populated multi-file result", query)
	}
	n := len(full.Groups)
	if n < 2 {
		t.Fatalf("ExploreDetail(%q, 20): got %d groups, want >= 2 so the boundary subtests below are meaningful", query, n)
	}

	t.Run("exactly-at-match-count", func(t *testing.T) {
		r, err := e.ExploreDetail(query, n)
		if err != nil {
			t.Fatalf("ExploreDetail(%q, %d): unexpected error: %v", query, n, err)
		}
		if len(r.Groups) != n {
			t.Fatalf("ExploreDetail(%q, %d): got %d groups, want exactly %d (maxFiles == match count truncates nothing)", query, n, len(r.Groups), n)
		}
	})

	t.Run("one-below", func(t *testing.T) {
		r, err := e.ExploreDetail(query, n-1)
		if err != nil {
			t.Fatalf("ExploreDetail(%q, %d): unexpected error: %v", query, n-1, err)
		}
		if len(r.Groups) != n-1 {
			t.Fatalf("ExploreDetail(%q, %d): got %d groups, want exactly %d (one below the match count drops exactly one group)", query, n-1, len(r.Groups), n-1)
		}
	})

	t.Run("zero-is-unchanged", func(t *testing.T) {
		files := make(map[string]bool)
		if err := scanNodes(e.reader, func(n *schema.Node) {
			if n.FilePath != "" {
				files[n.FilePath] = true
			}
		}); err != nil {
			t.Fatalf("scanNodes: unexpected error: %v", err)
		}
		wantMaxFiles := clampExploreBudget(getExploreOutputBudget(len(files)))

		zero, err := e.ExploreDetail(query, 0)
		if err != nil {
			t.Fatalf("ExploreDetail(%q, 0): unexpected error: %v", query, err)
		}
		explicit, err := e.ExploreDetail(query, wantMaxFiles)
		if err != nil {
			t.Fatalf("ExploreDetail(%q, %d): unexpected error: %v", query, wantMaxFiles, err)
		}
		if len(zero.Groups) != len(explicit.Groups) {
			t.Fatalf("ExploreDetail(%q, 0): got %d groups, want %d (the independently-computed H21 adaptive budget for this index)", query, len(zero.Groups), len(explicit.Groups))
		}
		gotRender := RenderExplore(zero.Query, len(zero.Groups), zero.SymbolCount, zero.Groups, zero.Blasts, zero.Sources, zero.Stale, zero.SkeletonFiles)
		wantRender := RenderExplore(explicit.Query, len(explicit.Groups), explicit.SymbolCount, explicit.Groups, explicit.Blasts, explicit.Sources, explicit.Stale, explicit.SkeletonFiles)
		if gotRender != wantRender {
			t.Fatalf("ExploreDetail(%q, 0) rendered output differs from the independently-computed explicit-budget equivalent:\ngot:\n%s\nwant:\n%s", query, gotRender, wantRender)
		}
	})
}

// TestResolveNodeForDetailClassifiesNotFound closes WR-08: this phase
// converted essentially every caller-reachable rejection in this package
// to notFoundf/invalidArgumentf so mapEngineError can classify by
// errors.Is instead of by message text, and resolveNodeForDetail's
// not-found was the one that was missed.
//
// It is currently unreachable as a SURFACED error — buildNodeDetail's
// fast path swallows it — which is precisely what made it dangerous:
// the message reads perfectly correct, so an unmistakable not-found
// arriving at a client as CodeInternal would look like a server fault
// rather than a missing symbol. Calling the resolver directly is the
// only way to assert the classification before something else starts
// propagating it.
//
// The message bytes are asserted too, not just the classification:
// classifiedError.Error() returns its msg verbatim, and this test is
// what proves the conversion moved no output — a golden or CLI-visible
// string change would fail here.
func TestResolveNodeForDetailClassifiesNotFound(t *testing.T) {
	e := newDetailFixtureEngine(t)

	t.Run("symbol-absent-from-the-named-file", func(t *testing.T) {
		_, err := e.resolveNodeForDetail("Alpha", "gamma.go")
		if err == nil {
			t.Fatal("resolveNodeForDetail(Alpha, gamma.go) succeeded, want a not-found error (Alpha lives in alpha.go)")
		}
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("resolveNodeForDetail: error %v is not classified ErrNotFound — mapEngineError would render it CodeInternal, not CodeNotFound", err)
		}
		if errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("resolveNodeForDetail: error %v is classified ErrInvalidArgument, want ErrNotFound only", err)
		}
		const want = `query: symbol "Alpha" not found in file "gamma.go"`
		if err.Error() != want {
			t.Fatalf("resolveNodeForDetail: message = %q, want %q — classification must not move the message bytes", err.Error(), want)
		}
	})

	t.Run("resolvable-pair-still-resolves", func(t *testing.T) {
		n, err := e.resolveNodeForDetail("Alpha", "alpha.go")
		if err != nil {
			t.Fatalf("resolveNodeForDetail(Alpha, alpha.go): %v, want the Alpha node", err)
		}
		if n.GetId() != "alpha1" {
			t.Fatalf("resolveNodeForDetail(Alpha, alpha.go): id = %q, want %q", n.GetId(), "alpha1")
		}
	})
}

// engineWithFiles is g.engine with a temp repository root that holds a
// file of twenty lines for each file path of g, so a multi-definition
// candidate can read its source.
func (g *defGraph) engineWithFiles(t *testing.T) *Engine {
	t.Helper()
	files := make(map[string]string, len(g.nodes))
	for _, n := range g.nodes {
		files[n.FilePath] = strings.Repeat("line\n", 20)
	}
	dir := testtree.Write(t, files)
	return NewWithRoot(&traverseFakeReader{nodes: g.nodes, edges: g.edges}, dir)
}

// singleDef returns the single-definition detail of symbol. It takes a
// *testing.T or a *rapid.T.
func singleDef(t testtree.T, e *Engine, symbol string) *DefinitionDetail {
	t.Helper()
	d, err := e.NodeDetail(symbol, "", nil)
	if err != nil {
		t.Fatalf("NodeDetail(%s): %v", symbol, err)
	}
	if d.Mode != NodeDetailModeSingleDef {
		t.Fatalf("NodeDetail(%s): mode %v, want single definition", symbol, d.Mode)
	}
	return d.Definition
}

// accessRows returns each access entry as "name path:line role".
func accessRows(access []DataAccess) []string {
	var out []string
	for _, a := range access {
		out = append(out, fmt.Sprintf("%s %s:%d %s", a.Node.Name, a.Node.FilePath, a.Node.StartLine, a.Access))
	}
	return out
}

func nodeNames(nodes []*schema.Node) []string {
	var out []string
	for _, n := range nodes {
		out = append(out, n.Name)
	}
	return out
}

func TestNodeDataAccess(t *testing.T) {
	access := func(role string) []string { return []string{goextract.MetaAccess, role} }

	t.Run("a read_write edge gives one entry with read_write", func(t *testing.T) {
		g := newDefGraph()
		g.node("bal", goextract.KindField, "balance", "p/Account.java", 3)
		g.node("dep", goextract.KindMethod, "deposit", "p/Account.java", 7)
		g.ref("dep", "bal", access(goextract.AccessReadWrite)...)
		got := accessRows(singleDef(t, g.engine(), "balance").AccessedBy)
		if want := []string{"deposit p/Account.java:7 read_write"}; !slices.Equal(got, want) {
			t.Fatalf("AccessedBy = %v, want %v", got, want)
		}
	})

	t.Run("an initializer that reads b lists a for b", func(t *testing.T) {
		g := newDefGraph()
		g.node("a", goextract.KindVariable, "a", "main.go", 3)
		g.node("b", goextract.KindVariable, "b", "main.go", 2)
		g.ref("a", "b", goextract.MetaAccess, goextract.AccessRead, goextract.MetaBinding, goextract.BindingInit)
		got := accessRows(singleDef(t, g.engine(), "b").AccessedBy)
		if want := []string{"a main.go:3 read"}; !slices.Equal(got, want) {
			t.Fatalf("AccessedBy = %v, want %v", got, want)
		}
	})

	t.Run("module-level code is listed by the file path", func(t *testing.T) {
		g := newDefGraph()
		g.node("file", goextract.KindFile, "main.go", "main.go", 1)
		g.node("x", goextract.KindVariable, "x", "main.go", 3)
		g.ref("file", "x", access(goextract.AccessWrite)...)
		d := singleDef(t, g.engine(), "x")
		if got, want := accessRows(d.AccessedBy), []string{"main.go main.go:1 write"}; !slices.Equal(got, want) {
			t.Fatalf("AccessedBy = %v, want %v", got, want)
		}
		if !strings.Contains(RenderNode(d), "**Accessed by ←** main.go (main.go:1, write)\n") {
			t.Fatalf("RenderNode lacks the file entry:\n%s", RenderNode(d))
		}
	})

	t.Run("a missing source is skipped", func(t *testing.T) {
		g := newDefGraph()
		g.node("x", goextract.KindVariable, "x", "main.go", 3)
		g.fn("use", "use", "main.go", 5)
		g.ref("ghost", "x", access(goextract.AccessRead)...)
		g.ref("use", "x", access(goextract.AccessRead)...)
		got := accessRows(singleDef(t, g.engine(), "x").AccessedBy)
		if want := []string{"use main.go:5 read"}; !slices.Equal(got, want) {
			t.Fatalf("AccessedBy = %v, want %v", got, want)
		}
	})

	t.Run("the file key sorts before the name key", func(t *testing.T) {
		g := newDefGraph()
		g.node("count", goextract.KindVariable, "count", "c.go", 1)
		g.fn("alpha", "alpha", "b.go", 1)
		g.fn("zeta", "zeta", "a.go", 1)
		g.ref("alpha", "count", access(goextract.AccessRead)...)
		g.ref("zeta", "count", access(goextract.AccessRead)...)
		got := accessRows(singleDef(t, g.engine(), "count").AccessedBy)
		if want := []string{"zeta a.go:1 read", "alpha b.go:1 read"}; !slices.Equal(got, want) {
			t.Fatalf("AccessedBy = %v, want %v", got, want)
		}
	})

	t.Run("a references edge without access is not an entry", func(t *testing.T) {
		g := newDefGraph()
		g.node("x", goextract.KindVariable, "x", "main.go", 3)
		g.fn("plain", "plain", "main.go", 5)
		g.fn("reader", "reader", "main.go", 9)
		g.ref("plain", "x")
		g.ref("reader", "x", access(goextract.AccessRead)...)
		got := accessRows(singleDef(t, g.engine(), "x").AccessedBy)
		if want := []string{"reader main.go:9 read"}; !slices.Equal(got, want) {
			t.Fatalf("AccessedBy = %v, want %v", got, want)
		}
	})

	t.Run("a calls edge with access is not an entry", func(t *testing.T) {
		g := newDefGraph()
		g.node("x", goextract.KindVariable, "x", "main.go", 3)
		g.fn("caller", "caller", "main.go", 5)
		g.fn("reader", "reader", "main.go", 9)
		g.edges = append(g.edges, &schema.Edge{Source: "caller", Target: "x", Kind: goextract.RefKindCalls,
			Metadata: map[string]string{goextract.MetaAccess: goextract.AccessRead}})
		g.ref("reader", "x", access(goextract.AccessRead)...)
		d := singleDef(t, g.engine(), "x")
		if got, want := accessRows(d.AccessedBy), []string{"reader main.go:9 read"}; !slices.Equal(got, want) {
			t.Fatalf("AccessedBy = %v, want %v", got, want)
		}
		if got := nodeNames(d.CalledBy); !slices.Equal(got, []string{"caller"}) {
			t.Fatalf("CalledBy = %v, want the calls edge from caller", got)
		}
	})

	t.Run("a function candidate gets no data lines", func(t *testing.T) {
		g := newDefGraph()
		g.node("v", goextract.KindVariable, "run", "a.go", 3)
		fn := g.fn("f", "run", "b.go", 5)
		g.ref("v", "f", goextract.MetaAccess, goextract.AccessRead, goextract.MetaBinding, goextract.BindingInit)
		d, err := g.engineWithFiles(t).NodeDetail("run", "", nil)
		if err != nil {
			t.Fatal(err)
		}
		if d.Mode != NodeDetailModeMultiDef {
			t.Fatalf("mode %v, want multi-definition", d.Mode)
		}
		fd, err := d.Multi.Definition(fn)
		if err != nil {
			t.Fatal(err)
		}
		if fd.AccessedBy != nil || fd.InitializedTo != nil {
			t.Fatalf("function candidate: AccessedBy = %v, InitializedTo = %v, want both nil", fd.AccessedBy, fd.InitializedTo)
		}
		if s := renderNodeSection(fd); strings.Contains(s, "Accessed by") || strings.Contains(s, "Initialized to") {
			t.Fatalf("function section has a data line:\n%s", s)
		}
		vd, err := d.Multi.Definition(g.nodes["v"])
		if err != nil {
			t.Fatal(err)
		}
		if got := nodeNames(vd.InitializedTo); !slices.Equal(got, []string{"run"}) {
			t.Fatalf("variable InitializedTo = %v, want [run]", got)
		}
	})

	t.Run("sources in one file come out by name", func(t *testing.T) {
		g := newDefGraph()
		g.node("x", goextract.KindVariable, "x", "main.go", 1)
		g.fn("b", "b", "main.go", 3)
		g.fn("a", "a", "main.go", 9)
		g.ref("b", "x", access(goextract.AccessRead)...)
		g.ref("a", "x", access(goextract.AccessRead)...)
		got := accessRows(singleDef(t, g.engine(), "x").AccessedBy)
		if want := []string{"a main.go:9 read", "b main.go:3 read"}; !slices.Equal(got, want) {
			t.Fatalf("AccessedBy = %v, want %v", got, want)
		}
	})

	t.Run("sources with one name in one file come out by line", func(t *testing.T) {
		g := newDefGraph()
		g.node("x", goextract.KindVariable, "x", "main.go", 1)
		g.fn("late", "use", "main.go", 9)
		g.fn("early", "use", "main.go", 3)
		g.ref("late", "x", access(goextract.AccessRead)...)
		g.ref("early", "x", access(goextract.AccessRead)...)
		got := accessRows(singleDef(t, g.engine(), "x").AccessedBy)
		if want := []string{"use main.go:3 read", "use main.go:9 read"}; !slices.Equal(got, want) {
			t.Fatalf("AccessedBy = %v, want %v", got, want)
		}
	})

	t.Run("a tie on every location key sorts by role", func(t *testing.T) {
		g := newDefGraph()
		g.node("x", goextract.KindVariable, "x", "main.go", 1)
		g.fn("w", "use", "main.go", 3)
		g.fn("r", "use", "main.go", 3)
		g.ref("w", "x", access(goextract.AccessWrite)...)
		g.ref("r", "x", access(goextract.AccessRead)...)
		got := accessRows(singleDef(t, g.engine(), "x").AccessedBy)
		if want := []string{"use main.go:3 read", "use main.go:3 write"}; !slices.Equal(got, want) {
			t.Fatalf("AccessedBy = %v, want %v", got, want)
		}
	})

	t.Run("a tie on every key prints the same text in either edge order", func(t *testing.T) {
		render := func(first, second string) string {
			g := newDefGraph()
			g.node("x", goextract.KindVariable, "x", "main.go", 1)
			g.fn("s1", "use", "main.go", 3)
			g.fn("s2", "use", "main.go", 3)
			g.ref(first, "x", access(goextract.AccessRead)...)
			g.ref(second, "x", access(goextract.AccessRead)...)
			d := singleDef(t, g.engine(), "x")
			if len(d.AccessedBy) != 2 {
				t.Fatalf("AccessedBy has %d entries, want 2", len(d.AccessedBy))
			}
			return RenderNode(d)
		}
		if a, b := render("s1", "s2"), render("s2", "s1"); a != b {
			t.Fatalf("output depends on edge order:\n%s\n---\n%s", a, b)
		}
	})

	t.Run("a binding=init edge to a function gives that function", func(t *testing.T) {
		g := newDefGraph()
		g.fn("start", "start", "main.go", 3)
		g.node("run", goextract.KindVariable, "run", "main.go", 7)
		g.ref("run", "start", goextract.MetaAccess, goextract.AccessRead, goextract.MetaBinding, goextract.BindingInit)
		got := nodeNames(singleDef(t, g.engine(), "run").InitializedTo)
		if !slices.Equal(got, []string{"start"}) {
			t.Fatalf("InitializedTo = %v, want [start]", got)
		}
	})

	t.Run("a references edge without binding=init is no initializer", func(t *testing.T) {
		g := newDefGraph()
		g.fn("start", "start", "main.go", 3)
		g.node("run", goextract.KindVariable, "run", "main.go", 7)
		g.ref("run", "start", access(goextract.AccessRead)...)
		if got := singleDef(t, g.engine(), "run").InitializedTo; len(got) != 0 {
			t.Fatalf("InitializedTo = %v, want none", nodeNames(got))
		}
	})

	t.Run("a calls edge with binding=init is no initializer", func(t *testing.T) {
		g := newDefGraph()
		g.fn("start", "start", "main.go", 3)
		g.node("run", goextract.KindVariable, "run", "main.go", 7)
		g.edges = append(g.edges, &schema.Edge{Source: "run", Target: "start", Kind: goextract.RefKindCalls,
			Metadata: map[string]string{goextract.MetaBinding: goextract.BindingInit}})
		d := singleDef(t, g.engine(), "run")
		if got := d.InitializedTo; len(got) != 0 {
			t.Fatalf("InitializedTo = %v, want none", nodeNames(got))
		}
		if got := nodeNames(d.Calls); !slices.Equal(got, []string{"start"}) {
			t.Fatalf("Calls = %v, want the calls edge to start", got)
		}
	})

	t.Run("a binding=init edge to a missing node gives an empty list", func(t *testing.T) {
		g := newDefGraph()
		g.node("run", goextract.KindVariable, "run", "main.go", 7)
		g.ref("run", "ghost", goextract.MetaAccess, goextract.AccessRead, goextract.MetaBinding, goextract.BindingInit)
		if got := singleDef(t, g.engine(), "run").InitializedTo; len(got) != 0 {
			t.Fatalf("InitializedTo = %v, want none", nodeNames(got))
		}
	})

	t.Run("only a data symbol scans the access index", func(t *testing.T) {
		count := func(t *testing.T, g *defGraph, symbol string) int {
			t.Helper()
			var n int
			original := buildAccessIndex
			buildAccessIndex = func(r graphstore.Reader) (map[string][]*schema.Edge, error) {
				n++
				return original(r)
			}
			t.Cleanup(func() { buildAccessIndex = original })
			d, err := g.engineWithFiles(t).NodeDetail(symbol, "", nil)
			if err != nil {
				t.Fatal(err)
			}
			if d.Multi != nil {
				for _, m := range d.Multi.Matches {
					if _, err := d.Multi.Definition(m); err != nil {
						t.Fatal(err)
					}
				}
			}
			return n
		}
		cases := []struct {
			name, symbol string
			graph        func(g *defGraph)
			want         int
		}{
			{"a function", "f", func(g *defGraph) { g.fn("f", "f", "a.go", 1) }, 0},
			{"a single-definition variable", "v", func(g *defGraph) { g.node("v", goextract.KindVariable, "v", "a.go", 1) }, 1},
			{"the size field and method pair", "size", func(g *defGraph) {
				g.node("sf", goextract.KindField, "size", "p/Account.java", 4)
				g.node("sm", goextract.KindMethod, "size", "p/Account.java", 12)
			}, 1},
			{"two data candidates", "x", func(g *defGraph) {
				g.node("x1", goextract.KindVariable, "x", "a.go", 1)
				g.node("x2", goextract.KindConstant, "x", "b.go", 1)
			}, 1},
			{"only functions", "f", func(g *defGraph) {
				g.fn("f1", "f", "a.go", 1)
				g.fn("f2", "f", "b.go", 1)
			}, 0},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				g := newDefGraph()
				c.graph(g)
				if got := count(t, g, c.symbol); got != c.want {
					t.Fatalf("buildAccessIndex calls = %d, want %d", got, c.want)
				}
			})
		}
	})
}

// TestAccessOrderIgnoresEdgeOrder checks that the access line and the
// AccessedBy rows of a data symbol do not depend on the order of the
// edges in its index entry, and that AccessedBy holds one entry for each
// source that the reader has.
func TestAccessOrderIgnoresEdgeOrder(t *testing.T) {
	var sameRoleTwins, otherRoleTwins, dropped int
	rapid.Check(t, func(t *rapid.T) {
		type source struct {
			name, file, sig, kind, role string
			line                        int32
		}
		roles := []string{goextract.AccessRead, goextract.AccessWrite, goextract.AccessReadWrite}
		var sources []source
		for i := range rapid.IntRange(1, 8).Draw(t, "sources") {
			if i > 0 && rapid.Bool().Draw(t, fmt.Sprintf("twin%d", i)) {
				s := sources[rapid.IntRange(0, i-1).Draw(t, fmt.Sprintf("of%d", i))]
				if rapid.Bool().Draw(t, fmt.Sprintf("sameRole%d", i)) {
					sameRoleTwins++
				} else {
					s.role = rapid.SampledFrom(roles).Draw(t, fmt.Sprintf("twinRole%d", i))
					otherRoleTwins++
				}
				sources = append(sources, s)
				continue
			}
			sources = append(sources, source{
				name: rapid.SampledFrom([]string{"a", "b", "c"}).Draw(t, fmt.Sprintf("name%d", i)),
				file: rapid.SampledFrom([]string{"a.go", "b.go"}).Draw(t, fmt.Sprintf("file%d", i)),
				line: rapid.Int32Range(1, 3).Draw(t, fmt.Sprintf("line%d", i)),
				sig:  rapid.SampledFrom([]string{"", "func()"}).Draw(t, fmt.Sprintf("sig%d", i)),
				kind: rapid.SampledFrom([]string{goextract.KindFunction, goextract.KindMethod}).Draw(t, fmt.Sprintf("kind%d", i)),
				role: rapid.SampledFrom(roles).Draw(t, fmt.Sprintf("role%d", i)),
			})
		}
		present := make([]bool, len(sources))
		want := 0
		for i := range sources {
			present[i] = !rapid.Bool().Draw(t, fmt.Sprintf("drop%d", i))
			if present[i] {
				want++
			} else {
				dropped++
			}
		}
		order := make([]int, len(sources))
		for i := range order {
			order[i] = i
		}
		permuted := rapid.Permutation(order).Draw(t, "order")

		detail := func(order []int) *DefinitionDetail {
			g := newDefGraph()
			g.node("x", goextract.KindVariable, "x", "x.go", 1)
			for _, i := range order {
				s := sources[i]
				id := fmt.Sprintf("s%d", i)
				if present[i] {
					g.node(id, s.kind, s.name, s.file, s.line).Signature = s.sig
				}
				g.ref(id, "x", goextract.MetaAccess, s.role)
			}
			return singleDef(t, g.engine(), "x")
		}
		accessLine := func(d *DefinitionDetail) string {
			for line := range strings.SplitSeq(RenderNode(d), "\n") {
				if strings.HasPrefix(line, "**Accessed by ←**") {
					return line
				}
			}
			t.Fatalf("RenderNode has no access line")
			return ""
		}

		a, b := detail(order), detail(permuted)
		if len(a.AccessedBy) != want {
			t.Fatalf("AccessedBy has %d entries, want one for each of the %d present sources", len(a.AccessedBy), want)
		}
		if la, lb := accessLine(a), accessLine(b); la != lb {
			t.Fatalf("access line depends on edge order:\n%s\n%s", la, lb)
		}
		if ra, rb := accessRows(a.AccessedBy), accessRows(b.AccessedBy); !slices.Equal(ra, rb) {
			t.Fatalf("AccessedBy rows depend on edge order:\n%v\n%v", ra, rb)
		}
	})
	// Positive assertion: the property ran over both kinds of tie and
	// over a source that the reader does not have.
	if sameRoleTwins == 0 || otherRoleTwins == 0 || dropped == 0 {
		t.Fatalf("runs drew %d same-role ties, %d other-role ties and %d dropped sources, want each above 0", sameRoleTwins, otherRoleTwins, dropped)
	}
}
