package query

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// scanCountingReader counts the full scans that reach the store.
type scanCountingReader struct {
	graphstore.Reader
	nodeScans, edgeScans int
}

func (r *scanCountingReader) IterateNodes() (graphstore.NodeIterator, error) {
	r.nodeScans++
	return r.Reader.IterateNodes()
}

func (r *scanCountingReader) IterateEdges(srcPrefix string) (graphstore.EdgeIterator, error) {
	if srcPrefix == "" {
		r.edgeScans++
	}
	return r.Reader.IterateEdges(srcPrefix)
}

// sharedScanEngine indexes a small tree whose names reach each stage of
// explore that scans the graph: Close has more than three definitions,
// so its seeds need the owning types, Open and Flush have one each, and
// the types form an interface family.
func sharedScanEngine(t *testing.T) *Engine {
	t.Helper()
	dir := t.TempDir()
	for name, src := range map[string]string{
		"go.mod": "module example.com/scan\n\ngo 1.24\n",
		"store.go": `package scan

type Closer interface{ Close() error }

type Store struct{ cache Cache }

var opened int

func Open() *Store { opened = 1; return &Store{} }

func Reopen() { opened++ }

func (s *Store) Close() error { return s.cache.Close() }
`,
		"cache.go": `package scan

type Cache struct{}

func (c Cache) Close() error { Flush(); return nil }

func Flush() {}
`,
		"readers.go": `package scan

type Reader struct{}

func (r Reader) Close() error { return nil }

type Writer struct{}

func (w Writer) Close() error { Flush(); return nil }
`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	return indexedEngine(t, dir)
}

// TestExploreScansTheStoreOnce pins the cost of one explore call: one
// scan of the nodes and at most one of the edges, whatever the number of
// names in the query. Each call makes its own scans, because no graph data
// outlives a call.
func TestExploreScansTheStoreOnce(t *testing.T) {
	e := sharedScanEngine(t)

	for _, tc := range []struct {
		name, query      string
		empty            bool
		nodeScans, edges int
	}{
		{name: "one name", query: "Open", nodeScans: 1, edges: 1},
		{name: "many names, one with many definitions", query: "Open Flush Store Close", nodeScans: 1, edges: 1},
		{name: "no match reads no edges", query: "zzzNoSuchName", empty: true, nodeScans: 1, edges: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			counting := &scanCountingReader{Reader: e.reader}
			engine := NewWithRoot(counting, e.repoRoot)
			for call := 1; call <= 2; call++ {
				r, err := engine.ExploreDetail(tc.query, 0)
				if err != nil {
					t.Fatalf("ExploreDetail(%q): %v", tc.query, err)
				}
				if r.Empty != tc.empty {
					t.Fatalf("ExploreDetail(%q).Empty = %v, want %v", tc.query, r.Empty, tc.empty)
				}
				if counting.nodeScans != call*tc.nodeScans || counting.edgeScans != call*tc.edges {
					t.Fatalf("after %d calls of ExploreDetail(%q): %d node scans and %d edge scans, want %d and %d",
						call, tc.query, counting.nodeScans, counting.edgeScans, call*tc.nodeScans, call*tc.edges)
				}
			}
		})
	}
}

// TestSharedEdgeScanReplaysStoreOrder pins that a replayed scan gives
// every edge of the store, whole and in store order, also after an
// earlier scan stopped early. The order decides ties in explore.
func TestSharedEdgeScanReplaysStoreOrder(t *testing.T) {
	r := sharedScanEngine(t).reader
	it, err := r.IterateEdges("")
	if err != nil {
		t.Fatalf("IterateEdges: %v", err)
	}
	defer it.Close()
	var want []*schema.Edge
	accesses := make(map[string]bool)
	for it.Next() {
		want = append(want, it.Edge())
		accesses[it.Edge().Metadata[goextract.MetaAccess]] = true
	}
	if err := it.Err(); err != nil {
		t.Fatalf("scan edges: %v", err)
	}
	// The metadata of these two differs in a value only.
	if !accesses[goextract.AccessWrite] || !accesses[goextract.AccessReadWrite] {
		t.Fatalf("fixture has the access values %v, want a write and a read_write", accesses)
	}

	shared := shareEdgeScan(r)
	partial, err := shared.IterateEdges("")
	if err != nil || !partial.Next() {
		t.Fatalf("first edge of the shared scan: err %v", err)
	}
	got, err := readAllEdges(shared)
	if err != nil {
		t.Fatalf("replay edges: %v", err)
	}
	if !slices.EqualFunc(got, want, func(a, b *schema.Edge) bool { return proto.Equal(a, b) }) {
		t.Errorf("replayed edges differ from the store:\ngot  %v\nwant %v", got, want)
	}
}

// brokenReader fails a full scan after its first record.
type brokenReader struct {
	graphstore.Reader
	err error
}

func (r *brokenReader) IterateNodes() (graphstore.NodeIterator, error) {
	return &brokenNodes{traverseFakeNodeIterator{nodes: []*schema.Node{{Id: "a", Name: "a"}}}, r.err}, nil
}

func (r *brokenReader) IterateEdges(string) (graphstore.EdgeIterator, error) {
	return &brokenEdges{edgeReplay{rest: []*schema.Edge{{Source: "a", Target: "b"}}}, r.err}, nil
}

type brokenNodes struct {
	traverseFakeNodeIterator
	err error
}

func (it *brokenNodes) Err() error { return it.err }

type brokenEdges struct {
	edgeReplay
	err error
}

func (it *brokenEdges) Err() error { return it.err }

// TestSharedEdgeScanReportsABrokenScan pins that a scan that fails part
// way is an error for each user of it, never a short graph.
func TestSharedEdgeScanReportsABrokenScan(t *testing.T) {
	broken := errors.New("broken scan")
	shared := shareEdgeScan(&brokenReader{err: broken})
	for range 2 {
		if _, err := shared.IterateEdges(""); !errors.Is(err, broken) {
			t.Errorf("IterateEdges error = %v, want %v", err, broken)
		}
	}
}

// TestScanNodesReportsABrokenScan is the node side of
// TestSharedEdgeScanReportsABrokenScan.
func TestScanNodesReportsABrokenScan(t *testing.T) {
	broken := errors.New("broken scan")
	if err := scanNodes(&brokenReader{err: broken}); !errors.Is(err, broken) {
		t.Errorf("scanNodes error = %v, want %v", err, broken)
	}
}

// TestExploreSizesItsBudgetByTheFilesOfTheIndex pins that the default
// number of files follows the file count of the index, on an index that
// is past the smallest budget step.
func TestExploreSizesItsBudgetByTheFilesOfTheIndex(t *testing.T) {
	const files = 24
	dir := t.TempDir()
	for i := range files {
		src := fmt.Sprintf("package p\n\nfunc Widget%02d() {}\n", i)
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("w%02d.go", i)), []byte(src), 0o644); err != nil {
			t.Fatalf("write fixture: %v", err)
		}
	}
	r, err := indexedEngine(t, dir).ExploreDetail("widget", 0)
	if err != nil {
		t.Fatalf("ExploreDetail: %v", err)
	}
	want := getExploreOutputBudget(files)
	if smallest := getExploreOutputBudget(0); want <= smallest {
		t.Fatalf("budget for %d files = %d, want more than the smallest budget %d", files, want, smallest)
	}
	if len(r.Groups) != want {
		t.Errorf("ExploreDetail over %d files gave %d file groups, want the budget %d", files, len(r.Groups), want)
	}
}
