package indexer

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/graphstore/storetest"
	"github.com/seanb4t/codegraph-go/internal/schema"
	"github.com/seanb4t/codegraph-go/internal/testtree"
)

// revisionTree is a Go tree with one call between two files.
func revisionTree() map[string]string {
	return map[string]string{
		"go.mod":       "module example.com/m\n\ngo 1.27\n",
		"pkg/a.go":     "package pkg\n\nfunc A() { B() }\n",
		"pkg/b.go":     "package pkg\n\nfunc B() {}\n",
		"pkg/extra.go": "package pkg\n\nfunc Extra() {}\n",
	}
}

// indexedRevisionTree writes revisionTree and indexes it.
func indexedRevisionTree(t *testing.T) (root, storeDir string) {
	t.Helper()
	root, storeDir = testtree.Write(t, revisionTree()), t.TempDir()
	if _, err := Run(root, storeDir, Options{}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	return root, storeDir
}

// setStoreRevision writes revision into the metadata of the store.
func setStoreRevision(t *testing.T, storeDir string, revision uint32) {
	t.Helper()
	clearMetaFlag(t, storeDir, func(m *schema.Meta) { m.ExtractorRevision = revision })
}

// setSyncBeforeLockHook sets syncBeforeLockHook for the test.
func setSyncBeforeLockHook(t *testing.T, hook func()) {
	t.Helper()
	syncBeforeLockHook = hook
	t.Cleanup(func() { syncBeforeLockHook = nil })
}

// requireRevision fails the test when the store does not record the
// revision of this binary.
func requireRevision(t *testing.T, storeDir, after string) {
	t.Helper()
	if got := readMeta(t, storeDir).GetExtractorRevision(); got != schema.ExtractorRevision {
		t.Errorf("after %s the store records the revision %d, want %d", after, got, schema.ExtractorRevision)
	}
}

// TestEveryMetaWriteRecordsTheRevision covers each write of the metadata:
// the full index, three kinds of sync, and an import of an export.
func TestEveryMetaWriteRecordsTheRevision(t *testing.T) {
	if schema.ExtractorRevision == 0 {
		t.Fatal("schema.ExtractorRevision is 0, which a store without the field also reads as")
	}
	root, storeDir := indexedRevisionTree(t)
	requireRevision(t, storeDir, "a full index")

	writeFile(t, filepath.Join(root, "pkg", "b.go"), "package pkg\n\nfunc B() { Extra() }\n")
	stats, err := Sync(root, storeDir, Options{})
	if err != nil || stats.FilesReparsed == 0 {
		t.Fatalf("Sync of a changed file: reparsed %d, err %v", stats.FilesReparsed, err)
	}
	requireRevision(t, storeDir, "a sync with a changed file")

	if err := os.Remove(filepath.Join(root, "pkg", "extra.go")); err != nil {
		t.Fatal(err)
	}
	if _, err := Sync(root, storeDir, Options{}); err != nil {
		t.Fatalf("Sync of a deleted file: %v", err)
	}
	requireRevision(t, storeDir, "a sync with a deleted file")

	writeFile(t, filepath.Join(root, "pkg", "a.go"), revisionTree()["pkg/a.go"])
	stats, err = Sync(root, storeDir, Options{})
	if err != nil || stats.FilesReparsed != 0 {
		t.Fatalf("Sync of a touched file: reparsed %d, want 0, err %v", stats.FilesReparsed, err)
	}
	requireRevision(t, storeDir, "a sync that reparses no file")

	src, err := graphstore.Open(storeDir)
	if err != nil {
		t.Fatalf("graphstore.Open: %v", err)
	}
	var export bytes.Buffer
	err = src.Export(&export)
	src.Close()
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	importedDir := t.TempDir()
	dst, err := graphstore.Open(importedDir)
	if err != nil {
		t.Fatalf("graphstore.Open: %v", err)
	}
	err = graphstore.Import(dst, &export)
	dst.Close()
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	requireRevision(t, importedDir, "an import of an export")
}

// TestSyncRebuildsAnOlderStore covers a store that an older indexer wrote:
// one with no revision, and one with a revision that is one lower. The
// first sync rebuilds every file, and the later syncs reparse only what
// changed.
func TestSyncRebuildsAnOlderStore(t *testing.T) {
	cases := []struct {
		name     string
		revision uint32
	}{
		{"no revision", 0},
		{"one lower", schema.ExtractorRevision - 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root, storeDir := indexedRevisionTree(t)
			stale := &schema.Node{Id: "function:Stale:pkg/a.go", Kind: "function", Name: "Stale", FilePath: "pkg/a.go"}
			putNode(t, storeDir, stale)
			setStoreRevision(t, storeDir, c.revision)

			stats, err := Sync(root, storeDir, Options{})
			if err != nil {
				t.Fatalf("Sync: %v", err)
			}
			if stats.FilesReparsed != stats.Files || stats.Files != len(revisionTree())-1 {
				t.Errorf("Sync reparsed %d of %d files, want a full rebuild of %d", stats.FilesReparsed, stats.Files, len(revisionTree())-1)
			}
			requireSyncEqualsRun(t, root, storeDir)
			requireRevision(t, storeDir, "the rebuild")

			// No file calls into extra.go, so a sync reparses it alone.
			for i, src := range []string{
				"package pkg\n\nfunc Extra() { _ = 1 }\n",
				"package pkg\n\nfunc Extra() { _ = 2 }\n",
			} {
				writeFile(t, filepath.Join(root, "pkg", "extra.go"), src)
				stats, err := Sync(root, storeDir, Options{})
				if err != nil {
					t.Fatalf("Sync %d: %v", i+2, err)
				}
				if stats.FilesReparsed != 1 {
					t.Errorf("Sync %d reparsed %d files, want 1: the rebuild happens once", i+2, stats.FilesReparsed)
				}
			}
		})
	}
}

// putNode writes node into the store at storeDir.
func putNode(t *testing.T, storeDir string, node *schema.Node) {
	t.Helper()
	store, err := graphstore.Open(storeDir)
	if err != nil {
		t.Fatalf("graphstore.Open: %v", err)
	}
	defer store.Close()
	w, err := store.NewWriter()
	if err != nil {
		t.Fatalf("NewWriter: %v", err)
	}
	if err := w.PutNode(node); err != nil {
		t.Fatalf("PutNode: %v", err)
	}
	if err := w.Commit(); err != nil {
		t.Fatalf("Commit: %v", err)
	}
}

// requireRefused runs a sync that must return the refusal for a store
// with the revision store, and fails the test when the sync changed the
// nodes, the edges or the metadata of the store.
func requireRefused(t *testing.T, root, storeDir string, store uint32, before func() []byte) {
	t.Helper()
	_, err := Sync(root, storeDir, Options{})
	if !errors.Is(err, ErrStoreNewer) {
		t.Fatalf("Sync = %v, want ErrStoreNewer", err)
	}
	for _, want := range []string{
		fmt.Sprintf("index revision %d", store),
		fmt.Sprintf("this codegraph has %d", schema.ExtractorRevision),
		"upgrade codegraph",
		`run "codegraph index"`,
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error %q does not hold %q", err, want)
		}
	}
	if after := storetest.ExportNormalized(t, storeDir, false); !bytes.Equal(before(), after) {
		t.Error("the refused sync changed the store")
	}
}

// TestSyncRefusesANewerStore covers a store with a higher revision than
// the binary. A sync leaves it as it is, also when the revision goes up
// while the sync waits for the writer lock, and a full index is the exit.
func TestSyncRefusesANewerStore(t *testing.T) {
	newer := schema.ExtractorRevision + 1
	changeA := func(t *testing.T, root string) {
		t.Helper()
		writeFile(t, filepath.Join(root, "pkg", "a.go"), "package pkg\n\nfunc A() { B(); Extra() }\n")
	}

	t.Run("a newer store", func(t *testing.T) {
		root, storeDir := indexedRevisionTree(t)
		setStoreRevision(t, storeDir, newer)
		changeA(t, root)
		before := storetest.ExportNormalized(t, storeDir, false)
		requireRefused(t, root, storeDir, newer, func() []byte { return before })

		if _, err := Run(root, storeDir, Options{}); err != nil {
			t.Fatalf("Run on the newer store: %v", err)
		}
		requireRevision(t, storeDir, "a full index of the newer store")
		writeFile(t, filepath.Join(root, "pkg", "a.go"), "package pkg\n\nfunc A() { B() }\n")
		stats, err := Sync(root, storeDir, Options{})
		if err != nil || stats.FilesReparsed != 1 {
			t.Errorf("Sync after the full index: reparsed %d, want 1, err %v", stats.FilesReparsed, err)
		}
	})

	t.Run("a newer store without a capability mark", func(t *testing.T) {
		root, storeDir := indexedRevisionTree(t)
		clearMetaFlag(t, storeDir, func(m *schema.Meta) {
			m.ExtractorRevision = newer
			m.HasCPrototypes = false
		})
		changeA(t, root)
		before := storetest.ExportNormalized(t, storeDir, false)
		requireRefused(t, root, storeDir, newer, func() []byte { return before })
	})

	t.Run("the revision goes up before the lock of an incremental sync", func(t *testing.T) {
		root, storeDir := indexedRevisionTree(t)
		changeA(t, root)
		var before []byte
		setSyncBeforeLockHook(t, func() {
			setStoreRevision(t, storeDir, newer)
			before = storetest.ExportNormalized(t, storeDir, false)
		})
		requireRefused(t, root, storeDir, newer, func() []byte { return before })
		if before == nil {
			t.Fatal("the hook before the lock did not run")
		}
	})

	t.Run("the revision goes up before the lock of a full index", func(t *testing.T) {
		root, storeDir := indexedRevisionTree(t)
		setStoreRevision(t, storeDir, 0)
		changeA(t, root)
		var before []byte
		setSyncBeforeLockHook(t, func() {
			setStoreRevision(t, storeDir, newer)
			before = storetest.ExportNormalized(t, storeDir, false)
		})
		requireRefused(t, root, storeDir, newer, func() []byte { return before })
		if before == nil {
			t.Fatal("the hook before the lock did not run")
		}
	})
}
