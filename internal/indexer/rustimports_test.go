package indexer

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/indexer/nodeid"
)

// rustCase is a tree of Rust files and each edge of one kind that its
// graph must have, from "file:name" to "file:name". A case names every
// edge, so an edge that it does not expect fails it.
type rustCase struct {
	name  string
	files map[string]string
	want  map[string][]string
}

// libManifest is the manifest of the package mylib, and printerManifest
// the manifest of the package grep-printer.
const (
	libManifest     = "[package]\nname = \"mylib\"\n"
	printerManifest = "[package]\nname = \"grep-printer\"\n"
	coreManifest    = "[package]\nname = \"core-app\"\n"
	utilHelper      = "pub fn helper() {}\n"
	textLine        = "pub struct Line;\nimpl Line {\n    pub fn new() -> Line { Line }\n    pub fn width(&self) {}\n}\n"
)

// inLib returns files with the manifest of mylib at the root.
func inLib(files map[string]string) map[string]string {
	return with(files, "Cargo.toml", libManifest)
}

// edgesByName maps the qualified source of each edge of kind to its
// targets, sorted, each as "file:name", or as "file:module::name" for a
// declaration in an inline module.
func edgesByName(g *overloadGraph, kind string) map[string][]string {
	byID := g.byID()
	label := func(id string) string {
		n := byID[id]
		if n == nil {
			return "no node " + id
		}
		return n.FilePath + ":" + nodeid.ScopedName(n.Module, n.QualifiedName)
	}
	out := map[string][]string{}
	for _, e := range g.edges {
		if e.Kind == kind {
			out[label(e.Source)] = append(out[label(e.Source)], label(e.Target))
		}
	}
	for _, targets := range out {
		slices.Sort(targets)
	}
	return out
}

func runRustCases(t *testing.T, kind string, cases []rustCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if diff := cmp.Diff(tc.want, edgesByName(indexTree(t, tc.files), kind)); diff != "" {
				t.Errorf("%s edges (-want +got):\n%s", kind, diff)
			}
		})
	}
}

// TestRustImportedFunctionCalls checks the call of a function that a use
// declaration imports. In each case where a name of `run` hides the
// import, `other` calls the import with no such name.
func TestRustImportedFunctionCalls(t *testing.T) {
	hidden := func(run string) map[string]string {
		return inLib(map[string]string{
			"src/util.rs": utilHelper,
			"src/lib.rs":  "use crate::util::helper;\n" + run + "\nfn other() { helper(); }\n",
		})
	}
	onlyOther := map[string][]string{"src/lib.rs:other": {"src/util.rs:helper"}}
	runRustCases(t, goextract.RefKindCalls, []rustCase{
		{"a name in a list", inLib(map[string]string{
			"src/util.rs": "pub fn helper() {}\npub fn other() {}\n",
			"src/lib.rs":  "use crate::util::{helper, other};\nfn run() { helper(); other(); }\n",
		}), map[string][]string{"src/lib.rs:run": {"src/util.rs:helper", "src/util.rs:other"}}},
		{"a name that as renames", inLib(map[string]string{
			"src/util.rs": utilHelper,
			"src/lib.rs":  "use crate::util::helper as h;\nfn run() { h(); }\n",
		}), map[string][]string{"src/lib.rs:run": {"src/util.rs:helper"}}},
		{"a path that starts with self", inLib(map[string]string{
			"src/a/b.rs":   "pub fn f() {}\n",
			"src/a/mod.rs": "use self::b::f;\nfn run() { f(); }\n",
		}), map[string][]string{"src/a/mod.rs:run": {"src/a/b.rs:f"}}},
		{"a path that starts with super", inLib(map[string]string{
			"src/a.rs":   utilHelper,
			"src/a/b.rs": "use super::helper;\nfn run() { helper(); }\n",
		}), map[string][]string{"src/a/b.rs:run": {"src/a.rs:helper"}}},
		{"a local with the name of an import", hidden("fn run() { let helper = |x: u8| x; helper(1); }"), onlyOther},
		{"a name that an if let binds", hidden("fn run(cb: Option<fn(u8)>) { if let Some(helper) = cb { helper(1); } }"), onlyOther},
		{"a name that a tuple pattern binds", hidden("fn run(pair: (fn(u8), u8)) { let (helper, n) = pair; helper(n); }"), onlyOther},
		{"a constant with the name of an imported type", inLib(map[string]string{
			"src/a.rs":   "pub struct S { pub n: u8 }\n",
			"src/lib.rs": "use crate::a::S;\nconst S: fn() = other;\nfn other() {}\nfn run() { S(); other(); }\n",
		}), map[string][]string{"src/lib.rs:run": {"src/lib.rs:other"}}},
		{"a module that as renames, with the name of a crate", map[string]string{
			"Cargo.toml":          "[package]\nname = \"mylib\"\n",
			"crates/b/Cargo.toml": "[package]\nname = \"b\"\n",
			"crates/b/src/lib.rs": "pub fn target() {}\n",
			"src/a.rs":            "pub fn target() {}\n",
			"src/lib.rs":          "mod a;\nuse a as b;\nuse b::target;\nfn run() { target(); }\n",
		}, map[string][]string{"src/lib.rs:run": {"src/a.rs:target"}}},
		{"a nested function with the name of an import", hidden("fn run() { fn helper() {} helper(); }"), onlyOther},
	})
}

func TestRustImportedModuleAndTypeCalls(t *testing.T) {
	runRustCases(t, goextract.RefKindCalls, []rustCase{
		{"a call through a module", inLib(map[string]string{
			"src/util.rs": utilHelper,
			"src/lib.rs":  "use crate::util;\nfn run() { util::helper(); }\n",
		}), map[string][]string{"src/lib.rs:run": {"src/util.rs:helper"}}},
		{"a call through a module of an imported module", inLib(map[string]string{
			"src/a/b.rs": "pub fn f() {}\n",
			"src/lib.rs": "use crate::a;\nfn run() { a::b::f(); }\n",
		}), map[string][]string{"src/lib.rs:run": {"src/a/b.rs:f"}}},
		{"a call through a type", inLib(map[string]string{
			"src/text.rs": textLine,
			"src/lib.rs":  "use crate::text::Line;\nfn run() { Line::new(); }\n",
		}), map[string][]string{"src/lib.rs:run": {"src/text.rs:Line.new"}}},
		{"a call through a type that as renames", inLib(map[string]string{
			"src/text.rs": textLine,
			"src/lib.rs":  "use crate::text::Line as L;\nfn run() { L::new(); }\n",
		}), map[string][]string{"src/lib.rs:run": {"src/text.rs:Line.new"}}},
		{"a list that imports the module itself", inLib(map[string]string{
			"src/text.rs": "pub fn width() {}\n",
			"src/lib.rs":  "use crate::text::{self};\nfn run() { text::width(); }\n",
		}), map[string][]string{"src/lib.rs:run": {"src/text.rs:width"}}},
		{"a module that the file declares", inLib(map[string]string{
			"src/flags.rs": "pub fn parse() {}\n",
			"src/lib.rs":   "mod flags;\nfn run() { flags::parse(); }\n",
		}), map[string][]string{"src/lib.rs:run": {"src/flags.rs:parse"}}},
		{"a module and a function with one name", inLib(map[string]string{
			"src/parse.rs": "pub fn parse() {}\npub fn other() {}\n",
			"src/lib.rs":   "use crate::parse::{self, parse};\nfn run() { parse(); parse::other(); }\n",
		}), map[string][]string{"src/lib.rs:run": {"src/parse.rs:other", "src/parse.rs:parse"}}},
		{"a child module and its function with one name", inLib(map[string]string{
			"src/walk.rs": "pub fn walk() {}\n",
			"src/lib.rs":  "mod walk;\npub use walk::walk;\nfn run() { walk(); }\n",
		}), map[string][]string{"src/lib.rs:run": {"src/walk.rs:walk"}}},
		{"a variable with the name of a module", inLib(map[string]string{
			"src/flags.rs": "pub fn parse() -> u8 { 1 }\n",
			"src/lib.rs":   "mod flags;\nfn run() { let flags = flags::parse(); }\n",
		}), map[string][]string{"src/lib.rs:run": {"src/flags.rs:parse"}}},
		{"a crate with another name", map[string]string{
			"crates/printer/Cargo.toml":  printerManifest,
			"crates/printer/src/util.rs": "pub fn trim() {}\n",
			"crates/core/Cargo.toml":     coreManifest,
			"crates/core/src/main.rs":    "extern crate grep_printer as printer;\nfn run() { printer::util::trim(); }\n",
		}, map[string][]string{"crates/core/src/main.rs:run": {"crates/printer/src/util.rs:trim"}}},
		{"a module with a method of that name", inLib(map[string]string{
			"src/util.rs": "pub struct T;\nimpl T { pub fn helper(&self) {} }\n",
			"src/lib.rs":  "use crate::util;\nuse crate::util::T;\nfn run() { util::helper(); }\nfn other(t: &T) { T::helper(t); }\n",
		}), map[string][]string{"src/lib.rs:other": {"src/util.rs:T.helper"}}},
	})
}

func TestRustPathCalls(t *testing.T) {
	runRustCases(t, goextract.RefKindCalls, []rustCase{
		{"a path from the crate root", inLib(map[string]string{
			"src/util.rs": utilHelper,
			"src/lib.rs":  "fn run() { crate::util::helper(); }\n",
		}), map[string][]string{"src/lib.rs:run": {"src/util.rs:helper"}}},
		{"a path from the parent module", inLib(map[string]string{
			"src/a.rs":   utilHelper,
			"src/a/b.rs": "fn run() { super::helper(); }\n",
		}), map[string][]string{"src/a/b.rs:run": {"src/a.rs:helper"}}},
		{"the name of a crate with no use declaration", inLib(map[string]string{
			"src/lib.rs": "pub fn run() {}\n",
			"tests/t.rs": "fn check() { mylib::run(); }\n",
		}), map[string][]string{"tests/t.rs:check": {"src/lib.rs:run"}}},
		{"a method of a type at a path", inLib(map[string]string{
			"src/text.rs": textLine,
			"src/lib.rs":  "fn run() { crate::text::Line::new(); }\n",
		}), map[string][]string{"src/lib.rs:run": {"src/text.rs:Line.new"}}},
		{"a path call with the name of the calling method", inLib(map[string]string{
			"src/lib.rs":   "pub fn from_str() {}\n",
			"src/value.rs": "pub struct Value;\nimpl Value { pub fn from_str() { crate::from_str(); } }\n",
		}), map[string][]string{"src/value.rs:Value.from_str": {"src/lib.rs:from_str"}}},
		{"a path that names nothing", inLib(map[string]string{
			"src/lib.rs": "fn helper() {}\nfn run() { crate::missing::helper(); }\nfn other() { crate::helper(); }\n",
		}), map[string][]string{"src/lib.rs:other": {"src/lib.rs:helper"}}},
		{"a full path to a module with a method of that name", inLib(map[string]string{
			"src/util.rs": "pub struct T;\nimpl T { pub fn helper() {} }\n",
			"src/lib.rs":  "fn run() { crate::util::helper(); }\nfn other() { crate::util::T::helper(); }\n",
		}), map[string][]string{"src/lib.rs:other": {"src/util.rs:T.helper"}}},
		{"a module with a raw name", inLib(map[string]string{
			"src/type.rs": utilHelper,
			"src/lib.rs":  "mod r#type;\nfn run() { r#type::helper(); }\nfn other() { crate::r#type::helper(); }\n",
		}), map[string][]string{"src/lib.rs:run": {"src/type.rs:helper"}, "src/lib.rs:other": {"src/type.rs:helper"}}},
		{"a type with a raw name", inLib(map[string]string{
			"src/text.rs": "pub struct r#type;\nimpl r#type { pub fn make() {} }\n",
			"src/lib.rs":  "use crate::text::r#type;\nfn run() { r#type::make(); }\nfn other() { crate::text::r#type::make(); }\n",
		}), map[string][]string{"src/lib.rs:run": {"src/text.rs:r#type.make"}, "src/lib.rs:other": {"src/text.rs:r#type.make"}}},
		{"a path to a function of the calling file", inLib(map[string]string{
			"src/lib.rs":  "pub fn run() {}\n",
			"src/main.rs": "fn run() {}\nfn own() { crate::run(); }\nfn main() { self::run(); }\n",
			"src/a.rs":    "fn below() { crate::a::run(); }\nfn run() {}\n",
		}), map[string][]string{"src/main.rs:own": {"src/main.rs:run"}, "src/main.rs:main": {"src/main.rs:run"}, "src/a.rs:below": {"src/a.rs:run"}}},
		{"a type with the name of the crate", inLib(map[string]string{
			"src/lib.rs": "struct mylib;\nimpl mylib { fn new() {} }\nfn run() { crate::new(); }\nfn other() { mylib::new(); }\n",
		}), map[string][]string{"src/lib.rs:other": {"src/lib.rs:mylib.new"}}},
	})
}

func TestRustImportedTypes(t *testing.T) {
	showWidth := map[string][]string{"src/lib.rs:show": {"src/text.rs:Line.width"}}
	withText := func(lib string) map[string]string {
		return inLib(map[string]string{"src/text.rs": textLine, "src/lib.rs": lib})
	}
	runRustCases(t, goextract.RefKindCalls, []rustCase{
		{"a parameter of an imported type", withText("use crate::text::Line;\nfn show(l: &Line) { l.width(); }\n"), showWidth},
		{"a parameter of a type that as renames", withText("use crate::text::Line as L;\nfn show(l: L) { l.width(); }\n"), showWidth},
		{"a type with a path through an imported module", withText("use crate::text;\nfn show(l: text::Line) { l.width(); }\n"), showWidth},
		{"a let of an imported type", withText("use crate::text::Line;\nfn show() { let l: Line = todo!(); l.width(); }\n"), showWidth},
		{"a struct expression of an imported type", inLib(map[string]string{
			"src/text.rs": "pub struct Line { pub n: u8 }\nimpl Line { pub fn width(&self) {} }\n",
			"src/lib.rs":  "use crate::text::Line;\nfn show() { let l = Line { n: 1 }; l.width(); }\n",
		}), showWidth},
		{"a struct field of an imported type", inLib(map[string]string{
			"src/text.rs": textLine,
			"src/page.rs": "use crate::text::Line;\npub struct Page { line: Line }\nimpl Page { pub fn show(&self) { self.line.width(); } }\n",
		}), map[string][]string{"src/page.rs:Page.show": {"src/text.rs:Line.width"}}},
		{"a field of a tuple struct", inLib(map[string]string{
			"src/text.rs": textLine,
			"src/page.rs": "use crate::text::Line;\npub struct Page(Line);\nimpl Page { pub fn show(&self) { self.0.width(); } }\n",
		}), map[string][]string{"src/page.rs:Page.show": {"src/text.rs:Line.width"}}},
		{"a field with the name of a parameter of another type", inLib(map[string]string{
			"src/text.rs":  textLine,
			"src/other.rs": "pub struct Other;\nimpl Other { pub fn width(&self) {} }\n",
			"src/page.rs":  "use crate::other::Other;\nuse crate::text::Line;\npub struct Page { line: Line }\nimpl Page { pub fn show(&self, line: &Other) { self.line.width(); } }\n",
		}), map[string][]string{"src/page.rs:Page.show": {"src/text.rs:Line.width"}}},
		{"a field of a parameter", withText("use crate::text::Line;\npub struct Page { line: Line }\nfn show(p: &Page) { p.line.width(); }\n"), showWidth},
		{"a field of a value of the type Self", withText("use crate::text::Line;\npub struct Page { line: Line }\nimpl Page { fn show(&self, other: &Self) { other.line.width(); } }\n"), map[string][]string{"src/lib.rs:Page.show": {"src/text.rs:Line.width"}}},
		{"a parameter of a nested function", withText("use crate::text::Line;\nfn show() { fn inner(l: &Line) { l.width(); } }\n"), showWidth},
		{"a parameter with a named lifetime", withText("use crate::text::Line;\nfn show<'a>(l: &'a Line) { l.width(); }\nfn edit<'a>(l: &'a mut Line) { l.width(); }\n"),
			map[string][]string{"src/lib.rs:show": {"src/text.rs:Line.width"}, "src/lib.rs:edit": {"src/text.rs:Line.width"}}},
		{"a type of the binary root with the name of one of the library", inLib(map[string]string{
			"src/lib.rs":  "pub struct Line;\nimpl Line { pub fn width(&self) {} }\n",
			"src/main.rs": "struct Line;\nimpl Line { fn width(&self) {} }\nfn show(l: crate::Line) { l.width(); }\n",
		}), map[string][]string{"src/main.rs:show": {"src/main.rs:Line.width"}}},
		{"the result of a method of an imported type", withText("use crate::text::Line;\nfn show() { let l = Line::new(); l.width(); }\n"),
			map[string][]string{"src/lib.rs:show": {"src/text.rs:Line.new", "src/text.rs:Line.width"}}},
		{"the result of an imported function", inLib(map[string]string{
			"src/a.rs": "pub struct Error;\nimpl Error { pub fn code(&self) {} }\npub fn make() -> Error { Error }\n",
			"src/b.rs": "use crate::a::make;\npub struct Error;\nimpl Error { pub fn code(&self) {} }\nfn show() { make().code(); }\n",
		}), map[string][]string{"src/b.rs:show": {"src/a.rs:Error.code", "src/a.rs:make"}}},
		{"a return type with a path of the repository", inLib(map[string]string{
			"src/text.rs":     textLine + "pub fn own() -> self::Line { Line }\npub fn root() -> crate::text::Line { todo!() }\n",
			"src/text/sub.rs": "pub fn up() -> super::Line { todo!() }\n",
			"src/lib.rs":      "use crate::text::{own, root, sub::up};\nfn a() { own().width(); }\nfn b() { root().width(); }\nfn c() { up().width(); }\n",
		}), map[string][]string{
			"src/lib.rs:a": {"src/text.rs:Line.width", "src/text.rs:own"},
			"src/lib.rs:b": {"src/text.rs:Line.width", "src/text.rs:root"},
			"src/lib.rs:c": {"src/text.rs:Line.width", "src/text/sub.rs:up"},
		}},
		{"a return type with more than one super", inLib(map[string]string{
			"src/lib.rs": "use crate::a::b::{both, far, up};\n" + textLine + "fn a() { up().width(); }\nfn b() { both().width(); }\nfn c() { far().width(); }\n",
			"src/a/b.rs": "pub fn up() -> super::super::Line { todo!() }\npub fn both() -> self::super::super::Line { todo!() }\npub fn far() -> super::super::super::Line { todo!() }\n",
		}), map[string][]string{
			"src/lib.rs:a": {"src/a/b.rs:up", "src/lib.rs:Line.width"},
			"src/lib.rs:b": {"src/a/b.rs:both", "src/lib.rs:Line.width"},
			"src/lib.rs:c": {"src/a/b.rs:far"},
		}},
		{"a static with the name of an imported type", inLib(map[string]string{
			"src/a.rs":   "pub struct S { pub n: u8 }\nimpl S { pub fn hit(&self) {} }\npub struct Other;\nimpl Other { pub fn hit(&self) {} }\n",
			"src/lib.rs": "use crate::a::{Other, S};\nstatic S: Other = Other;\nfn show() { S.hit(); }\nfn typed(s: &S) { s.hit(); }\n",
		}), map[string][]string{"src/lib.rs:typed": {"src/a.rs:S.hit"}}},
		{"a type of the file and a derive macro with its name", inLib(map[string]string{
			"src/lib.rs": "use thiserror::Error;\npub enum Error { A }\nimpl Error { pub fn make() -> Error { Error::A } pub fn code(&self) {} }\nfn show(e: &Error) { e.code(); }\nfn other() { Error::make(); }\n",
		}), map[string][]string{"src/lib.rs:show": {"src/lib.rs:Error.code"}, "src/lib.rs:other": {"src/lib.rs:Error.make"}}},
		{"two types with one name", inLib(map[string]string{
			"src/a.rs": "pub struct Error;\nimpl Error { pub fn code(&self) {} }\n",
			"src/b.rs": "pub struct Error;\nimpl Error { pub fn code(&self) {} }\nfn show(e: crate::a::Error) { e.code(); }\n",
		}), map[string][]string{"src/b.rs:show": {"src/a.rs:Error.code"}}},
	})
	runRustCases(t, goextract.EdgeKindImplements, []rustCase{
		{"an impl block for an imported trait", inLib(map[string]string{
			"src/shape.rs":  "pub trait Area {}\n",
			"src/square.rs": "use crate::shape::Area;\npub struct Square;\nimpl Area for Square {}\n",
		}), map[string][]string{"src/square.rs:Square": {"src/shape.rs:Area"}}},
		{"an impl block for a type outside the repository", inLib(map[string]string{
			"src/lib.rs": "trait Report {}\npub struct Error;\npub struct Fault;\nimpl Report for std::io::Error {}\nimpl Report for Fault {}\n",
		}), map[string][]string{"src/lib.rs:Fault": {"src/lib.rs:Report"}}},
		{"an impl block for a type of an inline module", inLib(map[string]string{
			"src/lib.rs": "mod b { pub struct Error; }\ntrait Report {}\npub struct Error;\npub struct Fault;\nimpl Report for b::Error {}\nimpl Report for Fault {}\n",
		}), map[string][]string{"src/lib.rs:Fault": {"src/lib.rs:Report"}, "src/lib.rs:b::Error": {"src/lib.rs:Report"}}},
	})
}

func TestRustManifestCrates(t *testing.T) {
	trimCall := map[string][]string{"crates/core/src/main.rs:run": {"crates/printer/src/util.rs:trim"}}
	workspace := func(printer string) map[string]string {
		return map[string]string{
			"crates/printer/Cargo.toml":  printer,
			"crates/printer/src/util.rs": "pub fn trim() {}\n",
			"crates/core/Cargo.toml":     coreManifest,
			"crates/core/src/main.rs":    "use grep_printer::util::trim;\nfn run() { trim(); }\n",
		}
	}
	binary := func(path string) map[string]string {
		return map[string]string{
			"Cargo.toml":   libManifest + "[[bin]]\nname = \"cli\"\npath = \"" + path + "\"\n",
			"cli/flags.rs": "pub fn parse() {}\n",
			"cli/main.rs":  "mod flags;\nfn main() { flags::parse(); }\n",
		}
	}
	parseCall := map[string][]string{"cli/main.rs:main": {"cli/flags.rs:parse"}}
	runRustCases(t, goextract.RefKindCalls, []rustCase{
		{"a crate of a workspace", workspace(printerManifest), trimCall},
		{"a library with a name and a path of its own", map[string]string{
			"Cargo.toml":  "[package]\nname = \"pkg\"\n[lib]\nname = \"mylib\"\npath = \"lib/root.rs\"\n",
			"lib/root.rs": "pub mod text;\n",
			"lib/text.rs": "pub fn width() {}\n",
			"tests/t.rs":  "use mylib::text::width;\nfn check() { width(); }\n",
		}, map[string][]string{"tests/t.rs:check": {"lib/text.rs:width"}}},
		{"a module in a mod.rs file", inLib(map[string]string{
			"src/text/mod.rs": "pub fn width() {}\n",
			"src/lib.rs":      "use crate::text::width;\nfn run() { width(); }\n",
		}), map[string][]string{"src/lib.rs:run": {"src/text/mod.rs:width"}}},
		{"a binary with a path of its own", binary("cli/main.rs"), parseCall},
		{"a manifest with a comment and single quotes", workspace("[package] # the printer\nname = 'grep-printer' # the name\n"), trimCall},
		{"a library at the package directory", map[string]string{
			"Cargo.toml": libManifest + "[lib]\npath = \"lib.rs\"\n",
			"lib.rs":     "pub mod text;\n",
			"text.rs":    "pub fn width() {}\n",
			"tests/t.rs": "use mylib::text::width;\nfn check() { width(); }\n",
		}, map[string][]string{"tests/t.rs:check": {"text.rs:width"}}},
		{"a target path with a leading dot", binary("./cli/main.rs"), parseCall},
		{"a test directory is no part of the library", inLib(map[string]string{
			"src/util.rs":   "pub fn setup() {}\n",
			"tests/util.rs": "pub fn setup() {}\n",
			"tests/json.rs": "use crate::util::setup;\nfn check() { setup(); }\n",
		}), map[string][]string{"tests/json.rs:check": {"tests/util.rs:setup"}}},
		{"a test that the manifest does not declare", map[string]string{
			"Cargo.toml":           libManifest + "[[test]]\nname = \"b\"\npath = \"tests/b.rs\"\n",
			"tests/b.rs":           "mod util;\nfn helper() {}\n",
			"tests/a.rs":           "mod common;\nfn helper() {}\nfn own() { crate::helper(); }\nfn child() { common::setup(); }\nfn path() { crate::common::setup(); }\nfn below() { self::common::setup(); }\n",
			"tests/util.rs":        "fn up() { crate::helper(); }\n",
			"tests/common/mod.rs":  "mod deep;\npub fn setup() { deep::go(); }\n",
			"tests/common/deep.rs": "pub fn go() {}\n",
		}, map[string][]string{
			"tests/a.rs:own":            {"tests/a.rs:helper"},
			"tests/a.rs:child":          {"tests/common/mod.rs:setup"},
			"tests/a.rs:path":           {"tests/common/mod.rs:setup"},
			"tests/a.rs:below":          {"tests/common/mod.rs:setup"},
			"tests/util.rs:up":          {"tests/b.rs:helper"},
			"tests/common/mod.rs:setup": {"tests/common/deep.rs:go"},
		}},
		{"a binary in a directory of its own", inLib(map[string]string{
			"src/bin/x/main.rs": "mod util;\nfn own() {}\nfn main() { crate::util::helper(); crate::own(); }\nfn child() { util::helper(); }\n",
			"src/bin/x/util.rs": utilHelper,
			"src/bin/util.rs":   utilHelper,
		}), map[string][]string{"src/bin/x/main.rs:main": {"src/bin/x/main.rs:own", "src/bin/x/util.rs:helper"}, "src/bin/x/main.rs:child": {"src/bin/x/util.rs:helper"}}},
		{"a package with a name that no crate has", map[string]string{
			"Cargo.toml":     libManifest + "[lib]\npath = \"lib.rs\"\n",
			"lib.rs":         utilHelper,
			"a.rs":           "fn other() { crate::helper(); }\n",
			"sub/Cargo.toml": "[package]\nname = \"{{project-name}}\"\n",
			"sub/src/a.rs":   "fn run() { crate::helper(); }\n",
		}, map[string][]string{"a.rs:other": {"lib.rs:helper"}}},
		{"a file outside each crate", map[string]string{
			"scripts/gen.rs":  "use crate::util::helper;\nfn run() { helper(); }\nfn local() {}\nfn other() { local(); }\n",
			"scripts/util.rs": utilHelper,
		}, map[string][]string{"scripts/gen.rs:other": {"scripts/gen.rs:local"}}},
	})
}

// TestRustImportsNotFollowed checks the forms that give no edge to the
// declaration of another file. In each
// case a second function shows that a form that the indexer follows does
// give the edge.
func TestRustImportsNotFollowed(t *testing.T) {
	const printerCrate = "[package]\nname = \"printer\"\n"
	core := func(main string) map[string]string {
		return map[string]string{
			"crates/printer/Cargo.toml": printerCrate,
			"crates/printer/src/lib.rs": "pub fn trim() {}\n",
			"crates/core/Cargo.toml":    coreManifest,
			"crates/core/src/main.rs":   main,
			"crates/core/src/other.rs":  "fn other() { printer::trim(); }\n",
		}
	}
	// deep is an import that is inside more lists than the extractor reads.
	deep := "use " + strings.Repeat("{", 129) + "outside as printer" + strings.Repeat("}", 129) + ";"
	coreOther := map[string][]string{"crates/core/src/other.rs:other": {"crates/printer/src/lib.rs:trim"}}
	utilOther := map[string][]string{"src/lib.rs:other": {"src/util.rs:helper"}}
	runRustCases(t, goextract.RefKindCalls, []rustCase{
		{"a path through a re-export", inLib(map[string]string{
			"src/util.rs": utilHelper,
			"src/lib.rs":  "pub use crate::util::helper;\n",
			"tests/t.rs":  "use mylib::helper;\nfn check() { helper(); }\nfn other() { mylib::util::helper(); }\n",
		}), map[string][]string{"tests/t.rs:other": {"src/util.rs:helper"}}},
		{"a crate outside the repository", inLib(map[string]string{
			"src/io.rs":  "pub fn read(p: &str) {}\n",
			"src/lib.rs": "use std::fs::read;\nfn run() { read(\"a\"); }\nfn other() { crate::io::read(\"a\"); }\n",
		}), map[string][]string{"src/lib.rs:other": {"src/io.rs:read"}}},
		{"a use declaration in a function body", inLib(map[string]string{
			"src/util.rs": utilHelper,
			"src/lib.rs":  "fn run() { use crate::util::helper; helper(); }\nfn other() { crate::util::helper(); }\n",
		}), utilOther},
		{"a body import with the name of a function of the file", inLib(map[string]string{
			"src/util.rs": utilHelper,
			"src/lib.rs":  "fn helper() {}\nfn run() { use crate::util::helper; helper(); }\nfn other() { crate::util::helper(); }\nfn third() { helper(); }\n",
		}), map[string][]string{"src/lib.rs:other": {"src/util.rs:helper"}, "src/lib.rs:third": {"src/lib.rs:helper"}}},
		{"a body import with the name of a crate", core("fn run() { use crate::fake::printer; printer::trim(); }\n"), coreOther},
		{"an inline module with the name of a crate", core("mod printer { pub fn trim() {} }\nfn run() { printer::trim(); }\n"), map[string][]string{
			"crates/core/src/main.rs:run":    {"crates/core/src/main.rs:printer::trim"},
			"crates/core/src/other.rs:other": {"crates/printer/src/lib.rs:trim"},
		}},
		{"an inline module with the name of a crate, without the function", core("mod printer { pub fn other() {} }\nfn run() { printer::trim(); }\n"), coreOther},
		{"a module of an inline module with the name of a crate", core("mod inner { pub mod printer { pub fn trim() {} } }\nuse inner::printer;\nfn run() { printer::trim(); }\n"), map[string][]string{
			"crates/core/src/main.rs:run":    {"crates/core/src/main.rs:inner::printer::trim"},
			"crates/core/src/other.rs:other": {"crates/printer/src/lib.rs:trim"},
		}},
		{"a crate of a function body with the name of a crate", core("fn run() { extern crate outside as printer; printer::trim(); }\n"), coreOther},
		{"an import inside too many lists with the name of a crate", core(deep + "\nfn run() { printer::trim(); }\n"), coreOther},
		{"a body import inside too many lists with the name of a crate", core("fn run() { " + deep + " printer::trim(); }\n"), coreOther},
		{"a method of a type outside the repository", inLib(map[string]string{
			"src/lib.rs": "pub struct Error;\nimpl Error { pub fn kind(&self) {} }\nfn kind() {}\ntrait Report { fn report(&self); }\nimpl Report for std::io::Error { fn report(&self) { self.kind(); } }\nfn other(e: &Error) { e.kind(); e.report(); }\n",
		}), map[string][]string{"src/lib.rs:other": {"src/lib.rs:Error.kind"}}},
		{"a return type from outside the repository", inLib(map[string]string{
			"src/a.rs": "use std::io::Error;\npub fn make() -> Error { todo!() }\n",
			"src/b.rs": "use crate::a::make;\npub struct Error;\nimpl Error { pub fn code(&self) {} }\nfn show() { make().code(); }\nfn other(e: &Error) { e.code(); }\n",
		}), map[string][]string{"src/b.rs:show": {"src/a.rs:make"}, "src/b.rs:other": {"src/b.rs:Error.code"}}},
		{"a return type with a path to outside the repository", inLib(map[string]string{
			"src/a.rs": "use std::io;\npub struct Error;\nimpl Error { pub fn code(&self) {} }\npub fn make() -> io::Error { todo!() }\nfn show() { make().code(); }\nfn other(e: &Error) { e.code(); }\n",
		}), map[string][]string{"src/a.rs:show": {"src/a.rs:make"}, "src/a.rs:other": {"src/a.rs:Error.code"}}},
	})
}

func TestRustBareNames(t *testing.T) {
	runRustCases(t, goextract.RefKindCalls, []rustCase{
		{"a library root and a binary root of one package", inLib(map[string]string{
			"src/lib.rs":  "pub fn run() {}\nfn other() { run(); }\n",
			"src/main.rs": "fn main() { run(); }\n",
		}), map[string][]string{"src/lib.rs:other": {"src/lib.rs:run"}}},
		{"the same call with an import", inLib(map[string]string{
			"src/lib.rs":  "pub fn run() {}\n",
			"src/main.rs": "use mylib::run;\nfn main() { run(); }\n",
		}), map[string][]string{"src/main.rs:main": {"src/lib.rs:run"}}},
		{"two tests with a function of one name", inLib(map[string]string{
			"tests/a.rs": "fn setup() {}\nfn check() { setup(); }\n",
			"tests/b.rs": "fn setup() {}\nfn check() { setup(); }\n",
		}), map[string][]string{"tests/a.rs:check": {"tests/a.rs:setup"}, "tests/b.rs:check": {"tests/b.rs:setup"}}},
	})
	runRustCases(t, goextract.EdgeKindImplements, []rustCase{
		{"a trait of the other root", inLib(map[string]string{
			"src/lib.rs":  "pub trait Area {}\npub struct A;\nimpl Area for A {}\n",
			"src/main.rs": "struct B;\nimpl Area for B {}\n",
		}), map[string][]string{"src/lib.rs:A": {"src/lib.rs:Area"}}},
	})
	t.Run("an impl block in another file than its type", func(t *testing.T) {
		g := indexTree(t, inLib(map[string]string{
			"src/a.rs":     "pub struct T;\nimpl T { pub fn near(&self) {} }\n",
			"src/a/mod.rs": "impl T { pub fn far(&self) {} }\n",
		}))
		g.node(t, "src/a/mod.rs", goextract.KindMethod, "far", "")
		want := []string{"src/a.rs:T.near"}
		if diff := cmp.Diff(want, edgesByName(g, goextract.RefKindContains)["src/a.rs:T"]); diff != "" {
			t.Errorf("members of T (-want +got):\n%s", diff)
		}
	})
}

// hasEdges checks every edge of kind in a graph, as a rustCase does.
func hasEdges(kind string, want map[string][]string) func(*testing.T, *overloadGraph) {
	return func(t *testing.T, g *overloadGraph) {
		t.Helper()
		if diff := cmp.Diff(want, edgesByName(g, kind)); diff != "" {
			t.Errorf("%s edges (-want +got):\n%s", kind, diff)
		}
	}
}

// TestRustImportSyncEquivalence checks that a sync gives the graph of a
// fresh index after the target of a Rust import or path arrives, moves or
// goes away. A case whose edits remove an edge has a twin that adds the
// same edge, or a check that names the edges that stay.
func TestRustImportSyncEquivalence(t *testing.T) {
	const (
		importHelper = "use crate::util::helper;\nfn run() { helper(); }\n"
		pathHelper   = "fn run() { crate::util::helper(); }\n"
		bareLine     = "pub struct Line;\n"
		square       = "use crate::shape::Area;\npub struct Square;\nimpl Area for Square {}\n"
		area         = "pub trait Area {}\n"
	)
	none := map[string][]string{}
	runTo := func(target string) func(*testing.T, *overloadGraph) {
		return hasEdges(goextract.RefKindCalls, map[string][]string{"src/lib.rs:run": {target}})
	}
	implements := func(file string) func(*testing.T, *overloadGraph) {
		return hasEdges(goextract.EdgeKindImplements, map[string][]string{"src/square.rs:Square": {file + ":Area"}})
	}
	lib := func(src string) map[string]string { return inLib(map[string]string{"src/lib.rs": src}) }
	runSyncCases(t, []syncCase{
		{"the imported function comes later", lib(importHelper), []syncStep{edit("src/util.rs", utilHelper)}, runTo("src/util.rs:helper")},
		{"the method of an imported type comes later",
			inLib(map[string]string{"src/text.rs": bareLine, "src/lib.rs": "use crate::text::Line;\nfn run() { Line::new(); }\n"}),
			[]syncStep{edit("src/text.rs", textLine)}, runTo("src/text.rs:Line.new")},
		{"the imported module goes away", with(lib(importHelper), "src/util.rs", utilHelper), []syncStep{drop("src/util.rs")},
			hasEdges(goextract.RefKindCalls, none)},
		{"a module file moves", with(lib(importHelper), "src/util.rs", utilHelper),
			[]syncStep{drop("src/util.rs"), edit("src/util/mod.rs", utilHelper)}, runTo("src/util/mod.rs:helper")},
		{"the file of an imported trait goes away", inLib(map[string]string{"src/shape.rs": area, "src/square.rs": square}),
			[]syncStep{drop("src/shape.rs")}, hasEdges(goextract.EdgeKindImplements, none)},
		{"the file of an imported trait moves", inLib(map[string]string{"src/shape.rs": area, "src/square.rs": square}),
			[]syncStep{drop("src/shape.rs"), edit("src/shape/mod.rs", area)}, implements("src/shape/mod.rs")},
		{"a second root file declares the called name", lib("fn run() { crate::helper(); }\n"),
			[]syncStep{edit("src/main.rs", "fn helper() {}\n")}, runTo("src/main.rs:helper")},

		// Each form of a reference whose target comes later.
		{"the function of a path call", lib(pathHelper), []syncStep{edit("src/util.rs", utilHelper)}, runTo("src/util.rs:helper")},
		{"the type and the method of a path call", lib("fn run() { crate::text::Line::new(); }\n"),
			[]syncStep{edit("src/text.rs", textLine)}, runTo("src/text.rs:Line.new")},
		{"the method of a path call", with(lib("fn run() { crate::text::Line::new(); }\n"), "src/text.rs", bareLine),
			[]syncStep{edit("src/text.rs", textLine)}, runTo("src/text.rs:Line.new")},
		{"the method of a parameter of an imported type", with(lib("use crate::text::Line;\nfn run(l: &Line) { l.width(); }\n"), "src/text.rs", bareLine),
			[]syncStep{edit("src/text.rs", textLine)}, runTo("src/text.rs:Line.width")},
		{"the type of a parameter", lib("use crate::text::Line;\nfn run(l: &Line) { l.width(); }\n"),
			[]syncStep{edit("src/text.rs", textLine)}, runTo("src/text.rs:Line.width")},
		{"the trait of an impl block", inLib(map[string]string{"src/square.rs": square}),
			[]syncStep{edit("src/shape.rs", area)}, implements("src/shape.rs")},

		// A second file with the module key of the target.
		{"a second root file declares a name that has a target", lib("fn helper() {}\nfn run() { crate::helper(); }\n"),
			[]syncStep{edit("src/main.rs", "fn helper() {}\n")}, func(t *testing.T, g *overloadGraph) {
				if got := edgesByName(g, goextract.RefKindCalls)["src/lib.rs:run"]; len(got) != 1 {
					t.Errorf("calls from run = %q, want one", got)
				}
			}},
		{"a type moves to the file with an impl block for it",
			inLib(map[string]string{"src/a.rs": bareLine, "src/a/mod.rs": "impl Line { pub fn far() {} }\n", "src/lib.rs": "fn run() { crate::a::Line::far(); }\n"}),
			[]syncStep{drop("src/a.rs"), edit("src/a/mod.rs", bareLine+"impl Line { pub fn far() {} }\n")}, runTo("src/a/mod.rs:Line.far")},
	})
}
