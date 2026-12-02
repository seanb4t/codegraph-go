package indexer

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
)

// nodeIDsOf returns the ids of the nodes of the file at path.
func nodeIDsOf(t *testing.T, r graphstore.Reader, path string) map[string]bool {
	t.Helper()
	it, err := r.IterateNodes()
	if err != nil {
		t.Fatal(err)
	}
	defer it.Close()
	ids := map[string]bool{}
	for it.Next() {
		if n := it.Node(); n.GetFilePath() == path {
			ids[n.GetId()] = true
		}
	}
	if err := it.Err(); err != nil {
		t.Fatal(err)
	}
	return ids
}

func TestSyncRemovesNewlyIgnoredFiles(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	const ignored = "target/debug/build/out.rs"
	repoRoot := writeFixture(t, map[string]string{
		ignored:      "pub fn generated() -> i32 { 1 }\n",
		"src/lib.rs": "pub fn kept() -> i32 { generated() }\n",
	})
	if err := os.MkdirAll(filepath.Join(repoRoot, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	storeDir := t.TempDir()
	if _, err := Sync(repoRoot, storeDir, Options{}); err != nil {
		t.Fatalf("Sync (backfill): %v", err)
	}

	r, closeAll := openSnapshot(t, storeDir)
	before := nodeIDsOf(t, r, ignored)
	closeAll()
	if len(before) == 0 {
		t.Fatalf("the first sync indexed no node of %s", ignored)
	}

	writeFile(t, filepath.Join(repoRoot, ".gitignore"), "target/\n")
	if _, err := Sync(repoRoot, storeDir, Options{}); err != nil {
		t.Fatalf("Sync (after .gitignore): %v", err)
	}

	r, closeAll = openSnapshot(t, storeDir)
	defer closeAll()
	if _, err := r.GetFile(ignored); err == nil {
		t.Errorf("the File record of %s is still in the index", ignored)
	}
	if _, err := r.GetFile("src/lib.rs"); err != nil {
		t.Errorf("GetFile(src/lib.rs): %v, want the file kept", err)
	}
	for id := range before {
		if _, err := r.GetNode(id); err == nil {
			t.Errorf("node %s of %s is still in the index", id, ignored)
		}
	}
	edges, err := r.IterateEdges("")
	if err != nil {
		t.Fatal(err)
	}
	defer edges.Close()
	for edges.Next() {
		e := edges.Edge()
		if before[e.GetSource()] || before[e.GetTarget()] {
			t.Errorf("edge %s -> %s still touches a node of %s", e.GetSource(), e.GetTarget(), ignored)
		}
	}
	if err := edges.Err(); err != nil {
		t.Fatal(err)
	}
}
