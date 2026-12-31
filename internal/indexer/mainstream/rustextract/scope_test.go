package rustextract

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/indexer/nodeid"
	"github.com/seanb4t/codegraph-go/internal/parser"
)

// nestedModules returns n inline modules inside each other. Each has the
// name m and a function f.
func nestedModules(n int) string {
	return strings.Repeat("mod m{fn f(){}", n) + strings.Repeat("}", n)
}

// TestRustModuleDepth checks that the extractor reads the outer 64 of the
// modules inside each other, however many there are.
func TestRustModuleDepth(t *testing.T) {
	var want []string
	for n := range maxModuleDepth {
		want = append(want, "m"+strings.Repeat("::m", n))
	}
	// A module nests two levels of the tree.
	whole := nestedModules(parser.MaxTreeDepth/2 - 10)
	for _, tc := range []struct{ name, src string }{
		{"one module below the limit", nestedModules(maxModuleDepth + 1)},
		{"a file at the size limit and near the depth limit", whole + strings.Repeat("\n", parser.MaxSourceBytes-len(whole))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := Extract(newTestParser(t), "mylib", "src/lib.rs", []byte(tc.src))
			if err != nil || result.Err != nil {
				t.Fatalf("Extract: %v, %v", err, result.Err)
			}
			var got []string
			for _, en := range result.Nodes {
				if en.Node.Kind == goextract.KindFunction {
					got = append(got, en.Node.Module)
				}
			}
			if !slices.Equal(got, want) {
				t.Errorf("the functions are in %d modules %q, want %d modules %q", len(got), got, len(want), want)
			}
		})
	}
}

// FuzzRustModules checks the module and the id of each declaration: the
// module is the chain of the inline modules around the declaration, and no
// two declarations have one id. It also checks that no input makes the
// extractor fail.
func FuzzRustModules(f *testing.F) {
	seeds := []string{
		nestedModules(3),
		nestedModules(maxModuleDepth + 2),
		"mod a { fn f() {} struct T; impl T { fn f(&self) {} } }\nmod a { fn f() {} }\nfn f() {}\n",
		"mod r#try { pub fn raw() {} }\nfn run() { r#try::raw(); }\n",
		"mod a { fn f() {}\nmod b { fn f() {}\n",
		"mod a { use self::a as a; fn f() { a(); a::a(); } }\n",
		"mod a { pub use super::b::x; fn f() { x(); } }\nmod b { pub use super::a::x; fn f() { x(); } }\n",
		"mod a { pub use super::b::*; pub fn f() { g(); h(); } }\nmod b { pub use super::a::*; pub fn g() { f(); T::h(); } }\nuse a::*;\n",
	}
	p := newTestParser(f)
	inModules := 0
	for _, src := range seeds {
		f.Add([]byte(src))
		result, err := Extract(p, "mylib", "src/lib.rs", []byte(src))
		if err != nil || result.Err != nil {
			f.Fatalf("Extract: %v, %v", err, result.Err)
		}
		for _, en := range result.Nodes {
			if en.Node.Module != "" {
				inModules++
			}
		}
	}
	if inModules == 0 {
		f.Fatal("no seed gives a declaration in a module")
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		if len(src) > parser.MaxSourceBytes {
			t.Skip("the parser reads no source of this size")
		}
		result, err := Extract(p, "mylib", "src/lib.rs", src)
		if err != nil || result.Err != nil {
			t.Fatalf("Extract: %v, %v", err, result.Err)
		}
		tree, err := p.Parse(src, nil)
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		defer tree.Close()
		modules := moduleChains(tree.Inner().(*tree_sitter.Tree).RootNode(), src)
		ids := map[string]string{}
		for _, en := range result.Nodes {
			if en.Node.Kind == goextract.KindFile {
				continue
			}
			decl := fmt.Sprintf("%s %s at %d:%d", en.Node.Kind, en.Node.QualifiedName, en.Node.StartLine, en.Node.StartCol)
			if other, ok := ids[en.Node.Id]; ok {
				t.Errorf("%s and %s have one id", other, decl)
			}
			ids[en.Node.Id] = decl
			want, ok := modules[[2]int32{en.Node.StartLine, en.Node.StartCol}]
			if !ok || strings.Join(want, "::") != en.Node.Module {
				t.Errorf("%s has the module %q, and the modules around it are %q", decl, en.Node.Module, want)
			}
		}
	})
}

// moduleChains maps the place of each declaration below root to the names
// of the inline modules around it, from the outer one to the inner one. It
// leaves out what is inside more than maxModuleDepth modules.
func moduleChains(root *tree_sitter.Node, src []byte) map[[2]int32][]string {
	out := map[[2]int32][]string{}
	var walk func(n *tree_sitter.Node, around []string)
	walk = func(n *tree_sitter.Node, around []string) {
		if len(around) > maxModuleDepth {
			return
		}
		start := n.StartPosition()
		switch n.Kind() {
		case "function_item", "struct_item", "enum_item", "union_item", "trait_item", "type_item":
			out[[2]int32{int32(start.Row) + 1, int32(start.Column)}] = around
		case "mod_item":
			if name := n.ChildByFieldName("name"); name != nil {
				around = append(slices.Clone(around), strings.TrimPrefix(name.Utf8Text(src), "r#"))
			}
		}
		for i := range n.NamedChildCount() {
			walk(n.NamedChild(i), around)
		}
	}
	walk(root, nil)
	return out
}

// fill returns head and then the text of part for 0, 1 and so on, as long
// as a source file can be.
func fill(head string, part func(i int) string) string {
	var b strings.Builder
	b.WriteString(head)
	for i := 0; ; i++ {
		next := part(i)
		if b.Len()+len(next) > parser.MaxSourceBytes {
			return b.String()
		}
		b.WriteString(next)
	}
}

// TestRustPathNames checks the longest path that a lookup follows. Each
// name m of the path is the module itself, and the crate m is outside the
// file.
func TestRustPathNames(t *testing.T) {
	const own = "mod m { pub use super::m; pub fn ok() {} }\n"
	unknown := goextract.UnknownAlias("scoped_identifier")
	for _, tc := range []struct {
		decl  string
		names int
		want  string
	}{
		{own, maxPathNames, "self::m"},
		{own, maxPathNames + 1, unknown},
		{"", maxPathNames, strings.Repeat("m::", maxPathNames-2) + "m"},
		{"", maxPathNames + 1, unknown},
	} {
		src := tc.decl + "fn f() { " + strings.Repeat("m::", tc.names-1) + "ok(); }\n"
		result, err := Extract(newTestParser(t), "mylib", "src/lib.rs", []byte(src))
		if err != nil || result.Err != nil {
			t.Fatalf("Extract: %v, %v", err, result.Err)
		}
		var got []string
		for _, ref := range result.Unresolved {
			if ref.Kind == goextract.RefKindCalls {
				got = append(got, ref.PkgAlias)
			}
		}
		if !slices.Equal(got, []string{tc.want}) {
			t.Errorf("after %q, a path of %d names has the aliases %q, want %q", tc.decl, tc.names, got, tc.want)
		}
	}
}

// TestRustImportHops checks the longest chain of use declarations that a
// name follows.
func TestRustImportHops(t *testing.T) {
	extract := func(src string) goextract.FileResult {
		result, err := Extract(newTestParser(t), "mylib", "src/lib.rs", []byte(src))
		if err != nil || result.Err != nil {
			t.Fatalf("Extract: %v, %v", err, result.Err)
		}
		return result
	}
	for hops, want := range map[int]string{maxImportHops: "a", maxImportHops + 1: ""} {
		var uses strings.Builder
		uses.WriteString("use a::ok as n1;\n")
		for i := 1; i < hops; i++ {
			fmt.Fprintf(&uses, "use n%d as n%d;\n", i, i+1)
		}
		last := fmt.Sprintf("fn f() { n%d(); }\n", hops)
		// near calls a name in the middle of the chain. The place of the
		// last name is the same before and after it.
		const near = "fn g() { n2(); }\n"
		for _, src := range []string{last + near, near + last} {
			got, names := map[string]string{}, map[string]string{}
			result := extract(uses.String() + src)
			for _, en := range result.Nodes {
				names[en.Node.Id] = en.Node.Name
			}
			for _, ref := range result.Unresolved {
				if ref.Kind == goextract.RefKindCalls && ref.Name == "ok" {
					got[names[ref.FromID]] = ref.PkgAlias
				}
			}
			if got["g"] != "a" || got["f"] != want {
				t.Errorf("%scalls through 2 and %d use declarations have the aliases %q, want a for g and %q for f", src, hops, got, want)
			}
		}
	}
}

// extractWithin is Extract as extract.File calls it: a file above
// nodeid.MaxSize gives the error nodeid.ErrTooLarge.
func extractWithin(t *testing.T, src string) (result goextract.FileResult, err error) {
	t.Helper()
	err = nodeid.Bounded(func() error {
		var err error
		result, err = Extract(newTestParser(t), "mylib", "src/lib.rs", []byte(src))
		return err
	})
	return result, err
}

// TestRustPathText checks that a file whose names repeat the path of a
// module too often fails. It does not lose the calls without a reason.
func TestRustPathText(t *testing.T) {
	const calls = 1000
	long := strings.Repeat("m", 2*nodeid.MaxSize/calls)
	var globs, selfCalls strings.Builder
	for i := range calls {
		fmt.Fprintf(&selfCalls, "self::n%d();", i)
		fmt.Fprintf(&globs, "mod g%d { use super::short::*; use a::*; fn f() { ok(); } }\n", i)
	}
	for name, src := range map[string]string{
		"declarations of one module":  "mod " + long + " { " + strings.Repeat("fn f(){}", calls) + " }\n",
		"calls in one module":         "mod " + long + " { fn ok() {} fn f() { " + strings.Repeat("ok();", calls) + " } }\n",
		"paths of self beside a glob": "mod " + long + " { use a::*; fn f() { " + selfCalls.String() + " } }\n",
		"globs of one module":         "mod " + long + " { pub fn ok() {} }\nuse self::" + long + " as short;\n" + globs.String(),
		"a list in a function":        "fn f() { use " + long + "::{" + strings.Repeat("a,", calls) + "}; }\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := extractWithin(t, src); !errors.Is(err, nodeid.ErrTooLarge) {
				t.Errorf("Extract: %v, want ErrTooLarge", err)
			}
		})
	}
}

// TestRustPathsAndReferences checks that the paths of the glob imports and
// the references of a file add up to one size. Each half alone is below
// nodeid.MaxSize.
func TestRustPathsAndReferences(t *testing.T) {
	const calls = 1000
	var globs, names strings.Builder
	for i := range calls {
		fmt.Fprintf(&globs, "use m%d::*;\n", i)
		fmt.Fprintf(&names, "n%d();", i)
	}
	paths := "mod m { " + globs.String() + "fn f() { " + names.String() + " } }\n"
	references := "fn g(x: " + strings.Repeat("T", nodeid.MaxSize/2/calls) + ") { " + strings.Repeat("x.a();", calls) + " }\n"
	for name, tc := range map[string]struct {
		src  string
		want error
	}{
		"paths":      {paths, nil},
		"references": {references, nil},
		"both":       {paths + references, nodeid.ErrTooLarge},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := extractWithin(t, tc.src); !errors.Is(err, tc.want) {
				t.Errorf("Extract: %v, want %v", err, tc.want)
			}
		})
	}
}

// TestRustGlobPathsCount checks the size that the lookup of a name counts: 32
// bytes and the length of the path for each glob import that gives one.
func TestRustGlobPathsCount(t *testing.T) {
	// counted returns the size that src counts, with a lookup of ok in the
	// module m or with none.
	counted := func(t *testing.T, src string, lookup bool) int {
		tree, err := newTestParser(t).Parse([]byte(src), nil)
		if err != nil {
			t.Fatal(err)
		}
		defer tree.Close()
		root := tree.Inner().(*tree_sitter.Tree).RootNode()
		return sort.Search(1000, func(size int) bool {
			return nodeid.Bounded(func() error {
				alloc := nodeid.NewAllocator("src/m.rs")
				alloc.AddSize(nodeid.MaxSize - size)
				for _, s := range newScopes(alloc, "k", "src/m.rs", root, []byte(src)) {
					if lookup && s.path == "m" {
						s.globbed("ok", valueNames)
					}
				}
				return nil
			}) == nil
		})
	}
	const own = "mod own { pub fn ok() {} }\n"
	for name, tc := range map[string]struct {
		src  string
		want int
	}{
		"no glob":                {own + "mod m { }", 0},
		"another file":           {own + "mod m { use other::*; }", 32 + len("other::ok")},
		"two other files":        {own + "mod m { use a::*; use b::*; }", 2 * (32 + len("a::ok"))},
		"a module of the file":   {own + "mod m { use super::own::*; }", 32 + len("own::ok")},
		"both, and a text of it": {own + "mod m { use super::own::*; use a::*; }", 32 + 2*len("own::ok") + 32 + len("a::ok")},
	} {
		t.Run(name, func(t *testing.T) {
			if got := counted(t, tc.src, true) - counted(t, tc.src, false); got != tc.want {
				t.Errorf("the lookup counts %d bytes, want %d", got, tc.want)
			}
		})
	}
}

// TestRustNameLimits checks that the extractor reads a file of the largest
// size whose names repeat each other's text. Without the limits of scope.go,
// the time or the memory grows with the square of the size of the file.
func TestRustNameLimits(t *testing.T) {
	long := strings.Repeat("m", 1024)
	for _, tc := range []struct {
		name, src string
		// aliases holds the aliases of the calls of ok and near.
		aliases []string
		// modules holds the modules of the functions named ok.
		modules []string
		// tooLarge marks a file above nodeid.MaxSize.
		tooLarge bool
	}{
		{
			name: "a chain of imports",
			src: fill("use a::near; use near as ok; fn f() { ok(); n0(); }\n", func(i int) string {
				return fmt.Sprintf("use n%d::n%d;\n", i+1, i)
			}),
			aliases: []string{"a"},
		},
		{
			name: "a long module name",
			src: fill("mod short { fn ok() {} }\nmod "+long+" { fn ok() {}\n", func(int) string {
				return "fn f(){}"
			}) + "}",
			tooLarge: true,
		},
		{
			name: "a long path of an import",
			src: fill("use a::ok;\nuse a::"+long+"::b;\nfn f() { ok(); }\n", func(i int) string {
				return fmt.Sprintf("use b::n%d;\n", i)
			}),
			aliases: []string{"a"},
		},
		{
			name: "globs of many files and calls of many names",
			src: fill("use a::ok;\nfn f() { ok(); }\n", func(i int) string {
				return fmt.Sprintf("use a::m%d::*; fn g%d() { n%d(); }\n", i, i, i)
			}),
			tooLarge: true,
		},
		{
			name: "globs of many files and a call of a long name",
			src: fill("use a::ok;\nfn f() { ok(); "+strings.Repeat("n", parser.MaxSourceBytes/2)+"(); }\n", func(i int) string {
				return fmt.Sprintf("use a::m%d::*;\n", i)
			}),
			tooLarge: true,
		},
		{
			name: "a path of many names",
			src: "use a::ok;\nmod m { pub use super::m; }\nfn f() { ok(); " +
				strings.Repeat("m::", parser.MaxTreeDepth-32) + "near(); }\n",
			aliases: []string{"a", goextract.UnknownAlias("scoped_identifier")},
		},
		{
			name: "a long path of a glob",
			src: fill("use a::ok;\nuse "+strings.Repeat("z", parser.MaxSourceBytes/2)+"::*;\nfn f() { ok(); }\n", func(i int) string {
				return fmt.Sprintf("fn g%d() { n%d(); }\n", i, i)
			}),
			tooLarge: true,
		},
		{
			name: "many imports of one name",
			src: "use a::ok;\nuse b::{" + strings.Repeat("self,", parser.MaxSourceBytes/40) + "};\nfn f() { ok(); " +
				strings.Repeat("b();", parser.MaxSourceBytes/40) + " }\n",
			aliases: []string{"a"},
		},
		{
			name: "many imports and calls of many names",
			src: fill("use a::ok;\nuse b::{"+strings.Repeat("c,", parser.MaxSourceBytes/4)+"};\nfn f() { ok(); }\n", func(i int) string {
				return fmt.Sprintf("fn g%d() { n%d(); }\n", i, i)
			}),
			tooLarge: true,
		},
		{
			name: "a chain of imports and calls of each name",
			src: fill("use a::ok;\nuse a::x as n0;\nfn f() { ok(); }\n", func(i int) string {
				return fmt.Sprintf("use n%d as n%d;\nfn g%d() { n%d(); }\n", i, i+1, i, i+1)
			}),
			aliases: []string{"a"},
		},
		{
			// The lookup of each name reads the one before it twice.
			name: "imports whose path names one import twice",
			src: fill("use a::ok;\nfn f() { ok(); }\nmod m0 { pub use super::m0; }\nfn g() { m90(); }\n", func(i int) string {
				return fmt.Sprintf("mod p%d { pub use super::m%d as q; pub use super::m%d as r; }\nuse p%d::q::r as m%d;\n", i, i, i, i, i+1)
			}),
			aliases: []string{"a"},
		},
		{
			name: "a long path before a list",
			src: "use a::ok;\nfn f() { ok(); }\nuse " + strings.Repeat("z", parser.MaxSourceBytes/2) + "::{" +
				strings.Repeat("a,", parser.MaxSourceBytes/5) + "};\n",
			tooLarge: true,
		},
		{
			name: "type parameters of an impl block and its methods",
			src: "use a::ok;\nfn f() { ok(); }\nstruct S;\nimpl<" + strings.Repeat("T,", parser.MaxSourceBytes/4) + "> S { " +
				strings.Repeat("fn m() {}", parser.MaxSourceBytes/20) + " }\n",
			aliases: []string{"a"},
		},
		{
			// The name a can be the import that the lists hold.
			name: "lists inside lists",
			src: "use a::ok;\nfn f() { ok(); }\nuse " + strings.Repeat("{", parser.MaxTreeDepth-32) + "b" +
				strings.Repeat("}", parser.MaxTreeDepth-32) + ";\n",
			aliases: []string{goextract.UnknownAlias("identifier")},
		},
		{
			name: "globs of many modules that declare one name",
			src: fill("use a::ok;\nfn f() { ok(); }\n", func(i int) string {
				return fmt.Sprintf("mod m%d { use super::*; pub fn x() {} fn g() { y(); } }\nuse m%d::*;\n", i, i)
			}),
			aliases: []string{"a"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := tc.src
			if len(src) > parser.MaxSourceBytes {
				src = src[:parser.MaxSourceBytes]
			}
			result, err := extractWithin(t, src)
			if tooLarge := errors.Is(err, nodeid.ErrTooLarge); tooLarge != tc.tooLarge || err != nil && !tooLarge || result.Err != nil {
				t.Fatalf("Extract: %v, %v; want ErrTooLarge: %v", err, result.Err, tc.tooLarge)
			}
			var modules []string
			for _, en := range result.Nodes {
				if en.Node.Name == "ok" {
					modules = append(modules, en.Node.Module)
				}
			}
			if !slices.Equal(modules, tc.modules) {
				t.Errorf("the functions named ok are in the modules %.80q, want %q", modules, tc.modules)
			}
			var aliases []string
			for _, ref := range result.Unresolved {
				if ref.Kind == goextract.RefKindCalls && (ref.Name == "ok" || ref.Name == "near") {
					aliases = append(aliases, ref.PkgAlias)
				}
			}
			if !slices.Equal(aliases, tc.aliases) {
				t.Errorf("the calls of ok and near have the aliases %q, want %q", aliases, tc.aliases)
			}
		})
	}
}

// TestRustMacroParserError: a macro at the end of a file of the largest size
// needs one byte more for the parse of its arguments. The file fails, and
// does not lose the call without a reason.
func TestRustMacroParserError(t *testing.T) {
	const macro = "m!(g())"
	for size, want := range map[int]error{parser.MaxSourceBytes - 1: nil, parser.MaxSourceBytes: parser.ErrSourceTooLarge} {
		src := strings.Repeat("\n", size-len(macro)) + macro
		result, err := Extract(newTestParser(t), "mylib", "src/lib.rs", []byte(src))
		if err != nil || !errors.Is(result.Err, want) {
			t.Errorf("a file of %d bytes: %v, %v, want %v", size, err, result.Err, want)
		}
	}
}
