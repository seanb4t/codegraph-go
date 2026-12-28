package query

import (
	"encoding/json"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// TestFileCallerRows checks the rows of a call edge whose source is a file
// node, as a Rust macro at the top level of a file gives it.
func TestFileCallerRows(t *testing.T) {
	const path = "tests/t.rs"
	store, err := graphstore.Open(t.TempDir())
	if err != nil {
		t.Fatalf("graphstore.Open: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	w, err := store.NewWriter()
	if err != nil {
		t.Fatalf("NewWriter: %v", err)
	}
	for _, put := range []error{
		w.PutNode(&schema.Node{Id: "file", Kind: goextract.KindFile, Name: path, QualifiedName: path, FilePath: path, Language: "rust", StartLine: 1, EndLine: 2}),
		w.PutNode(&schema.Node{Id: "setup", Kind: goextract.KindFunction, Name: "setup", QualifiedName: "setup", FilePath: path, Language: "rust", StartLine: 1, EndLine: 1}),
		w.PutEdge(&schema.Edge{Source: "file", Target: "setup", Kind: goextract.RefKindCalls, Line: 2, Provenance: "ast"}, path),
		w.PutMeta(schema.NewMeta()),
		w.Commit(),
	} {
		if put != nil {
			t.Fatalf("seed: %v", put)
		}
	}
	snap, err := store.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	t.Cleanup(func() { _ = snap.Close() })
	e := New(snap)
	file := Location{Name: path, Kind: "file", FilePath: path, StartLine: 1}
	setup := Location{Name: "setup", Kind: "function", FilePath: path, StartLine: 1}

	callers, err := e.Callers("setup", 0)
	if err != nil {
		t.Fatalf("Callers: %v", err)
	}
	if diff := cmp.Diff([]Location{file}, callers.Callers); diff != "" {
		t.Errorf("callers of setup (-want +got):\n%s", diff)
	}
	row, err := json.Marshal(callers)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if want := `{"symbol":"setup","callers":[{"name":"tests/t.rs","kind":"file","filePath":"tests/t.rs","startLine":1}]}`; string(row) != want {
		t.Errorf("JSON of the callers = %s, want %s", row, want)
	}

	callees, err := e.Callees(path, 0)
	if err != nil {
		t.Fatalf("Callees: %v", err)
	}
	if diff := cmp.Diff([]Location{setup}, callees.Callees); diff != "" {
		t.Errorf("callees of the file (-want +got):\n%s", diff)
	}

	impact, err := e.Impact("setup", 1)
	if err != nil {
		t.Fatalf("Impact: %v", err)
	}
	var files []Location
	for _, l := range impact.Affected {
		if l.Kind == "file" {
			files = append(files, l)
		}
	}
	if diff := cmp.Diff([]Location{file}, files); diff != "" {
		t.Errorf("files that the impact of setup reaches (-want +got):\n%s", diff)
	}
}
