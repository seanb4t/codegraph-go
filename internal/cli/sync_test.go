package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/seanb4t/codegraph-go/internal/indexer"
)

func TestSyncCmdErrorsWhenUninitialized(t *testing.T) {
	freshDir := t.TempDir()
	_, _, err := execCmd("sync", freshDir)
	if !errors.Is(err, ErrNotInitialized) {
		t.Fatalf("expected ErrNotInitialized, got: %v", err)
	}
}

func TestSyncCmdUpdatesGraph(t *testing.T) {
	dir := copyFixture(t)
	codegraphDir := filepath.Join(dir, codegraphDirName)

	if _, _, err := execCmd("init", dir); err != nil {
		t.Fatalf("init: unexpected error: %v", err)
	}
	nodesBefore, _ := readGraphCounts(t, codegraphDir)

	// Edit main.go so sync has a genuine change to reparse (content-hash
	// diff, D-01a) — a new top-level function adds a node.
	mainPath := filepath.Join(dir, "main.go")
	data, err := os.ReadFile(mainPath)
	if err != nil {
		t.Fatalf("read main.go: %v", err)
	}
	edited := string(data) + "\nfunc helper() {}\n"
	if err := os.WriteFile(mainPath, []byte(edited), 0o644); err != nil {
		t.Fatalf("write main.go: %v", err)
	}

	out, _, err := execCmd("sync", dir)
	if err != nil {
		t.Fatalf("sync: unexpected error: %v", err)
	}
	if !strings.Contains(out, "files=") {
		t.Fatalf("expected summary output to mention files, got %q", out)
	}
	if !strings.Contains(out, "reparsed=") {
		t.Fatalf("expected sync summary to mention reparsed, got %q", out)
	}

	nodesAfter, _ := readGraphCounts(t, codegraphDir)
	if nodesAfter <= nodesBefore {
		t.Fatalf("expected node count to grow after adding a function: before=%d after=%d", nodesBefore, nodesAfter)
	}
}

// TestSyncReportsAFullIndex checks what `sync` and the startup sync of
// `serve` print after a sync that left its work to a full index, and after
// the runs that do not get the line.
func TestSyncReportsAFullIndex(t *testing.T) {
	const line = "sync: 3000 of 4761 files to reparse, so a full index ran\n"
	const summary = "files=4761 nodes=9 edges=8 duration=2s\n" +
		"reparsed=4761 pruned=0 nodesRemoved=0 edgesRemoved=0 dependentsRecomputed=0\n"
	full := indexer.Stats{Files: 4761, Nodes: 9, Edges: 8, FilesReparsed: 4761, Duration: 2 * time.Second}
	tooLarge := full
	tooLarge.TooLargeForSync = &indexer.ReparseCount{Reparse: 3000, Total: 4761}
	errRun := errors.New("injected sync error")

	for _, tc := range []struct {
		name           string
		stats          indexer.Stats
		err            error
		quiet, startup bool
		stdout, stderr string
	}{
		{name: "The command", stats: tooLarge, stdout: summary, stderr: line},
		{name: "The command with --quiet", stats: tooLarge, quiet: true},
		{name: "A run that failed", stats: indexer.Stats{Files: 4761, TooLargeForSync: &indexer.ReparseCount{Reparse: 3000, Total: 4761}}, err: errRun},
		{name: "A full index for another reason", stats: full, stdout: summary},
		{name: "The startup sync", stats: tooLarge, startup: true, stderr: line},
		{name: "A startup sync for another reason", stats: full, startup: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			saved := runSync
			t.Cleanup(func() { runSync = saved })
			runSync = func(string, string, indexer.Options) (indexer.Stats, error) { return tc.stats, tc.err }
			dir := initializedDir(t)

			var stdout, stderr string
			var err error
			if tc.startup {
				var buf bytes.Buffer
				err = serveReconcile(dir, &buf)
				stderr = buf.String()
			} else {
				args := []string{"sync", dir}
				if tc.quiet {
					args = append(args, "--quiet")
				}
				stdout, stderr, err = execCmd(args...)
			}

			if !errors.Is(err, tc.err) {
				t.Fatalf("the sync = %v, want %v", err, tc.err)
			}
			if stdout != tc.stdout || stderr != tc.stderr {
				t.Errorf("stdout = %q, want %q\nstderr = %q, want %q", stdout, tc.stdout, stderr, tc.stderr)
			}
		})
	}
}
