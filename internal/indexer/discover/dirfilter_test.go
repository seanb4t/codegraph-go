package discover

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/indexdir"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// linkFixture builds a repository with main.go at its root, runs layout on
// the root to add an index layout, and returns the root. A file that a
// layout plants is a Go file, so discovery would index it if the walk
// reached it.
func linkFixture(t *testing.T, layout func(root string)) string {
	t.Helper()
	root := t.TempDir()
	writeFixtureFile(t, root, "main.go", "package main\n")
	layout(root)
	return root
}

func symlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Fatalf("symlink: %v", err)
	}
}

func storeLinkLayout(t *testing.T, root string) {
	writeFixtureFile(t, root, "store-real/planted.go", "package store\n")
	writeFixtureFile(t, root, "store-real.swap", "")
	writeFixtureFile(t, root, "store-real.write", "")
	writeFixtureFile(t, root, "store-real.scratch-123/store/planted.go", "package store\n")
	writeFixtureFile(t, root, "store-real.scratch-123/.lock", "")
	writeFixtureFile(t, root, "store-real.scratch.pending-456/planted.go", "package store\n")
	writeFixtureFile(t, root, "store-real.scratch.pending-456/.lock.tmp", "")
	if err := os.Mkdir(filepath.Join(root, ".codegraph"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	symlink(t, filepath.Join("..", "store-real"), filepath.Join(root, ".codegraph", "store"))
}

func TestDiscoverAllSkipsTheIndexBehindALink(t *testing.T) {
	for _, tc := range []struct {
		name   string
		layout func(t *testing.T, root string)
		// index is the name that every path of the index starts with.
		index string
		// viaLink walks the root through a link to its parent.
		viaLink bool
	}{
		{"a .codegraph link to a directory with a plain name", func(t *testing.T, root string) {
			writeFixtureFile(t, root, "cg-real/store/planted.go", "package store\n")
			writeFixtureFile(t, root, "cg-real/store.scratch-1/store/planted.go", "package store\n")
			writeFixtureFile(t, root, "cg-real/store.scratch-1/.lock", "")
			writeFixtureFile(t, root, "cg-real/store/OPTIONS-000008", "")
			symlink(t, "cg-real", filepath.Join(root, ".codegraph"))
		}, "cg-real", false},
		{"a store link to a directory with a plain name", storeLinkLayout, "store-real", false},
		{"a store link, with a link to the parent of the root", storeLinkLayout, "store-real", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := linkFixture(t, func(root string) { tc.layout(t, root) })
			if tc.viaLink {
				link := filepath.Join(t.TempDir(), "parent")
				symlink(t, filepath.Dir(root), link)
				root = filepath.Join(link, filepath.Base(root))
			}

			d, err := DiscoverAll(root)
			if err != nil {
				t.Fatalf("DiscoverAll: %v", err)
			}
			found := false
			for _, f := range d.Files {
				if strings.HasPrefix(f.RelPath, tc.index) {
					t.Errorf("discovered %s, a file of the index", f.RelPath)
				}
				found = found || f.RelPath == "main.go"
			}
			if !found {
				t.Fatalf("main.go not discovered: %+v", d.Files)
			}
			for _, e := range d.Excluded {
				if strings.HasPrefix(e.GetPath(), tc.index) {
					t.Errorf("recorded an exclusion for %s, a path of the index", e.GetPath())
				}
			}
		})
	}
}

// TestDiscoverAllIndexesADirectoryThatOnlyStartsLikeScratch checks that a
// directory whose name starts like the name of a scratch directory but is
// not the exact shape that scratchdir.New gives is source, and that a
// directory with the exact shape is skipped even when it holds source.
func TestDiscoverAllIndexesADirectoryThatOnlyStartsLikeScratch(t *testing.T) {
	root := linkFixture(t, func(root string) { storeLinkLayout(t, root) })
	writeFixtureFile(t, root, "store-real.scratch-notes/a.go", "package a\n")
	writeFixtureFile(t, root, "store-real.scratch-notes/.lock", "")
	writeFixtureFile(t, root, "store-real.scratch-012/c.go", "package c\n")
	writeFixtureFile(t, root, "store-real.scratch.pending-notes/b.go", "package b\n")
	writeFixtureFile(t, root, "store-real.scratch-789/d.go", "package d\n")

	d, err := DiscoverAll(root)
	if err != nil {
		t.Fatalf("DiscoverAll: %v", err)
	}
	var got []string
	for _, f := range d.Files {
		got = append(got, f.RelPath)
	}
	want := []string{"main.go", "store-real.scratch-012/c.go", "store-real.scratch-notes/a.go", "store-real.scratch.pending-notes/b.go"}
	if !slices.Equal(got, want) {
		t.Fatalf("discovered %v, want %v", got, want)
	}
}

func TestDirFilterMatchesTheIndexInAnyLetterCase(t *testing.T) {
	root := linkFixture(t, func(root string) {
		writeFixtureFile(t, root, "cg-real/store/planted.go", "package store\n")
	})
	symlink(t, "CG-REAL", filepath.Join(root, ".codegraph"))
	if _, err := os.Stat(filepath.Join(root, "CG-REAL")); err != nil {
		t.Skipf("the file system is case-sensitive: %v", err)
	}

	f, err := NewDirFilter(root)
	if err != nil {
		t.Fatalf("NewDirFilter: %v", err)
	}
	if !f.SkipDir(filepath.Join(root, "cg-real")) {
		t.Errorf("SkipDir(cg-real) = false for an index that the link names CG-REAL")
	}
	if f.SkipDir(filepath.Join(root, "cg-other")) {
		t.Errorf("SkipDir(cg-other) = true, want false")
	}
}

// TestDirFilterKeepsADirectoryThatDiffersFromTheIndexInCase covers a
// case-sensitive file system, where a name that differs from the index in
// letter case is another directory.
func TestDirFilterKeepsADirectoryThatDiffersFromTheIndexInCase(t *testing.T) {
	root := linkFixture(t, func(root string) {
		writeFixtureFile(t, root, "cg-real/store/planted.go", "package store\n")
	})
	if _, err := os.Stat(filepath.Join(root, "CG-REAL")); err == nil {
		t.Skip("the file system is case-insensitive")
	}
	writeFixtureFile(t, root, "CG-REAL/kept.go", "package kept\n")
	symlink(t, "cg-real", filepath.Join(root, ".codegraph"))

	f, err := NewDirFilter(root)
	if err != nil {
		t.Fatalf("NewDirFilter: %v", err)
	}
	if !f.SkipDir(filepath.Join(root, "cg-real")) {
		t.Errorf("SkipDir(cg-real) = false for the index")
	}
	if f.SkipDir(filepath.Join(root, "CG-REAL")) {
		t.Errorf("SkipDir(CG-REAL) = true for a directory that is not the index")
	}
}

func TestDiscoverAllRecordsAnIndexThatANameRuleSkips(t *testing.T) {
	root := linkFixture(t, func(root string) {
		writeFixtureFile(t, root, ".codegraph/store/planted.go", "package store\n")
	})
	d, err := DiscoverAll(root)
	if err != nil {
		t.Fatalf("DiscoverAll: %v", err)
	}
	var got []string
	for _, e := range d.Excluded {
		got = append(got, e.GetPath())
		if e.GetPath() == ".codegraph" && e.GetReason() != schema.ExclusionReason_EXCLUSION_REASON_DIR_DOTPREFIX {
			t.Errorf("the exclusion of .codegraph has reason %v, want DIR_DOTPREFIX", e.GetReason())
		}
	}
	if len(got) != 1 || got[0] != ".codegraph" {
		t.Fatalf("exclusions = %q, want one for .codegraph", got)
	}
}

func TestNewDirFilterRefusesAnIndexOutsideTheRoot(t *testing.T) {
	root := linkFixture(t, func(root string) {
		symlink(t, t.TempDir(), filepath.Join(root, ".codegraph"))
	})
	if _, err := NewDirFilter(root); !errors.Is(err, indexdir.ErrOutsideRoot) {
		t.Fatalf("NewDirFilter = %v, want indexdir.ErrOutsideRoot", err)
	}
	if _, err := DiscoverAll(root); !errors.Is(err, indexdir.ErrOutsideRoot) {
		t.Fatalf("DiscoverAll = %v, want indexdir.ErrOutsideRoot", err)
	}
}

// TestDirFilterNameRuleWinsInAWorkTree gives vendor/ and .cache/ both a
// name rule and an ignore rule. The name rule decides, so each keeps its
// name reason, and a directory that only the ignore rule names is skipped
// as ignored.
func TestDirFilterNameRuleWinsInAWorkTree(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		".git/":       "",
		".gitignore":  "vendor/\n.cache/\nout/\n",
		"vendor/v.go": "package v\n",
		".cache/c.go": "package c\n",
		"out/o.go":    "package o\n",
		"src/s.go":    "package s\n",
	})
	filter, err := NewDirFilter(root)
	if err != nil {
		t.Fatal(err)
	}
	for dir, want := range map[string]Skip{"vendor": SkipName, ".cache": SkipName, "out": SkipIgnored, "src": Keep} {
		if got := filter.DirVerdict(filepath.Join(root, dir)); got != want {
			t.Errorf("DirVerdict(%s) = %v, want %v", dir, got, want)
		}
	}

	d, err := DiscoverAll(root)
	if err != nil {
		t.Fatal(err)
	}
	reasons := map[string]schema.ExclusionReason{}
	for _, e := range d.Excluded {
		reasons[e.GetPath()] = e.GetReason()
	}
	want := map[string]schema.ExclusionReason{
		"vendor": schema.ExclusionReason_EXCLUSION_REASON_DIR_VENDOR,
		".cache": schema.ExclusionReason_EXCLUSION_REASON_DIR_DOTPREFIX,
		"out":    schema.ExclusionReason_EXCLUSION_REASON_DIR_GITIGNORED,
	}
	for path, reason := range want {
		if got := reasons[path]; got != reason {
			t.Errorf("record of %s has reason %v, want %v", path, got, reason)
		}
	}
}

// TestDirFilterSkipFile checks the rule by which the walk, the watcher and
// the stale check of status leave out a file by its name.
func TestDirFilterSkipFile(t *testing.T) {
	root := t.TempDir()
	f, err := NewDirFilter(root)
	if err != nil {
		t.Fatalf("NewDirFilter: %v", err)
	}
	for name, want := range map[string]bool{
		"a.go": false, "a_linux.go": false, "_draft.go": true, ".gen.go": true, "sub/_draft.go": true, "_draft.py": false,
	} {
		if got := f.SkipFile(filepath.Join(root, name)); got != want {
			t.Errorf("SkipFile(%s) = %v, want %v", name, got, want)
		}
	}
}
