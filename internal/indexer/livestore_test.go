package indexer

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/indexdir"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/nofollow"
	"github.com/seanb4t/codegraph-go/internal/scratchdir"
)

func TestIndexRefusesLiveStoreBeforeBuilding(t *testing.T) {
	type refusal struct {
		name    string
		prepare func(t *testing.T, root string) (storeDir string, check func(t *testing.T))
		want    error
	}
	for _, tc := range []refusal{
		{"a directory that is not a store", func(t *testing.T, root string) (string, func(*testing.T)) {
			src := filepath.Join(root, "src")
			main := filepath.Join(src, "main.go")
			writeFile(t, main, "package main\n")
			return src, func(t *testing.T) {
				entries, err := os.ReadDir(src)
				if err != nil || len(entries) != 1 {
					t.Fatalf("%s holds %d entries (err %v), want only main.go", src, len(entries), err)
				}
				if data, err := os.ReadFile(main); err != nil || string(data) != "package main\n" {
					t.Fatalf("main.go = %q, %v, want it unchanged", data, err)
				}
			}
		}, graphstore.ErrNotStore},
		{"a store that holds a link", func(t *testing.T, root string) (string, func(*testing.T)) {
			storeDir := filepath.Join(root, ".codegraph", "store")
			if _, err := Run(root, storeDir, Options{}); err != nil {
				t.Fatalf("Run: %v", err)
			}
			outside := filepath.Join(t.TempDir(), "outside")
			writeFile(t, outside, "keep me\n")
			if err := os.Symlink(outside, filepath.Join(storeDir, "OPTIONS-999999")); err != nil {
				t.Fatal(err)
			}
			return storeDir, func(t *testing.T) {
				if data, err := os.ReadFile(outside); err != nil || string(data) != "keep me\n" {
					t.Fatalf("outside file = %q, %v, want it unchanged", data, err)
				}
			}
		}, nofollow.ErrSymlink},
		{"a link at the store", func(t *testing.T, root string) (string, func(*testing.T)) {
			storeDir := filepath.Join(root, ".codegraph", "store")
			target := filepath.Join(root, "store-real")
			if err := os.MkdirAll(filepath.Dir(storeDir), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, storeDir); err != nil {
				t.Fatal(err)
			}
			return storeDir, func(t *testing.T) {
				if got, err := os.Readlink(storeDir); err != nil || got != target {
					t.Fatalf("the store link reads %q, %v, want %q", got, err, target)
				}
				if _, err := os.Lstat(target); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("the link target exists after the refusal: %v", err)
				}
			}
		}, nofollow.ErrSymlink},
	} {
		for name, index := range map[string]func(root, storeDir string) (Stats, error){
			"Run":  func(root, storeDir string) (Stats, error) { return Run(root, storeDir, Options{}) },
			"Sync": func(root, storeDir string) (Stats, error) { return Sync(root, storeDir, Options{}) },
		} {
			t.Run(tc.name+"/"+name, func(t *testing.T) {
				root := goTree(t, 20, false)
				storeDir, check := tc.prepare(t, root)

				stats, err := index(root, storeDir)
				if !errors.Is(err, tc.want) {
					t.Fatalf("%s = %v, want %v", name, err, tc.want)
				}
				if stats.Nodes != 0 {
					t.Fatalf("%s built %d nodes before it refused the store", name, stats.Nodes)
				}
				check(t)
			})
		}
	}
}

// linkedStoreTree returns a tree whose .codegraph/store is a link to
// store-real at the root, and the resolved store.
func linkedStoreTree(t *testing.T) (root, storeDir string) {
	t.Helper()
	root = goTree(t, 20, false)
	if err := os.MkdirAll(filepath.Join(root, ".codegraph"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join("..", "store-real"), filepath.Join(root, ".codegraph", "store")); err != nil {
		t.Fatal(err)
	}
	paths, err := indexdir.Resolve(root)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	return root, paths.Store
}

// TestIndexNamesAndKeepsTheDirectoriesBesideALinkedStore runs a full index of
// a tree whose store is a link to a directory at the root. The directories
// beside the store with the name of a scratch directory stay, and
// Stats.SweepErr names the ones that no process holds. A directory whose
// name only starts like one is source and is indexed.
func TestIndexNamesAndKeepsTheDirectoriesBesideALinkedStore(t *testing.T) {
	root, storeDir := linkedStoreTree(t)
	files := map[string]string{
		filepath.Join(root, "store-real.scratch-notes", "a.go"):         "package a\n\nfunc Notes() {}\n",
		filepath.Join(root, "store-real.scratch.pending-notes", "b.go"): "package b\n\nfunc Pending() {}\n",
		// The next three have the exact name that a run gives a scratch
		// directory. The first holds source that a person wrote. The
		// second is the leftover of a stopped run, which looks the same.
		filepath.Join(root, "store-real.scratch-123", "c.go"):       "package c\n\nfunc Shaped() {}\n",
		filepath.Join(root, "store-real.scratch-777", ".lock"):      "",
		filepath.Join(root, "store-real.scratch-777", "000001.sst"): "data",
	}
	for path, content := range files {
		writeFile(t, path, content)
	}

	stats, err := Run(root, storeDir, Options{})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	for path, content := range files {
		if data, err := os.ReadFile(path); err != nil || string(data) != content {
			t.Errorf("%s = %q, %v, want it unchanged", path, data, err)
		}
	}
	if stats.SweepErr == nil {
		t.Fatal("Stats.SweepErr = nil, want an error that names the directories that stay")
	}
	for _, name := range []string{"store-real.scratch-123", "store-real.scratch-777"} {
		if !strings.Contains(stats.SweepErr.Error(), filepath.Join(root, name)) {
			t.Errorf("Stats.SweepErr does not name %s: %v", name, stats.SweepErr)
		}
	}
	if strings.Contains(stats.SweepErr.Error(), "notes") {
		t.Errorf("Stats.SweepErr names a directory that only starts like a scratch directory: %v", stats.SweepErr)
	}
	for name, want := range map[string]int{"Notes": 1, "Pending": 1, "Shaped": 0} {
		if got := storeNodes(t, storeDir, goextract.KindFunction, name); len(got) != want {
			t.Errorf("the store holds %d functions named %s, want %d", len(got), name, want)
		}
	}
}

// TestIndexKeepsADirectoryBesideAStoreThroughAnIndexLink checks the layouts
// in which .codegraph is a link: the directory that holds the store may hold
// files of the repository, so a full index removes nothing there.
func TestIndexKeepsADirectoryBesideAStoreThroughAnIndexLink(t *testing.T) {
	for _, tc := range []struct {
		name string
		// link is what .codegraph links to, relative to the root.
		link string
	}{
		{"a link to the root", "."},
		{"a link to a directory of the repository", "cg-real"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := goTree(t, 20, false)
			mkdir(t, filepath.Join(root, tc.link))
			link(t, tc.link, filepath.Join(root, ".codegraph"))
			paths, err := indexdir.Resolve(root)
			if err != nil {
				t.Fatalf("Resolve: %v", err)
			}
			mine := filepath.Join(filepath.Dir(paths.Store), "store.scratch-123", "c.go")
			writeFile(t, mine, "package c\n")

			stats, err := Run(root, paths.Store, Options{})
			if err != nil {
				t.Fatalf("Run: %v", err)
			}

			if data, err := os.ReadFile(mine); err != nil || string(data) != "package c\n" {
				t.Errorf("%s = %q, %v, want it unchanged", mine, data, err)
			}
			if stats.SweepErr == nil || !strings.Contains(stats.SweepErr.Error(), filepath.Dir(mine)) {
				t.Errorf("Stats.SweepErr = %v, want an error that names %s", stats.SweepErr, filepath.Dir(mine))
			}
		})
	}
}

func TestIndexRemovesALeftoverInARealIndexDirectory(t *testing.T) {
	root := goTree(t, 20, false)
	storeDir := filepath.Join(root, ".codegraph", "store")
	leftover := filepath.Join(root, ".codegraph", "store.scratch-777")
	writeFile(t, filepath.Join(leftover, ".lock"), "")
	writeFile(t, filepath.Join(leftover, "staging", "000001.sst"), "data")

	stats, err := Run(root, storeDir, Options{})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	if stats.SweepErr != nil {
		t.Errorf("Stats.SweepErr = %v, want nil", stats.SweepErr)
	}
	if _, err := os.Lstat(leftover); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Lstat(%s) = %v, want the leftover gone", leftover, err)
	}
}

func TestIndexReportsALeftoverThatItCannotRemove(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("a process that runs as root ignores directory permissions")
	}
	root := goTree(t, 20, false)
	storeDir := filepath.Join(root, ".codegraph", "store")
	leftover := filepath.Join(root, ".codegraph", "store.scratch-777")
	writeFile(t, filepath.Join(leftover, ".lock"), "")
	writeFile(t, filepath.Join(leftover, "sub", "data"), "data")
	// A directory without the write bit keeps its entries.
	if err := os.Chmod(filepath.Join(leftover, "sub"), 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(leftover, "sub"), 0o755) })

	stats, err := Run(root, storeDir, Options{})
	if err != nil {
		t.Fatalf("Run: %v, want the leftover not to fail the run", err)
	}

	if stats.SweepErr == nil || !strings.Contains(stats.SweepErr.Error(), leftover) {
		t.Fatalf("Stats.SweepErr = %v, want an error that names %s", stats.SweepErr, leftover)
	}
}

func TestScratchParent(t *testing.T) {
	for _, tc := range []struct {
		name string
		// layout builds the tree under root and returns the directory that
		// holds the store.
		layout func(t *testing.T, root string) (holder string)
		want   scratchdir.Parent
	}{
		{"a real .codegraph directory", func(t *testing.T, root string) string {
			mkdir(t, filepath.Join(root, ".codegraph"))
			return filepath.Join(root, ".codegraph")
		}, scratchdir.PrivateParent},
		{".codegraph is a link to a directory of the repository", func(t *testing.T, root string) string {
			mkdir(t, filepath.Join(root, "cg-real"))
			link(t, "cg-real", filepath.Join(root, ".codegraph"))
			return filepath.Join(root, "cg-real")
		}, scratchdir.SharedParent},
		{".codegraph is a link to the root", func(t *testing.T, root string) string {
			link(t, ".", filepath.Join(root, ".codegraph"))
			return root
		}, scratchdir.SharedParent},
		{".codegraph is a link to a directory of sources", func(t *testing.T, root string) string {
			mkdir(t, filepath.Join(root, "src"))
			link(t, "src", filepath.Join(root, ".codegraph"))
			return filepath.Join(root, "src")
		}, scratchdir.SharedParent},
		{"the store is a link to a directory at the root", func(t *testing.T, root string) string {
			mkdir(t, filepath.Join(root, ".codegraph"))
			return root
		}, scratchdir.SharedParent},
		{"a store outside the repository", func(t *testing.T, root string) string {
			return t.TempDir()
		}, scratchdir.SharedParent},
		{"no .codegraph", func(t *testing.T, root string) string {
			return root
		}, scratchdir.SharedParent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			holder := tc.layout(t, root)

			if got := scratchParent(root, holder); got != tc.want {
				t.Errorf("scratchParent = %v, want %v", got, tc.want)
			}
		})
	}
}

func mkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
}

func link(t *testing.T, target, path string) {
	t.Helper()
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
}
