package indexer

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"testing"

	gocmp "github.com/google/go-cmp/cmp"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// inOneFile returns the package mylib with src as its src/lib.rs.
func inOneFile(src string) map[string]string {
	return inLib(map[string]string{"src/lib.rs": src})
}

// ownedNode is a declaration of a graph, with the qualified name of its
// owner. The owner of a declaration that a file contains is its path.
type ownedNode struct {
	Kind, Name, Module, Owner string
}

// ownedNodes returns each node of g that is no file, sorted.
func ownedNodes(g *overloadGraph) []ownedNode {
	byID, owner := g.byID(), map[string]string{}
	for _, e := range g.edges {
		if e.Kind == "contains" {
			owner[e.Target] = byID[e.Source].QualifiedName
		}
	}
	var out []ownedNode
	for _, n := range g.nodes {
		if n.Kind != goextract.KindFile {
			out = append(out, ownedNode{n.Kind, n.QualifiedName, n.Module, owner[n.Id]})
		}
	}
	slices.SortFunc(out, func(a, b ownedNode) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Module, b.Module), cmp.Compare(a.Kind, b.Kind))
	})
	return out
}

// TestRustInlineModuleNodes checks every declaration of a tree with inline
// modules: its names, its module and its owner. The sync cases check that
// an edit of one module keeps the ids of the declarations outside it.
func TestRustInlineModuleNodes(t *testing.T) {
	const file = "src/lib.rs"
	const nested = "mod a { mod b { struct T; impl T { fn go(&self) {} } } }\n"
	for _, tc := range []struct {
		name, src string
		want      []ownedNode
	}{
		{"a test function", "#[cfg(test)]\nmod tests {\n    #[test]\n    fn width_is_one() {}\n}\n", []ownedNode{
			{"function", "width_is_one", "tests", file},
		}},
		{"a method in a nested module", nested, []ownedNode{
			{"struct", "T", "a::b", file},
			{"method", "T.go", "a::b", "T"},
		}},
		{"one function name in two modules", "fn make() {}\nmod first { fn make() {} }\nmod second { fn make() {} }\n", []ownedNode{
			{"function", "make", "", file},
			{"function", "make", "first", file},
			{"function", "make", "second", file},
		}},
		{"a raw module name", "mod r#try { pub fn raw() {} }\n", []ownedNode{
			{"function", "raw", "try", file},
		}},
		{"a module in a function body", "fn run() { mod deep { pub fn x() {} } deep::x(); }\n", []ownedNode{
			{"function", "run", "", file},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if diff := gocmp.Diff(tc.want, ownedNodes(indexTree(t, inOneFile(tc.src)))); diff != "" {
				t.Errorf("declarations (-want +got):\n%s", diff)
			}
		})
	}

	ids := func(t *testing.T, g *overloadGraph) map[ownedNode]string {
		t.Helper()
		out := map[ownedNode]string{}
		for _, n := range g.nodes {
			out[ownedNode{Kind: n.Kind, Name: n.QualifiedName, Module: n.Module}] = n.Id
		}
		return out
	}
	// keeps checks that each declaration of src has the id that it had in
	// an index of src, and that the graph has n declarations.
	keeps := func(src string, n int) func(*testing.T, *overloadGraph) {
		return func(t *testing.T, g *overloadGraph) {
			t.Helper()
			after := ids(t, g)
			for key, id := range ids(t, indexTree(t, inOneFile(src))) {
				if after[key] != id {
					t.Errorf("%+v has the id %q, want the id %q of before", key, after[key], id)
				}
			}
			if got := len(ownedNodes(g)); got != n || len(g.byID()) != len(g.nodes) {
				t.Errorf("%d declarations with %d ids for %d nodes, want %d declarations with one id each", got, len(g.byID()), len(g.nodes), n)
			}
		}
	}
	const (
		line   = "pub struct Line;\nimpl Line { pub fn width(&self) {} }\nfn helper() {}\n"
		first  = "mod first { fn make() {} }\n"
		second = "mod second { fn make() {} }\n"
	)
	runSyncCases(t, []syncCase{
		{"a declaration in an inline module above another", inOneFile(line),
			[]syncStep{edit(file, "mod tests { fn helper() {} }\n"+line)}, keeps(line, 4)},
		{"two modules change places", inOneFile(first + second),
			[]syncStep{edit(file, second+first)}, keeps(first+second, 2)},
	})
}

// TestRustInlineModulePaths checks a path and an import that go through an
// inline module.
func TestRustInlineModulePaths(t *testing.T) {
	const run = "src/lib.rs:run"
	runRustCases(t, goextract.RefKindCalls, []rustCase{
		{"a call into a module of the file", inOneFile("mod a { pub mod b { pub fn f() {} } }\nfn run() { a::b::f(); }\nfn full() { crate::a::b::f(); }\n"),
			map[string][]string{run: {"src/lib.rs:a::b::f"}, "src/lib.rs:full": {"src/lib.rs:a::b::f"}}},
		{"a path from another file", inLib(map[string]string{
			"src/util.rs": "pub mod inner { pub fn f() {} }\n",
			"src/lib.rs":  "mod util;\nfn run() { crate::util::inner::f(); }\n",
		}), map[string][]string{run: {"src/util.rs:inner::f"}}},
		{"an import from another file", inLib(map[string]string{
			"src/util.rs": "pub mod inner { pub fn f() {} pub struct T; impl T { pub fn go(&self) {} } }\n",
			"src/lib.rs":  "use crate::util::inner::{f, T};\nfn run(t: &T) { f(); t.go(); }\n",
		}), map[string][]string{run: {"src/util.rs:inner::T.go", "src/util.rs:inner::f"}}},
		{"an inline module with the name of a crate", map[string]string{
			"crates/printer/Cargo.toml": "[package]\nname = \"printer\"\n",
			"crates/printer/src/lib.rs": "pub fn trim() {}\n",
			"crates/core/Cargo.toml":    coreManifest,
			"crates/core/src/main.rs":   "mod printer { pub fn trim() {} }\nfn run() { printer::trim(); }\n",
		}, map[string][]string{"crates/core/src/main.rs:run": {"crates/core/src/main.rs:printer::trim"}}},
		{"a raw module name", inOneFile("mod r#try { pub fn raw() {} }\nfn run() { r#try::raw(); }\n"),
			map[string][]string{run: {"src/lib.rs:try::raw"}}},
		{"self and super in an inline module", inOneFile("pub fn f() {}\npub fn g() {}\nmod a { pub fn f() {} pub mod b { pub fn f() {} fn t() { self::f(); super::super::f(); } fn u() { self::super::f(); } } }\n"),
			map[string][]string{"src/lib.rs:a::b::t": {"src/lib.rs:a::b::f", "src/lib.rs:f"}, "src/lib.rs:a::b::u": {"src/lib.rs:a::f"}}},
		{"super out of the file", inLib(map[string]string{
			"src/lib.rs": "mod a;\npub fn helper() {}\n",
			"src/a.rs":   "use self::super::helper as h;\nfn run() { self::super::helper(); }\nfn u() { h(); }\nmod tests { fn t() { super::super::helper(); } }\n",
		}), map[string][]string{"src/a.rs:run": {"src/lib.rs:helper"}, "src/a.rs:u": {"src/lib.rs:helper"}, "src/a.rs:tests::t": {"src/lib.rs:helper"}}},
		{"the full path of the own file", inLib(map[string]string{
			"src/lib.rs":  "mod util;\n",
			"src/util.rs": "fn helper() {}\nmod tests { use crate::util::*; fn t() { helper(); } fn u() { crate::util::helper(); crate::util::g(); } }\nmod a { pub fn f() {} }\nuse a::f as g;\n",
		}), map[string][]string{"src/util.rs:tests::t": {"src/util.rs:helper"}, "src/util.rs:tests::u": {"src/util.rs:a::f", "src/util.rs:helper"}}},
		{"a module file that an inline module declares", inLib(map[string]string{
			"src/lib.rs": "mod a { mod b; fn t() { b::f(); } }\n",
			"src/a/b.rs": "pub fn f() {}\n",
		}), map[string][]string{"src/lib.rs:a::t": {"src/a/b.rs:f"}}},
		{"a module of one name in two root files", inLib(map[string]string{
			"src/lib.rs":  "mod inner { pub fn f() {} }\nfn run() { inner::f(); }\n",
			"src/main.rs": "mod inner { pub fn f() {} }\nfn main() { inner::f(); }\n",
		}), map[string][]string{run: {"src/lib.rs:inner::f"}, "src/main.rs:main": {"src/main.rs:inner::f"}}},
	})
	runRustCases(t, "implements", []rustCase{
		{"a trait of the file around the module", inOneFile("pub trait Area {}\nmod inner { use super::Area; struct Sq; impl Area for Sq {} }\n"),
			map[string][]string{"src/lib.rs:inner::Sq": {"src/lib.rs:Area"}}},
		{"a trait of the inline module and one of another module", inOneFile("mod b { pub trait Edge {} }\nmod a { trait Area {} struct Sq; impl Area for Sq {} impl super::b::Edge for Sq {} }\n"),
			map[string][]string{"src/lib.rs:a::Sq": {"src/lib.rs:a::Area", "src/lib.rs:b::Edge"}}},
		{"a trait for a type parameter", inOneFile("struct R;\ntrait Area {}\nimpl<R> Area for R {}\n"), map[string][]string{}},
		{"a trait of an inline module of another file", inLib(map[string]string{
			"src/util.rs": "pub mod inner { pub trait Area {} }\n",
			"src/lib.rs":  "struct Sq;\nimpl crate::util::inner::Area for Sq {}\n",
		}), map[string][]string{"src/lib.rs:Sq": {"src/util.rs:inner::Area"}}},
	})
}

// TestRustInlineModuleNames checks the names, the types and the receivers
// of code in an inline module, and that a name does not leave its module.
func TestRustInlineModuleNames(t *testing.T) {
	const typeT = "struct T; impl T { fn go(&self) {} }"
	const b = "src/lib.rs:inner::b"
	runRustCases(t, goextract.RefKindCalls, []rustCase{
		{"a call in the module", inOneFile("mod inner { fn a() {} fn b() { a(); } }\n"),
			map[string][]string{b: {"src/lib.rs:inner::a"}}},
		{"a call to the module around", inOneFile("fn helper() {}\nmod inner { fn b() { super::helper(); } }\n"),
			map[string][]string{b: {"src/lib.rs:helper"}}},
		{"an import of the module", inLib(map[string]string{
			"src/util.rs": utilHelper,
			"src/lib.rs":  "mod util;\nmod inner { use crate::util::helper; fn b() { helper(); } }\nfn out() { helper(); }\n",
		}), map[string][]string{b: {"src/util.rs:helper"}}},
		{"two types with one name", inOneFile(typeT + "\nmod inner { " + typeT + " fn b(t: &T) { t.go(); } fn c(u: &super::T) { u.go(); } }\n"),
			map[string][]string{b: {"src/lib.rs:inner::T.go"}, "src/lib.rs:inner::c": {"src/lib.rs:T.go"}}},
		{"two structs with one name and other field types", inOneFile(
			"struct P; impl P { fn go(&self) {} }\nstruct Q; impl Q { fn go(&self) {} }\nstruct S { f: P }\nfn out(s: &S) { s.f.go(); }\n" +
				"mod inner { struct S { f: super::Q } fn b(s: &S) { s.f.go(); } }\n"),
			map[string][]string{b: {"src/lib.rs:Q.go"}, "src/lib.rs:out": {"src/lib.rs:P.go"}}},
		{"a method call on the result of a function", inOneFile(typeT + "\nmod inner { " + typeT + " fn make() -> T { T } fn b() { make().go(); } }\n"),
			map[string][]string{b: {"src/lib.rs:inner::T.go", "src/lib.rs:inner::make"}}},
		{"a method call on the result of a method with two copies", inOneFile("struct T; impl T { fn end(&self) {} }\nmod inner { struct T; impl T { fn end(&self) {} } struct S;\n" +
			"impl S { #[cfg(unix)] fn make(a: u8) -> T { T }\n#[cfg(windows)] fn make(a: u16) -> T { T } } fn b() { S::make(other()).end(); } }\n"),
			map[string][]string{b: {"src/lib.rs:inner::S.make", "src/lib.rs:inner::T.end"}}},
		{"a function of the module with the name of a local", inOneFile("mod inner { fn helper() {} fn b() { let helper = |x: u8| x; helper(1); } }\n"),
			map[string][]string{b: {"src/lib.rs:inner::helper"}}},
		{"an impl block for a type of the module around", inOneFile(
			"pub struct Line;\nimpl Line { pub fn width(&self) {} }\nmod tests { use super::Line; impl Line { fn extra(&self) { self.width(); } } fn t(l: &Line) { l.extra(); } }\n"),
			map[string][]string{"src/lib.rs:tests::Line.extra": {"src/lib.rs:Line.width"}, "src/lib.rs:tests::t": {"src/lib.rs:tests::Line.extra"}}},
		{"a library root and a binary root of one package", inLib(map[string]string{
			"src/lib.rs":  "pub fn run() {}\nfn ok() { run(); }\n",
			"src/main.rs": "fn main() { run(); }\n",
		}), map[string][]string{"src/lib.rs:ok": {"src/lib.rs:run"}}},
		{"a type of the file and a derive macro with its name", inOneFile("use thiserror::Error;\npub enum Error { A }\nimpl Error { pub fn code(&self) {} }\nfn show(e: &Error) { e.code(); }\n"),
			map[string][]string{"src/lib.rs:show": {"src/lib.rs:Error.code"}}},
		{"the same call with an import", inLib(map[string]string{
			"src/lib.rs":  "pub fn run() {}\n",
			"src/main.rs": "use mylib::run;\nfn main() { run(); }\n",
		}), map[string][]string{"src/main.rs:main": {"src/lib.rs:run"}}},
		{"a function around an inline module", inOneFile("fn helper() {}\nfn plain() { helper(); }\nmod inner { fn b() { helper(); } }\n"),
			map[string][]string{"src/lib.rs:plain": {"src/lib.rs:helper"}}},
		{"a type around an inline module", inOneFile(typeT + "\nfn plain(t: &T) { t.go(); }\nmod inner { fn b(t: &T) { t.go(); T::go(t); } }\n"),
			map[string][]string{"src/lib.rs:plain": {"src/lib.rs:T.go"}}},
		{"a function in an inline module", inOneFile("mod inner { pub fn helper() {} }\nfn plain() { inner::helper(); }\nfn out() { helper(); }\n"),
			map[string][]string{"src/lib.rs:plain": {"src/lib.rs:inner::helper"}}},
	})

	t.Run("the methods of a type in two other modules", func(t *testing.T) {
		g := indexTree(t, inOneFile("mod a { pub struct T; }\nmod b { impl super::a::T { fn go(&self) {} } }\nmod c { impl super::a::T { fn go(&self, x: u8) {} } }\n"))
		var sets []string
		for _, n := range g.nodes {
			if n.Kind == goextract.KindOverloadSet {
				sets = append(sets, n.Module+"::"+n.QualifiedName)
			}
		}
		if want := []string{"a::T.go"}; !slices.Equal(sets, want) {
			t.Errorf("sets %q, want %q", sets, want)
		}
	})

	// Two functions with one signature get no set in Rust, in one module
	// either, so the second tree gives the functions different parameters.
	for _, tc := range []struct{ name, second string }{
		{"one function name in two inline modules", "mod second { fn make() {} fn go() { make(); } }\n"},
		{"one function name with other parameters in two inline modules", "mod second { fn make(n: u8) {} fn go() { make(1); } }\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := indexTree(t, inOneFile("mod first { fn make() {} fn go() { make(); } }\n"+tc.second))
			want := map[string][]string{
				"src/lib.rs:first::go":  {"src/lib.rs:first::make"},
				"src/lib.rs:second::go": {"src/lib.rs:second::make"},
			}
			if diff := gocmp.Diff(want, edgesByName(g, goextract.RefKindCalls)); diff != "" {
				t.Errorf("calls edges (-want +got):\n%s", diff)
			}
			for _, n := range g.nodes {
				if n.Kind == goextract.KindOverloadSet {
					t.Errorf("the graph has a set node for %s", n.QualifiedName)
				}
			}
		})
	}
}

// TestRustInlineModuleMacros checks a call in the arguments of a macro that
// is an item of an inline module.
func TestRustInlineModuleMacros(t *testing.T) {
	runRustCases(t, goextract.RefKindCalls, []rustCase{
		{"a function of the module", inOneFile("fn f() {}\nmod inner { fn f() {} check!(f()); }\n"),
			map[string][]string{"src/lib.rs:src/lib.rs": {"src/lib.rs:inner::f"}}},
		{"a function around the module", inOneFile("fn f() {}\nfn plain() { f(); }\nmod inner { check!(f()); }\n"),
			map[string][]string{"src/lib.rs:plain": {"src/lib.rs:f"}}},
	})
}

// TestRustGlobImports checks a name that a glob import gives.
func TestRustGlobImports(t *testing.T) {
	const run, helper = "src/lib.rs:run", "src/util.rs:helper"
	cases := []rustCase{
		{"a glob of a module file", inLib(map[string]string{
			"src/util.rs": utilHelper,
			"src/lib.rs":  "mod util;\nuse crate::util::*;\nfn run() { helper(); }\n",
		}), map[string][]string{run: {helper}}},
		{"a test module", inOneFile("fn helper() -> u8 { 1 }\nmod tests { use super::*; fn t() { assert_eq!(helper(), 1); } }\n"),
			map[string][]string{"src/lib.rs:tests::t": {"src/lib.rs:helper"}}},
		{"a type", inLib(map[string]string{
			"src/text.rs": textLine,
			"src/lib.rs":  "mod text;\nuse crate::text::*;\nfn run(l: &Line) { l.width(); Line::new(); }\n",
		}), map[string][]string{run: {"src/text.rs:Line.new", "src/text.rs:Line.width"}}},
		{"a type of a struct field", inLib(map[string]string{
			"src/text.rs": textLine,
			"src/lib.rs":  "use crate::text::*;\nstruct Page { line: Line }\nfn run(p: &Page) { p.line.width(); }\n",
		}), map[string][]string{run: {"src/text.rs:Line.width"}}},
		{"an import of the module around", inLib(map[string]string{
			"src/util.rs": utilHelper,
			"src/lib.rs":  "mod util;\nuse crate::util::helper;\nmod tests { use super::*; fn t() { helper(); } }\n",
		}), map[string][]string{"src/lib.rs:tests::t": {helper}}},
		{"an import with another name of the module around", inLib(map[string]string{
			"src/util.rs":  utilHelper,
			"src/other.rs": "pub fn one() {}\n",
			"src/lib.rs":   "use crate::util::helper as help;\nmod tests { use super::*; use crate::other::*; fn t() { help(); one(); } }\n",
		}), map[string][]string{"src/lib.rs:tests::t": {"src/other.rs:one", helper}}},
		{"a module of the module around, beside a glob of another file", inLib(map[string]string{
			"src/util.rs":  utilHelper,
			"src/other.rs": "pub fn one() {}\n",
			"src/lib.rs": "mod util;\nmod own { pub fn f() {} }\n" +
				"mod tests { use super::*; use crate::other::*; use util::helper as help; fn t() { util::helper(); own::f(); one(); } fn u() { help(); } }\n",
		}), map[string][]string{
			"src/lib.rs:tests::t": {"src/lib.rs:own::f", "src/other.rs:one", helper},
			"src/lib.rs:tests::u": {helper},
		}},
		{"a glob of a module that another glob gives", inOneFile("mod own { pub fn f() {} }\nmod tests { use own::*; use super::*; fn t() { f(); } }\n"),
			map[string][]string{"src/lib.rs:tests::t": {"src/lib.rs:own::f"}}},
		{"a private function of another module", inLib(map[string]string{
			"src/util.rs": "fn helper() {}\npub fn open() {}\n",
			"src/lib.rs":  "use crate::util::*;\nfn run() { helper(); open(); }\n",
		}), map[string][]string{run: {"src/util.rs:open"}}},
		{"a private function of the module around, in another file", inLib(map[string]string{
			"src/util.rs":       "fn helper() {}\nmod tests;\n",
			"src/util/tests.rs": "use super::*;\nfn t() { helper(); }\n",
		}), map[string][]string{"src/util/tests.rs:t": {helper}}},
		{"an impl block for a type that a glob gives", inOneFile("pub struct Line;\nmod tests { use super::*; impl Line { fn extra(&self) {} } fn t(l: &Line) { l.extra(); } }\n"),
			map[string][]string{"src/lib.rs:tests::t": {"src/lib.rs:tests::Line.extra"}}},
		{"two modules that glob each other", inOneFile("mod a { use super::b::*; pub fn fa() { fb(); none(); } }\nmod b { use super::a::*; pub fn fb() { fa(); } }\n"),
			map[string][]string{"src/lib.rs:a::fa": {"src/lib.rs:b::fb"}, "src/lib.rs:b::fb": {"src/lib.rs:a::fa"}}},
	}

	// Each of 60 modules has a glob of every other one. A lookup that
	// walks each path between them does not end.
	const n = 60
	var src strings.Builder
	want := map[string][]string{}
	for i := range n {
		fmt.Fprintf(&src, "mod m%d {\n", i)
		for j := range n {
			if j != i {
				fmt.Fprintf(&src, "    use super::m%d::*;\n", j)
			}
		}
		next := (i + 1) % n
		fmt.Fprintf(&src, "    pub fn f%d() { f%d(); none(); }\n}\n", i, next)
		want[fmt.Sprintf("src/lib.rs:m%d::f%d", i, i)] = []string{fmt.Sprintf("src/lib.rs:m%d::f%d", next, next)}
	}
	cases = append(cases, rustCase{"60 modules that glob each other", inOneFile(src.String()), want})
	runRustCases(t, goextract.RefKindCalls, cases)

	runRustCases(t, "implements", []rustCase{
		{"a trait", inLib(map[string]string{
			"src/util.rs": "pub trait Area {}\n",
			"src/lib.rs":  "use crate::util::*;\nstruct Sq;\nimpl Area for Sq {}\n",
		}), map[string][]string{"src/lib.rs:Sq": {"src/util.rs:Area"}}},
	})
}

// TestRustGlobOrder checks which declaration a name has when a glob import
// and something else can give it.
func TestRustGlobOrder(t *testing.T) {
	const run, helper, other = "src/lib.rs:run", "src/util.rs:helper", "src/other.rs:helper"
	runRustCases(t, goextract.RefKindCalls, []rustCase{
		{"a declaration of the file", inLib(map[string]string{
			"src/util.rs": utilHelper,
			"src/lib.rs":  "use crate::util::*;\nfn helper() {}\nfn run() { helper(); }\n",
		}), map[string][]string{run: {"src/lib.rs:helper"}}},
		{"a named import", inLib(map[string]string{
			"src/util.rs":  utilHelper,
			"src/other.rs": utilHelper,
			"src/lib.rs":   "use crate::util::*;\nuse crate::other::helper;\nfn run() { helper(); }\n",
		}), map[string][]string{run: {other}}},
		{"a named import from outside the repository", inLib(map[string]string{
			"src/util.rs": "pub fn swap() {}\npub fn open() {}\n",
			"src/lib.rs":  "use std::mem::swap;\nuse crate::util::*;\nfn run() { swap(); }\nfn ok() { open(); }\n",
		}), map[string][]string{"src/lib.rs:ok": {"src/util.rs:open"}}},
		{"a local of the function", inLib(map[string]string{
			"src/util.rs": utilHelper,
			"src/lib.rs":  "use crate::util::*;\nfn run() { let helper = |x: u8| x; helper(1); }\nfn ok() { helper(); }\n",
		}), map[string][]string{"src/lib.rs:ok": {helper}}},
		{"two globs with one name", inLib(map[string]string{
			"src/util.rs":  utilHelper,
			"src/other.rs": utilHelper + "pub fn one() {}\n",
			"src/lib.rs":   "use crate::util::*;\nuse crate::other::*;\nfn run() { helper(); one(); }\n",
		}), map[string][]string{run: {"src/other.rs:one"}}},
		{"a private declaration does not count", inOneFile("mod a { fn f() {} pub fn g() {} }\nmod b { pub fn f() {} }\nmod c { use super::a::*; use super::b::*; fn t() { f(); g(); } }\n"),
			map[string][]string{"src/lib.rs:c::t": {"src/lib.rs:a::g", "src/lib.rs:b::f"}}},
		{"a private type does not count", inOneFile("mod a { struct T; impl T { fn go(&self) {} } }\nmod b { pub struct T; impl T { pub fn go(&self) {} } }\nmod c { use super::a::*; use super::b::*; fn t(t: &T) { t.go(); } }\n"),
			map[string][]string{"src/lib.rs:c::t": {"src/lib.rs:b::T.go"}}},
		{"a private function with the name of a public module", inOneFile("mod a { pub mod f {} fn f() {} }\nmod b { use super::a::*; fn t() { f(); } }\n"), map[string][]string{}},
		{"a function for the whole crate", inOneFile("mod a { pub(crate) fn f() {} pub(super) fn g() {} }\nmod b { use super::a::*; fn t() { f(); g(); } }\n"),
			map[string][]string{"src/lib.rs:b::t": {"src/lib.rs:a::f", "src/lib.rs:a::g"}}},
		{"two modules of the file with one name", inOneFile("mod a { pub fn f() {} }\nmod b { pub fn f() {} }\nmod c { use super::a::*; use super::b::*; fn t() { f(); } }\n"), map[string][]string{}},
		{"a module of the file and another file with one name", inLib(map[string]string{
			"src/util.rs": utilHelper,
			"src/lib.rs":  "mod util;\nmod a { pub fn helper() {} }\nmod c { use super::a::*; use crate::util::*; fn t() { helper(); } }\n",
		}), map[string][]string{}},
		{"a glob behind a glob", inLib(map[string]string{
			"src/util.rs": utilHelper,
			"src/lib.rs":  "mod util;\nuse crate::util::*;\nmod tests { use super::*; fn t() { helper(); } }\n",
		}), map[string][]string{"src/lib.rs:tests::t": {helper}}},
		{"a function of the file beside a glob from outside the repository", inOneFile("fn helper() {}\nmod tests { use super::*; use proptest::prelude::*; fn t() { helper(); } }\n"),
			map[string][]string{"src/lib.rs:tests::t": {"src/lib.rs:helper"}}},
		{"a crate beside a glob of another file", map[string]string{
			"printer/Cargo.toml": "[package]\nname = \"printer\"\n",
			"printer/src/lib.rs": "pub fn trim() {}\n",
			"core/Cargo.toml":    "[package]\nname = \"core2\"\n",
			"core/src/util.rs":   utilHelper,
			"core/src/lib.rs":    "mod util;\nuse crate::util::*;\nfn run() { printer::trim(); }\nmod tests { use crate::util::*; fn t() { printer::trim(); } }\n",
		}, map[string][]string{"core/src/lib.rs:run": {"printer/src/lib.rs:trim"}, "core/src/lib.rs:tests::t": {"printer/src/lib.rs:trim"}}},
		{"a crate that a module re-exports is no function", inOneFile("fn log() {}\nmod pre { pub use log; }\nmod tests { use super::pre::*; use testlib::*; fn t() { log(); } }\n"), map[string][]string{}},
		{"a type that an inline module does not see beside a glob", inOneFile("struct Line;\nimpl Line { fn go(&self) {} }\nmod a { use std::io::*; fn t(l: &Line) { l.go(); } }\n"), map[string][]string{}},
		{"a function of an extern block", inLib(map[string]string{
			"src/util.rs": utilHelper,
			"src/lib.rs":  "mod util;\nuse crate::util::*;\nextern \"C\" { fn helper(); }\nfn run() { helper(); }\nmod ffi { use super::*; extern \"C\" { pub fn zip(); } }\nfn zip() { ffi::zip(); }\n",
		}), map[string][]string{}},
		{"a crate with a public alias", map[string]string{
			"Cargo.toml": "[package]\nname = \"mylib\"\n",
			"src/lib.rs": "pub fn f() {}\n",
			"tests/t.rs": "mod a { pub extern crate mylib as m; }\nmod b { use super::a::*; fn t() { m::f(); } }\n",
		}, map[string][]string{"tests/t.rs:b::t": {"src/lib.rs:f"}}},
		{"a type parameter", inLib(map[string]string{
			"src/regs.rs": "pub struct R;\nimpl R { pub fn go(&self) {} }\n",
			"src/lib.rs":  "mod regs;\nuse crate::regs::*;\nstruct H<R> { r: R }\nimpl<R> H<R> { fn m(&self, r: &R) { r.go(); self.r.go(); } }\nfn f<R>(r: &R) { r.go(); }\nfn ok(r: &R) { r.go(); }\n",
		}), map[string][]string{"src/lib.rs:ok": {"src/regs.rs:R.go"}}},
		{"a type parameter of a nested function, impl block and trait", inOneFile("struct R;\nimpl R { fn go(&self) {} }\n" +
			"fn a(r: &R) { fn n<R>(r: &R) { r.go(); } r.go(); }\n" +
			"fn b() { fn n<R>(r: &R) { r.go(); } }\n" +
			"fn c() { struct S; impl<R> Of<R> for S { fn n(r: &R) { r.go(); } } trait Of<R> { fn n(r: &R) { r.go(); } } }\n" +
			"fn d() { struct S; impl S { fn n(r: &R) { r.go(); } } }\n"),
			map[string][]string{"src/lib.rs:a": {"src/lib.rs:R.go"}, "src/lib.rs:d": {"src/lib.rs:R.go"}}},
		{"a type argument of the crate glob", inLib(map[string]string{
			"src/util.rs": utilHelper,
			"src/lib.rs": "mod util;\nuse crate::util::*;\nstruct Line;\nimpl Line { fn width(&self) {} }\nstruct Wrap<T> { inner: Line, t: T }\nimpl<T> Wrap<T> { fn go(&self) {} }\n" +
				"fn run(w: &Wrap<glob::Pattern>) { helper(); w.go(); w.inner.width(); }\n",
		}), map[string][]string{run: {"src/lib.rs:Line.width", "src/lib.rs:Wrap.go", helper}}},
		{"a path through an import that a glob starts with, and then the glob", inOneFile("mod a { pub mod b { pub fn f() {} pub fn g() {} } }\nmod tests { use super::*; use a::b; use b::*; fn t() { b::f(); g(); } }\n"),
			map[string][]string{"src/lib.rs:tests::t": {"src/lib.rs:a::b::f", "src/lib.rs:a::b::g"}}},
		{"one declaration through two globs", inLib(map[string]string{
			"src/util.rs": utilHelper,
			"src/lib.rs":  "use crate::util::helper;\nmod tests { use super::*; use crate::util::*; fn t() { helper(); } }\n",
		}), map[string][]string{"src/lib.rs:tests::t": {helper}}},
		{"a glob import from outside the repository", inLib(map[string]string{
			"src/util.rs": utilHelper,
			"src/lib.rs":  "use std::io::*;\nfn run() { helper(); }\nfn ok() { crate::util::helper(); }\n",
		}), map[string][]string{"src/lib.rs:ok": {helper}}},
		{"a type of the file that the inline module does not see", inOneFile("struct Line;\nimpl Line { fn new() {} }\n" +
			"mod a { use std::io::*; fn hidden() { Line::new(); } }\nmod b { use super::*; use std::io::*; fn seen() { Line::new(); } }\n"),
			map[string][]string{"src/lib.rs:b::seen": {"src/lib.rs:Line.new"}}},
		{"a type of the file beside a glob from outside the repository", inOneFile("struct Inner;\nimpl Inner { fn go(&self) {} }\nstruct Line { inner: Inner }\nimpl Line { fn width(&self) {} }\n" +
			"mod tests { use super::*; use proptest::prelude::*; impl Line { fn extra(&self) { self.width(); } } fn t(l: &Line) { l.extra(); l.inner.go(); } }\n"),
			map[string][]string{"src/lib.rs:tests::Line.extra": {"src/lib.rs:Line.width"}, "src/lib.rs:tests::t": {"src/lib.rs:Inner.go", "src/lib.rs:tests::Line.extra"}}},
		{"a type and a function of two globs", inLib(map[string]string{
			"src/util.rs":  "pub fn T() {}\n",
			"src/other.rs": "pub struct T;\nimpl T { pub fn go(&self) {} }\n",
			"src/lib.rs":   "use crate::util::*;\nuse crate::other::*;\nfn run(t: &T) { t.go(); }\n",
		}), map[string][]string{run: {"src/other.rs:T.go"}}},
		{"a re-export of a module of the file", inLib(map[string]string{
			"src/util.rs": utilHelper,
			"src/lib.rs":  "mod util;\nmod a { pub use crate::util::helper; }\nfn run() { a::helper(); }\n",
		}), map[string][]string{run: {helper}}},
		{"a module that a glob of another file gives", inLib(map[string]string{
			"src/a/b.rs": "pub fn f() {}\n",
			"src/a.rs":   "pub mod b;\npub fn g() {}\n",
			"src/lib.rs": "mod a;\nuse crate::a::*;\nfn run() { b::f(); }\nfn ok() { g(); }\n",
		}), map[string][]string{"src/lib.rs:ok": {"src/a.rs:g"}}},
		{"a glob of a module that re-exports", inLib(map[string]string{
			"src/util.rs": utilHelper,
			"src/pre.rs":  "pub use crate::util::helper;\npub fn g() {}\n",
			"src/lib.rs":  "use crate::pre::*;\nfn run() { helper(); }\nfn ok() { g(); }\n",
		}), map[string][]string{"src/lib.rs:ok": {"src/pre.rs:g"}}},
	})

	// The two copies have one name, so this case compares lines.
	t.Run("two conditional copies of one function", func(t *testing.T) {
		g := indexTree(t, inLib(map[string]string{
			"src/util.rs": "#[cfg(unix)]\npub fn helper() {}\n#[cfg(windows)]\npub fn helper() {}\n",
			"src/lib.rs":  "use crate::util::*;\nfn run() { helper(); }\n",
		}))
		byID := g.byID()
		var got []string
		for _, e := range g.edges {
			if e.Kind == goextract.RefKindCalls {
				got = append(got, fmt.Sprintf("%s -> %s:%d", byID[e.Source].GetName(), byID[e.Target].GetFilePath(), byID[e.Target].GetStartLine()))
			}
		}
		if want := []string{"run -> src/util.rs:2"}; !slices.Equal(got, want) {
			t.Errorf("calls %q, want %q", got, want)
		}
	})
}
