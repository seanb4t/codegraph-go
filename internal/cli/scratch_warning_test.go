package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/seanb4t/codegraph-go/internal/indexer"
	"github.com/seanb4t/codegraph-go/internal/wtindex"
)

func TestWarnFullIndexPrintsEachProblemWithItsOwnWording(t *testing.T) {
	var stderr bytes.Buffer

	warnFullIndex(&stderr, "/repo/store-real", indexer.Stats{
		PriorGenerationErr: errors.New("prior-err"),
		SweepErr:           errors.New("sweep-err"),
		AfterReplaceErr:    errors.New("after-err"),
	})

	lines := strings.Split(strings.TrimSpace(stderr.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("the warnings are %q, want three lines", stderr.String())
	}
	for i, want := range []string{
		"warning: could not read prior coverage generation from /repo/store-real (prior-err); rebuilding with floor 0",
		"warning: sweep-err",
		"warning: the new index is in place at /repo/store-real, but a later step failed: after-err",
	} {
		if lines[i] != want {
			t.Errorf("line %d = %q, want %q", i, lines[i], want)
		}
	}
	if strings.Contains(lines[1], "later step failed") {
		t.Errorf("a sweep error is worded as a later step that failed: %q", lines[1])
	}

	// An error that joins several directories prints one line for each.
	stderr.Reset()
	warnFullIndex(&stderr, "/repo/store-real", indexer.Stats{
		SweepErr:        errors.Join(errors.New("dir-one"), errors.Join(errors.New("dir-two"), errors.New("dir-three"))),
		AfterReplaceErr: errors.Join(errors.New("after-one"), errors.New("after-two")),
	})
	if got := stderr.String(); strings.Contains(got, "<U+000A>") {
		t.Errorf("the warnings hold an escaped newline: %q", got)
	}
	lines = strings.Split(strings.TrimSpace(stderr.String()), "\n")
	wantLines := []string{
		"warning: dir-one",
		"warning: dir-two",
		"warning: dir-three",
		"warning: the new index is in place at /repo/store-real, but a later step failed: after-one",
		"warning: the new index is in place at /repo/store-real, but a later step failed: after-two",
	}
	if len(lines) != len(wantLines) {
		t.Fatalf("the warnings are %q, want %d lines", stderr.String(), len(wantLines))
	}
	for i, want := range wantLines {
		if lines[i] != want {
			t.Errorf("line %d = %q, want %q", i, lines[i], want)
		}
	}

	// Control characters in a path or an error never reach the terminal.
	stderr.Reset()
	warnFullIndex(&stderr, "/repo/\x1b[31mstore", indexer.Stats{
		PriorGenerationErr: errors.New("prior\x1b]0;x\a"),
		SweepErr:           errors.New("sweep\x1b[2J"),
		AfterReplaceErr:    errors.New("after\x07"),
	})
	for _, r := range stderr.String() {
		if r != '\n' && (r < 0x20 || r == 0x7f) {
			t.Errorf("the warnings hold the control character %U: %q", r, stderr.String())
		}
	}

	stderr.Reset()
	warnFullIndex(&stderr, "/repo/store-real", indexer.Stats{})
	if stderr.Len() != 0 {
		t.Errorf("a clean full index printed %q", stderr.String())
	}
}

// linkedStoreRepo makes a repository whose store is a link to store-real at
// the root, and a directory at the root with the exact name of a scratch
// directory of that store. It returns the root and that directory.
func linkedStoreRepo(t *testing.T) (root, shaped string) {
	t.Helper()
	root = copyFixture(t)
	// The warning names the resolved path.
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, codegraphDirName), 0o755); err != nil {
		t.Fatal(err)
	}
	symlinkT(t, filepath.Join("..", "store-real"), filepath.Join(root, codegraphDirName, storeDirName))
	shaped = filepath.Join(root, "store-real.scratch-123")
	if err := os.Mkdir(shaped, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(shaped, "notes.txt"), []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root, shaped
}

func requireNamedAndKept(t *testing.T, stderr string, shaped string) {
	t.Helper()
	for _, want := range []string{"warning: codegraph left " + shaped + ", which has the name of a scratch directory", "remove it by hand if it is not yours"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr %q does not contain %q", stderr, want)
		}
	}
	if data, err := os.ReadFile(filepath.Join(shaped, "notes.txt")); err != nil || string(data) != "mine\n" {
		t.Errorf("notes.txt = %q, %v, want it unchanged", data, err)
	}
}

func TestSyncWarnsOfADirectoryItLeavesBesideALinkedStore(t *testing.T) {
	root, shaped := linkedStoreRepo(t)

	// The store does not exist yet, so the sync is a full index.
	_, stderr, err := execCmd("sync", root)
	if err != nil {
		t.Fatalf("sync: %v", err)
	}

	requireNamedAndKept(t, stderr, shaped)
}

func TestIndexWarnsOfADirectoryItLeavesBesideALinkedStore(t *testing.T) {
	root, shaped := linkedStoreRepo(t)

	_, stderr, err := execCmd("index", "--force", root)
	if err != nil {
		t.Fatalf("index: %v", err)
	}

	requireNamedAndKept(t, stderr, shaped)
}

func TestServeReconcileWarnsOfADirectoryItLeavesBesideALinkedStore(t *testing.T) {
	root, shaped := linkedStoreRepo(t)
	var stderr bytes.Buffer

	if err := serveReconcile(root, &stderr); err != nil {
		t.Fatalf("serveReconcile: %v", err)
	}

	requireNamedAndKept(t, stderr.String(), shaped)
}

func TestServePrepareIndexWarnsOfAnOldSeedDirectory(t *testing.T) {
	wt, _ := siblingWorktreeFixture(t)
	// The warning names the resolved path.
	wt, err := filepath.EvalSymlinks(wt)
	if err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(wt, ".codegraph.seed-123")
	if err := os.MkdirAll(filepath.Join(old, "store"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(old, ".lock"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer

	_, _, hasIndex, pending, err := servePrepareIndex(context.Background(), wt, false, wtindex.DefaultLimits, &stderr)

	if err != nil || !hasIndex || pending != nil {
		t.Fatalf("servePrepareIndex = hasIndex %v, pending %v, err %v; want a ready worktree index", hasIndex, pending, err)
	}
	if !strings.Contains(stderr.String(), "warning: codegraph left "+old+", which has the name of a scratch directory") {
		t.Errorf("stderr = %q, want a warning that names %s", stderr.String(), old)
	}
	if _, err := os.Stat(filepath.Join(old, ".lock")); err != nil {
		t.Errorf("the old seed directory lost its lock file: %v", err)
	}
}

// TestServeWatchStartWarnsAfterAPendingWorktreeBuild checks that a build that
// Prepare left pending prints its warning after Finish, once, and after the
// line that says that the index is ready.
func TestServeWatchStartWarnsAfterAPendingWorktreeBuild(t *testing.T) {
	t.Setenv("CODEGRAPH_NO_WATCH", "")
	wt, _ := siblingWorktreeFixture(t)
	wt, err := filepath.EvalSymlinks(wt)
	if err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(wt, ".codegraph.seed-123")
	if err := os.MkdirAll(filepath.Join(old, "store"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(old, ".lock"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for name, src := range map[string]string{
		"onlyhere.go": "package fixture\n\nfunc OnlyHere() {}\n",
		"other.go":    "package fixture\n\nfunc Other() {}\n",
	} {
		if err := os.WriteFile(filepath.Join(wt, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var prepared bytes.Buffer
	indexRoot, _, hasIndex, pending, err := servePrepareIndex(context.Background(), wt, false, wtindex.Limits{Foreground: 1, SeededFraction: 1}, &prepared)
	if err != nil || !hasIndex || pending == nil {
		t.Fatalf("servePrepareIndex = hasIndex %v, pending %v, err %v; want a pending build", hasIndex, pending, err)
	}
	if strings.Contains(prepared.String(), "codegraph left") {
		t.Fatalf("Prepare printed the warning of a build that is still pending: %q", prepared.String())
	}
	stderr := newSyncWriter()

	cancel, done := serveWatchStart(indexRoot, true, pending, false, true, indexer.Options{Quiet: true}, stderr, nil)
	awaitDaemonLock(t, wt, stderr)
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("serveWatchStart's goroutine did not join within 5s of cancel()")
	}

	out := stderr.String()
	ready := strings.Index(out, "is ready")
	warning := strings.Index(out, "warning: codegraph left "+old+", which has the name of a scratch directory")
	if ready < 0 || warning < ready {
		t.Errorf("stderr = %q, want the warning about %s after the line that says the index is ready", out, old)
	}
	if strings.Count(out, "codegraph left") != 1 {
		t.Errorf("stderr = %q, want the warning once", out)
	}
}

func TestInitWarnsOfWhatAFullIndexLeft(t *testing.T) {
	saved := runFullIndex
	t.Cleanup(func() { runFullIndex = saved })
	runFullIndex = func(string, string, indexer.Options) (indexer.Stats, error) {
		return indexer.Stats{SweepErr: errors.New("left-dir"), AfterReplaceErr: errors.New("late-step")}, nil
	}

	_, stderr, err := execCmd("init", copyFixture(t))

	if err != nil {
		t.Fatalf("init: %v", err)
	}
	for _, want := range []string{"warning: left-dir\n", "but a later step failed: late-step\n"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr %q does not contain %q", stderr, want)
		}
	}
}

// TestInitWarnsOfWhatAFailedFullIndexLeft checks that the clean-up error of a
// full index that failed is not lost.
func TestInitWarnsOfWhatAFailedFullIndexLeft(t *testing.T) {
	saved := runFullIndex
	t.Cleanup(func() { runFullIndex = saved })
	errRun := errors.New("injected run error")
	runFullIndex = func(string, string, indexer.Options) (indexer.Stats, error) {
		return indexer.Stats{SweepErr: errors.New("left-dir")}, errRun
	}

	_, stderr, err := execCmd("init", copyFixture(t))

	if !errors.Is(err, errRun) {
		t.Fatalf("init = %v, want the error of the full index", err)
	}
	if !strings.Contains(stderr, "warning: left-dir\n") {
		t.Errorf("stderr %q does not contain the clean-up warning", stderr)
	}
}
