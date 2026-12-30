package indexer

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"testing"

	gocmp "github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/seanb4t/codegraph-go/internal/indexer/extract"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/indexer/nodeid"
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

// numbered joins n copies of format, each with its number.
func numbered(n int, format, separator string) string {
	parts := make([]string, n)
	for i := range parts {
		parts[i] = fmt.Sprintf(format, i)
	}
	return strings.Join(parts, separator)
}

// textShapes returns, for each language, sources in which one name of
// length bytes comes back n times in the symbols, the references or the
// tables of variable types of the file.
func textShapes(length, n int) map[string]map[string]string {
	long := "L" + strings.Repeat("o", length-1)
	script := map[string]string{
		"members":   "class " + long + " {\n" + numbered(n, "a%d = 1;", "\n") + "\n}\n",
		"calls":     "function f() { const x = new " + long + "(); " + strings.Repeat("x.a();", n) + " }\n",
		"imports":   "import {" + numbered(n, "a%d", ",") + "} from './" + long + "';\n",
		"receivers": "class " + long + " { f() { " + strings.Repeat("this.a();", n) + " } }\n",
	}
	return map[string]map[string]string{
		"c": {
			"calls":     "void f(void) { " + long + " x; " + strings.Repeat("x.a();", n) + " }\n",
			"variables": "void f(void) { struct " + long + " " + numbered(n, "*a%d", ",") + "; }\n",
		},
		"cpp": {
			"members":   "class " + long + " {\n" + numbered(n, "void a%d(){}", "\n") + "\n};\n",
			"calls":     "void f() { " + long + " x; " + strings.Repeat("x.a();", n) + " }\n",
			"variables": "void f() { const " + long + " " + numbered(n, "*a%d", ",") + "; }\n",
		},
		"csharp": {
			"members":   "class " + long + " {\n" + numbered(n, "void a%d(){}", "\n") + "\n}\n",
			"calls":     "class C { void f(" + long + " x) { " + strings.Repeat("x.a();", n) + " } }\n",
			"variables": "class C { void f() { D<int, " + long + "> " + numbered(n, "a%d", ",") + "; } }\n",
		},
		"go": {
			"members":   "package p\n\ntype " + long + " struct {\n" + numbered(n, "a%d int", "\n") + "\n}\n",
			"calls":     "package p\n\nfunc f(x " + long + ") {\n" + strings.Repeat("x.a();", n) + "\n}\n",
			"variables": "package p\n\nfunc f() {\nvar " + numbered(n, "a%d", ",") + " chan " + long + "\n}\n",
			"arguments": "package p\n\nfunc f(x " + long + ") {\ng(" + strings.Repeat("x,", n) + ")\n}\n",
			"slices":    "package p\n\nfunc f(x [4]" + long + ") {\ng(" + strings.Repeat("x[:],", n) + ")\n}\n",
			"elements":  "package p\n\nfunc f(x [4]chan " + long + ") {\ng(" + strings.Repeat("x[0],", n) + ")\n}\n",
		},
		"java": {
			"members":   "class " + long + " {\n" + numbered(n, "int a%d;", "\n") + "\n}\n",
			"calls":     "class C { void f(" + long + " x) { " + strings.Repeat("x.a();", n) + " } }\n",
			"variables": "class C { void f() { D<Integer, " + long + "> " + numbered(n, "a%d", ",") + "; } }\n",
		},
		"javascript": script,
		"kotlin": {
			"members": "class " + long + " {\n" + numbered(n, "fun a%d(){}", "\n") + "\n}\n",
			"calls":   "fun f(x: " + long + ") {\n" + strings.Repeat("x.a();", n) + "\n}\n",
		},
		"php": {
			"members": "<?php\nclass " + long + " {\n" + numbered(n, "function a%d(){}", "\n") + "\n}\n",
			"calls":   "<?php\nfunction f(" + long + " $x) { " + strings.Repeat("$x->a();", n) + " }\n",
			"imports": "<?php\nuse " + long + "\\{" + numbered(n, "A%d", ",") + "};\n",
		},
		"python": {
			"members": "class " + long + ":\n" + numbered(n, "    a%d = 1", "\n") + "\n",
			"calls":   "def f(x: " + long + "):\n    " + strings.Repeat("x.a();", n) + "\n",
			"imports": "from " + long + " import " + numbered(n, "a%d", ",") + "\n",
		},
		"ruby": {
			"members": "class " + long + "\n" + numbered(n, "def a%d;end", "\n") + "\nend\n",
			"calls":   "def f\n  x = " + long + ".new\n" + strings.Repeat("x.a;", n) + "\nend\n",
		},
		"rust": {
			"members": "struct " + long + ";\nimpl " + long + " {\n" + numbered(n, "fn a%d(){}", "\n") + "\n}\n",
			"calls":   "fn f(x: " + long + ") { " + strings.Repeat("x.a();", n) + " }\n",
		},
		"swift": {
			"members": "class " + long + " {\n" + numbered(n, "func a%d(){}", "\n") + "\n}\n",
			"calls":   "func f(x: " + long + ") {\n" + strings.Repeat("x.a();", n) + "\n}\n",
		},
		"tsx":        script,
		"typescript": script,
	}
}

// TestSizeLimit covers the requirement "The size of what one file gives is
// bounded".
func TestSizeLimit(t *testing.T) {
	// The text of each source is 2 GB with no limit. Where each use makes a
	// new string, as for a member, a stop only at the end of the extraction
	// passes maxAllocated. The scenario for members allows 200 MiB.
	const length, n, maxAllocated = 1_000_000, 2_000, 200 << 20
	shapes := textShapes(length, n)
	for _, id := range shippedLanguages() {
		if len(shapes[id]) == 0 {
			t.Errorf("textShapes has no source for the language %q", id)
		}
		spec, _ := extract.ByID(id)
		for shape, source := range shapes[id] {
			t.Run(id+"/"+shape, func(t *testing.T) {
				p, err := spec.NewParser()
				if err != nil {
					t.Fatalf("new parser: %v", err)
				}
				defer p.Close()
				path := "big" + spec.Extensions[0]
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				got, err := extract.File(spec, p, "key", path, []byte(source))
				runtime.ReadMemStats(&after)
				if err != nil {
					t.Fatalf("extract.File: %v", err)
				}
				if !errors.Is(got.Err, nodeid.ErrTooLarge) {
					t.Fatalf("the error of the file is %v, want ErrTooLarge", got.Err)
				}
				allocated := after.TotalAlloc - before.TotalAlloc
				t.Logf("a source of %d KB: %d MiB allocated", len(source)>>10, allocated>>20)
				if allocated > maxAllocated {
					t.Errorf("the extraction allocated %d MiB, want a stop before %d", allocated>>20, maxAllocated>>20)
				}
				want := goextract.NewFileResult(id, "key", path, []byte(source))
				got.Err = nil
				if diff := gocmp.Diff(want, got); diff != "" {
					t.Errorf("result (-want +got):\n%.600s", diff)
				}
			})
		}
	}
}

// recordShapes returns small sources whose references grow with the product
// of two counts, by language.
func recordShapes(depth, width int) map[string]map[string]string {
	calls := strings.Repeat("a();", width)
	return map[string]map[string]string{
		"go": {
			"names and values": "package p\n\nvar " + numbered(depth, "a%d", ",") + " = " + strings.Repeat("b,", width) + "b\n",
			"names and calls":  "package p\n\nvar " + numbered(depth, "a%d", ",") + " = " + strings.Repeat("b(),", width) + "b()\n",
		},
		"java":       {"nested classes": "class C { void f() { " + strings.Repeat("class D { void g() { ", depth) + calls + strings.Repeat(" } }", depth) + " } }\n"},
		"javascript": {"nested functions": strings.Repeat("function f(){", depth) + calls + strings.Repeat("}", depth) + "\n"},
		"python": {"nested classes": numberedLines(depth, func(i int) string {
			return strings.Repeat(" ", 2*i) + "class C:\n" + strings.Repeat(" ", 2*i+1) + "def f():\n"
		}) + strings.Repeat(" ", 2*depth) + calls + "\n"},
		"ruby":       {"nested classes": strings.Repeat("class C;def f;", depth) + calls + strings.Repeat("end;end;", depth) + "\n"},
		"rust":       {"globs and calls": numbered(10*depth, "use m%d::*;", "") + "\nfn f() {" + numbered(width/4, "a%d();", "") + "}\n"},
		"typescript": {"a pattern and arguments": "const [" + numbered(depth, "a%d", ",") + "] = f(" + strings.Repeat("x,", width) + "x);\n"},
	}
}

func numberedLines(n int, line func(i int) string) string {
	var b strings.Builder
	for i := range n {
		b.WriteString(line(i))
	}
	return b.String()
}

// TestReferencesCount covers the requirement "Each declaration and each
// reference counts for the size of a file". The references of a small file
// can grow with a product, so each one counts, however short its name is.
// Each source has 900,000 of them or more with no limit. The calls of the
// Rust file have a path for each glob import instead.
func TestReferencesCount(t *testing.T) {
	// The references up to the limit are large. This keeps the test below
	// 500 MB.
	defer debug.SetGCPercent(debug.SetGCPercent(10))
	for id, shapes := range recordShapes(150, 6_000) {
		spec, _ := extract.ByID(id)
		for shape, source := range shapes {
			t.Run(id+"/"+shape, func(t *testing.T) {
				p, err := spec.NewParser()
				if err != nil {
					t.Fatalf("new parser: %v", err)
				}
				defer p.Close()
				got, err := extract.File(spec, p, "key", "big"+spec.Extensions[0], []byte(source))
				if err != nil || !errors.Is(got.Err, nodeid.ErrTooLarge) {
					t.Errorf("a source of %d KB gives %d references and the errors %v and %v, want ErrTooLarge", len(source)>>10, len(got.Unresolved), err, got.Err)
				}
			})
		}
	}
}

// TestSizeLimitInAnIndex covers the scenarios of the same requirement that
// name the whole run.
func TestSizeLimitInAnIndex(t *testing.T) {
	const digits = "0123456789abcdefghijklmnopqrstuvwxyz"
	long := strings.Repeat("L", 1_000_000)
	root, storeDir := testtree.Write(t, map[string]string{
		"a.go":     runSources["go"],
		"big.go":   textShapes(50_000, 4_000)["go"]["calls"],
		"Big.java": "class " + long + " { int " + numbered(100_000, "a%d", ",") + "; }\n",
		"big.php":  "<?php\nuse " + long + "\\{" + numbered(100_000, "A%d", ",") + "};\n",
		"big.c":    "struct " + long + " " + numbered(100_000, "*a%d", ",") + ";\n" + "void f(void) { struct " + long + " " + numbered(100_000, "*a%d", ",") + "; }\n",
		"many.go":  "package p\n\n" + numbered(40_000, "func a%059d() {}", "\n") + "\n",
	}), t.TempDir()
	if _, err := Run(root, storeDir, Options{}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	tooMuch := []string{"its symbols and references add up to more than 64 MiB"}
	if diff := gocmp.Diff(map[string][]string{"big.go": tooMuch, "Big.java": tooMuch, "big.php": tooMuch, "big.c": tooMuch}, fileErrors(t, storeDir)); diff != "" {
		t.Errorf("errors (-want +got):\n%s", diff)
	}
	declared := declaredIn(t, storeDir)
	if diff := gocmp.Diff([]string{"a.go", "many.go"}, slices.Sorted(maps.Keys(declared))); diff != "" {
		t.Errorf("files with symbols (-want +got):\n%s", diff)
	}
	if !slices.Contains(declared["a.go"], "run") || len(declared["many.go"]) != 40_000 {
		t.Errorf("a.go declares %q and many.go %d functions, want run and 40,000", declared["a.go"], len(declared["many.go"]))
	}

	// Many short names stay below the limit.
	const fields = 100_000
	var body strings.Builder
	for i := range fields {
		body.Write([]byte{'A' + byte(i/(36*36*36)), digits[i/(36*36)%36], digits[i/36%36], digits[i%36]})
		body.WriteString([]string{",", " T\n"}[i%2])
	}
	spec, _ := extract.ByID("go")
	p, err := spec.NewParser()
	if err != nil {
		t.Fatalf("new parser: %v", err)
	}
	defer p.Close()
	got, err := extract.File(spec, p, "key", strings.Repeat("d", 197)+".go", []byte("package p\n\ntype T struct {\n"+body.String()+"}\n"))
	if err != nil || got.Err != nil {
		t.Fatalf("a struct of 100,000 fields: %v, %v", err, got.Err)
	}
	// The other two nodes are the file and the struct.
	if len(got.Nodes) != fields+2 {
		t.Errorf("the file has %d nodes, want %d", len(got.Nodes), fields+2)
	}
}

// TestScannerStateDoesNotEndARun covers the requirement "The state of a
// grammar scanner does not end a run".
func TestScannerStateDoesNotEndARun(t *testing.T) {
	blocks := func(n int, deepest string) string {
		var b strings.Builder
		for i := range n {
			fmt.Fprintf(&b, "%sif x:\n", strings.Repeat(" ", i))
		}
		return b.String() + strings.Repeat(" ", n) + deepest + "\n"
	}
	heredocs := func(lengths ...int) string {
		var open, bodies strings.Builder
		for i, n := range lengths {
			word := strings.Repeat(string(rune('A'+i)), n)
			open.WriteString("<<" + word + ", ")
			bodies.WriteString("text\n" + word + "\n")
		}
		return "x = [" + open.String() + "1]\n" + bodies.String() + "def after\nend\n"
	}
	for name, tc := range map[string]struct {
		files      map[string]string
		wantErrors map[string][]string
		want       map[string][]string
	}{
		"a long heredoc word": {
			files: map[string]string{"a.rb": heredocs(300)},
			want:  map[string][]string{"a.rb": {"after"}},
		},
		"several heredocs on one line": {
			files: map[string]string{"a.rb": heredocs(200, 200, 200, 200, 203)},
			want:  map[string][]string{"a.rb": {"after"}},
		},
		"many nested Python blocks": {
			files:      map[string]string{"a.py": blocks(520, `f"{x}"`), "b.py": runSources["python"]},
			wantErrors: map[string][]string{"a.py": {"more than 380 indentation widths"}},
			want:       map[string][]string{"b.py": {"run"}},
		},
		"Python blocks below the limit": {
			files: map[string]string{"a.py": blocks(100, `f"{x}"`) + "def after():\n    pass\n"},
			want:  map[string][]string{"a.py": {"after"}},
		},
		"Python blocks after a comment with a NUL byte": {
			files:      map[string]string{"a.py": strings.ReplaceAll(blocks(520, `f"{x}"`), "\n", "\n#\x00"), "b.py": runSources["python"]},
			wantErrors: map[string][]string{"a.py": {"more than 380 indentation widths"}},
			want:       map[string][]string{"b.py": {"run"}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			storeDir := indexInChild(t, tc.files, 0)
			if diff := gocmp.Diff(tc.wantErrors, fileErrors(t, storeDir), cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("errors (-want +got):\n%s", diff)
			}
			if diff := gocmp.Diff(tc.want, declaredIn(t, storeDir)); diff != "" {
				t.Errorf("symbols (-want +got):\n%s", diff)
			}
		})
	}
}
