package watch

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/seanb4t/codegraph-go/internal/realpath/realpathtest"
)

// gitignoreHarness runs a watcher over root and collects every path that
// it flushes.
type gitignoreHarness struct {
	root    string
	flushed chan map[string]struct{}
	seen    map[string]bool
}

func startGitignoreHarness(t *testing.T, root string) *gitignoreHarness {
	t.Helper()
	t.Setenv("CODEGRAPH_DEBOUNCE_MS", "20")
	w, err := Open(root)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	h := &gitignoreHarness{root: root, flushed: make(chan map[string]struct{}, 64), seen: map[string]bool{}}
	ctx, cancel := context.WithCancel(context.Background())
	deb := NewDebouncer(ctx, DebounceDuration(), func(paths map[string]struct{}) {
		h.flushed <- paths
	})
	done := make(chan struct{})
	go func() {
		defer close(done)
		w.Run(ctx, deb)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
		w.Close()
	})
	return h
}

// waitFor collects flushes until the watcher flushed path.
func (h *gitignoreHarness) waitFor(t *testing.T, path string) {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for !h.seen[path] {
		select {
		case batch := <-h.flushed:
			for p := range batch {
				h.seen[p] = true
			}
		case <-deadline:
			t.Fatalf("the watcher flushed no event for %s; it flushed %v", path, h.seen)
		}
	}
}

// flushedUnder returns the flushed paths at or under dir.
func (h *gitignoreHarness) flushedUnder(dir string) []string {
	var out []string
	for p := range h.seen {
		if p == dir || strings.HasPrefix(p, dir+string(filepath.Separator)) {
			out = append(out, p)
		}
	}
	return out
}

func gitignoreTree(t *testing.T, files map[string]string) string {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	// FSEvents reports real paths (/private/var/..., not /var/...).
	root := realpathtest.TempDir(t)
	if err := os.MkdirAll(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	for rel, content := range files {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// TestWatcherSkipsIgnoredBuildOutput opens the watcher before target/
// exists, then creates and removes build output under target/. A write to
// src/lib.rs after that must flush, and no flush may name a path under
// target/.
func TestWatcherSkipsIgnoredBuildOutput(t *testing.T) {
	root := gitignoreTree(t, map[string]string{".gitignore": "target/\n", "src/lib.rs": "fn a() {}\n"})
	h := startGitignoreHarness(t, root)

	target := filepath.Join(root, "target")
	out := filepath.Join(target, "debug", "build", "out.rs")
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, []byte("fn b() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(target); err != nil {
		t.Fatal(err)
	}
	lib := filepath.Join(root, "src", "lib.rs")
	if err := os.WriteFile(lib, []byte("fn c() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	h.waitFor(t, lib)
	if got := h.flushedUnder(target); len(got) > 0 {
		t.Errorf("the watcher flushed ignored paths %v", got)
	}
}

// TestWatcherReloadsGitignore opens the watcher with no .gitignore, flushes
// a file in web/, then writes web/.gitignore. After that flush, a file under web/gen/ must not
// flush and a file under web/src/ must.
func TestWatcherReloadsGitignore(t *testing.T) {
	root := gitignoreTree(t, map[string]string{"web/index.ts": "export {}\n"})
	h := startGitignoreHarness(t, root)

	// A flush of a file in web/ loads and caches the rules of web/ while
	// it has no .gitignore. Without a reload, the cache stays stale.
	first := filepath.Join(root, "web", "first.ts")
	if err := os.WriteFile(first, []byte("export {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	h.waitFor(t, first)

	ignoreFile := filepath.Join(root, "web", ".gitignore")
	if err := os.WriteFile(ignoreFile, []byte("gen/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	h.waitFor(t, ignoreFile)

	gen := filepath.Join(root, "web", "gen")
	srcDir := filepath.Join(root, "web", "src")
	for _, d := range []string{gen, srcDir} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// The inotify backend adds the watch of a new directory when it
	// handles its Create event. A file written before that gets no event,
	// so the files come after the flush of web/src.
	h.waitFor(t, srcDir)
	src := filepath.Join(srcDir, "a.go")
	for _, p := range []string{filepath.Join(gen, "a.go"), src} {
		if err := os.WriteFile(p, []byte("package a\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	h.waitFor(t, src)
	if got := h.flushedUnder(gen); len(got) > 0 {
		t.Errorf("the watcher flushed paths under the newly ignored web/gen/: %v", got)
	}
}
