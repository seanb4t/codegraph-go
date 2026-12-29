package query

import (
	"context"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/seanb4t/codegraph-go/internal/indexdir"
	"github.com/seanb4t/codegraph-go/internal/indexer/discover"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// TestStalenessSidecarPresent pins the D-04a watcher/daemon signal: a
// `.codegraph/.sync-pending` sidecar present (however fresh the graph
// itself is) always reports Stale, regardless of the mtime fallback.
func TestStalenessSidecarPresent(t *testing.T) {
	engine, dir := filesStatusFixture(t)

	sidecar := filepath.Join(dir, indexdir.Name, staleSidecarName)
	if err := os.WriteFile(sidecar, nil, 0o644); err != nil {
		t.Fatalf("write sidecar: %v", err)
	}

	got, err := engine.Status(context.Background())
	if err != nil {
		t.Fatalf("Status: unexpected error: %v", err)
	}
	if !got.Stale {
		t.Fatal("Status.Stale: got false, want true (sidecar present)")
	}
}

// TestStalenessMtimeFallback pins the D-04a no-daemon fallback: with no
// sidecar present, a source file whose mtime is newer than
// Meta.last_sync_unix_ms marks the graph stale.
func TestStalenessMtimeFallback(t *testing.T) {
	engine, dir := filesStatusFixture(t)

	future := time.Now().Add(time.Hour)
	target := filepath.Join(dir, "main.go")
	if err := os.Chtimes(target, future, future); err != nil {
		t.Fatalf("chtimes: %v", err)
	}

	got, err := engine.Status(context.Background())
	if err != nil {
		t.Fatalf("Status: unexpected error: %v", err)
	}
	if !got.Stale {
		t.Fatal("Status.Stale: got false, want true (a file's mtime is newer than last_sync_unix_ms)")
	}
}

// TestStalenessFreshNotStale pins the not-stale steady state: a graph
// indexed after its fixture files were written (so last_sync_unix_ms is
// newer than every file's mtime) with no sidecar present reports not
// stale.
func TestStalenessFreshNotStale(t *testing.T) {
	engine, _ := filesStatusFixture(t)

	got, err := engine.Status(context.Background())
	if err != nil {
		t.Fatalf("Status: unexpected error: %v", err)
	}
	if got.Stale {
		t.Fatal("Status.Stale: got true, want false (freshly indexed, no sidecar, no newer files)")
	}
}

// TestNewestSourceMtimeSkipsTheIndexBehindALink pins the walk of the
// fallback to the sources: a store that links to a directory at the root,
// its lock files and its scratch directories all hold newer files, and
// none of them counts.
func TestNewestSourceMtimeSkipsTheIndexBehindALink(t *testing.T) {
	root := t.TempDir()
	old := time.Now().Add(-time.Hour).Truncate(time.Second)
	source := filepath.Join(root, "main.go")
	if err := os.WriteFile(source, []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(source, old, old); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"store-real/000001.log", "store-real.swap", "store-real.write", "store-real.scratch-123/store/000002.sst"} {
		path := filepath.Join(root, f)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(root, indexdir.Name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join("..", "store-real"), filepath.Join(root, indexdir.Name, indexdir.StoreName)); err != nil {
		t.Fatal(err)
	}

	got, err := newestSourceMtime(root)
	if err != nil {
		t.Fatalf("newestSourceMtime: %v", err)
	}
	if !got.Equal(old) {
		t.Fatalf("newestSourceMtime = %v, want %v, the time of main.go", got, old)
	}
}

// staleTree writes a work tree whose .gitignore excludes target/, with one
// ignored Rust file, an unsupported file and one source file.
func staleTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"src", "target/debug"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeFixture(t, root, ".gitignore", "target/\n")
	writeFixture(t, root, "src/lib.rs", "pub fn kept() -> i32 { 1 }\n")
	writeFixture(t, root, "target/debug/out.rs", "pub fn generated() -> i32 { 2 }\n")
	writeFixture(t, root, "notes.txt", "notes\n")
	return root
}

func TestStaleWalkVisitsOnlyDiscoveredFiles(t *testing.T) {
	root := staleTree(t)
	writeFixture(t, root, "go.mod", "module example.com/stale\n\ngo 1.24\n")
	writeFixture(t, root, "main.go", "package main\n\nfunc main() {}\n")
	writeFixture(t, root, "tagged.go", "//go:build ignore\n\npackage main\n")
	writeFixture(t, root, "_draft.go", "package main\n")
	writeOversizeGoFileForQuery(t, root, "big.go")

	d, err := discover.DiscoverAll(root)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, f := range d.Files {
		want[f.RelPath] = true
	}
	for _, e := range d.Excluded {
		if e.GetReason() == schema.ExclusionReason_EXCLUSION_REASON_SIZE_LIMIT {
			want[e.GetPath()] = true
		}
	}
	for _, p := range []string{"main.go", "src/lib.rs", "tagged.go", "big.go"} {
		if !want[p] {
			t.Fatalf("DiscoverAll did not return or record %s, so the fixture does not test it: %v", p, want)
		}
	}
	if want["_draft.go"] {
		t.Fatal("DiscoverAll returned _draft.go, which the go command ignores")
	}

	got := map[string]bool{}
	err = walkSourceFiles(root, func(p string, _ fs.FileInfo) {
		rel, err := filepath.Rel(root, p)
		if err != nil {
			t.Fatal(err)
		}
		got[filepath.ToSlash(rel)] = true
	})
	if err != nil {
		t.Fatalf("walkSourceFiles: %v", err)
	}
	if !maps.Equal(got, want) {
		t.Errorf("the stale walk stats %v, want %v", slices.Sorted(maps.Keys(got)), slices.Sorted(maps.Keys(want)))
	}
}

func TestStaleWalkDoesNotReadIgnoredDir(t *testing.T) {
	root := staleTree(t)
	locked := filepath.Join(root, "target")
	if err := os.MkdirAll(filepath.Join(locked, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, "target/sub/a.rs", "fn a() {}\n")
	if err := os.Chmod(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	if _, err := os.ReadDir(locked); err == nil {
		t.Skip("the test runs with permission to read a mode 0000 directory")
	}
	if _, err := newestSourceMtime(root); err != nil {
		t.Fatalf("newestSourceMtime: %v, want the walk to skip target/ unread", err)
	}
}

// staleAfterTouch indexes a staleTree, moves the mtime of rel an hour
// ahead, and returns the Stale field of Status.
func staleAfterTouch(t *testing.T, rel string) bool {
	t.Helper()
	root := staleTree(t)
	eng, closer := indexCoverageFixture(t, root)
	defer closer()
	future := time.Now().Add(time.Hour)
	if err := os.Chtimes(filepath.Join(root, rel), future, future); err != nil {
		t.Fatal(err)
	}
	got, err := eng.Status(context.Background())
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	return got.Stale
}

func TestStaleIgnoresBuildOutput(t *testing.T) {
	if staleAfterTouch(t, "target/debug/out.rs") {
		t.Error("Status.Stale = true after a change under the ignored target/, want false")
	}
}

func TestStaleIgnoresUnsupportedFile(t *testing.T) {
	if staleAfterTouch(t, "notes.txt") {
		t.Error("Status.Stale = true after a change to notes.txt, want false")
	}
}

func TestStaleSeesSourceChange(t *testing.T) {
	if !staleAfterTouch(t, "src/lib.rs") {
		t.Error("Status.Stale = false after a change to src/lib.rs, want true")
	}
}
