package indexer

import (
	"strings"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

const (
	freeFn    = "pub fn free() -> usize { 1 }\n"
	lineType  = "pub struct Line { end: usize }\nimpl Line {\n    pub fn new(end: usize) -> Line { Line { end } }\n    pub fn width(&self) -> usize { self.end }\n}\n"
	plainFree = "fn plain() { free(); }\n"
	plainLine = "fn plain(l: &Line) { l.width(); }\n"
)

// inFile returns the tree of the one file src/lib.rs with the content of
// parts.
func inFile(parts ...string) map[string]string {
	return map[string]string{"src/lib.rs": strings.Join(parts, "")}
}

// callsIn maps the functions of src/lib.rs in from to the names that they
// call in src/lib.rs, as rustCase.want has them.
func callsIn(from map[string][]string) map[string][]string {
	out := map[string][]string{}
	for caller, targets := range from {
		for _, target := range targets {
			out["src/lib.rs:"+caller] = append(out["src/lib.rs:"+caller], "src/lib.rs:"+target)
		}
	}
	return out
}

// nested returns inner inside depth invocations of dbg.
func nested(depth int, inner string) string {
	return strings.Repeat("dbg!(", depth) + inner + strings.Repeat(")", depth)
}

func TestRustMacroArgumentCalls(t *testing.T) {
	assertion := inFile(freeFn, "pub fn macro_free() { assert_eq!(free(), 1); }\n")
	runRustCases(t, goextract.RefKindCalls, []rustCase{
		{"a function call in an assertion", assertion, callsIn(map[string][]string{"macro_free": {"free"}})},
		{"a method call on a typed parameter", inFile(lineType, "pub fn macro_method(l: &Line) { println!(\"{}\", l.width()); }\n"),
			callsIn(map[string][]string{"macro_method": {"Line.width"}})},
		{"a method call on a local of the function", inFile(lineType, "pub fn local_in_macro() { let l = Line { end: 1 }; dbg!(l.width()); }\n"),
			callsIn(map[string][]string{"local_in_macro": {"Line.width"}})},
		{"a method call on self in a macro of the project", inFile(
			"macro_rules! tri { ($e:expr) => { $e }; }\npub struct Reader;\n",
			"impl Reader {\n    fn skip_space(&self) {}\n    fn parse(&self) { tri!(self.skip_space()); }\n}\n",
		), callsIn(map[string][]string{"Reader.parse": {"Reader.skip_space"}})},
		{"arguments in brackets", inFile(freeFn, lineType, "fn total(l: &Line) { let v = vec![l.width(), free()]; }\n"),
			callsIn(map[string][]string{"total": {"Line.width", "free"}})},
		{"a macro inside the arguments of a macro", inFile(freeFn, "fn nested() { println!(\"{}\", format!(\"{}\", free())); }\n"),
			callsIn(map[string][]string{"nested": {"free"}})},
		{"a macro with a path", inFile(freeFn, "fn logged() { log::debug!(\"{}\", free()); }\n"),
			callsIn(map[string][]string{"logged": {"free"}})},
		{"a call in a closure in macro arguments", inFile(freeFn, "fn mapped(items: Vec<u8>) { assert!(items.iter().all(|i| free() > 0)); }\n"),
			callsIn(map[string][]string{"mapped": {"free"}})},
		{"a path call with a type", inFile(lineType, "fn built() { assert_eq!(Line::new(1).width(), 1); }\n"),
			callsIn(map[string][]string{"built": {"Line.new", "Line.width"}})},
		{"a call to an imported function", inLib(map[string]string{
			"src/util.rs": "pub fn helper() -> u8 { 1 }\n",
			"src/lib.rs":  "use crate::util::helper;\nfn run() { assert_eq!(helper(), 1); }\n",
		}), map[string][]string{"src/lib.rs:run": {"src/util.rs:helper"}}},
		{"a function that the arguments declare", inFile(freeFn, lineType,
			"fn outer() { run!({ fn inner(l: &Line) { l.width(); dbg!(free()); } }); }\n"),
			callsIn(map[string][]string{"outer": {"Line.width", "free"}})},
	})
	t.Run("the provenance", func(t *testing.T) {
		var got []string
		for _, e := range indexTree(t, assertion).edges {
			if e.Kind == goextract.RefKindCalls {
				got = append(got, e.Provenance)
			}
		}
		if len(got) != 1 || got[0] != "ast" {
			t.Errorf("provenances of the call edges = %q, want one ast", got)
		}
	})
}

func TestRustMacroArgumentsNotRead(t *testing.T) {
	// Each tree holds a plain call too, so an empty graph fails the case.
	notRead := func(name, src string) rustCase {
		return rustCase{name, inFile(freeFn, plainFree, src), callsIn(map[string][]string{"plain": {"free"}})}
	}
	read := func(name, caller, src string) rustCase {
		return rustCase{name, inFile(freeFn, plainFree, src), callsIn(map[string][]string{"plain": {"free"}, caller: {"free"}})}
	}
	const anyFn = "fn any() -> bool { true }\nfn plain() { any(); }\n"
	onlyAny := callsIn(map[string][]string{"plain": {"any"}})
	cases := []rustCase{
		notRead("arguments that do not parse", "fn encoded() { let v = json!({ \"size\": free() }); }\n"),
		notRead("arguments of which one part parses", "fn traced(id: u8) { tracing::info!(%id, size = free()); }\n"),
		notRead("arguments in braces", "fn chosen() { select! { v = free() => v } }\nlazy_static! { static ref SIZE: usize = free(); }\n"),
		notRead("arguments in braces that parse as Rust", "fn braced() { run! { free() } }\n"),
		{"the other calls of the function", inFile(freeFn, plainFree, "fn other() {}\nfn mixed() {\n    let v = json!({ \"size\": free() });\n    other();\n}\n"),
			callsIn(map[string][]string{"plain": {"free"}, "mixed": {"other"}})},
		read("eight invocations deep", "deep8", "fn deep8() { "+nested(8, "free()")+"; }\n"),
		notRead("nine invocations deep", "fn deep9() { "+nested(9, "free()")+"; }\n"),
		read("eight invocations deep through a declared function", "deep8", "fn deep8() { run!({ fn inner() { "+nested(7, "free()")+"; } }); }\n"),
		notRead("nine invocations deep through a declared function", "fn deep9() { run!({ fn inner() { "+nested(8, "free()")+"; } }); }\n"),

		{"a configuration predicate", inFile(anyFn, "fn gated() { if cfg!(any(unix, windows)) { } }\n"), onlyAny},
		notRead("tokens that the macro turns into text", "fn named() { let s = stringify!(free()); }\n"),
		notRead("a pattern macro", "fn matched() -> bool { matches!(free(), 1) }\n"),
		notRead("a name with a path", "fn named() { let s = core::stringify!(free()); }\n"),
		{"a listed macro inside a macro that is read", inFile(anyFn, "fn gated() { assert!(cfg!(any(unix, windows))); }\n"), onlyAny},
		notRead("a macro inside a listed macro", "fn named() { let s = stringify!(dbg!(free())); }\n"),
		read("a listed name that is not the last segment", "expanded", "fn expanded() { quote::run!(free()); }\n"),
	}
	for _, name := range []string{
		"cfg", "stringify", "quote", "quote_spanned", "parse_quote", "parse_quote_spanned",
		"matches", "assert_matches", "debug_assert_matches", "asm", "global_asm", "naked_asm",
	} {
		cases = append(cases, notRead("the macro "+name, "fn listed() { "+name+"!(free()); }\n"))
	}
	runRustCases(t, goextract.RefKindCalls, cases)
}

func TestRustMacroArgumentTypes(t *testing.T) {
	const (
		page = "pub struct Page;\nimpl Page {\n    pub fn width(&self) {}\n    pub fn count(&self) {}\n}\n"
		// item is a type with the name of a local.
		item = "pub struct item;\nimpl item { pub fn width(&self) {} }\nfn plain(i: &item) { i.width(); }\n"
	)
	line := func(name, caller, src string) rustCase {
		return rustCase{name, inFile(lineType, src), callsIn(map[string][]string{caller: {"Line.width"}})}
	}
	// Each tree with no edge from macro arguments holds a plain call on a
	// typed receiver too, so an empty graph fails the case.
	noType := func(name, src string) rustCase {
		return rustCase{name, inFile(item, src), callsIn(map[string][]string{"plain": {"item.width"}})}
	}
	runRustCases(t, goextract.RefKindCalls, []rustCase{
		line("a closure parameter with a written type", "checked", "fn checked() { run!(|l: &Line| l.width()); }\n"),
		line("a mutable closure parameter with a written type", "edited", "fn edited() { run!(|n: u8, mut l: Line| l.width()); }\n"),
		line("a let binding in a block", "blocked", "fn blocked() { assert!({ let l = Line { end: 1 }; l.width() } == 1); }\n"),
		noType("a closure parameter with no type and the name of a type", "fn each() { run!(|item| item.width()); }\n"),
		noType("a for pattern with the name of a type", "fn looped() { run!({ for item in rows() { item.width(); } }); }\n"),
		line("a closure parameter with the name of a typed parameter", "shadowed",
			"fn shadowed(line: &Line) {\n    run!(|line| line.trim());\n    line.width();\n}\n"),
		line("a call before a closure parameter with the same name and another type", "plain",
			page+plainLine+"fn first(l: &Line) { run!(l.width(), |l: &Page| 1); }\n"),
		line("a let after a closure parameter with the same name and another type", "plain",
			page+plainLine+"fn first(l: &Line) { run!(|l: &Page| 1, { let m = l; m.width() }); }\n"),
		{"two invocations declare one name with two types", inFile(lineType, page,
			"fn both() {\n    run!(|l: &Line| l.width());\n    run!(|l: &Page| l.count());\n}\n"),
			callsIn(map[string][]string{"both": {"Line.width", "Page.count"}})},
		line("a typed closure parameter in a nested function", "outer", "fn outer() { fn inner() { run!(|l: &Line| l.width()); } }\n"),
		noType("a closure parameter with the name of a type in a nested function", "fn outer() { fn inner() { run!(|item| item.width()); } }\n"),
		line("a call after an invocation that declares a function", "after",
			"fn after(line: &Line) {\n    run!({ fn inner() {} });\n    line.width();\n}\n"),
	})
}

func TestRustMacroArgumentNames(t *testing.T) {
	const helper = "pub fn helper(n: u8) -> u8 { n }\n"
	// importing returns a tree whose src/lib.rs imports helper, calls it in
	// macro arguments that do not hide it, and holds src.
	importing := func(src string) map[string]string {
		return inLib(map[string]string{
			"src/util.rs": helper,
			"src/lib.rs":  "use crate::util::helper;\nfn called() { run!(helper(1)); }\n" + src,
		})
	}
	imported := func(callers ...string) map[string][]string {
		out := map[string][]string{"src/lib.rs:called": {"src/util.rs:helper"}}
		for _, caller := range callers {
			out["src/lib.rs:"+caller] = []string{"src/util.rs:helper"}
		}
		return out
	}
	hidden := func(name, src string) rustCase { return rustCase{name, importing(src), imported()} }
	runRustCases(t, goextract.RefKindCalls, []rustCase{
		hidden("a closure parameter with the name of an import",
			"fn hidden() { run!(|helper| helper(1)); }\nfn inside() { run!(|helper| dbg!(helper(1))); }\n"),
		{"the import outside the arguments that hide it", importing(
			"fn plain() { run!(|helper| helper(1)); helper(2); }\nfn next() { run!(|helper| helper(1)); run!(helper(2)); }\n",
		), imported("plain", "next")},
		{"a pattern of more than one name with the name of a type", inFile(
			"pub struct item;\nimpl item { pub fn width(&self) {} }\nfn plain(i: &item) { i.width(); }\n",
			"fn paired() { run!(|(n, item)| item.width()); }\n",
		), callsIn(map[string][]string{"plain": {"item.width"}})},
		hidden("a tuple pattern", "fn hidden() { run!(|(helper, n)| helper(n)); }\n"),
		hidden("a use declaration in the arguments", "fn hidden() { run!({ use crate::other::helper; helper(1) }); }\n"),
		hidden("a function that the arguments declare", "fn hidden() { run!({ fn helper(n: u8) {} helper(1) }); }\n"),
		hidden("a struct that the arguments declare", "fn hidden() { run!({ struct helper(u8); helper(1) }); }\n"),
		hidden("a parameter of a function that the arguments declare", "fn hidden() { run!({ fn inner(helper: fn(u8)) { helper(1); } }); }\n"),
	})
}

// The trees of the file tests/t.rs that calls setup at its top level, and
// of a file that calls a function of another file at its top level.
const (
	setupFn   = "fn setup() -> usize { 1 }\n"
	setupPair = "pub fn setup() {}\npub fn other() {}\n"
)

func rootMacroTree() map[string]string {
	return map[string]string{"tests/t.rs": setupFn + "check!(setup());\n"}
}

func rootMacroPathTree() map[string]string {
	return inLib(map[string]string{"src/a.rs": setupPair, "src/b.rs": "check!(crate::a::setup());\n"})
}

var (
	rootMacroCalls     = map[string][]string{"tests/t.rs:tests/t.rs": {"tests/t.rs:setup"}}
	rootMacroPathCalls = map[string][]string{"src/b.rs:src/b.rs": {"src/a.rs:setup"}}
)

func TestRustFileRootMacroCalls(t *testing.T) {
	runRustCases(t, goextract.RefKindCalls, []rustCase{
		{"the file as the caller", rootMacroTree(), rootMacroCalls},
		{"a closure in a macro at the top level", map[string]string{
			"tests/t.rs": "fn decode() -> usize { 1 }\nrgtest!(basic, |dir: Dir| { let n = decode(); });\n",
		}, map[string][]string{"tests/t.rs:tests/t.rs": {"tests/t.rs:decode"}}},
		{"a method call on a typed closure parameter at the top level", inLib(map[string]string{
			"src/text.rs": "pub struct Line;\nimpl Line { pub fn width(&self) {} }\n",
			"src/lib.rs":  "use crate::text::Line;\nrgtest!(basic, |n: u8, mut l: Line| { l.width(); });\n",
		}), map[string][]string{"src/lib.rs:src/lib.rs": {"src/text.rs:Line.width"}}},
		{"a closure parameter with the name of an import at the top level", inLib(map[string]string{
			"src/util.rs": "pub fn helper(n: u8) -> u8 { n }\n",
			"src/lib.rs":  "use crate::util::helper;\nfn called() { helper(1); }\ncheck!(|helper| helper(1));\n",
		}), map[string][]string{"src/lib.rs:called": {"src/util.rs:helper"}}},
		{"a macro in a function of the same file", map[string]string{
			"tests/t.rs": setupFn + "check!(setup());\nfn inner() { check!(setup()); }\n",
		}, map[string][]string{"tests/t.rs:tests/t.rs": {"tests/t.rs:setup"}, "tests/t.rs:inner": {"tests/t.rs:setup"}}},
		{"a comment before the semicolon", inFile(freeFn, "check!(free()) /* note */;\n"),
			map[string][]string{"src/lib.rs:src/lib.rs": {"src/lib.rs:free"}}},
		{"an invocation at the last byte of the file", inFile(freeFn, "check!(free())"),
			map[string][]string{"src/lib.rs:src/lib.rs": {"src/lib.rs:free"}}},
	})
}

// TestRustMacroCallSyncEquivalence checks that a sync gives the graph of a
// fresh index when a call edge has a file as its source.
func TestRustMacroCallSyncEquivalence(t *testing.T) {
	runRustCases(t, goextract.RefKindCalls, []rustCase{
		{"before the macro changes", rootMacroTree(), rootMacroCalls},
		{"before the callee goes away", rootMacroPathTree(), rootMacroPathCalls},
	})
	none := map[string][]string{}
	runSyncCases(t, []syncCase{
		{"the macro changes", rootMacroTree(), []syncStep{edit("tests/t.rs", setupFn+"check!(1);\n")},
			hasEdges(goextract.RefKindCalls, none)},
		{"the callee goes away in another file", rootMacroPathTree(), []syncStep{edit("src/a.rs", "pub fn other() {}\n")},
			hasEdges(goextract.RefKindCalls, none)},
		{"the macro comes to a file", map[string]string{"tests/t.rs": setupFn},
			[]syncStep{edit("tests/t.rs", rootMacroTree()["tests/t.rs"])}, hasEdges(goextract.RefKindCalls, rootMacroCalls)},
	})
}
