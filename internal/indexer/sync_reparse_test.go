package indexer

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// reparseStep is one edit of a scenario and the files that its sync must
// reparse, in path order. A nil content removes the file.
type reparseStep struct {
	name     string
	files    map[string]*string
	reparsed []string
	check    func(*testing.T, graphstore.Reader)
}

// runReparseSteps indexes files, then applies and syncs each step. After
// each one, the sync must have reparsed the files of the step and no other
// file, and the store must equal a fresh index.
func runReparseSteps(t *testing.T, files map[string]string, steps []reparseStep) {
	t.Helper()
	root := writeFixture(t, files)
	storeDir := t.TempDir()
	if _, err := Run(root, storeDir, Options{}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	var reparsed []string
	syncReparsedHook = func(paths []string) { reparsed = paths }
	t.Cleanup(func() { syncReparsedHook = nil })
	for _, s := range steps {
		for path, content := range s.files {
			if content == nil {
				removeAt(t, root, path)
				continue
			}
			writeFile(t, filepath.Join(root, path), *content)
		}
		reparsed = nil
		if _, err := Sync(root, storeDir, Options{}); err != nil {
			t.Fatalf("Sync after %q: %v", s.name, err)
		}
		t.Run(s.name, func(t *testing.T) {
			if !slices.Equal(reparsed, s.reparsed) {
				t.Errorf("the sync reparsed %q, want %q", reparsed, s.reparsed)
			}
			requireSyncEqualsRun(t, root, storeDir)
			if s.check != nil {
				r, done := openSnapshot(t, storeDir)
				defer done()
				s.check(t, r)
			}
		})
	}
}

// TestSyncReparsesBindingDependents edits the files of a chain of Go package
// variables: fn.Fn holds a function of lib, alias.Alias holds fn.Fn, and
// call.run calls through alias.Alias. far.go reads another variable of the
// file call.go. An edit that changes no binding reparses the edited file and
// the files with an edge to one of its declarations, which for lib.go are
// fn.go and the file of the derived call. An edit that changes what a
// variable of the chain holds also reparses each file that reads a later
// variable of the chain, and never far.go, whose edges cannot change.
func TestSyncReparsesBindingDependents(t *testing.T) {
	const (
		lib   = "package lib\n\nfunc List() {}\n\nfunc Other() {}\n"
		fn    = "package fn\n\nimport \"example.com/m/lib\"\n\nvar Fn = lib.List\n"
		alias = "package alias\n\nimport \"example.com/m/fn\"\n\nvar Alias = fn.Fn\n"
		call  = "package call\n\nimport \"example.com/m/alias\"\n\nvar Count = 1\n\nfunc run() { alias.Alias() }\n"
		far   = "package far\n\nimport \"example.com/m/call\"\n\nvar Total = call.Count\n"

		otherFn = "package fn\n\nimport \"example.com/m/lib\"\n\nvar Fn = lib.Other\n"
		write   = "package fn\n\nimport \"example.com/m/lib\"\n\nfunc init() { Fn = lib.Other }\n"
		broken  = "package fn\n\nfunc broken() {\n\tx := (\n}\n"
	)
	run := declRef{"call/call.go", goextract.KindFunction, "run"}
	list, other, none := callsOnly(run, "lib/lib.go List"), callsOnly(run, "lib/lib.go Other"), callsOnly(run)
	chain := func(edited ...string) []string {
		return slices.Sorted(slices.Values(append(edited, "alias/alias.go", "call/call.go")))
	}
	runReparseSteps(t, map[string]string{
		"go.mod":         "module example.com/m\n\ngo 1.27\n",
		"lib/lib.go":     lib,
		"fn/fn.go":       fn,
		"alias/alias.go": alias,
		"call/call.go":   call,
		"far/far.go":     far,
	}, []reparseStep{
		{"a comment beside the function", map[string]*string{"lib/lib.go": new(lib + "\n// a comment\n")},
			[]string{"call/call.go", "fn/fn.go", "lib/lib.go"}, list},
		{"a comment beside the first variable", map[string]*string{"fn/fn.go": new(fn + "\n// a comment\n")},
			[]string{"alias/alias.go", "fn/fn.go"}, list},
		{"a comment beside the last variable", map[string]*string{"alias/alias.go": new(alias + "\n// a comment\n")},
			[]string{"alias/alias.go", "call/call.go"}, list},
		{"another initializer", map[string]*string{"fn/fn.go": new(otherFn)}, chain("fn/fn.go"), other},
		{"the first initializer again", map[string]*string{"fn/fn.go": new(fn)}, chain("fn/fn.go"), list},
		{"a new competing write", map[string]*string{"fn/write.go": new(write)}, chain("fn/write.go"), none},
		{"a comment beside the write", map[string]*string{"fn/write.go": new(write + "\n// a comment\n")}, []string{"fn/write.go"}, none},
		{"the write goes", map[string]*string{"fn/write.go": nil}, chain(), list},
		{"a syntax error in the package of the variable", map[string]*string{"fn/broken.go": new(broken)}, chain("fn/broken.go"), none},
		{"a comment in the file with the syntax error", map[string]*string{"fn/broken.go": new(broken + "\n// a comment\n")}, []string{"fn/broken.go"}, none},
		{"the file with the syntax error goes", map[string]*string{"fn/broken.go": nil}, chain(), list},
		{"another name for the variable", map[string]*string{"fn/fn.go": new("package fn\n\nimport \"example.com/m/lib\"\n\nvar Fn2 = lib.List\n")},
			chain("fn/fn.go"), none},
		{"the name that alias.go waits on", map[string]*string{"fn/fn.go": new(fn)}, chain("fn/fn.go"), list},
		{"the function goes", map[string]*string{"lib/lib.go": new("package lib\n\nfunc Other() {}\n")}, chain("fn/fn.go", "lib/lib.go"), none},
		{"the function comes back", map[string]*string{"lib/lib.go": new(lib)}, chain("fn/fn.go", "lib/lib.go"), list},
	})
}

// TestSyncReparsesVariableTypeDependents changes the recorded type of a Go
// package variable. The files that call a method through it are reparsed,
// and a comment beside the variable does not reach the files that only read
// a variable of those files.
func TestSyncReparsesVariableTypeDependents(t *testing.T) {
	const (
		types = "package p\n\ntype A struct{}\n\nfunc (A) Run() {}\n\ntype B struct{}\n\nfunc (B) Run() {}\n"
		value = "package p\n\nvar Value A\n"
		use   = "package p\n\nvar Uses = 1\n\nfunc use() { Value.Run() }\n"
		far   = "package p\n\nvar Total = Uses\n"
	)
	src := declRef{"use.go", goextract.KindFunction, "use"}
	runReparseSteps(t, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.27\n", "types.go": types, "value.go": value, "use.go": use, "far.go": far,
	}, []reparseStep{
		{"a comment", map[string]*string{"value.go": new(value + "\n// a comment\n")}, []string{"use.go", "value.go"}, callsOnly(src, "types.go A.Run")},
		{"another type", map[string]*string{"value.go": new("package p\n\nvar Value B\n")}, []string{"use.go", "value.go"}, callsOnly(src, "types.go B.Run")},
	})
}

// TestSyncReparsesDamagedBindingDependents has a Go package variable with
// no initializer and one write from another package. A first syntax error in
// either package ends the call through the variable, so the two files that
// refer to the variable are reparsed although no value changes.
func TestSyncReparsesDamagedBindingDependents(t *testing.T) {
	const damage = "\n\nfunc damage() {\n\tx := (\n}\n"
	src := declRef{"call/call.go", goextract.KindFunction, "run"}
	called, none := callsOnly(src, "lib/lib.go List"), callsOnly(src)
	runReparseSteps(t, map[string]string{
		"go.mod":       "module example.com/m\n\ngo 1.27\n",
		"lib/lib.go":   "package lib\n\nfunc List() {}\n",
		"fn/fn.go":     "package fn\n\nvar Fn func()\n",
		"set/set.go":   "package set\n\nimport (\n\t\"example.com/m/fn\"\n\t\"example.com/m/lib\"\n)\n\nfunc init() { fn.Fn = lib.List }\n",
		"call/call.go": "package call\n\nimport \"example.com/m/fn\"\n\nfunc run() { fn.Fn() }\n",
	}, []reparseStep{
		{"a new file beside the write", map[string]*string{"set/more.go": new("package set\n\n// a comment\n")}, []string{"set/more.go"}, called},
		{"an error in the package of the write", map[string]*string{"set/broken.go": new("package set" + damage)}, []string{"call/call.go", "set/broken.go", "set/set.go"}, none},
		{"that error goes", map[string]*string{"set/broken.go": nil}, []string{"call/call.go", "set/set.go"}, called},
		{"an error in the package of the variable", map[string]*string{"fn/broken.go": new("package fn" + damage)}, []string{"call/call.go", "fn/broken.go", "set/set.go"}, none},
		{"the other error goes", map[string]*string{"fn/broken.go": nil}, []string{"call/call.go", "set/set.go"}, called},
	})
}

// TestSyncReparsesMovedWriteDependents moves the one write of a Go package
// variable from a file to a test file of the same package. The variable
// keeps its value, but the write counts only in a test now, so the calling
// file is reparsed.
func TestSyncReparsesMovedWriteDependents(t *testing.T) {
	const write = "package set\n\nimport (\n\t\"example.com/m/fn\"\n\t\"example.com/m/lib\"\n)\n\nfunc init() { fn.Fn = lib.List }\n"
	runReparseSteps(t, map[string]string{
		"go.mod":          "module example.com/m\n\ngo 1.27\n",
		"lib/lib.go":      "package lib\n\nfunc List() {}\n",
		"fn/fn.go":        "package fn\n\nvar Fn func()\n",
		"set/set.go":      write,
		"set/set_test.go": "package set\n",
		"call/call.go":    "package call\n\nimport \"example.com/m/fn\"\n\nfunc run() { fn.Fn() }\n",
	}, []reparseStep{
		{name: "the write moves", files: map[string]*string{"set/set.go": new("package set\n"), "set/set_test.go": new(write)},
			reparsed: []string{"call/call.go", "set/set.go", "set/set_test.go"}},
	})
}

// TestSyncReparsesLiteralDependents gives a Go struct field its value in a
// keyed literal, which has no edge to the value. The value is a variable
// with no initializer and no write. An edit that ends the declaration of
// the variable reparses the file of the literal and the file that calls
// through the field.
func TestSyncReparsesLiteralDependents(t *testing.T) {
	const variable = "package lib\n\nvar Run func()\n"
	use := declRef{"use/use.go", goextract.KindFunction, "use"}
	readers := func(edited ...string) []string {
		return append(edited, "make/make.go", "use/use.go")
	}
	runReparseSteps(t, map[string]string{
		"go.mod":       "module example.com/m\n\ngo 1.27\n",
		"lib/lib.go":   variable,
		"conf/conf.go": "package conf\n\ntype Conf struct{ Hook func() }\n",
		"make/make.go": "package make\n\nimport (\n\t\"example.com/m/conf\"\n\t\"example.com/m/lib\"\n)\n\nfunc Make() conf.Conf { return conf.Conf{Hook: lib.Run} }\n",
		"use/use.go":   "package use\n\nimport \"example.com/m/conf\"\n\nfunc use(c conf.Conf) { c.Hook() }\n",
	}, []reparseStep{
		{"a comment", map[string]*string{"lib/lib.go": new(variable + "\n// a comment\n")}, []string{"lib/lib.go"}, callsOnly(use)},
		{"a function in place of the variable", map[string]*string{"lib/lib.go": new("package lib\n\nfunc Run() {}\n")}, readers("lib/lib.go"), callsOnly(use, "lib/lib.go Run")},
		{"the variable again", map[string]*string{"lib/lib.go": new(variable)}, readers("lib/lib.go"), callsOnly(use)},
		{"the variable moves", map[string]*string{"lib/lib.go": new("package lib\n"), "lib/moved.go": new(variable)}, readers("lib/lib.go", "lib/moved.go"), callsOnly(use)},
		{"the variable goes", map[string]*string{"lib/moved.go": nil}, readers(), callsOnly(use)},
		{"a function of that name in a new file", map[string]*string{"lib/run.go": new("package lib\n\nfunc Run() {}\n")}, readers("lib/run.go"), callsOnly(use, "lib/run.go Run")},
	})
}

// TestSyncReparsesBareLiteralDependents has a keyed literal whose value is
// a function of the same package, named with no qualifier. The file of the
// struct also calls the function. When the function gets another name and
// then the first one again, the literal takes its value again.
func TestSyncReparsesBareLiteralDependents(t *testing.T) {
	const handler = "package p\n\nfunc handler() {}\n"
	use := declRef{"use.go", goextract.KindFunction, "use"}
	all := []string{"conf.go", "handler.go", "make.go", "use.go"}
	runReparseSteps(t, map[string]string{
		"go.mod":     "module example.com/m\n\ngo 1.27\n",
		"conf.go":    "package p\n\ntype Conf struct{ Hook func() }\n\nfunc other() { handler() }\n",
		"make.go":    "package p\n\nvar made = Conf{Hook: handler}\n",
		"use.go":     "package p\n\nfunc use() { made.Hook() }\n",
		"handler.go": handler,
	}, []reparseStep{
		{"another name", map[string]*string{"handler.go": new("package p\n\nfunc handle() {}\n")}, all, callsOnly(use)},
		{"the first name again", map[string]*string{"handler.go": new(handler)}, all, callsOnly(use, "handler.go handler")},
	})
}

// TestSyncReparsesMethodValueDependents has a struct field that holds a
// method of a type of another package, in a keyed literal or by an
// assignment. The file of the struct uses the file of the type, so it is
// reparsed in each step. When the method comes or goes, the field gains or
// loses its value.
func TestSyncReparsesMethodValueDependents(t *testing.T) {
	const (
		imports = "package w\n\nimport (\n\t\"example.com/m/c\"\n\t\"example.com/m/s\"\n)\n\n"
		conf    = "package c\n\ntype Conf struct{}\n\nfunc New() {}\n"
		hook    = conf + "\nfunc (Conf) Hook() {}\n"
	)
	use := declRef{"z/z.go", goextract.KindFunction, "Use"}
	all := []string{"c/c.go", "s/s.go", "w/w.go", "z/z.go"}
	for _, tc := range []struct{ name, write string }{
		{"keyed literal", "func Make(x c.Conf) s.S { return s.S{F: x.Hook} }\n"},
		{"assignment", "func Set(x c.Conf, y *s.S) { y.F = x.Hook }\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runReparseSteps(t, map[string]string{
				"go.mod": "module example.com/m\n\ngo 1.27\n",
				"c/c.go": conf,
				"s/s.go": "package s\n\nimport \"example.com/m/c\"\n\ntype S struct{ F func() }\n\nfunc other() { c.New() }\n",
				"w/w.go": imports + tc.write,
				"z/z.go": "package z\n\nimport \"example.com/m/s\"\n\nfunc Use(x s.S) { x.F() }\n",
			}, []reparseStep{
				{"the method comes", map[string]*string{"c/c.go": new(hook)}, all, callsOnly(use, "c/c.go Conf.Hook")},
				{"the method goes", map[string]*string{"c/c.go": new(conf)}, all, callsOnly(use)},
				{"the method comes again", map[string]*string{"c/c.go": new(hook)}, all, callsOnly(use, "c/c.go Conf.Hook")},
			})
		})
	}
}

// TestSyncReparsesLiteralValueRivals changes what the value of a keyed
// literal resolves to, in a file that does not declare the value: the type
// of its receiver goes, or a second declaration of its name comes.
func TestSyncReparsesLiteralValueRivals(t *testing.T) {
	use := declRef{"use.go", goextract.KindFunction, "use"}
	t.Run("receiver type", func(t *testing.T) {
		const conf = "package p\n\ntype Conf struct{}\n"
		all := []string{"conf.go", "hook.go", "make.go", "use.go"}
		runReparseSteps(t, map[string]string{
			"go.mod":  "module example.com/m\n\ngo 1.27\n",
			"conf.go": conf,
			"hook.go": "package p\n\nfunc (Conf) Hook() {}\n",
			"s.go":    "package p\n\ntype S struct{ F func() }\n",
			"make.go": "package p\n\nfunc Make(x Conf) S { return S{F: x.Hook} }\n",
			"use.go":  "package p\n\nfunc use(x S) { x.F() }\n",
		}, []reparseStep{
			{"the type goes", map[string]*string{"conf.go": new("package p\n")}, all, callsOnly(use)},
			{"the type comes back", map[string]*string{"conf.go": new(conf)}, all, callsOnly(use, "hook.go Conf.Hook")},
		})
	})
	t.Run("second declaration", func(t *testing.T) {
		all := []string{"a.go", "make.go", "use.go"}
		runReparseSteps(t, map[string]string{
			"go.mod":  "module example.com/m\n\ngo 1.27\n",
			"b.go":    "package p\n\nfunc Run() {}\n",
			"s.go":    "package p\n\ntype S struct{ F func() }\n",
			"make.go": "package p\n\nvar made = S{F: Run}\n",
			"use.go":  "package p\n\nfunc use() { made.F() }\n",
		}, []reparseStep{
			{"it comes", map[string]*string{"a.go": new("package p\n\nfunc Run() {}\n")}, all, callsOnly(use, "a.go Run")},
			{"it goes", map[string]*string{"a.go": nil}, []string{"make.go", "use.go"}, callsOnly(use, "b.go Run")},
		})
	})
}

// TestSyncReparsesUnknownReceiverWriters has a write to a field through a
// package variable. A type with the name of the variable, in any package,
// ends the write, and the write is back when the type goes.
func TestSyncReparsesUnknownReceiverWriters(t *testing.T) {
	use := declRef{"z/z.go", goextract.KindFunction, "Use"}
	all := []string{"l/l.go", "s/s.go", "w/w.go", "z/z.go"}
	runReparseSteps(t, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.27\n",
		"l/l.go": "package l\n",
		"s/s.go": "package s\n\ntype S struct{ F func() }\n\nfunc A() {}\n\nfunc Make() S { return S{F: A} }\n",
		"w/w.go": "package w\n\nimport \"example.com/m/s\"\n\nvar conf = pick()\n\nfunc pick() *s.S { return nil }\n\nfunc clear() { conf.F = nil }\n",
		"z/z.go": "package z\n\nimport \"example.com/m/s\"\n\nfunc Use(x s.S) { x.F() }\n",
	}, []reparseStep{
		{"the type comes", map[string]*string{"l/l.go": new("package l\n\ntype conf struct{}\n")}, all, callsOnly(use, "s/s.go A")},
		{"the type goes", map[string]*string{"l/l.go": new("package l\n")}, all, callsOnly(use)},
	})
}

// TestSyncReparsesReplacedFunctionCallers has a file that assigns another
// function to a function or a method. While that file is there, a call by
// the name of the function is no call of it, so the calling file is
// reparsed when the file comes and when it goes, and not for a comment in
// it.
func TestSyncReparsesReplacedFunctionCallers(t *testing.T) {
	for _, tc := range []struct {
		name, ext, comment, target string
		lib, call, patch           string
	}{
		{
			name: "Python function", ext: ".py", comment: "\n# a comment\n", target: "run",
			lib:   "def run():\n    pass\n\n\ndef other():\n    pass\n",
			call:  "from lib import run\n\n\ndef go():\n    run()\n",
			patch: "import lib\n\n\ndef patch():\n    lib.run = lib.other\n",
		},
		{
			name: "Python method", ext: ".py", comment: "\n# a comment\n", target: "Conf.run",
			lib:   "class Conf:\n    @staticmethod\n    def run():\n        pass\n\n\ndef other():\n    pass\n",
			call:  "from lib import Conf\n\n\ndef go():\n    Conf.run()\n",
			patch: "from lib import Conf, other\n\n\ndef patch():\n    Conf.run = other\n",
		},
		{
			name: "TypeScript method", ext: ".ts", comment: "\n// a comment\n", target: "Conf.run",
			lib:   "export class Conf { static run() {} }\nexport function other() {}\n",
			call:  "import { Conf } from './lib'\nexport function go() { Conf.run() }\n",
			patch: "import { Conf, other } from './lib'\nexport function patch() { Conf.run = other }\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lib, call, patch := "lib"+tc.ext, "call"+tc.ext, "patch"+tc.ext
			src := declRef{call, goextract.KindFunction, "go"}
			called, none := callsOnly(src, lib+" "+tc.target), callsOnly(src)
			runReparseSteps(t, map[string]string{lib: tc.lib, call: tc.call}, []reparseStep{
				{"the write comes", map[string]*string{patch: new(tc.patch)}, []string{call, patch}, none},
				{"a comment", map[string]*string{patch: new(tc.patch + tc.comment)}, []string{patch}, none},
				{"the write goes", map[string]*string{patch: nil}, []string{call}, called},
			})
		})
	}
}

// TestSyncReparsesFieldBindingDependents has a constant or a variable that
// holds a class field, and a file that calls through it. A subclass can
// write a field, so a first subclass in a new file ends the call, and the
// calling file is reparsed although no value of the chain changes. A comment
// beside the field reaches only the file that reads it.
func TestSyncReparsesFieldBindingDependents(t *testing.T) {
	for _, tc := range []struct {
		name, ext, comment string
		run, lib, link     string
		call, sub          string
	}{
		{
			name: "TypeScript", ext: ".ts", comment: "\n// a comment\n",
			run:  "export function run() {}\n",
			lib:  "import { run } from './run'\nexport class Conf { static hook = run }\n",
			link: "import { Conf } from './lib'\nexport const direct = Conf.hook\n",
			call: "import { direct } from './link'\nexport function go() { direct() }\n",
			sub:  "import { Conf } from './lib'\nexport class Sub extends Conf {}\n",
		},
		{
			name: "Python", ext: ".py", comment: "\n# a comment\n",
			run:  "def run():\n    pass\n",
			lib:  "from run import run\n\n\nclass Conf:\n    hook = run\n",
			link: "from lib import Conf\n\ndirect = Conf.hook\n",
			call: "from link import direct\n\n\ndef go():\n    direct()\n",
			sub:  "from lib import Conf\n\n\nclass Sub(Conf):\n    pass\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run, lib, link, call, sub := "run"+tc.ext, "lib"+tc.ext, "link"+tc.ext, "call"+tc.ext, "sub"+tc.ext
			src := declRef{call, goextract.KindFunction, "go"}
			runReparseSteps(t, map[string]string{run: tc.run, lib: tc.lib, link: tc.link, call: tc.call}, []reparseStep{
				{"a comment", map[string]*string{lib: new(tc.lib + tc.comment)}, []string{lib, link}, callsOnly(src, run+" run")},
				{"a first subclass", map[string]*string{sub: new(tc.sub)}, []string{call, link, sub}, callsOnly(src)},
				{"a comment in the subclass", map[string]*string{sub: new(tc.sub + tc.comment)}, []string{sub}, callsOnly(src)},
				{"the subclass goes", map[string]*string{sub: nil}, []string{call, link}, callsOnly(src, run+" run")},
			})
		})
	}
}

// TestSyncReparsesJavaFieldReaders comments a Java class whose static field
// initializes a field of a second class, which a third class reads. Only the
// second class reads the edited file.
func TestSyncReparsesJavaFieldReaders(t *testing.T) {
	const first = "package p;\n\npublic class First {\n    static int size = 1;\n}\n"
	runReparseSteps(t, map[string]string{
		"p/First.java":  first,
		"p/Second.java": "package p;\n\npublic class Second {\n    static int size = First.size;\n}\n",
		"p/Third.java":  "package p;\n\npublic class Third {\n    int use() { return Second.size; }\n}\n",
	}, []reparseStep{
		{name: "a comment", files: map[string]*string{"p/First.java": new(first + "\n// a comment\n")},
			reparsed: []string{"p/First.java", "p/Second.java"}},
	})
}
