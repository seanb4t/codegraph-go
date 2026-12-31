package indexer

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// The holders of a bindingTree are h0 to h3, and the callers are r0 and r1.
// Each one is a file, or a package in Go.
const (
	bindingHolders = 4
	bindingCallers = 2
	// noValue is the value of a Go variable with no initializer. In the
	// other languages it is the function -1.
	noValue = -3
)

// bindingHolder is a file with a variable that holds a function. Value is
// the number of the holder that it takes its value from, always a lower
// one, or -1 and -2 for the two functions of the library file, or noValue.
// Broken adds a syntax error to the module of the file. With Field, the
// variable takes the value through a static field of a class of the file. In
// Go another file of the package has a keyed literal of a struct with the
// value instead, and the callers call through the field of that struct.
// With Method, the literal has the method Run of the type Job as its value.
// Func puts a function in place of a Go variable.
type bindingHolder struct {
	Present, Field, Broken, Func, Method bool
	Value                                int
}

// bindingJob tells which declarations the Go package job has: the type Job
// and its method Run, each in a file of its own.
type bindingJob struct{ Type, Run bool }

// bindingWriter is a file that assigns a function of the library to the
// variable of a holder, or to its field. Test puts a Go write in a test
// file.
type bindingWriter struct {
	Present, Broken, Test bool
	Holder, Value         int
}

// bindingTree is the tree that TestSyncEqualsFreshIndex_Bindings writes to
// disk, in one language. Callers holds the number of the holder that each
// caller calls through. Subclass is the number of the holder whose class a
// file of its own extends, or -1. Go has no such file.
// Rival adds a second declaration of the function Alpha to the Go library.
// Comments counts the comment-only edits of each file.
type bindingTree struct {
	Lang     string
	Job      bindingJob
	Rival    bool
	Holders  [bindingHolders]bindingHolder
	Writer   bindingWriter
	Callers  [bindingCallers]int
	Subclass int
	Comments map[string]int
}

// drawBindingTree draws a tree in which each holder takes the value of the
// holder before it. The first caller calls through the last holder, so an
// edit of any holder can change what that caller reaches.
func drawBindingTree(t *rapid.T) *bindingTree {
	m := &bindingTree{
		Lang:     rapid.SampledFrom([]string{"go", "ts", "py"}).Draw(t, "lang"),
		Job:      bindingJob{Type: true, Run: true},
		Subclass: -1,
		Comments: make(map[string]int),
	}
	for i := range m.Holders {
		m.Holders[i] = bindingHolder{Present: true, Field: rapid.Bool().Draw(t, "field"), Value: i - 1}
		m.Holders[i].Method = m.Lang == "go" && rapid.Bool().Draw(t, "method")
	}
	m.Holders[0].Value = rapid.SampledFrom([]int{-1, noValue}).Draw(t, "first value")
	m.Callers = [bindingCallers]int{bindingHolders - 1, rapid.IntRange(0, bindingHolders-1).Draw(t, "caller")}
	m.Writer = m.drawWriter(t)
	m.Writer.Present = rapid.Bool().Draw(t, "written")
	return m
}

func (m *bindingTree) drawWriter(t *rapid.T) bindingWriter {
	return bindingWriter{
		Present: true,
		Broken:  rapid.Bool().Draw(t, "broken writer"),
		Test:    m.Lang == "go" && rapid.Bool().Draw(t, "test"),
		Holder:  rapid.IntRange(0, bindingHolders-1).Draw(t, "written holder"),
		Value:   rapid.IntRange(-2, -1).Draw(t, "written value"),
	}
}

// edits returns the edits that change the tree in its present state.
func (m *bindingTree) edits() []string {
	out := []string{"value", "field", "present", "broken", "writer", "comment"}
	if m.Lang == "go" {
		out = append(out, "func", "method", "job type", "job method", "rival")
	} else {
		out = append(out, "subclass")
	}
	if m.Writer.Present {
		out = append(out, "broken writer")
		if m.Lang == "go" {
			out = append(out, "moved write")
		}
	}
	return out
}

// edit changes the tree and returns a description of the edit.
func (m *bindingTree) edit(t *rapid.T) string {
	i := rapid.IntRange(0, bindingHolders-1).Draw(t, "edited")
	h := &m.Holders[i]
	switch rapid.SampledFrom(m.edits()).Draw(t, "edit") {
	case "value":
		h.Value = rapid.IntRange(noValue, i-1).Draw(t, "value")
		return fmt.Sprintf("h%d takes the value %d", i, h.Value)
	case "field":
		h.Field = !h.Field
		return fmt.Sprintf("h%d has a field: %t", i, h.Field)
	case "present":
		h.Present = !h.Present
		return fmt.Sprintf("h%d is present: %t", i, h.Present)
	case "broken":
		h.Broken = !h.Broken
		return fmt.Sprintf("h%d is broken: %t", i, h.Broken)
	case "writer":
		if m.Writer.Present {
			m.Writer.Present = false
			return "the writer goes"
		}
		m.Writer = m.drawWriter(t)
		return fmt.Sprintf("the writer is %+v", m.Writer)
	case "broken writer":
		m.Writer.Broken = !m.Writer.Broken
		return fmt.Sprintf("the writer is %+v", m.Writer)
	case "moved write":
		m.Writer.Test = !m.Writer.Test
		return fmt.Sprintf("the writer is %+v", m.Writer)
	case "func":
		h.Func = !h.Func
		return fmt.Sprintf("h%d is a function: %t", i, h.Func)
	case "method":
		h.Method = !h.Method
		return fmt.Sprintf("the literal of h%d has a method: %t", i, h.Method)
	case "job type":
		m.Job.Type = !m.Job.Type
		return fmt.Sprintf("the type Job is present: %t", m.Job.Type)
	case "job method":
		m.Job.Run = !m.Job.Run
		return fmt.Sprintf("the method Run is present: %t", m.Job.Run)
	case "rival":
		m.Rival = !m.Rival
		return fmt.Sprintf("the library has a second Alpha: %t", m.Rival)
	case "subclass":
		m.Subclass = rapid.IntRange(-1, bindingHolders-1).Draw(t, "subclass")
		return fmt.Sprintf("the subclass extends the class of h%d", m.Subclass)
	case "comment":
		files := m.files()
		delete(files, "go.mod")
		path := rapid.SampledFrom(slices.Sorted(maps.Keys(files))).Draw(t, "path")
		m.Comments[path]++
		return "append a comment to " + path
	}
	panic("no such edit")
}

// files renders the tree as a map from a path to the text of the file.
func (m *bindingTree) files() map[string]string {
	out := make(map[string]string)
	switch m.Lang {
	case "go":
		m.renderGo(out)
	case "ts":
		m.renderTypeScript(out)
	case "py":
		m.renderPython(out)
	}
	mark := "//"
	if m.Lang == "py" {
		mark = "#"
	}
	for p, n := range m.Comments {
		if src, ok := out[p]; ok {
			out[p] = src + fmt.Sprintf("\n%s edit %d\n", mark, n)
		}
	}
	return out
}

// bindingFuncs are the functions of the library file, by their
// number.
var bindingFuncs = map[int]string{-1: "Alpha", -2: "Beta", noValue: "Alpha"}

func (m *bindingTree) renderGo(out map[string]string) {
	const damage = "\nfunc damage() {\n\tx := (\n}\n"
	header := func(pkg string, imports ...string) string {
		var b strings.Builder
		fmt.Fprintf(&b, "package %s\n", pkg)
		for _, dir := range imports {
			fmt.Fprintf(&b, "\nimport \"example.com/m/%s\"\n", dir)
		}
		return b.String() + "\n"
	}
	// value returns the directory and the expression of a value.
	value := func(v int) (dir, expr string) {
		if v < 0 {
			return "lib", "lib." + bindingFuncs[v]
		}
		return fmt.Sprintf("h%d", v), fmt.Sprintf("h%d.Held", v)
	}
	out["go.mod"] = "module example.com/m\n\ngo 1.27\n"
	out["lib/lib.go"] = "package lib\n\nfunc Alpha() {}\n\nfunc Beta() {}\n"
	if m.Rival {
		out["lib/a.go"] = "package lib\n\nfunc Alpha() {}\n"
	}
	if m.Job.Type {
		out["job/job.go"] = "package job\n\ntype Job struct{}\n"
	}
	if m.Job.Run {
		out["job/run.go"] = "package job\n\nfunc (Job) Run() {}\n"
	}
	for i, h := range m.Holders {
		name := fmt.Sprintf("h%d", i)
		if h.Present {
			dir, expr := value(h.Value)
			decl, imports := "var Held = "+expr, []string{dir}
			if h.Value == noValue {
				decl, imports = "var Held func()", nil
			}
			if h.Func {
				decl, imports = "func Held() {}", nil
			}
			out[name+"/held.go"] = header(name, imports...) + decl + "\n"
		}
		if h.Field {
			dir, expr := value(h.Value)
			imports := []string{dir}
			if h.Value == noValue {
				expr, imports = "Held", nil
			}
			param := ""
			if h.Method {
				expr, imports, param = "x.Run", []string{"job"}, "x job.Job"
			}
			out[name+"/make.go"] = header(name, imports...) + "type Conf struct{ Hook func() }\n\nfunc Make(" + param + ") Conf { return Conf{Hook: " + expr + "} }\n"
		}
		if h.Broken {
			out[name+"/broken.go"] = header(name) + damage
		}
	}
	for i, h := range m.Callers {
		dir, expr := value(h)
		name := fmt.Sprintf("r%d", i)
		call := "func use() { " + expr + "() }\n"
		if m.Holders[h].Field {
			call = "func use(c " + dir + ".Conf) { c.Hook() }\n"
		}
		out[name+"/call.go"] = header(name, dir) + call
	}
	if w := m.Writer; w.Present {
		dir, expr := value(w.Holder)
		from, fn := value(w.Value)
		paths := []string{"w/write.go", "w/write_test.go"}
		if w.Test {
			slices.Reverse(paths)
		}
		out[paths[0]] = header("w", dir, from) + "func write() { " + expr + " = " + fn + " }\n"
		out[paths[1]] = header("w")
		if w.Broken {
			out["w/broken.go"] = header("w") + damage
		}
	}
}

func (m *bindingTree) renderTypeScript(out map[string]string) {
	const damage = "\nfunction damage() {\n  let x = (;\n}\n"
	// value returns the import and the expression of a value.
	value := func(v int) (imports, expr string) {
		if v < 0 {
			return fmt.Sprintf("import { %s } from './lib';\n", bindingFuncs[v]), bindingFuncs[v]
		}
		return fmt.Sprintf("import { held%d } from './h%d';\n", v, v), fmt.Sprintf("held%d", v)
	}
	out["lib.ts"] = "export function Alpha() {}\nexport function Beta() {}\n"
	for i, h := range m.Holders {
		if !h.Present {
			continue
		}
		src, expr := value(h.Value)
		src += fmt.Sprintf("export class Conf%d { static hook = %s; }\n", i, expr)
		if h.Field {
			expr = fmt.Sprintf("Conf%d.hook", i)
		}
		src += fmt.Sprintf("export const held%d = %s;\n", i, expr)
		if h.Broken {
			src += damage
		}
		out[fmt.Sprintf("h%d.ts", i)] = src
	}
	for i, h := range m.Callers {
		imports, expr := value(h)
		out[fmt.Sprintf("r%d.ts", i)] = imports + "export function use() { " + expr + "(); }\n"
	}
	if w := m.Writer; w.Present {
		imports, fn := value(w.Value)
		src := imports + fmt.Sprintf("import { Conf%d } from './h%d';\nexport function write() { Conf%d.hook = %s; }\n", w.Holder, w.Holder, w.Holder, fn)
		if w.Broken {
			src += damage
		}
		out["w.ts"] = src
	}
	if i := m.Subclass; i >= 0 {
		out["sub.ts"] = fmt.Sprintf("import { Conf%d } from './h%d';\nexport class Sub extends Conf%d {}\n", i, i, i)
	}
}

func (m *bindingTree) renderPython(out map[string]string) {
	const damage = "\n\ndef damage():\n    x = )\n"
	// value returns the import and the expression of a value.
	value := func(v int) (imports, expr string) {
		if v < 0 {
			return fmt.Sprintf("from lib import %s\n", bindingFuncs[v]), bindingFuncs[v]
		}
		return fmt.Sprintf("from h%d import held%d\n", v, v), fmt.Sprintf("held%d", v)
	}
	out["lib.py"] = "def Alpha():\n    pass\n\n\ndef Beta():\n    pass\n"
	for i, h := range m.Holders {
		if !h.Present {
			continue
		}
		src, expr := value(h.Value)
		src += fmt.Sprintf("\n\nclass Conf%d:\n    hook = %s\n\n\n", i, expr)
		if h.Field {
			expr = fmt.Sprintf("Conf%d.hook", i)
		}
		src += fmt.Sprintf("held%d = %s\n", i, expr)
		if h.Broken {
			src += damage
		}
		out[fmt.Sprintf("h%d.py", i)] = src
	}
	for i, h := range m.Callers {
		imports, expr := value(h)
		out[fmt.Sprintf("r%d.py", i)] = imports + "\n\ndef use():\n    " + expr + "()\n"
	}
	if w := m.Writer; w.Present {
		imports, fn := value(w.Value)
		target := fmt.Sprintf("h%d.held%d", w.Holder, w.Holder)
		if m.Holders[w.Holder].Field {
			target = fmt.Sprintf("h%d.Conf%d.hook", w.Holder, w.Holder)
		}
		src := fmt.Sprintf("import h%d\n%s\n\ndef write():\n    %s = %s\n", w.Holder, imports, target, fn)
		if w.Broken {
			src += damage
		}
		out["w.py"] = src
	}
	if i := m.Subclass; i >= 0 {
		out["sub.py"] = fmt.Sprintf("from h%d import Conf%d\n\n\nclass Sub(Conf%d):\n    pass\n", i, i, i)
	}
}

// bindingCalls returns the calls edges of the callers of the tree in the
// store at storeDir, each as the path of the caller and the target.
func bindingCalls(t *rapid.T, storeDir string) map[[2]string]bool {
	r, done := openRapidSnapshot(t, storeDir)
	defer done()
	callers := make(map[string]string)
	nodes, err := r.IterateNodes()
	if err != nil {
		t.Fatalf("IterateNodes: %v", err)
	}
	defer nodes.Close()
	for nodes.Next() {
		if n := nodes.Node(); n.Name == "use" {
			callers[n.Id] = n.FilePath
		}
	}
	if err := nodes.Err(); err != nil {
		t.Fatalf("IterateNodes: %v", err)
	}
	out := make(map[[2]string]bool)
	for id, path := range callers {
		edges, err := r.IterateEdges(id)
		if err != nil {
			t.Fatalf("IterateEdges(%s): %v", id, err)
		}
		for edges.Next() {
			if e := edges.Edge(); e.Kind == goextract.RefKindCalls {
				out[[2]string{path, e.Target}] = true
			}
		}
		err = edges.Err()
		edges.Close()
		if err != nil {
			t.Fatalf("IterateEdges(%s): %v", id, err)
		}
	}
	return out
}

// TestSyncEqualsFreshIndex_Bindings is TestSyncEqualsFreshIndex for chains
// of variables that hold a function. An edit of one file can change what an
// unchanged file calls through the last variable of a chain, over any
// number of unchanged files between them.
func TestSyncEqualsFreshIndex_Bindings(t *testing.T) {
	base := t.TempDir()
	changed := 0
	defer func() {
		if !t.Failed() && changed == 0 {
			t.Errorf("no edit changed what a caller calls")
		}
	}()
	rapid.Check(t, func(t *rapid.T) {
		dir, root, _ := newPropRun(t, base)
		storeDir := filepath.Join(dir, "store")
		m := drawBindingTree(t)
		written := syncTree(t, root, m.files(), nil)
		if _, err := Run(root, storeDir, Options{}); err != nil {
			t.Fatalf("Run: %v", err)
		}
		calls := bindingCalls(t, storeDir)
		for i := range rapid.IntRange(1, 4).Draw(t, "steps") {
			desc := m.edit(t)
			t.Logf("step %d: %s", i+1, desc)
			written = syncTree(t, root, m.files(), written)
			if _, err := Sync(root, storeDir, Options{}); err != nil {
				t.Fatalf("Sync after %q: %v", desc, err)
			}
			freshDir := filepath.Join(dir, fmt.Sprintf("fresh%d", i))
			if _, err := Run(root, freshDir, Options{}); err != nil {
				t.Fatalf("Run (fresh): %v", err)
			}
			requireEqualStores(t, storeDir, freshDir, written)
			if now := bindingCalls(t, freshDir); !maps.Equal(calls, now) {
				changed++
				calls = now
			}
		}
	})
}
