package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
		"warning: codegraph could not clear these scratch directories beside /repo/store-real: sweep-err",
		"warning: the new index is in place at /repo/store-real, but a later step failed: after-err",
	} {
		if lines[i] != want {
			t.Errorf("line %d = %q, want %q", i, lines[i], want)
		}
	}
	if strings.Contains(lines[1], "later step failed") {
		t.Errorf("a sweep error is worded as a later step that failed: %q", lines[1])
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
	for _, want := range []string{"could not clear these scratch directories", shaped, "remove it by hand"} {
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
	if !strings.Contains(stderr.String(), old) || !strings.Contains(stderr.String(), "could not clear these scratch directories") {
		t.Errorf("stderr = %q, want a warning that names %s", stderr.String(), old)
	}
	if _, err := os.Stat(filepath.Join(old, ".lock")); err != nil {
		t.Errorf("the old seed directory lost its lock file: %v", err)
	}
}
