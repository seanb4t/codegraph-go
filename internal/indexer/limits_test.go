package indexer

import (
	"maps"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"testing"

	gocmp "github.com/google/go-cmp/cmp"

	"github.com/seanb4t/codegraph-go/internal/indexer/extract"
	"github.com/seanb4t/codegraph-go/internal/parser"
	"github.com/seanb4t/codegraph-go/internal/testtree"
)

// runSources maps each language of the indexer to a source that declares
// the function or the method run.
var runSources = map[string]string{
	"c":          "int run(void) { return 1; }\n",
	"cpp":        "int run() { return 1; }\n",
	"csharp":     "class Runner { void run() {} }\n",
	"go":         "package p\n\nfunc run() {}\n",
	"java":       "class Runner { void run() {} }\n",
	"javascript": "function run() {}\n",
	"kotlin":     "fun run() {}\n",
	"php":        "<?php\nfunction run() {}\n",
	"python":     "def run():\n    pass\n",
	"ruby":       "def run\nend\n",
	"rust":       "fn run() {}\n",
	"swift":      "func run() {}\n",
	"tsx":        "function run() {}\n",
	"typescript": "function run() {}\n",
}

// shippedLanguages returns the registered languages without go-dup, which
// the tests of the worker pool register as a second name of Go.
func shippedLanguages() []string {
	return slices.DeleteFunc(extract.RegisteredLanguageIDs(), func(id string) bool { return id == "go-dup" })
}

// fileErrors returns the errors of each file record that has one.
func fileErrors(t *testing.T, storeDir string) map[string][]string {
	t.Helper()
	r, closeFn := openSnapshot(t, storeDir)
	defer closeFn()
	files, err := r.IterateFiles()
	if err != nil {
		t.Fatalf("IterateFiles: %v", err)
	}
	defer files.Close()
	out := make(map[string][]string)
	for files.Next() {
		if f := files.File(); len(f.GetErrors()) > 0 {
			out[f.GetPath()] = f.GetErrors()
		}
	}
	if err := files.Err(); err != nil {
		t.Fatalf("IterateFiles: %v", err)
	}
	return out
}

// declaredIn returns the names of the symbols that the index holds, by file.
// A file with no symbols has no entry.
func declaredIn(t *testing.T, storeDir string) map[string][]string {
	t.Helper()
	out := make(map[string][]string)
	for _, n := range readGraph(t, storeDir).nodes {
		if n.Kind != "file" {
			out[n.FilePath] = append(out[n.FilePath], n.Name)
		}
	}
	return out
}

// indexInChild indexes files in a child process whose stack ends at stack
// bytes, or at the limit of Go for 0. So a fault that ends the process
// fails the test and does not end it.
func indexInChild(t *testing.T, files map[string]string, stack int) (storeDir string) {
	t.Helper()
	root, storeDir := testtree.Write(t, files), t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=^TestHelperIndex$", "-test.count=1")
	cmd.Env = append(os.Environ(), indexRootEnv+"="+root, indexStoreEnv+"="+storeDir)
	if stack > 0 {
		cmd.Env = append(cmd.Env, indexStackEnv+"="+strconv.Itoa(stack))
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the child process: %v\n%.600s", err, out)
	}
	return storeDir
}

// TestDeepFileIsSkipped covers the requirement "A file that is nested too
// deeply does not stop a run".
func TestDeepFileIsSkipped(t *testing.T) {
	tooDeep := []string{parser.ErrTreeTooDeep.Error()}

	t.Run("a long chain of names", func(t *testing.T) {
		// With no limit on the depth, an extractor needs more than 128 MB
		// of stack for this chain, and more than the 1 GB of Go for one of
		// 2,000,000 names.
		storeDir := indexInChild(t, map[string]string{
			"deep.js": "function lost(x) { return x" + strings.Repeat(".a", 300_000) + "; }\n",
			"a.js":    runSources["javascript"],
		}, 64<<20)
		if diff := gocmp.Diff(map[string][]string{"deep.js": tooDeep}, fileErrors(t, storeDir)); diff != "" {
			t.Errorf("errors (-want +got):\n%s", diff)
		}
		if diff := gocmp.Diff(map[string][]string{"a.js": {"run"}}, declaredIn(t, storeDir)); diff != "" {
			t.Errorf("symbols (-want +got):\n%s", diff)
		}
	})

	t.Run("each language", func(t *testing.T) {
		files, wantErrors := make(map[string]string), make(map[string][]string)
		var runs []string
		for _, id := range shippedLanguages() {
			spec, _ := extract.ByID(id)
			source, ok := runSources[id]
			if !ok {
				t.Fatalf("runSources has no source for the language %q", id)
			}
			deep, run := id+"/deep"+spec.Extensions[0], id+"/run"+spec.Extensions[0]
			files[deep], files[run] = testtree.NestedSource(t, id, 11_000), source
			wantErrors[deep] = tooDeep
			runs = append(runs, run)
		}
		root, storeDir := testtree.Write(t, files), t.TempDir()
		if _, err := Run(root, storeDir, Options{}); err != nil {
			t.Fatalf("Run: %v", err)
		}
		if diff := gocmp.Diff(wantErrors, fileErrors(t, storeDir)); diff != "" {
			t.Errorf("errors (-want +got):\n%s", diff)
		}
		declared := declaredIn(t, storeDir)
		if diff := gocmp.Diff(runs, slices.Sorted(maps.Keys(declared))); diff != "" {
			t.Errorf("files with symbols (-want +got):\n%s", diff)
		}
		for path, names := range declared {
			if !slices.Contains(names, "run") {
				t.Errorf("%s declares %q, want run", path, names)
			}
		}
	})

	t.Run("deep arguments of a Rust macro", func(t *testing.T) {
		root, storeDir := testtree.Write(t, map[string]string{
			"deep.rs": "fn lost() { print!(x" + strings.Repeat(".a", 11_000) + "); }\n",
			"a.rs":    runSources["rust"],
		}), t.TempDir()
		if _, err := Run(root, storeDir, Options{}); err != nil {
			t.Fatalf("Run: %v", err)
		}
		if diff := gocmp.Diff(map[string][]string{"deep.rs": tooDeep}, fileErrors(t, storeDir)); diff != "" {
			t.Errorf("errors (-want +got):\n%s", diff)
		}
		if diff := gocmp.Diff(map[string][]string{"a.rs": {"run"}}, declaredIn(t, storeDir)); diff != "" {
			t.Errorf("symbols (-want +got):\n%s", diff)
		}
	})

	t.Run("a deep file below the limit", func(t *testing.T) {
		root, storeDir := testtree.Write(t, map[string]string{
			"table.go": "package p\n\nvar T = \"a\"" + strings.Repeat(" + \"a\"", 4_999) + "\n\nfunc After() {}\n",
		}), t.TempDir()
		if _, err := Run(root, storeDir, Options{}); err != nil {
			t.Fatalf("Run: %v", err)
		}
		if diff := gocmp.Diff(map[string][]string{}, fileErrors(t, storeDir)); diff != "" {
			t.Errorf("errors (-want +got):\n%s", diff)
		}
		got := declaredIn(t, storeDir)["table.go"]
		slices.Sort(got)
		if diff := gocmp.Diff([]string{"After", "T"}, got); diff != "" {
			t.Errorf("symbols (-want +got):\n%s", diff)
		}
	})
}
