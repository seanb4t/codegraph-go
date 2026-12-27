package cli

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/seanb4t/codegraph-go/internal/indexer"
)

// pendingMarkPath is where every released daemon writes the stale mark of
// the index of dir.
func pendingMarkPath(dir string) string {
	return filepath.Join(dir, ".codegraph", ".sync-pending")
}

// touchPendingMark creates or touches the stale mark as a released daemon
// does.
func touchPendingMark(t *testing.T, dir string) {
	t.Helper()
	if err := os.WriteFile(pendingMarkPath(dir), nil, 0o644); err != nil {
		t.Fatalf("touch the stale mark: %v", err)
	}
}

// leaveOldPendingMark leaves the stale mark of a daemon that failed an hour
// ago, so each later touch gives the mark another modification time.
func leaveOldPendingMark(t *testing.T, dir string) {
	t.Helper()
	touchPendingMark(t, dir)
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(pendingMarkPath(dir), old, old); err != nil {
		t.Fatalf("age the stale mark: %v", err)
	}
}

func hasPendingMark(t *testing.T, dir string) bool {
	t.Helper()
	_, err := os.Lstat(pendingMarkPath(dir))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Lstat of the stale mark: %v", err)
	}
	return err == nil
}

// graphRuns are the runs of a command that bring the graph up to date.
var graphRuns = []struct {
	name string
	run  func(dir string) error
}{
	{"sync", func(dir string) error { _, _, err := execCmd("sync", dir); return err }},
	{"index", func(dir string) error { _, _, err := execCmd("index", "--force", dir); return err }},
	{"startup sync", func(dir string) error { return serveReconcile(dir, io.Discard) }},
}

// afterGraphRun makes each sync and each full index of the commands call
// after with its result, before the command gets it. The error that after
// returns is the error of the run.
func afterGraphRun(t *testing.T, after func(error) error) {
	t.Helper()
	savedSync, savedFull := runSync, runFullIndex
	t.Cleanup(func() { runSync, runFullIndex = savedSync, savedFull })
	runSync = func(root, storeDir string, opts indexer.Options) (indexer.Stats, error) {
		stats, err := savedSync(root, storeDir, opts)
		return stats, after(err)
	}
	runFullIndex = func(root, storeDir string, opts indexer.Options) (indexer.Stats, error) {
		stats, err := savedFull(root, storeDir, opts)
		return stats, after(err)
	}
}

func TestRunClearsAnOldPendingMark(t *testing.T) {
	for _, tc := range graphRuns {
		t.Run(tc.name, func(t *testing.T) {
			dir := setupIndexedFixture(t)
			leaveOldPendingMark(t, dir)
			if out, _, err := execCmd("status", "-p", dir); err != nil || strings.Contains(out, "Index is up to date.") {
				t.Fatalf("status with a stale mark = %q, %v, want a stale index", out, err)
			}

			if err := tc.run(dir); err != nil {
				t.Fatalf("%s: %v", tc.name, err)
			}

			if hasPendingMark(t, dir) {
				t.Errorf("the stale mark is still there after a successful %s", tc.name)
			}
			out, _, err := execCmd("status", "-p", dir)
			if err != nil {
				t.Fatalf("status: %v", err)
			}
			if !strings.Contains(out, "Index is up to date.") {
				t.Errorf("status after a successful %s = %q, want an index that is up to date", tc.name, out)
			}
			if text := callTool(t, dir, "codegraph_status", nil); !strings.Contains(text, "Index is up to date.") {
				t.Errorf("codegraph_status after a successful %s = %q, want an index that is up to date", tc.name, text)
			}
		})
	}
}

func TestRunKeepsAPendingMarkTouchedWhileItRan(t *testing.T) {
	for _, tc := range graphRuns {
		for _, before := range []struct {
			name  string
			setup func(*testing.T, string)
		}{
			{"renewed", leaveOldPendingMark},
			{"created", func(*testing.T, string) {}},
		} {
			t.Run(tc.name+"/"+before.name, func(t *testing.T) {
				dir := setupIndexedFixture(t)
				before.setup(t, dir)
				afterGraphRun(t, func(err error) error {
					touchPendingMark(t, dir)
					return err
				})

				if err := tc.run(dir); err != nil {
					t.Fatalf("%s: %v", tc.name, err)
				}

				if !hasPendingMark(t, dir) {
					t.Errorf("the %s removed a stale mark that a daemon %s while it ran", tc.name, before.name)
				}
			})
		}
	}
}

func TestFailedRunKeepsThePendingMark(t *testing.T) {
	for _, tc := range graphRuns {
		t.Run(tc.name, func(t *testing.T) {
			dir := setupIndexedFixture(t)
			leaveOldPendingMark(t, dir)
			failure := errors.New("injected failure")
			afterGraphRun(t, func(error) error { return failure })

			if err := tc.run(dir); !errors.Is(err, failure) {
				t.Fatalf("%s = %v, want the injected failure", tc.name, err)
			}

			if !hasPendingMark(t, dir) {
				t.Errorf("a failed %s removed the stale mark", tc.name)
			}
		})
	}
}

func TestSyncRemovesAPendingMarkThatIsALink(t *testing.T) {
	dir := setupIndexedFixture(t)
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("keep me\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, pendingMarkPath(dir)); err != nil {
		t.Fatal(err)
	}

	if _, _, err := execCmd("sync", dir); err != nil {
		t.Fatalf("sync: %v", err)
	}

	if hasPendingMark(t, dir) {
		t.Error("the link is still there after a successful sync")
	}
	if got, err := os.ReadFile(outside); err != nil || string(got) != "keep me\n" {
		t.Errorf("the target of the link = %q, %v, want it unchanged", got, err)
	}
}

// TestSyncWarnsOfAPendingMarkItCannotRemove makes the mark a directory that
// is not empty, which os.Remove refuses for every user.
func TestSyncWarnsOfAPendingMarkItCannotRemove(t *testing.T) {
	dir := setupIndexedFixture(t)
	if err := os.MkdirAll(filepath.Join(pendingMarkPath(dir), "sub"), 0o755); err != nil {
		t.Fatal(err)
	}

	_, stderr, err := execCmd("sync", dir)
	if err != nil {
		t.Fatalf("sync = %v, want success, because the graph is up to date", err)
	}
	if strings.Count(stderr, "\n") != 1 || !strings.HasPrefix(stderr, "warning: ") || !strings.Contains(stderr, ".sync-pending") {
		t.Errorf("stderr = %q, want one warning that names the mark", stderr)
	}
}
