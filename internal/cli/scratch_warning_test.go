package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/indexer"
	"github.com/seanb4t/codegraph-go/internal/wtindex"
)

func TestWarnFullIndexPrintsEachProblemWithItsOwnWording(t *testing.T) {
	var stderr bytes.Buffer

	warnFullIndex(&stderr, "/repo/store-real", indexer.Stats{
		PriorGenerationErr: errors.New("prior-err"),
		SweepErr:           errors.New("sweep-err"),
		AfterReplaceErr:    errors.New("after-err"),
	}, nil)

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
	}, nil)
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
	}, nil)
	for _, r := range stderr.String() {
		if r != '\n' && (r < 0x20 || r == 0x7f) {
			t.Errorf("the warnings hold the control character %U: %q", r, stderr.String())
		}
	}

	stderr.Reset()
	warnFullIndex(&stderr, "/repo/store-real", indexer.Stats{}, nil)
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
	for _, want := range []string{"warning: codegraph did not remove " + shaped + ", which has the name of a scratch directory", "remove it by hand if it is not yours"} {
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

func TestIndexWarnsOfADirectoryItLeavesThroughAnIndexLink(t *testing.T) {
	root := copyFixture(t)
	// The warning names the resolved path.
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "cg-real"), 0o755); err != nil {
		t.Fatal(err)
	}
	symlinkT(t, "cg-real", filepath.Join(root, codegraphDirName))
	shaped := filepath.Join(root, "cg-real", "store.scratch-123")
	if err := os.Mkdir(shaped, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(shaped, "notes.txt"), []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}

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
	if !strings.Contains(stderr.String(), "warning: codegraph did not remove "+old+", which has the name of a scratch directory") {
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
	if strings.Contains(prepared.String(), "codegraph did not remove") {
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
	warning := strings.Index(out, "warning: codegraph did not remove "+old+", which has the name of a scratch directory")
	if ready < 0 || warning < ready {
		t.Errorf("stderr = %q, want the warning about %s after the line that says the index is ready", out, old)
	}
	if strings.Count(out, "codegraph did not remove") != 1 {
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

// initializedDir returns a copy of the fixture with an empty .codegraph/store,
// so that `index` and `sync` accept it. The tests below replace the full index
// and the sync, so the store stays empty.
func initializedDir(t *testing.T) string {
	t.Helper()
	dir := copyFixture(t)
	if err := os.MkdirAll(filepath.Join(dir, codegraphDirName, storeDirName), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestWarnFullIndexPrintsEachLeafOnItsOwnLine checks the printer: a wrapper of
// two errors is one line, and the escaped newline of a forged text does not
// make a line.
func TestWarnFullIndexPrintsEachLeafOnItsOwnLine(t *testing.T) {
	a, b := errors.New("a-text"), errors.New("b-text")
	var stderr bytes.Buffer

	warnFullIndex(&stderr, "/store", indexer.Stats{
		AfterReplaceErr: fmt.Errorf("%w: %w", a, b),
		SweepErr:        errors.New("dir\nwarning: forged"),
	}, nil)

	lines := strings.Split(strings.TrimSpace(stderr.String()), "\n")
	if len(lines) != 2 || strings.Count(stderr.String(), "warning: forged") != 1 || !strings.HasPrefix(lines[0], "warning: dir<U+000A>warning: forged") ||
		lines[1] != "warning: the new index is in place at /store, but a later step failed: a-text: b-text" {
		t.Errorf("the warnings are %q, want two lines and no forged line", stderr.String())
	}
}

// TestWarnFullIndexOfAFailedRunPrintsOnlyTheCleanUp checks that a run that
// failed reports the directories that it left and nothing about an index
// that is in place.
// TestWarnWorktreeBuildPrintsEveryFieldOfTheBuild checks that serve prints the
// three warnings of a worktree index, each as the full index prints them.
func TestWarnWorktreeBuildPrintsEveryFieldOfTheBuild(t *testing.T) {
	var stderr bytes.Buffer

	warnWorktreeBuild(&stderr, &wtindex.Build{Warnings: indexer.Stats{
		PriorGenerationErr: errors.New("prior-err"),
		SweepErr:           errors.New("sweep-err"),
		AfterReplaceErr:    errors.New("after-err"),
	}})

	lines := strings.Split(strings.TrimSpace(stderr.String()), "\n")
	if len(lines) != 3 ||
		!strings.HasPrefix(lines[0], "warning: could not read prior coverage generation from ") || !strings.HasSuffix(lines[0], "(prior-err); rebuilding with floor 0") ||
		lines[1] != "warning: sweep-err" ||
		!strings.HasPrefix(lines[2], "warning: the new index is in place at ") || !strings.HasSuffix(lines[2], "but a later step failed: after-err") {
		t.Errorf("the warnings are %q, want the prior generation, clean-up and late lines", stderr.String())
	}
}

func TestWarnFullIndexOfAFailedRunPrintsOnlyTheCleanUp(t *testing.T) {
	var stderr bytes.Buffer

	warnFullIndex(&stderr, "/store", indexer.Stats{
		PriorGenerationErr: errors.New("prior-err"),
		SweepErr:           errors.New("sweep-err"),
		AfterReplaceErr:    errors.New("after-err"),
	}, errors.New("the run failed"))

	if got := stderr.String(); got != "warning: sweep-err\n" {
		t.Errorf("the warnings are %q, want only the clean-up line", got)
	}
}

func TestIndexWarnsOfWhatAFailedFullIndexLeft(t *testing.T) {
	for name, errRun := range map[string]error{
		"a failure":      errors.New("injected run error"),
		"a locked store": fmt.Errorf("%w: injected", graphstore.ErrStoreLocked),
	} {
		t.Run(name, func(t *testing.T) {
			saved := runFullIndex
			t.Cleanup(func() { runFullIndex = saved })
			runFullIndex = func(string, string, indexer.Options) (indexer.Stats, error) {
				return indexer.Stats{SweepErr: errors.New("left-dir")}, errRun
			}

			_, stderr, err := execCmd("index", "--force", initializedDir(t))

			if !errors.Is(err, errRun) {
				t.Fatalf("index = %v, want the error of the full index", err)
			}
			if !strings.Contains(stderr, "warning: left-dir\n") {
				t.Errorf("stderr %q does not contain the clean-up warning", stderr)
			}
		})
	}
}

func TestSyncWarnsOfWhatAFailedSyncLeft(t *testing.T) {
	saved := runSync
	t.Cleanup(func() { runSync = saved })
	errRun := errors.New("injected sync error")
	runSync = func(string, string, indexer.Options) (indexer.Stats, error) {
		return indexer.Stats{SweepErr: errors.New("left-dir")}, errRun
	}

	_, stderr, err := execCmd("sync", initializedDir(t))

	if !errors.Is(err, errRun) {
		t.Fatalf("sync = %v, want the error of the sync", err)
	}
	if !strings.Contains(stderr, "warning: left-dir\n") {
		t.Errorf("stderr %q does not contain the clean-up warning", stderr)
	}
}

func TestServeReconcileWarnsOfWhatAFailedSyncLeft(t *testing.T) {
	for name, errRun := range map[string]error{
		"a failure":      errors.New("injected sync error"),
		"a locked store": fmt.Errorf("%w: injected", graphstore.ErrStoreLocked),
	} {
		t.Run(name, func(t *testing.T) {
			saved := runSync
			t.Cleanup(func() { runSync = saved })
			runSync = func(string, string, indexer.Options) (indexer.Stats, error) {
				return indexer.Stats{SweepErr: errors.New("left-dir")}, errRun
			}
			var stderr bytes.Buffer

			err := serveReconcile(initializedDir(t), &stderr)

			locked := errors.Is(errRun, graphstore.ErrStoreLocked)
			if locked != (err == nil) {
				t.Fatalf("serveReconcile = %v for %v", err, errRun)
			}
			if !strings.Contains(stderr.String(), "warning: left-dir\n") {
				t.Errorf("stderr %q does not contain the clean-up warning", stderr.String())
			}
			const skipLine = "codegraph serve: startup reconcile skipped — the graph store is locked by another codegraph process"
			if got := strings.Contains(stderr.String(), skipLine); got != locked {
				t.Errorf("stderr %q holds the line of a skipped startup reconcile = %v, want %v", stderr.String(), got, locked)
			}
		})
	}
}

// TestServePrepareIndexWarnsWhenPrepareFails checks the failure line and the
// warning lines of a Prepare that cannot make its seed directory: the
// warning is a line of its own and is not part of the failure.
func TestServePrepareIndexWarnsWhenPrepareFails(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("a process that runs as root ignores directory permissions")
	}
	wt, _ := siblingWorktreeFixture(t)
	wt, err := filepath.EvalSymlinks(wt)
	if err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(wt, ".codegraph.seed-123")
	if err := os.MkdirAll(old, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(wt, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(wt, 0o755) })
	var stderr bytes.Buffer

	_, _, hasIndex, pending, err := servePrepareIndex(context.Background(), wt, false, wtindex.DefaultLimits, &stderr)

	if err != nil || !hasIndex || pending != nil {
		t.Fatalf("servePrepareIndex = hasIndex %v, pending %v, err %v; want the borrowed index and nothing pending", hasIndex, pending, err)
	}
	lines := strings.Split(strings.TrimSpace(stderr.String()), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "codegraph serve: could not make an index for the worktree "+wt+", using the index in ") ||
		strings.Contains(lines[0], old) || lines[1] != "warning: codegraph did not remove "+old+", which has the name of a scratch directory: remove it by hand if it is not yours" {
		t.Errorf("stderr = %q, want the failure line and then one warning line for %s", stderr.String(), old)
	}
}

func TestWarnWorktreeFailurePrintsEachCauseOnItsOwnLine(t *testing.T) {
	var stderr bytes.Buffer

	warnWorktreeFailure(&stderr, "/wt", "/main", errors.Join(errors.New("first cause"), errors.New("second cause")), nil)

	prefix := "codegraph serve: could not make an index for the worktree /wt, using the index in /main: "
	want := prefix + "first cause\n" + prefix + "second cause\n"
	if stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr.String(), want)
	}
}

// TestServeWatchStartWarnsWhenAPendingBuildFails is the same check for a
// pending build that Finish cannot place.
func TestServeWatchStartWarnsWhenAPendingBuildFails(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("a process that runs as root ignores directory permissions")
	}
	t.Setenv("CODEGRAPH_NO_WATCH", "")
	wt, _ := siblingWorktreeFixture(t)
	wt, err := filepath.EvalSymlinks(wt)
	if err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(wt, ".codegraph.seed-123")
	if err := os.MkdirAll(old, 0o755); err != nil {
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
	indexRoot, _, _, pending, err := servePrepareIndex(context.Background(), wt, false, wtindex.Limits{Foreground: 1, SeededFraction: 1}, &prepared)
	if err != nil || pending == nil {
		t.Fatalf("servePrepareIndex = pending %v, err %v; want a pending build", pending, err)
	}
	// With a root that cannot change, the build works inside its seed
	// directory but cannot be placed.
	if err := os.Chmod(wt, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(wt, 0o755) })
	stderr := newSyncWriter()

	cancel, done := serveWatchStart(indexRoot, true, pending, false, true, indexer.Options{Quiet: true}, stderr, nil)
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		cancel()
		t.Fatalf("serveWatchStart did not stop after the build failed; stderr: %q", stderr.String())
	}
	cancel()

	out := stderr.String()
	failure := strings.Index(out, "codegraph serve: could not make an index for the worktree "+wt+", using the index in ")
	warning := strings.Index(out, "\nwarning: codegraph did not remove "+old+", which has the name of a scratch directory")
	if failure < 0 || warning < failure || strings.Contains(out[failure:warning], old) || strings.Contains(out[failure:warning], "<U+000A>") {
		t.Errorf("stderr = %q, want the failure line and then a warning line for %s", out, old)
	}
}
