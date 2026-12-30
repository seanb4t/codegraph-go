package rustextract

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	tree_sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/seanb4t/codegraph-go/internal/indexer/nodeid"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// everyUse holds each form of a use declaration.
const everyUse = `use std::fmt;
use crate::a::{b, c::{d, e as f}, g::*, self};
use h as i;
use j::k as _;
pub use l::m;
use n::{self as o};
use super::p;
use self::q::r;
use s::*;
use ::t::u;
use {v, w::x};
use y;
`

// TestRustNames checks the names that the scope of a file has: the modules
// and crates that it declares or a `self` in a list gives, the leaves of
// its use declarations, and the full path of each. The path "" is a name
// with no path.
func TestRustNames(t *testing.T) {
	type slots = map[string]string
	for _, tc := range []struct {
		name, key, src  string
		modules, leaves slots
	}{
		{"a plain use", "k::m", "use a::b;", slots{}, slots{"b": "a::b"}},
		{"a list", "k::m", "use a::{b, c};", slots{}, slots{"b": "a::b", "c": "a::c"}},
		{"a list in a list", "k::m", "use a::{b::{c, d}, e};", slots{}, slots{"c": "a::b::c", "d": "a::b::d", "e": "a::e"}},
		{"as", "k::m", "use a::b as c;", slots{}, slots{"c": "a::b"}},
		{"self in a list", "k::m", "use a::b::{self, c};", slots{"b": "a::b"}, slots{"c": "a::b::c"}},
		{"self in a list with as", "k::m", "use a::b::{self as c};", slots{"c": "a::b"}, slots{}},
		{"a glob", "k::m", "use a::*; use b::{c::*}; use d::e;", slots{}, slots{"e": "d::e"}},
		{"as _", "k::m", "use a::B as _; use d::e;", slots{}, slots{"e": "d::e"}},
		{"pub use", "k::m", "pub use a::b;", slots{}, slots{"b": "a::b"}},
		{"extern crate", "k::m", "extern crate a;", slots{"a": "a"}, slots{}},
		{"extern crate with as", "k::m", "extern crate a as b; use b::c;", slots{"b": "a"}, slots{"c": "a::c"}},
		{"a child module", "k::m", "mod x;", slots{"x": "k::m::x"}, slots{}},
		{"an inline module", "k::m", "mod x { pub fn f() {} } use x::f; use a::b;", slots{"x": "k::m::x"}, slots{"f": "self::x::f", "b": "a::b"}},
		{"a module through an inline one", "k::m", "mod x { pub mod a { } } use x::a; use a::b;", slots{"x": "k::m::x"}, slots{"a": "k::m::x::a", "b": "self::x::a::b"}},
		{"a module and its function", "k::m", "use a::parse::{self, parse};", slots{"parse": "a::parse"}, slots{"parse": "a::parse::parse"}},
		{"a child module and its function", "k", "mod walk; pub use walk::walk;", slots{"walk": "k::walk"}, slots{"walk": "k::walk::walk"}},
		{"a child module after the use", "k", "use walk::go; mod walk;", slots{"walk": "k::walk"}, slots{"go": "k::walk::go"}},
		{"two leaves with one name", "k::m", "use a::c; use b::c;", slots{}, slots{"c": "a::c"}},
		{"crate", "k/tests::m::n", "use crate::a::b;", slots{}, slots{"b": "k/tests::a::b"}},
		{"self", "k::m", "use self::a::b;", slots{}, slots{"b": "k::m::a::b"}},
		{"super", "k::m::n", "use super::a;", slots{}, slots{"a": "k::m::a"}},
		{"super twice", "k::m::n", "use super::super::a;", slots{}, slots{"a": "k::a"}},
		{"super in a root file", "k", "use super::a; use super::b::{self}; use d::c;", slots{"a": "", "b": ""}, slots{"c": "d::c"}},
		{"a path from the crate list", "k::m", "mod a; use ::a::b;", slots{"a": "k::m::a"}, slots{"b": "a::b"}},
		{"a list from the crate list", "k::m", "mod a; use ::{a::b, c::{d}};", slots{"a": "k::m::a"}, slots{"b": "a::b", "d": "c::d"}},
		{"a first name of another use", "k::m", "use a::b; use crate::a;", slots{}, slots{"a": "k::a", "b": "k::a::b"}},
		{"a first name that is a crate and its item", "k::m", "use a::{a, b};", slots{}, slots{"a": "a::a", "b": "a::b"}},
		{"a module that as renames", "k", "mod a; use a as b; use b::c;", slots{"a": "k::a"}, slots{"b": "k::a", "c": "k::a::c"}},
		{"a crate that as renames", "k::m", "use a as b; use b::c::d;", slots{}, slots{"b": "a", "d": "a::c::d"}},
		{"a path with no name", "k::m", "use $x as y; use $a::b as c; use d::e;", slots{"y": "", "c": ""}, slots{"e": "d::e"}},
		{"a chain of other uses", "k::m", "use c::d; use b::c; use a::b;", slots{}, slots{"b": "a::b", "c": "a::b::c", "d": "a::b::c::d"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tree, err := newTestParser(t).Parse([]byte(tc.src), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer tree.Close()
			root := tree.Inner().(*tree_sitter.Tree).RootNode()
			s := newScopes(nodeid.NewAllocator("src/m.rs"), tc.key, "src/m.rs", root, []byte(tc.src))[0]
			modules, leaves := slots{}, slots{}
			for name, path := range s.modules {
				modules[name] = path
			}
			for name, child := range s.children {
				modules[name] = child.key
			}
			for name := range s.imported {
				for _, i := range s.imported[name] {
					p := s.leafPlace(i, typeNames)
					path := p.text()
					if p.kind == modulePlace {
						path = p.scope.key
					}
					into := leaves
					if s.leaves[i].self || path == "" {
						into = modules
					}
					if _, ok := into[name]; !ok {
						into[name] = path
					}
				}
			}
			if diff := cmp.Diff(tc.modules, modules); diff != "" {
				t.Errorf("module slots (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tc.leaves, leaves); diff != "" {
				t.Errorf("leaf slots (-want +got):\n%s", diff)
			}
		})
	}

	t.Run("the imports references", func(t *testing.T) {
		result, err := Extract(newTestParser(t), "k::m", "src/m.rs", []byte(everyUse))
		if err != nil || result.Err != nil {
			t.Fatalf("Extract: %v / %v", err, result.Err)
		}
		type ref struct {
			Name string
			Line int32
		}
		var got []ref
		for _, r := range result.Unresolved {
			if r.Kind == goextract.RefKindImports {
				got = append(got, ref{r.Name, r.Line})
			}
		}
		want := []ref{
			{"std::fmt", 1},
			{"crate::a::b", 2}, {"crate::a::c::d", 2}, {"crate::a::c::e", 2}, {"crate::a::g", 2}, {"crate::a::self", 2},
			{"h", 3}, {"j::k", 4}, {"l::m", 5}, {"n::self", 6}, {"super::p", 7}, {"self::q::r", 8},
			{"s", 9}, {"::t::u", 10}, {"v", 11}, {"w::x", 11}, {"y", 12},
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("imports references (-want +got):\n%s", diff)
		}
	})
}

// TestRustReferencePaths checks the reference that each form of a path
// gives. Each source has one call of the name `target`, or an impl block
// with the trait `target`. The file is the module k::m. The alias of a
// module that the file declares inside itself starts with `self::`.
func TestRustReferencePaths(t *testing.T) {
	type ref struct{ Alias, Receiver, Name string }
	local, unknown := goextract.LocalAlias, goextract.UnknownAlias
	for _, tc := range []struct {
		name, src string
		want      ref
	}{
		// A bare call.
		{"an imported function", "use a::target; fn f() { target(); }", ref{"a", "", "target"}},
		{"a renamed function", "use a::b::target as g; fn f() { g(); }", ref{"a::b", "", "target"}},
		{"a function of a crate path", "use crate::target; fn f() { target(); }", ref{"k", "", "target"}},
		{"a function of the file", "fn f() { target(); }", ref{"", "", "target"}},
		{"a function of the file and a macro with its name", "use a::target; fn target() {} fn f() { target(); }", ref{"", "", "target"}},
		{"a tuple struct of the file and a derive macro with its name", "use a::target; struct target(u8); fn f() { target(1); }", ref{"", "", "target"}},
		{"an imported function and a struct with fields", "use a::target; struct target { n: u8 } fn f() { target(1); }", ref{"a", "", "target"}},
		{"a crate with the name of the call", "use target; fn f() { target(); }", ref{"", "", "target"}},
		{"a body import", "use a::target; fn f() { use b::target; target(); }", ref{unknown("use_declaration"), "", "target"}},
		{"a tuple struct of the body", "use a::target; fn f() { struct target(u8); target(1); }", ref{unknown("use_declaration"), "", "target"}},
		{"a name of a parameter", "use a::target; fn f(target: fn()) { target(); }", ref{"", "", "target"}},
		{"a name of a let", "use a::target; fn f() { let target = g; target(); }", ref{"", "", "target"}},
		{"a name of a let mut", "use a::target; fn f() { let mut target = g; target(); }", ref{"", "", "target"}},
		{"a name of a tuple pattern", "use a::target; fn f() { let (target, n) = g; target(); }", ref{"", "", "target"}},
		{"a name of a struct pattern", "use a::target; fn f() { let S { target, .. } = g; target(); }", ref{"", "", "target"}},
		{"a name of an if let", "use a::target; fn f() { if let Some(target) = g { target(); } }", ref{"", "", "target"}},
		{"a name of a while let", "use a::target; fn f() { while let Some(&target) = g { target(); } }", ref{"", "", "target"}},
		{"a name of a match arm", "use a::target; fn f() { match g { S { x: target } if ok => target(), _ => {} } }", ref{"", "", "target"}},
		{"a name of a for", "use a::target; fn f() { for (i, target) in g { target(); } }", ref{"", "", "target"}},
		{"a name of a closure parameter", "use a::target; fn f() { g(|target| target()); }", ref{"", "", "target"}},
		{"a name of a nested function", "use a::target; fn f() { fn target() {} target(); }", ref{"", "", "target"}},
		{"a path in a pattern binds no name", "use a::target; fn f() { match g { b::target => target(), _ => {} } }", ref{"a", "", "target"}},
		{"the type in a pattern binds no name", "use a::target; fn f() { if let target(x) = target() {} }", ref{"a", "", "target"}},
		{"the guard of an arm binds no name", "use a::target; fn f() { match g { _ if target() => {} } }", ref{"a", "", "target"}},

		{"a raw name below a raw module", "use a::r#type::target; fn f() { target(); }", ref{"a::type", "", "target"}},

		// A path call.
		{"an imported module", "use a::b; fn f() { b::target(); }", ref{"a::b", "a::b", "target"}},
		{"a module below an imported one", "use a::b; fn f() { b::c::target(); }", ref{"a::b::c", "a::b::c", "target"}},
		{"a child module", "mod b; fn f() { b::target(); }", ref{"k::m::b", "k::m::b", "target"}},
		{"a module before a function of its name", "use a::b::{self, b}; fn f() { b::target(); }", ref{"a::b", "a::b", "target"}},
		{"a path from the crate", "fn f() { crate::b::target(); }", ref{"k::b", "k::b", "target"}},
		{"a path from super", "fn f() { super::b::target(); }", ref{"k::b", "k::b", "target"}},
		{"crate alone", "fn f() { crate::target(); }", ref{"k", "", "target"}},
		{"self alone", "fn f() { self::target(); }", ref{"k::m", "", "target"}},
		{"a function of the file through self", "fn target() {} fn f() { self::target(); }", ref{"", "", "target"}},
		{"a function of the file through crate below the root", "fn target() {} fn f() { crate::target(); }", ref{"k", "", "target"}},
		{"a module with the name of a function of the file", "use a::b; fn b() {} fn f() { b::target(); }", ref{"a::b", "a::b", "target"}},
		{"super alone", "fn f() { super::target(); }", ref{"k", "", "target"}},
		{"more super than names", "fn f() { super::super::target(); }", ref{unknown("scoped_identifier"), "", "target"}},
		{"the name of a crate", "fn f() { a::b::target(); }", ref{"a::b", "a::b", "target"}},
		{"a crate in place of a module of that name", "mod a; fn f() { ::a::target(); }", ref{"a", "a", "target"}},
		{"a raw module", "mod r#type; fn f() { r#type::target(); }", ref{"k::m::type", "k::m::r#type", "target"}},
		{"a raw module in a path", "fn f() { crate::r#type::B::target(); }", ref{"k::type::B", "k::type::B", "target"}},
		{"a raw type of a module", "use a::r#type; fn f() { r#type::target(); }", ref{"a::type", "a::r#type", "target"}},
		{"a crate of the body", "fn f() { extern crate a as b; b::target(); }", ref{unknown("identifier"), "", "target"}},
		{"a module through an inline one", "mod x { pub mod a { } } use x::a; fn f() { a::target(); }", ref{"self::x::a", "", "target"}},
		{"another name for the crate of the file", "extern crate self as c; fn f() { c::b::target(); }", ref{"k::b", "k::b", "target"}},
		{"a variable with the name of the module", "mod b; fn f() { let b = b::target(); }", ref{"k::m::b", "k::m::b", "target"}},
		{"a module of a body import", "fn f() { use a::b; b::target(); }", ref{unknown("identifier"), "", "target"}},
		{"a type of the body", "use a::B; fn f() { struct B; B::target(); }", ref{unknown("identifier"), "", "target"}},
		{"an enum of the body", "use a::B; fn f() { enum B { C } B::target(); }", ref{unknown("identifier"), "", "target"}},
		{"a union of the body", "use a::B; fn f() { union B { n: u8 } B::target(); }", ref{unknown("identifier"), "", "target"}},
		{"a trait of the body", "use a::B; fn f() { trait B {} B::target(); }", ref{unknown("identifier"), "", "target"}},
		{"a type alias of the body", "use a::B; fn f() { type B = u8; B::target(); }", ref{unknown("identifier"), "", "target"}},
		{"a module of the body", "use a::b; fn f() { mod b { } b::target(); }", ref{unknown("identifier"), "", "target"}},
		{"an inline module", "mod b { } fn f() { b::target(); }", ref{"self::b", "", "target"}},
		{"a module below an inline one", "mod b { } fn f() { b::c::target(); }", ref{"self::b::c", "self::b::c", "target"}},
		{"a type of the file", "struct B; fn f() { B::target(); }", ref{"B", "B", "target"}},
		{"an enum of the file and a derive macro with its name", "use a::B; enum B { C } fn f() { B::target(); }", ref{"B", "B", "target"}},
		{"Self", "struct B; impl B { fn f() { Self::target(); } }", ref{"", "B", "target"}},
		{"type arguments", "use a::B; fn f() { B::<u8>::target(); }", ref{unknown("generic_type"), "", "target"}},
		{"angle brackets", "use a::B; fn f() { <B as C>::target(); }", ref{unknown("bracketed_type"), "", "target"}},

		// The type of a declared name.
		{"a parameter", "use a::Line; fn f(l: Line) { l.target(); }", ref{"", "a::Line", "target"}},
		{"a parameter of a renamed type", "use a::Line as L; fn f(l: &L) { l.target(); }", ref{"", "a::Line", "target"}},
		{"a parameter with a lifetime", "use a::Line; fn f<'a>(l: &'a Line) { l.target(); }", ref{"", "a::Line", "target"}},
		{"a parameter with a lifetime and mut", "use a::Line; fn f<'a>(l: &'a mut Line) { l.target(); }", ref{"", "a::Line", "target"}},
		{"a parameter with a path", "use a::b; fn f(l: b::Line) { l.target(); }", ref{"", "a::b::Line", "target"}},
		{"a parameter with type arguments", "use a::Line; fn f(l: Line<u8>) { l.target(); }", ref{"", "a::Line<u8>", "target"}},
		{"a parameter through an inline module", "mod b { } fn f(l: b::Line) { l.target(); }", ref{"", "self::b::Line", "target"}},
		{"a parameter with angle brackets", "struct Out; fn f(l: <B as C>::Out) { l.target(); }", ref{local("l"), "", "target"}},
		{"a parameter of a type of the file and a derive macro with its name", "use a::Line; struct Line; fn f(l: &Line) { l.target(); }", ref{"", "Line", "target"}},
		{"a let", "use a::Line; fn f() { let l: Line = g(); l.target(); }", ref{"", "a::Line", "target"}},
		{"a closure parameter", "use a::Line; fn f() { g(|l: &Line| l.target()); }", ref{"", "a::Line", "target"}},
		{"a struct expression", "use a::Line; fn f() { let l = Line { n: 1 }; l.target(); }", ref{"", "a::Line", "target"}},
		{"a struct expression with a path", "fn f() { let l = crate::b::Line { n: 1 }; l.target(); }", ref{"", "k::b::Line", "target"}},
		{"a struct field", "use a::Line; struct P { l: Line } impl P { fn f(&self) { self.l.target(); } }", ref{"", "a::Line", "target"}},
		{"a field of a tuple struct", "use a::Line; struct P(u8, pub Line); impl P { fn f(&self) { self.1.target(); } }", ref{"", "a::Line", "target"}},
		{"a struct field and a parameter with one name", "use a::Line; struct P { l: Line } impl P { fn f(&self, l: &Other) { self.l.target(); } }", ref{"", "a::Line", "target"}},
		{"a bound name with the name of a field", "use a::Line; struct P { l: Line } impl P { fn f(&self) { if let Some(l) = g { l.target(); } } }", ref{local("l"), "", "target"}},
		{"a field of a parameter", "use a::Line; struct P { l: Line } fn f(p: &P) { p.l.target(); }", ref{"", "a::Line", "target"}},
		{"a field of a field", "use a::Line; struct P { l: Line } struct Q<T> { p: P } impl Q<u8> { fn f(&self) { self.p.l.target(); } }", ref{"", "a::Line", "target"}},
		{"a field of a value of the type Self", "use a::Line; struct P { l: Line } impl P { fn f(&self, p: &Self) { p.l.target(); } }", ref{"", "a::Line", "target"}},
		{"a field of a type with the path of the file", "use a::Line; struct P { l: Line } fn f(p: &self::P) { p.l.target(); }", ref{"", "a::Line", "target"}},
		{"a field of a type of another module", "use a::Line; struct P { l: Line } fn f(p: &b::P) { p.l.target(); }", ref{unknown("field_expression"), "", "target"}},
		{"self of a type of another module", "struct P; impl T for b::P { fn f(&self) { self.target(); } }", ref{local("self"), "", "target"}},
		{"self of a type of an inline module", "mod b { } struct P; impl T for b::P { fn f(&self) { self.target(); } }", ref{"", "self::b::P", "target"}},
		{"self of a type with the path of the file", "struct P; impl self::P { fn f(&self) { self.target(); } }", ref{"", "P", "target"}},
		{"a field of a struct of the body", "use a::Line; struct P { l: Line } fn f() { struct P { l: u8 } let p = P { l: 1 }; p.l.target(); }", ref{unknown("field_expression"), "", "target"}},
		{"a parameter of a nested function", "use a::Line; fn f(l: u8) { fn g(l: &Line) { l.target(); } }", ref{"", "a::Line", "target"}},
		{"a method of a type of the body", "struct P { l: Line } fn f() { struct P { l: u8 } impl P { fn g(&self) { self.l.target(); } } }", ref{unknown("field_expression"), "", "target"}},
		{"a type of the body import", "use a::Line; fn f() { use b::Line; let l: Line = g(); l.target(); }", ref{local("l"), "", "target"}},
		{"a type of one name that the file does not import", "fn f(l: &Line) { l.target(); }", ref{"", "Line", "target"}},

		// The receiver of a method call is never a module.
		{"a bound name with the name of a crate", "fn f() { a::g(); if let Some(a) = g { a.target(); } }", ref{local("a"), "", "target"}},
		{"an imported unit struct", "use a::Line; fn f() { Line.target(); }", ref{"", "a::Line", "target"}},
		{"an imported unit struct below a raw module", "use a::r#type::Line; fn f() { Line.target(); }", ref{"", "a::type::Line", "target"}},

		// The trait of an impl block.
		{"an imported trait", "use a::target; struct S; impl target for S {}", ref{"a", "", "target"}},
		{"a renamed trait", "use a::target as T; struct S; impl T<u8> for S {}", ref{"a", "", "target"}},
		{"a trait with a raw name", "use a::b::r#target as T; struct S; impl T for S {}", ref{"a::b", "", "r#target"}},
		{"a trait with a path", "use a::b; struct S; impl b::target for S {}", ref{"a::b", "", "target"}},
		{"a trait of the file", "struct S; impl target for S {}", ref{"", "", "target"}},
		{"a trait of an inline module", "mod b { } struct S; impl b::target for S {}", ref{"self::b", "", "target"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := Extract(newTestParser(t), "k::m", "src/m.rs", []byte(tc.src))
			if err != nil || result.Err != nil {
				t.Fatalf("Extract: %v / %v", err, result.Err)
			}
			if result.SyntaxErrors {
				t.Fatalf("the source of the case has a syntax error")
			}
			var got []ref
			for _, r := range result.Unresolved {
				if (r.Kind == goextract.RefKindCalls || r.Kind == goextract.RefKindEmbeds) && strings.TrimPrefix(r.Name, "r#") == "target" {
					got = append(got, ref{r.PkgAlias, r.ReceiverType, r.Name})
				}
			}
			if diff := cmp.Diff([]ref{tc.want}, got); diff != "" {
				t.Errorf("references (-want +got):\n%s", diff)
			}
			for alias, module := range result.Imports {
				if alias != module {
					t.Errorf("Imports[%q] = %q, want the alias itself", alias, module)
				}
			}
			if a := tc.want.Alias; a != "" && a[0] != '<' && result.Imports[a] != a {
				t.Errorf("Imports has no entry for %q: %v", a, result.Imports)
			}
		})
	}
}

// TestRootPaths checks which paths `crate` and a child module have in a
// file, and whether the file is a root file.
func TestRootPaths(t *testing.T) {
	for _, tc := range []struct {
		file, key, crate, base string
		root                   bool
	}{
		{"src/lib.rs", "k", "k", "k", true},
		{"src/a/b.rs", "k::a::b", "k", "k::a::b", false},
		{"src/tests/a.rs", "k::tests::a", "k", "k::tests::a", false},
		{"cli/main.rs", "k/cli", "k/cli", "k/cli", true},
		{"cli/flags.rs", "k/cli::flags", "k/cli", "k/cli::flags", false},
		{"tests/a.rs", "k/tests::a", "k/tests", "k/tests", true},
		{"src/bin/a.rs", "k/src/bin::a", "k/src/bin", "k/src/bin", true},
		{"tests/a/mod.rs", "k/tests::a", "k/tests", "k/tests::a", false},
		{"tests/a/main.rs", "k/tests::a::main", "k/tests::a", "k/tests::a", true},
		{"tests/a/b.rs", "k/tests::a::b", "k/tests", "k/tests::a::b", false},
		{"tests/a/b/main.rs", "k/tests::a::b::main", "k/tests", "k/tests::a::b::main", false},
		{"scripts/a.rs", "scripts/a.rs", "scripts/a.rs", "scripts/a.rs", true},
	} {
		t.Run(tc.file, func(t *testing.T) {
			crate, base, root := rootPaths(tc.key, tc.file)
			if crate != tc.crate || base != tc.base || root != tc.root {
				t.Errorf("rootPaths = %q, %q, %v, want %q, %q, %v", crate, base, root, tc.crate, tc.base, tc.root)
			}
		})
	}
}
