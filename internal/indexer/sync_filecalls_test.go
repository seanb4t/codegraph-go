package indexer

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/testtree"
)

// callEdges returns a check that the graph has the calls edges want and no
// other, in the form of edgesByName.
func callEdges(want map[string][]string) func(*testing.T, *overloadGraph) {
	return func(t *testing.T, g *overloadGraph) {
		t.Helper()
		if diff := cmp.Diff(want, edgesByName(g, goextract.RefKindCalls)); diff != "" {
			t.Errorf("calls edges (-want +got):\n%s", diff)
		}
	}
}

// TestFileCallSyncEquivalence covers the requirement "A sync keeps the calls
// of a file and of a variable equal to a fresh index". A second call in most
// trees keeps an edge after the sync, so an empty graph fails the case.
func TestFileCallSyncEquivalence(t *testing.T) {
	const (
		run      = "export function run() {}\nexport function go() {}\n"
		renamed  = "export function run2() {}\nexport function go() {}\n"
		runsTest = "import { run, go } from \"./a\";\nit(\"runs\", () => { run(); });\n"
		both     = "import { run, go } from \"./a\";\nit(\"runs\", () => { run(); go(); });\n"

		suite = `var _ = Describe("a", func() { It("x", func() { Value(3) }) })`
	)
	value := suiteTree("func Value(x int) int { return x }\n", suite)
	hooks := suiteTree("func Other() {}\n\nfunc Kept() {}\n", "var hooks = map[string]func(){\"o\": func() { Other() }}\n\nvar kept = map[string]func(){\"k\": func() { Kept() }}\n")
	runSyncCases(t, []syncCase{
		{
			name:  "The callee gets a new name",
			files: map[string]string{"a.ts": run, "a.test.ts": both},
			steps: []syncStep{edit("a.ts", renamed)},
			check: callEdges(map[string][]string{"a.test.ts:a.test.ts": {"a.ts:go"}}),
		},
		{
			name:  "The file of the callee appears",
			files: map[string]string{"a.test.ts": "import { later } from \"./late\";\nlater();\n"},
			steps: []syncStep{edit("late.ts", "export function later() {}\n")},
			check: callEdges(map[string][]string{"a.test.ts:a.test.ts": {"late.ts:later"}}),
		},
		{
			name:  "A callback calls another function",
			files: map[string]string{"a.ts": run, "a.test.ts": runsTest},
			steps: []syncStep{edit("a.test.ts", "import { run, go } from \"./a\";\nit(\"goes\", () => { go(); });\n")},
			check: callEdges(map[string][]string{"a.test.ts:a.test.ts": {"a.ts:go"}}),
		},
		{
			name:  "The test file moves",
			files: map[string]string{"a.ts": run, "a.test.ts": runsTest},
			steps: []syncStep{
				drop("a.test.ts"),
				edit("sub/a.test.ts", "import { run } from \"../a\";\nit(\"runs\", () => { run(); });\n"),
			},
			check: callEdges(map[string][]string{"sub/a.test.ts:sub/a.test.ts": {"a.ts:run"}}),
		},
		{
			name: "A file with a plain call is deleted",
			files: map[string]string{
				"a.ts":      run,
				"a.test.ts": runsTest,
				"plain.ts":  "import { run } from \"./a\";\nrun();\n",
			},
			steps: []syncStep{drop("plain.ts")},
			check: callEdges(map[string][]string{"a.test.ts:a.test.ts": {"a.ts:run"}}),
		},
		{
			name: "The method that a callback sets becomes a field",
			files: map[string]string{
				"a.ts":      "export function real() {}\nexport function kept() {}\nexport class Svc {\n  static all() {}\n  use() { Svc.all(); kept(); }\n}\n",
				"a.test.ts": "import { Svc } from \"./a\";\nit(\"x\", () => { Svc.all = fake; });\n",
			},
			steps: []syncStep{edit("a.ts", "export function real() {}\nexport function kept() {}\nexport class Svc {\n  static all = real;\n  use() { Svc.all(); kept(); }\n}\n")},
			check: callEdges(map[string][]string{"a.ts:Svc.use": {"a.ts:kept"}}),
		},
		{
			name: "A callback sets an inherited method and a caller changes",
			files: map[string]string{
				"a.ts":      "export class Base { find() {} }\nexport class Svc extends Base {}\n",
				"b.ts":      "import { Base } from \"./a\";\nexport function use(b: Base) { b.find(); }\n",
				"a.test.ts": "import { Svc } from \"./a\";\nit(\"x\", () => { const s = new Svc(); s.find = fake; });\n",
			},
			steps: []syncStep{edit("b.ts", "import { Base } from \"./a\";\n// A comment.\nexport function use(b: Base) { b.find(); }\n")},
			check: callEdges(map[string][]string{"b.ts:use": {"a.ts:Base.find"}}),
		},
		{
			name:  "A Go callee gets a new name",
			files: value,
			steps: []syncStep{edit("g/g.go", "package g\n\nfunc Value2(x int) int { return x }\n")},
			check: callEdges(map[string][]string{"g/g_test.go:g/g_test.go": {"g/g_test.go:Describe", "g/g_test.go:It"}}),
		},
		{
			name:  "A Go variable with a function goes away",
			files: hooks,
			steps: []syncStep{edit("g/g_test.go", "package g\n\nvar kept = map[string]func(){\"k\": func() { Kept() }}\n")},
			check: callEdges(map[string][]string{"g/g_test.go:kept": {"g/g.go:Kept"}}),
		},
	})

	t.Run("The callee gets its name back", func(t *testing.T) {
		root, storeDir := testtree.Write(t, map[string]string{"a.ts": run, "a.test.ts": runsTest}), t.TempDir()
		if _, err := Run(root, storeDir, Options{}); err != nil {
			t.Fatalf("Run: %v", err)
		}
		for _, step := range []struct {
			src  string
			want map[string][]string
		}{
			{renamed, map[string][]string{}},
			{run, map[string][]string{"a.test.ts:a.test.ts": {"a.ts:run"}}},
		} {
			writeFile(t, filepath.Join(root, "a.ts"), step.src)
			if _, err := Sync(root, storeDir, Options{}); err != nil {
				t.Fatalf("Sync: %v", err)
			}
			requireSyncEqualsRun(t, root, storeDir)
			callEdges(step.want)(t, readGraph(t, storeDir))
		}
	})
}

// TestSyncReparsesReadersOfACallbackWrite edits an assignment in a function
// value that no function with a node holds. An edit that changes what the
// variable holds also reparses the file that calls through the variable, and
// a comment in the function value does not.
func TestSyncReparsesReadersOfACallbackWrite(t *testing.T) {
	const (
		goRun  = "package m\n\nfunc Real() {}\n\nfunc Stub() {}\n\nvar run = Real\n"
		goMod  = "module example.com/m\n\ngo 1.27\n"
		tsRun  = "export function real() {}\nexport function stub() {}\n"
		tsSet  = "import { real, stub } from \"./a\";\nexport let state = real;\n"
		tsName = "import { state } from \"./set\";\nexport const alias = state;\n"
	)
	for _, tc := range []struct {
		name  string
		files map[string]string
		// writer is the file whose function value sets the variable, and
		// write is its source with code in the function value. set is the
		// code that assigns the second function.
		writer string
		write  func(code string) string
		set    string
		// beside are the files that each edit of the writer reparses.
		beside []string
		// caller makes the calls of always, and one of real when the
		// variable holds only the first function.
		caller declRef
		always []string
		real   string
	}{
		{
			name:   "a function literal of a Go variable",
			files:  map[string]string{"go.mod": goMod, "run.go": goRun, "use.go": "package m\n\nfunc Use() { run() }\n"},
			writer: "hooks.go",
			write: func(code string) string {
				return "package m\n\nvar hooks = map[string]func(){\"swap\": func() { " + code + " }}\n"
			},
			set:    "run = Stub",
			caller: declRef{"use.go", goextract.KindFunction, "Use"},
			real:   "run.go Real",
		},
		{
			name: "a function literal of a blank Go variable in a test file",
			files: map[string]string{
				"go.mod": goMod, "run.go": goRun,
				"it_test.go":  "package m\n\nfunc It(body func()) bool { return true }\n",
				"use_test.go": "package m\n\nvar _ = It(func() { run() })\n",
			},
			writer: "set_test.go",
			write:  func(code string) string { return "package m\n\nvar _ = It(func() { " + code + " })\n" },
			set:    "run = Stub",
			caller: declRef{"use_test.go", goextract.KindFile, "use_test.go"},
			always: []string{"it_test.go It"},
			real:   "run.go Real",
		},
		{
			name: "a method of an object literal in TypeScript",
			files: map[string]string{
				"a.ts": tsRun, "alias.ts": tsName,
				"use.ts": "import { alias } from \"./alias\";\nexport function use() { alias(); }\n",
			},
			writer: "set.ts",
			write:  func(code string) string { return tsSet + "export const hooks = { swap() { " + code + " } };\n" },
			set:    "state = stub;",
			beside: []string{"alias.ts"},
			caller: declRef{"use.ts", goextract.KindFunction, "use"},
			real:   "a.ts real",
		},
		{
			name: "a callback at the top level of a TypeScript file",
			files: map[string]string{
				"a.ts": tsRun, "alias.ts": tsName,
				"use.ts": "import { alias } from \"./alias\";\nit(\"x\", () => { alias(); });\n",
			},
			writer: "set.ts",
			write:  func(code string) string { return tsSet + "setup(() => { " + code + " });\n" },
			set:    "state = stub;",
			beside: []string{"alias.ts"},
			caller: declRef{"use.ts", goextract.KindFile, "use.ts"},
			real:   "a.ts real",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := maps.Clone(tc.files)
			files[tc.writer] = tc.write("")
			one := callsOnly(tc.caller, append(slices.Clone(tc.always), tc.real)...)
			none := callsOnly(tc.caller, tc.always...)
			step := func(name, code string, check func(*testing.T, graphstore.Reader), readers ...string) reparseStep {
				reparsed := slices.Concat([]string{tc.writer}, tc.beside, readers)
				slices.Sort(reparsed)
				return reparseStep{name, map[string]*string{tc.writer: new(tc.write(code))}, reparsed, check}
			}
			runReparseSteps(t, files, []reparseStep{
				step("a comment in the function value", "/* a comment */", one),
				step("a second value", tc.set, none, tc.caller.path),
				step("a comment beside the assignment", "/* a comment */ "+tc.set, none),
				step("the assignment goes", "", one, tc.caller.path),
			})
		})
	}
}
