package indexer

import (
	"strings"
	"testing"

	gocmp "github.com/google/go-cmp/cmp"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/testtree"
)

// TestLimitSyncEquivalence covers the requirement "A sync treats a file over
// a limit as a full index does".
func TestLimitSyncEquivalence(t *testing.T) {
	const run = "export function run() {}\n"
	const caller = "import { run } from './a';\nexport function start() { run(); }\n"
	call := []string{"calls b.js:start -> a.js:run"}
	// graphHolds checks the calls of the graph and the files that declare a
	// symbol.
	graphHolds := func(calls []string, files ...string) func(*testing.T, *overloadGraph) {
		return func(t *testing.T, g *overloadGraph) {
			t.Helper()
			if diff := gocmp.Diff(calls, edgeLines(g, goextract.RefKindCalls)); diff != "" {
				t.Errorf("calls (-want +got):\n%s", diff)
			}
			declares := map[string]bool{}
			for _, n := range g.nodes {
				if n.Kind != goextract.KindFile {
					declares[n.FilePath] = true
				}
			}
			want := map[string]bool{}
			for _, f := range files {
				want[f] = true
			}
			if diff := gocmp.Diff(want, declares); diff != "" {
				t.Errorf("files with symbols (-want +got):\n%s", diff)
			}
		}
	}
	for limit, over := range map[string]string{
		"depth": run + "export function deep(x) { return x" + strings.Repeat(".a", 11_000) + "; }\n",
		"text":  run + textShapes(1_000_000, 200)["javascript"]["members"],
	} {
		t.Run(limit, func(t *testing.T) {
			runSyncCases(t, []syncCase{
				{
					name:  "A file goes over the limit",
					files: map[string]string{"a.js": run, "b.js": caller},
					steps: []syncStep{edit("a.js", over)},
					check: graphHolds([]string{}, "b.js"),
				},
				{
					name:  "A file comes back below the limit",
					files: map[string]string{"a.js": over, "b.js": caller},
					steps: []syncStep{edit("a.js", run)},
					check: graphHolds(call, "a.js", "b.js"),
				},
				{
					name:  "A new file is over the limit",
					files: map[string]string{"b.js": caller},
					steps: []syncStep{edit("a.js", over)},
					check: graphHolds([]string{}, "b.js"),
				},
				{
					name:  "A file over the limit is deleted",
					files: map[string]string{"a.js": over, "b.js": caller},
					steps: []syncStep{drop("a.js")},
					check: graphHolds([]string{}, "b.js"),
				},
			})
			t.Run("Nothing changed", func(t *testing.T) {
				stats := syncCase{
					files: map[string]string{"a.js": over, "b.js": caller},
					check: graphHolds([]string{}, "b.js"),
				}.run(t)
				if stats.FilesReparsed != 0 {
					t.Errorf("the sync extracted %d files, want 0", stats.FilesReparsed)
				}
			})
			t.Run("The record of the file", func(t *testing.T) {
				root, storeDir := testtree.Write(t, map[string]string{"a.js": over}), t.TempDir()
				if _, err := Run(root, storeDir, Options{}); err != nil {
					t.Fatalf("Run: %v", err)
				}
				if got := fileErrors(t, storeDir); len(got["a.js"]) != 1 {
					t.Fatalf("errors = %q, want one for a.js", got)
				}
				writeFile(t, root+"/a.js", run)
				if _, err := Sync(root, storeDir, Options{}); err != nil {
					t.Fatalf("Sync: %v", err)
				}
				if got := fileErrors(t, storeDir); len(got) != 0 {
					t.Errorf("errors after the sync = %q, want none", got)
				}
			})
		})
	}
}
