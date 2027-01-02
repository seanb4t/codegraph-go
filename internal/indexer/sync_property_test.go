package indexer

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"
	"pgregory.net/rapid"

	gocmp "github.com/google/go-cmp/cmp"
	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/indexer/invariant"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// propDecl is one declaration in the model of TestSyncEqualsFreshIndex.
type propDecl struct {
	Name string
	// Class makes the declaration a class (TypeScript, Java) or a struct
	// type (Go) with one method, run.
	Class bool
	// Repeat marks a copy of an earlier declaration of the same name. In
	// TypeScript it is written inside an it(...) callback, as in a test
	// file.
	Repeat bool
	// Overload gives a Java method a String parameter, so that it is an
	// overload of the method of the same name with none (design.md D7).
	Overload bool
	// Include makes the declaration a quoted #include of that path in a C
	// file. Static and Prototype mark a C function, Prototype as one
	// with no body.
	Include string
	// Import makes the declaration an import of that path in a Go file.
	Import    string
	Static    bool
	Prototype bool
	Calls     []propCall
}

// propCall is one call in a declaration body. Args is the argument text,
// such as a String literal for a typed call. Receiver names another Java
// file's class: the call goes through a local typed from that class's
// factory, `var r = Receiver.make(); r.callee(args);`, so the local's
// type comes from a call into another file (design.md D17).
type propCall struct {
	Callee   string
	Args     string
	Receiver string
}

// propModel is the tree that the property writes to disk.
type propModel struct {
	files map[string][]propDecl
	recv  propReceiver
	// rust maps each Rust file to its declarations, each from
	// propRustDecls.
	rust map[string][]string
	// builds is the part whose edges depend on the build of each file.
	builds propBuilds
	// constraint and system hold, by the path of a Go file of any part,
	// the expression of its //go:build line and the system in its name.
	constraint, system map[string]string
}

// propBuilds is one Go package with two copies of a type, of a function and
// of a variable.
type propBuilds struct {
	// Gone holds the files that the tree does not have.
	Gone map[string]bool
	// More adds a call to the function that uses the copies.
	More bool
}

// propBuildsDir is the directory of the part propBuilds.
const propBuildsDir = "builds/"

// propBuildsFiles are the files of the part propBuilds: two copies, the
// structs that they embed, a method in another file than its type, an
// interface, a method that overrides a promoted one, and calls through a
// variable with a function value and on a returned value.
var propBuildsFiles = map[string]string{
	"one.go":    "type Conn struct{ BaseA }\n\nfunc Open() {}\n\nvar Dial = Open\n",
	"two.go":    "type Conn struct{ BaseB }\n\nfunc Open() {}\n\nvar Dial = Open\n",
	"base.go":   "type BaseA struct{}\n\nfunc (BaseA) Ping() {}\n\ntype BaseB struct{}\n\nfunc (BaseB) Ping() {}\n",
	"close.go":  "func (Conn) Close() {}\n",
	"closer.go": "type Closer interface{ Close() }\n",
	"wrap.go":   "type Wrap struct{ Conn }\n\nfunc (Wrap) Close() {}\n\nfunc (Wrap) Ping() {}\n",
	"mk.go":     "func mk() Conn { return Conn{} }\n",
	"use.go":    "func use(c Conn) {\n\tOpen()\n\tDial()\n\tc.Close()\n\tmk().Ping()\n}\n",
}

// sources returns the content of the files of b by path.
func (b propBuilds) sources() map[string]string {
	out := make(map[string]string, len(propBuildsFiles))
	for name, src := range propBuildsFiles {
		if b.Gone[name] {
			continue
		}
		if b.More && name == "use.go" {
			src += "\nfunc more() { mk().Close() }\n"
		}
		out[propBuildsDir+name] = "package builds\n\n" + src
	}
	return out
}

// propRustDir is the directory of the Rust package prop_rs, whose manifest
// no operation changes. No operation on the other files of the model
// reaches it.
const propRustDir = "rs/"

var (
	// propRustPaths holds two pairs of files with one module key: the two
	// root files, and the two places of the module a.
	propRustPaths = []string{"src/lib.rs", "src/main.rs", "src/a.rs", "src/a/mod.rs", "src/a/c.rs", "src/b.rs", "tests/t.rs", "tests/a.rs"}
	// propRustDecls declare a function, a type and a trait of one name
	// each, import them, and reach them by a bare name, by a path and
	// through a parameter, also from a macro in a function and at the top
	// level of a file. Some are private, some are in an inline module, and
	// some reach a name through a glob import.
	propRustDecls = []string{
		"pub fn alpha() {}",
		"pub struct Line;",
		"impl Line { pub fn run(&self) {} }",
		"pub trait Area {}",
		"use crate::a;",
		"mod a;",
		"use crate::a::alpha;",
		"use crate::a::Line;",
		"use crate::a::Area;",
		"use crate::b::{alpha, Line, Area};",
		"use prop_rs::{alpha, Line};",
		"pub struct Square; impl Area for Square {}",
		"fn bare() { alpha(); }",
		"fn module() { a::alpha(); }",
		"fn path() { crate::a::alpha(); }",
		"fn root() { crate::alpha(); }",
		"fn parent() { super::alpha(); }",
		"fn method() { crate::b::Line::run(); }",
		"fn typed() { Line::run(); }",
		"fn param(l: &Line) { l.run(); }",
		"check!(alpha());",
		"check!(crate::a::alpha());",
		"fn in_macro() { check!(alpha()); }",
		"fn alpha() {}",
		"mod c;",
		"use crate::a::*;",
		"use crate::b::*;",
		"use super::*;",
		"pub mod inner { pub fn alpha() {} pub struct Line; pub trait Area {} }",
		"mod ext { impl super::Line { pub fn run(&self) {} } }",
		"mod tests { use super::*; fn t(l: &Line) { alpha(); l.run(); } struct Sq; impl Area for Sq {} }",
		"mod far { use crate::a::*; use crate::b::*; fn t(l: &Line) { alpha(); l.run(); } }",
		"fn nested() { crate::a::inner::alpha(); }",
	}
)

// propReceiver is the part of the model whose declarations type the
// receiver of a call from another file, with the type Multi, which no
// caller names. It is one Go package. Each caller has a file of its own,
// and no declaration shares a file with a caller, so an edit of a
// declaration leaves the file of each caller as it is. No operation on the
// files of the model reaches these files.
type propReceiver struct {
	// Field is the type of the field set of Holder, Set or Other, or ""
	// for no field.
	Field string
	// Embeds makes Holder embed Base, which declares the field deep.
	Embeds bool
	// Roots makes Set embed Root, which declares the method Deep.
	Roots bool
	// Var declares the variable shared of the package.
	Var bool
	// Multi declares the type Multi, and Over the parameter types of its
	// methods M in each of two other files. One file holds each parameter
	// type at most once, so a copy of a signature is in the other file.
	Multi bool
	Over  [2][]string
}

// propOverTypes are the parameter types that an entry of
// propReceiver.Over draws from.
var propOverTypes = []string{"int", "string", "bool"}

// propRecvDir is the directory of the receiver part. propRecvCallers are
// its functions that call through a field of Holder.
const propRecvDir = "recv/"

var propRecvCallers = []string{"useField", "usePromoted", "useRoot"}

// sources returns the content of the files of r by path.
func (r propReceiver) sources() map[string]string {
	const pkg = "package recv\n\n"
	set, holder := "type Set struct{}\n", "type Holder struct {\n"
	if r.Roots {
		set = "type Set struct{ Root }\n"
	}
	if r.Embeds {
		holder += "\tBase\n"
	}
	if r.Field != "" {
		holder += "\tset *" + r.Field + "\n"
	}
	out := map[string]string{
		propRecvDir + "set.go":          pkg + set + "\nfunc (*Set) Inc() {}\n\ntype Other struct{}\n\nfunc (*Other) Inc() {}\n",
		propRecvDir + "root.go":         pkg + "type Root struct{}\n\nfunc (*Root) Deep() {}\n",
		propRecvDir + "base.go":         pkg + "type Base struct{ deep *Set }\n",
		propRecvDir + "holder.go":       pkg + holder + "}\n",
		propRecvDir + "use_field.go":    pkg + "func useField(h *Holder) { h.set.Inc() }\n",
		propRecvDir + "use_promoted.go": pkg + "func usePromoted(h *Holder) { h.deep.Inc() }\n",
		propRecvDir + "use_root.go":     pkg + "func useRoot(h *Holder) { h.set.Deep() }\n",
		propRecvDir + "use_var.go":      pkg + "func useVar() { shared.Inc() }\n",
	}
	if r.Multi {
		out[propRecvDir+"multi.go"] = pkg + "type Multi struct{}\n"
	}
	for i, params := range r.Over {
		if len(params) == 0 {
			continue
		}
		src := pkg
		for _, p := range params {
			src += "func (Multi) M(a " + p + ") {}\n"
		}
		out[fmt.Sprintf("%sover%d.go", propRecvDir, i)] = src
	}
	if r.Var {
		out[propRecvDir+"vars.go"] = pkg + "var shared *Set\n"
	}
	return out
}

// goSources returns the content of each Go file of the tree by the path
// that its part gives it, without the constraint and the system.
func (m *propModel) goSources() map[string]string {
	out := m.recv.sources()
	maps.Copy(out, m.builds.sources())
	for _, p := range m.goPaths() {
		out[p] = m.render(p)
	}
	return out
}

// sources returns the content of each file of the tree by path.
func (m *propModel) sources() map[string]string {
	out := make(map[string]string)
	for p, src := range m.goSources() {
		if x := m.constraint[p]; x != "" {
			src = "//go:build " + x + "\n\n" + src
		}
		if system := m.system[p]; system != "" {
			p = strings.TrimSuffix(p, ".go") + "_" + system + ".go"
		}
		out[p] = src
	}
	for p := range m.files {
		if !strings.HasSuffix(p, ".go") {
			out[p] = m.render(p)
		}
	}
	out[propRustDir+"Cargo.toml"] = "[package]\nname = \"prop-rs\"\n"
	for p, decls := range m.rust {
		out[propRustDir+p] = strings.Join(decls, "\n") + "\n"
	}
	return out
}

var (
	propPaths = []string{"a.go", "b.go", "sub/c.go", "x.ts", "y.ts", "sub/z.ts", "App.java", "Util.java", "sub/Deep.java", "PartA.cs", "PartB.cs", "sub/PartC.cs", "main.c", "lib.h", "sub/s.c", "sub/lib.h"}
	propExts  = []string{".go", ".ts", ".java", ".cs", ".c", ".h"}
	propNames = []string{"alpha", "beta", "gamma"}
	// propIncludes are the include paths of the C files. From sub/, each
	// one matches the file beside the includer or the file under the
	// root.
	propIncludes = []string{"lib.h", "sub/lib.h"}
	// propImports are the intra-module import paths of the Go files.
	propImports = []string{"example.com/prop", "example.com/prop/sub"}
)

// cPaths returns the model's C files and headers.
func (m *propModel) cPaths() []string {
	var out []string
	for _, p := range m.paths() {
		if ext := filepath.Ext(p); ext == ".c" || ext == ".h" {
			out = append(out, p)
		}
	}
	return out
}

// javaPaths returns the model's Java files.
func (m *propModel) javaPaths() []string {
	var out []string
	for _, p := range m.paths() {
		if strings.HasSuffix(p, ".java") {
			out = append(out, p)
		}
	}
	return out
}

// javaClass is the class a Java file of the model declares: its stem.
func javaClass(path string) string {
	return strings.TrimSuffix(filepath.Base(path), ".java")
}

func (m *propModel) paths() []string {
	out := make([]string, 0, len(m.files))
	for p := range m.files {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

func (m *propModel) unused(ext string) []string {
	var out []string
	for _, p := range propPaths {
		if _, ok := m.files[p]; !ok && strings.HasSuffix(p, ext) {
			out = append(out, p)
		}
	}
	return out
}

func renderGo(decls []propDecl) string {
	var b strings.Builder
	b.WriteString("package prop\n")
	for _, d := range decls {
		if d.Import != "" {
			fmt.Fprintf(&b, "\nimport _ %q\n", d.Import)
		}
	}
	for _, d := range decls {
		if d.Import != "" {
			continue
		}
		if d.Class {
			fmt.Fprintf(&b, "\ntype %s struct{}\n\nfunc (%s) run() {}\n", d.Name, d.Name)
			continue
		}
		fmt.Fprintf(&b, "\nfunc %s() {\n", d.Name)
		for _, c := range d.Calls {
			fmt.Fprintf(&b, "\t%s(%s)\n", c.Callee, c.Args)
		}
		b.WriteString("}\n")
	}
	return b.String()
}

// renderJava writes one class named after the file, with each function
// declaration as a method, each class declaration as a nested class, and
// a static factory for the typed-local operation.
func renderJava(class string, decls []propDecl) string {
	var b strings.Builder
	fmt.Fprintf(&b, "package prop;\n\npublic class %s {\n    public static %s make() {\n        return new %s();\n    }\n", class, class, class)
	for _, d := range decls {
		if d.Class {
			fmt.Fprintf(&b, "\n    public static class %s {\n        public void run() {\n        }\n    }\n", d.Name)
			continue
		}
		params := ""
		if d.Overload {
			params = "String s"
		}
		fmt.Fprintf(&b, "\n    public void %s(%s) {\n", d.Name, params)
		for i, c := range d.Calls {
			if c.Receiver != "" {
				fmt.Fprintf(&b, "        var r%d = %s.make();\n        r%d.%s(%s);\n", i, c.Receiver, i, c.Callee, c.Args)
				continue
			}
			fmt.Fprintf(&b, "        %s(%s);\n", c.Callee, c.Args)
		}
		b.WriteString("    }\n")
	}
	b.WriteString("}\n")
	return b.String()
}

func renderTS(decls []propDecl) string {
	var b strings.Builder
	for _, d := range decls {
		var body strings.Builder
		if d.Class {
			fmt.Fprintf(&body, "class %s {\n  run() {}\n}\n", d.Name)
		} else {
			fmt.Fprintf(&body, "function %s() {\n", d.Name)
			for _, c := range d.Calls {
				fmt.Fprintf(&body, "  %s(%s);\n", c.Callee, c.Args)
			}
			body.WriteString("}\n")
		}
		if d.Repeat {
			fmt.Fprintf(&b, "\nit(%q, () => {\n%s});\n", d.Name, body.String())
		} else {
			fmt.Fprintf(&b, "\nexport %s", body.String())
		}
	}
	return b.String()
}

// renderCS renders one part of the C# partial type Shared, which every
// .cs file of the model declares. Several files then emit one node id, so
// the property reaches the merge of a shared node. Each part names its own
// base interface, and it is public or not by the number of its
// declarations, so the base edges and the merged visibility change as the
// edits go.
func renderCS(path string, decls []propDecl) string {
	base := "I" + strings.TrimSuffix(filepath.Base(path), ".cs")
	modifier := ""
	if len(decls)%2 == 0 {
		modifier = "public "
	}
	var b strings.Builder
	fmt.Fprintf(&b, "namespace Prop;\n\npublic interface %s\n{\n}\n\n%spartial class Shared : %s\n{\n", base, modifier, base)
	for _, d := range decls {
		params := ""
		if d.Overload {
			params = "string s"
		}
		fmt.Fprintf(&b, "    public void %s(%s)\n    {\n    }\n", d.Name, params)
	}
	b.WriteString("}\n")
	return b.String()
}

// renderC writes a C file: each include, a struct for a class, and each
// function as a prototype or as a definition with its calls.
func renderC(decls []propDecl) string {
	var b strings.Builder
	for _, d := range decls {
		switch {
		case d.Include != "":
			fmt.Fprintf(&b, "#include %q\n", d.Include)
		case d.Class:
			fmt.Fprintf(&b, "struct %s { int x; };\n", d.Name)
		default:
			if d.Static {
				b.WriteString("static ")
			}
			fmt.Fprintf(&b, "void %s(void)", d.Name)
			if d.Prototype {
				b.WriteString(";\n")
				continue
			}
			b.WriteString(" {\n")
			for _, c := range d.Calls {
				fmt.Fprintf(&b, "\t%s();\n", c.Callee)
			}
			b.WriteString("}\n")
		}
	}
	return b.String()
}

func (m *propModel) render(path string) string {
	switch filepath.Ext(path) {
	case ".c", ".h":
		return renderC(m.files[path])
	case ".cs":
		return renderCS(path, m.files[path])
	case ".go":
		return renderGo(m.files[path])
	case ".java":
		return renderJava(javaClass(path), m.files[path])
	}
	return renderTS(m.files[path])
}

// propOps are the operations of design.md D7, and three that edit C
// files: add an include, add or remove static, and add or remove a
// function body. Each returns a description for the log, or "" when it
// does not apply to the current model.
var propOps = []func(t *rapid.T, m *propModel) string{
	func(t *rapid.T, m *propModel) string { // add a file
		free := m.unused(rapid.SampledFrom(propExts).Draw(t, "ext"))
		if len(free) == 0 {
			return ""
		}
		p := rapid.SampledFrom(free).Draw(t, "path")
		m.files[p] = []propDecl{{Name: rapid.SampledFrom(propNames).Draw(t, "name")}}
		return "add file " + p
	},
	func(t *rapid.T, m *propModel) string { // delete a file
		if len(m.files) == 0 {
			return ""
		}
		p := rapid.SampledFrom(m.paths()).Draw(t, "path")
		delete(m.files, p)
		return "delete file " + p
	},
	func(t *rapid.T, m *propModel) string { // rename a file
		if len(m.files) == 0 {
			return ""
		}
		from := rapid.SampledFrom(m.paths()).Draw(t, "from")
		free := m.unused(filepath.Ext(from))
		if len(free) == 0 {
			return ""
		}
		to := rapid.SampledFrom(free).Draw(t, "to")
		m.files[to] = m.files[from]
		delete(m.files, from)
		return "rename file " + from + " to " + to
	},
	func(t *rapid.T, m *propModel) string { // add a declaration
		if len(m.files) == 0 {
			return ""
		}
		p := rapid.SampledFrom(m.paths()).Draw(t, "path")
		name := rapid.SampledFrom(propNames).Draw(t, "name")
		m.files[p] = append(m.files[p], propDecl{Name: name})
		return "add function " + name + " to " + p
	},
	func(t *rapid.T, m *propModel) string { // remove a declaration
		p, i, ok := drawDecl(t, m, false)
		if !ok {
			return ""
		}
		name := m.files[p][i].Name
		m.files[p] = append(m.files[p][:i:i], m.files[p][i+1:]...)
		return fmt.Sprintf("remove declaration %d (%s) from %s", i, name, p)
	},
	func(t *rapid.T, m *propModel) string { // rename a declaration
		p, i, ok := drawDecl(t, m, false)
		if !ok {
			return ""
		}
		name := rapid.SampledFrom(propNames).Draw(t, "name")
		old := m.files[p][i].Name
		m.files[p][i].Name = name
		return fmt.Sprintf("rename declaration %d of %s from %s to %s", i, p, old, name)
	},
	func(t *rapid.T, m *propModel) string { // add a call
		p, i, ok := drawDecl(t, m, true)
		if !ok {
			return ""
		}
		callee := rapid.SampledFrom(propNames).Draw(t, "callee")
		m.files[p][i].Calls = append(m.files[p][i].Calls, propCall{Callee: callee})
		return fmt.Sprintf("add call to %s in %s of %s", callee, m.files[p][i].Name, p)
	},
	func(t *rapid.T, m *propModel) string { // remove a call
		p, i, ok := drawDecl(t, m, true)
		if !ok || len(m.files[p][i].Calls) == 0 {
			return ""
		}
		calls := m.files[p][i].Calls
		j := rapid.IntRange(0, len(calls)-1).Draw(t, "call")
		removed := calls[j]
		m.files[p][i].Calls = append(append([]propCall(nil), calls[:j]...), calls[j+1:]...)
		return fmt.Sprintf("remove call to %s from %s of %s", removed.Callee, m.files[p][i].Name, p)
	},
	func(t *rapid.T, m *propModel) string { // add a repeated declaration
		p, i, ok := drawDecl(t, m, true)
		if !ok {
			return ""
		}
		d := m.files[p][i]
		d.Repeat = true
		d.Calls = append([]propCall(nil), d.Calls...)
		m.files[p] = append(m.files[p], d)
		return fmt.Sprintf("repeat function %s in %s", d.Name, p)
	},
	func(t *rapid.T, m *propModel) string { // add a repeated class with a method
		if len(m.files) == 0 {
			return ""
		}
		p := rapid.SampledFrom(m.paths()).Draw(t, "path")
		name := rapid.SampledFrom(propNames).Draw(t, "name")
		m.files[p] = append(m.files[p], propDecl{Name: name, Class: true}, propDecl{Name: name, Class: true, Repeat: true})
		return "add class " + name + " twice to " + p
	},
	func(t *rapid.T, m *propModel) string { // add an overload and a typed call to it
		java := m.javaPaths()
		if len(java) == 0 {
			return ""
		}
		p := rapid.SampledFrom(java).Draw(t, "path")
		name := rapid.SampledFrom(propNames).Draw(t, "name")
		m.files[p] = append(m.files[p], propDecl{Name: name, Overload: true})
		q, i, ok := drawDecl(t, m, true)
		if ok {
			m.files[q][i].Calls = append(m.files[q][i].Calls, propCall{Callee: name, Args: `"x"`})
			return fmt.Sprintf("add overload %s(String) to %s and a typed call from %s of %s", name, p, m.files[q][i].Name, q)
		}
		return fmt.Sprintf("add overload %s(String) to %s", name, p)
	},
	func(t *rapid.T, m *propModel) string { // add a call through a local typed from another Java file
		java := m.javaPaths()
		if len(java) < 2 {
			return ""
		}
		p := rapid.SampledFrom(java).Draw(t, "path")
		var others []string
		for _, q := range java {
			if q != p {
				others = append(others, q)
			}
		}
		q := rapid.SampledFrom(others).Draw(t, "other")
		var funcs []int
		for i, d := range m.files[p] {
			if !d.Class {
				funcs = append(funcs, i)
			}
		}
		if len(funcs) == 0 {
			return ""
		}
		i := funcs[rapid.IntRange(0, len(funcs)-1).Draw(t, "decl")]
		callee := rapid.SampledFrom(propNames).Draw(t, "callee")
		m.files[p][i].Calls = append(m.files[p][i].Calls, propCall{Callee: callee, Receiver: javaClass(q)})
		return fmt.Sprintf("add call to %s through a local of %s in %s of %s", callee, javaClass(q), m.files[p][i].Name, p)
	},
	func(t *rapid.T, m *propModel) string { // add an include to a C file
		c := m.cPaths()
		if len(c) == 0 {
			return ""
		}
		p := rapid.SampledFrom(c).Draw(t, "path")
		inc := rapid.SampledFrom(propIncludes).Draw(t, "include")
		m.files[p] = append([]propDecl{{Include: inc}}, m.files[p]...)
		return "include " + inc + " in " + p
	},
	func(t *rapid.T, m *propModel) string { // add or remove static on a C function
		p, i, ok := drawCFunction(t, m)
		if !ok {
			return ""
		}
		d := &m.files[p][i]
		d.Static = !d.Static
		return fmt.Sprintf("set static to %v on %s in %s", d.Static, d.Name, p)
	},
	func(t *rapid.T, m *propModel) string { // add or remove a C function body
		p, i, ok := drawCFunction(t, m)
		if !ok {
			return ""
		}
		d := &m.files[p][i]
		d.Prototype = !d.Prototype
		return fmt.Sprintf("set prototype to %v on %s in %s", d.Prototype, d.Name, p)
	},
	func(t *rapid.T, m *propModel) string { // add an intra-module import to a Go file
		g := m.goPaths()
		if len(g) == 0 {
			return ""
		}
		p := rapid.SampledFrom(g).Draw(t, "path")
		imp := rapid.SampledFrom(propImports).Draw(t, "import")
		m.files[p] = append(m.files[p], propDecl{Import: imp})
		return "import " + imp + " in " + p
	},
}

// propRecvOps are the operations on the declarations of the receiver
// part.
var propRecvOps = []func(t *rapid.T, m *propModel) string{
	func(t *rapid.T, m *propModel) string { // change the type of the receiver field
		switch m.recv.Field {
		case "":
			return ""
		case "Set":
			m.recv.Field = "Other"
		default:
			m.recv.Field = "Set"
		}
		return "change the type of Holder.set to " + m.recv.Field
	},
	func(t *rapid.T, m *propModel) string { // remove the receiver field, or add it again
		if m.recv.Field != "" {
			m.recv.Field = ""
			return "remove Holder.set"
		}
		m.recv.Field = rapid.SampledFrom([]string{"Set", "Other"}).Draw(t, "fieldType")
		return "add Holder.set of the type " + m.recv.Field
	},
	func(t *rapid.T, m *propModel) string { // add or remove the embedded struct
		m.recv.Embeds = !m.recv.Embeds
		return fmt.Sprintf("set Holder embeds Base to %v", m.recv.Embeds)
	},
	func(t *rapid.T, m *propModel) string { // add or remove the struct with the method
		m.recv.Roots = !m.recv.Roots
		return fmt.Sprintf("set Set embeds Root to %v", m.recv.Roots)
	},
	func(t *rapid.T, m *propModel) string { // add or remove the variable of the package
		m.recv.Var = !m.recv.Var
		return fmt.Sprintf("set the variable shared to %v", m.recv.Var)
	},
}

// propOverloadOps are the operations on the type Multi and its methods M.
var propOverloadOps = []func(t *rapid.T, m *propModel) string{
	func(t *rapid.T, m *propModel) string { // add or remove the type of the methods M, which stay
		m.recv.Multi = !m.recv.Multi
		return fmt.Sprintf("set the type Multi to %v", m.recv.Multi)
	},
	func(t *rapid.T, m *propModel) string { // add or remove a method M in one of two files
		i := rapid.IntRange(0, len(m.recv.Over)-1).Draw(t, "overFile")
		p := rapid.SampledFrom(propOverTypes).Draw(t, "overType")
		over := &m.recv.Over[i]
		if j := slices.Index(*over, p); j >= 0 {
			*over = slices.Concat((*over)[:j], (*over)[j+1:])
			return fmt.Sprintf("remove M(%s) from over%d.go", p, i)
		}
		*over = append(slices.Clone(*over), p)
		return fmt.Sprintf("add M(%s) to over%d.go", p, i)
	},
}

// propRustOps are the operations on the Rust files of the model.
var propRustOps = []func(t *rapid.T, m *propModel) string{
	func(t *rapid.T, m *propModel) string { // add a declaration, and the file when there is none
		p := rapid.SampledFrom(propRustPaths).Draw(t, "rust path")
		d := rapid.SampledFrom(propRustDecls).Draw(t, "rust declaration")
		if slices.Contains(m.rust[p], d) {
			return ""
		}
		m.rust[p] = append(m.rust[p], d)
		return "add " + d + " to " + p
	},
	func(t *rapid.T, m *propModel) string { // remove a declaration
		p := rapid.SampledFrom(propRustPaths).Draw(t, "rust path")
		if len(m.rust[p]) == 0 {
			return ""
		}
		i := rapid.IntRange(0, len(m.rust[p])-1).Draw(t, "rust index")
		d := m.rust[p][i]
		m.rust[p] = slices.Concat(m.rust[p][:i], m.rust[p][i+1:])
		return "remove " + d + " from " + p
	},
	func(t *rapid.T, m *propModel) string { // delete a file
		p := rapid.SampledFrom(propRustPaths).Draw(t, "rust path")
		if _, ok := m.rust[p]; !ok {
			return ""
		}
		delete(m.rust, p)
		return "delete " + p
	},
	func(t *rapid.T, m *propModel) string { // rename a file
		from := rapid.SampledFrom(propRustPaths).Draw(t, "rust path")
		to := rapid.SampledFrom(propRustPaths).Draw(t, "rust target")
		if _, ok := m.rust[from]; !ok || from == to {
			return ""
		}
		m.rust[to] = m.rust[from]
		delete(m.rust, from)
		return "rename " + from + " to " + to
	},
}

// propBuildOps are the operations on the constraint of a Go file of any
// part, and on the files of the part propBuilds. The first one, and no
// other, changes the //go:build line of a file.
var propBuildOps = []func(t *rapid.T, m *propModel) string{
	func(t *rapid.T, m *propModel) string { // set the constraint of a file
		p := rapid.SampledFrom(slices.Sorted(maps.Keys(m.goSources()))).Draw(t, "path")
		x := rapid.SampledFrom([]string{"", "cgo", "!cgo", "slow", "!slow", "linux", "windows", "slow && !windows"}).Draw(t, "constraint")
		if m.constraint[p] == x {
			return ""
		}
		m.constraint[p] = x
		return fmt.Sprintf("set the constraint of %s to %q", p, x)
	},
	func(t *rapid.T, m *propModel) string { // rename a file to a name with another system
		p := rapid.SampledFrom(slices.Sorted(maps.Keys(m.goSources()))).Draw(t, "path")
		system := rapid.SampledFrom([]string{"", "linux", "darwin", "windows"}).Draw(t, "system")
		if m.system[p] == system {
			return ""
		}
		m.system[p] = system
		return fmt.Sprintf("set the system in the name of %s to %q", p, system)
	},
	func(t *rapid.T, m *propModel) string { // delete a file, or add it again
		name := rapid.SampledFrom(slices.Sorted(maps.Keys(propBuildsFiles))).Draw(t, "name")
		m.builds.Gone[name] = !m.builds.Gone[name]
		return fmt.Sprintf("set %s%s is gone to %v", propBuildsDir, name, m.builds.Gone[name])
	},
	func(t *rapid.T, m *propModel) string { // add or remove a function that uses the copies
		m.builds.More = !m.builds.More
		return fmt.Sprintf("set more calls in %suse.go to %v", propBuildsDir, m.builds.More)
	},
}

// propHideCopy takes the copies of one.go out of the default build, so the
// edges of their users change. It is an edit for the first step of a run,
// where the constraint of that file is cgo.
func propHideCopy(t *rapid.T, m *propModel) string {
	x := rapid.SampledFrom([]string{"!cgo", "slow", "slow && !windows"}).Draw(t, "hiding constraint")
	m.constraint[propBuildsDir+"one.go"] = x
	return fmt.Sprintf("set the constraint of %sone.go to %q", propBuildsDir, x)
}

// goPaths returns the model's Go files.
func (m *propModel) goPaths() []string {
	var out []string
	for _, p := range m.paths() {
		if strings.HasSuffix(p, ".go") {
			out = append(out, p)
		}
	}
	return out
}

// drawCFunction draws a function of a C file of the model.
func drawCFunction(t *rapid.T, m *propModel) (string, int, bool) {
	type ref struct {
		path string
		i    int
	}
	var refs []ref
	for _, p := range m.cPaths() {
		for i, d := range m.files[p] {
			if !d.Class && d.Include == "" {
				refs = append(refs, ref{p, i})
			}
		}
	}
	if len(refs) == 0 {
		return "", 0, false
	}
	r := refs[rapid.IntRange(0, len(refs)-1).Draw(t, "cfunction")]
	return r.path, r.i, true
}

// drawDecl draws a declaration of the model, a function only when
// functions is true. An include or an import is no function.
func drawDecl(t *rapid.T, m *propModel, functions bool) (string, int, bool) {
	type ref struct {
		path string
		i    int
	}
	var refs []ref
	for _, p := range m.paths() {
		for i, d := range m.files[p] {
			if !functions || (!d.Class && d.Include == "" && d.Import == "") {
				refs = append(refs, ref{p, i})
			}
		}
	}
	if len(refs) == 0 {
		return "", 0, false
	}
	r := refs[rapid.IntRange(0, len(refs)-1).Draw(t, "decl")]
	return r.path, r.i, true
}

// writeModel makes the tree under root match m: it writes each file whose
// content differs from written, and removes each written file that is not
// in m.
func writeModel(t *rapid.T, root string, m *propModel, written map[string]string) {
	sources := m.sources()
	for p := range written {
		if _, ok := sources[p]; !ok {
			if err := os.Remove(filepath.Join(root, p)); err != nil {
				t.Fatalf("remove %s: %v", p, err)
			}
			delete(written, p)
		}
	}
	for _, p := range slices.Sorted(maps.Keys(sources)) {
		src := sources[p]
		if prev, ok := written[p]; ok && prev == src {
			continue
		}
		// writeFile gives each write a distinct mtime, so Sync's stat
		// pre-filter reads every rewritten file.
		writeFile(t, filepath.Join(root, p), src)
		written[p] = src
	}
}

// checkStore runs invariant.Check on the store at storeDir, which must
// hold at least one node for each of the model's files.
func checkStore(t *rapid.T, storeDir string, files int) {
	store, err := graphstore.Open(storeDir)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	r, err := store.Snapshot()
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	defer r.Close()
	c, err := invariant.Check(r)
	if err != nil {
		t.Fatalf("invariant.Check:\n%v", err)
	}
	if c.Nodes < files {
		t.Fatalf("invariant.Check scanned %d nodes for %d files", c.Nodes, files)
	}
}

// newPropRun makes the directory of one run of a property under base, and
// in it a repository root that holds a go.mod. It returns both, and the
// model of the tree that each property starts from. The run directory is
// removed when the run ends.
func newPropRun(t *rapid.T, base string) (dir, root string, m *propModel) {
	dir, err := os.MkdirTemp(base, "run")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	root = filepath.Join(dir, "repo")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/prop\n\ngo 1.26\n"), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	return dir, root, &propModel{
		files: map[string][]propDecl{
			"a.go": {{Name: "alpha"}},
			"x.ts": {{Name: "alpha"}},
		},
		recv: propReceiver{
			Field: "Set", Embeds: true, Roots: true, Var: true,
			// One file holds both copies of the method, so one edit of the
			// other file gives the type a third one.
			Multi: true, Over: [2][]string{{"int", "string"}, nil},
		},
		builds:     propBuilds{Gone: map[string]bool{}},
		constraint: map[string]string{propBuildsDir + "one.go": "cgo", propBuildsDir + "two.go": "!cgo"},
		system:     map[string]string{},
		rust: map[string][]string{
			"src/lib.rs": {"use crate::a::alpha;", "use crate::a::Line;", "fn bare() { alpha(); }", "fn typed() { Line::run(); }"},
			"src/a.rs":   {"pub fn alpha() {}", "pub struct Line;", "impl Line { pub fn run(&self) {} }"},
			"src/b.rs":   {"use crate::a::Area;", "pub struct Square; impl Area for Square {}", "fn param(l: &crate::a::Line) { l.run(); }"},
		},
	}
}

// callsThroughField reports whether a function of the receiver part that
// calls through a field of Holder has a call edge in r.
func callsThroughField(t *rapid.T, r graphstore.Reader) bool {
	nit, err := r.IterateNodes()
	if err != nil {
		t.Fatalf("IterateNodes: %v", err)
	}
	var callers []string
	for nit.Next() {
		n := nit.Node()
		if strings.HasPrefix(n.FilePath, propRecvDir) && n.Kind == goextract.KindFunction && slices.Contains(propRecvCallers, n.Name) {
			callers = append(callers, n.Id)
		}
	}
	err = nit.Err()
	nit.Close()
	if err != nil {
		t.Fatalf("IterateNodes: %v", err)
	}
	for _, id := range callers {
		eit, err := r.IterateEdges(id)
		if err != nil {
			t.Fatalf("IterateEdges: %v", err)
		}
		found := false
		for eit.Next() {
			found = found || eit.Edge().Kind == goextract.RefKindCalls
		}
		err = eit.Err()
		eit.Close()
		if err != nil {
			t.Fatalf("IterateEdges: %v", err)
		}
		if found {
			return true
		}
	}
	return false
}

// callsAcrossRustFiles reports whether r has a call edge between two Rust
// files.
func callsAcrossRustFiles(t *rapid.T, r graphstore.Reader) bool {
	it, err := r.IterateEdges("")
	if err != nil {
		t.Fatalf("IterateEdges: %v", err)
	}
	defer it.Close()
	for it.Next() {
		e := it.Edge()
		if e.Kind != goextract.RefKindCalls {
			continue
		}
		src, srcErr := r.GetNode(e.Source)
		dst, dstErr := r.GetNode(e.Target)
		if srcErr == nil && dstErr == nil && src.Language == "rust" && src.FilePath != dst.FilePath {
			return true
		}
	}
	if err := it.Err(); err != nil {
		t.Fatalf("IterateEdges: %v", err)
	}
	return false
}

// TestSyncEqualsFreshIndex runs Sync after each step of a generated
// sequence of file and declaration edits, checks the invariants after each
// sync, and then checks that the store equals a fresh index of the final
// tree. Most runs draw only the operations of one part: the receiver part,
// the Rust files or the build constraints. Half of the runs start with an
// edit of a constraint that changes edges (propHideCopy). At least one
// run must edit a declaration of the receiver part and end with a call edge
// through a field, and at least one must edit the Rust files and end with a
// call edge between two of them, so the property reaches the receivers that
// a declaration types and the imports of Rust. In at least one run an edit
// of a constraint must change an edge, and in at least one a sync must
// leave a tree with constraints without a rebuild, so the property reaches
// both the rebuild for a constraint and the sync beside one. The first sync
// of each run has drawn limits above which it runs a full index. In at least
// one run a sync must pass the limits, and in at least one a sync must
// reparse some of the files itself.
func TestSyncEqualsFreshIndex(t *testing.T) {
	base := t.TempDir()
	throughField, acrossRust, constraintMoved, noRebuild := 0, 0, 0, 0
	aboveLimits, belowLimits := 0, 0
	defer func() {
		if !t.Failed() && constraintMoved == 0 {
			t.Errorf("no edit of a constraint changed an edge")
		}
		if !t.Failed() && noRebuild == 0 {
			t.Errorf("each sync of a tree with constraints rebuilt the store")
		}
		if !t.Failed() && acrossRust == 0 {
			t.Errorf("no run edited the Rust files and ended with a call edge between two of them")
		}
		if !t.Failed() && throughField == 0 {
			t.Errorf("no run edited the receiver part and ended with a call edge through a field of it")
		}
		if !t.Failed() && (aboveLimits == 0 || belowLimits == 0) {
			t.Errorf("%d syncs ran a full index because of the drawn limits and %d reparsed some of the files themselves; want some of each", aboveLimits, belowLimits)
		}
	}()
	rapid.Check(t, func(t *rapid.T) {
		dir, root, m := newPropRun(t, base)
		storeDir, freshDir := filepath.Join(dir, "store"), filepath.Join(dir, "fresh")
		// In half of the draws the tree starts with two parts of one C#
		// partial type, so the edits below reach a node that two files
		// emit.
		if rapid.Bool().Draw(t, "partialType") {
			m.files["PartA.cs"] = []propDecl{{Name: "alpha"}}
			m.files["PartB.cs"] = []propDecl{{Name: "beta"}, {Name: "gamma"}}
		}
		// In half of the draws the tree starts with a C call through a
		// header prototype to its definition in another file.
		if rapid.Bool().Draw(t, "cTree") {
			m.files["main.c"] = []propDecl{{Include: "lib.h"}, {Name: "alpha", Calls: []propCall{{Callee: "beta"}}}}
			m.files["lib.h"] = []propDecl{{Name: "beta", Prototype: true}}
			m.files["sub/s.c"] = []propDecl{{Name: "beta"}}
		}
		written := make(map[string]string)
		writeModel(t, root, m, written)
		// The worker count is drawn, so the parallel extraction path runs
		// too.
		workers := rapid.IntRange(1, 4).Draw(t, "workers")
		if _, err := Run(root, storeDir, Options{Workers: workers}); err != nil {
			t.Fatalf("Run: %v", err)
		}
		checkStore(t, storeDir, len(m.files))
		// Only the first sync has the drawn limits. A full index in a later
		// step would hide a wrong edge that an earlier sync left.
		origFiles, origPercent := fullIndexFiles, fullIndexPercent
		restoreLimits := func() { fullIndexFiles, fullIndexPercent = origFiles, origPercent }
		defer restoreLimits()
		fullIndexFiles = rapid.IntRange(0, 2).Draw(t, "fullIndexFiles")
		fullIndexPercent = rapid.IntRange(0, 30).Draw(t, "fullIndexPercent")

		ops := slices.Concat(propOps, propOverloadOps, propRecvOps, propRustOps, propBuildOps)
		firstRecvOp := len(propOps) + len(propOverloadOps)
		firstRustOp := firstRecvOp + len(propRecvOps)
		firstBuildOp := firstRustOp + len(propRustOps)
		firstOp, lastOp := 0, len(ops)-1
		switch rapid.SampledFrom([]string{"all", "receiver", "rust"}).Draw(t, "edits") {
		case "receiver":
			firstOp, lastOp = len(propOps), firstRustOp-1
		case "rust":
			firstOp, lastOp = firstRustOp, firstBuildOp-1
		default:
			if rapid.Bool().Draw(t, "onlyBuilds") {
				firstOp = firstBuildOp
			}
		}
		hideFirst := rapid.Bool().Draw(t, "hideFirst")
		recvEdited, rustEdited, moved, kept := false, false, false, false
		steps := rapid.IntRange(1, 8).Draw(t, "steps")
		if hideFirst {
			steps++
		}
		for i := 0; i < steps; i++ {
			op, change := firstBuildOp, propHideCopy
			if i > 0 || !hideFirst {
				op = rapid.IntRange(firstOp, lastOp).Draw(t, "op")
				change = ops[op]
			}
			desc := change(t, m)
			if desc == "" {
				continue
			}
			recvEdited = recvEdited || op >= firstRecvOp && op < firstRustOp
			rustEdited = rustEdited || op >= firstRustOp && op < firstBuildOp
			t.Logf("step %d: %s", i+1, desc)
			writeModel(t, root, m, written)
			var before map[string]bool
			if op == firstBuildOp {
				before = edgeKeys(t, storeDir)
			}
			stats, err := Sync(root, storeDir, Options{Workers: workers})
			if err != nil {
				t.Fatalf("Sync after %q: %v", desc, err)
			}
			checkStore(t, storeDir, len(m.files))
			switch {
			case stats.TooLargeForSync != nil:
				aboveLimits++
			case stats.FilesReparsed > 0 && stats.FilesReparsed < stats.Files:
				belowLimits++
			}
			restoreLimits()
			if op == firstBuildOp {
				moved = moved || !maps.Equal(before, edgeKeys(t, storeDir))
			}
			constrained := slices.ContainsFunc(slices.Collect(maps.Values(m.constraint)), func(x string) bool { return x != "" })
			kept = kept || constrained && stats.FilesReparsed > 0 && stats.FilesReparsed < stats.Files
		}

		if _, err := Run(root, freshDir, Options{Workers: workers}); err != nil {
			t.Fatalf("Run (fresh): %v", err)
		}
		synced, closeSynced := openRapidSnapshot(t, storeDir)
		defer closeSynced()
		fresh, closeFresh := openRapidSnapshot(t, freshDir)
		defer closeFresh()
		if err := invariant.Equal(synced, fresh); err != nil {
			t.Fatalf("the synced store differs from a fresh index (first store: synced):\n%v", err)
		}
		requireEqualFiles(t, synced, fresh)
		if moved {
			constraintMoved++
		}
		if kept {
			noRebuild++
		}
		if recvEdited && callsThroughField(t, fresh) {
			throughField++
		}
		if rustEdited && callsAcrossRustFiles(t, fresh) {
			acrossRust++
		}
	})
}

// requireEqualFiles fails when the file records of the synced store are not
// those of the fresh one.
func requireEqualFiles(t *rapid.T, synced, fresh graphstore.Reader) {
	records := func(r graphstore.Reader) map[string]*schema.File {
		it, err := r.IterateFiles()
		if err != nil {
			t.Fatalf("IterateFiles: %v", err)
		}
		defer it.Close()
		out := make(map[string]*schema.File)
		for it.Next() {
			out[it.File().GetPath()] = proto.Clone(it.File()).(*schema.File)
		}
		if err := it.Err(); err != nil {
			t.Fatalf("IterateFiles: %v", err)
		}
		return out
	}
	if diff := gocmp.Diff(records(fresh), records(synced), protocmp.Transform()); diff != "" {
		t.Fatalf("the file records differ from those of a fresh index (-fresh +synced):\n%s", diff)
	}
}

// edgeKeys returns the source, the kind and the target of each edge of the
// store at storeDir.
func edgeKeys(t *rapid.T, storeDir string) map[string]bool {
	r, closeAll := openRapidSnapshot(t, storeDir)
	defer closeAll()
	it, err := r.IterateEdges("")
	if err != nil {
		t.Fatalf("IterateEdges: %v", err)
	}
	defer it.Close()
	out := make(map[string]bool)
	for it.Next() {
		e := it.Edge()
		out[e.Source+" "+e.Kind+" "+e.Target] = true
	}
	if err := it.Err(); err != nil {
		t.Fatalf("IterateEdges: %v", err)
	}
	return out
}

func openRapidSnapshot(t *rapid.T, storeDir string) (graphstore.Reader, func()) {
	store, err := graphstore.Open(storeDir)
	if err != nil {
		t.Fatalf("open %s: %v", storeDir, err)
	}
	r, err := store.Snapshot()
	if err != nil {
		store.Close()
		t.Fatalf("snapshot %s: %v", storeDir, err)
	}
	return r, func() { r.Close(); store.Close() }
}
