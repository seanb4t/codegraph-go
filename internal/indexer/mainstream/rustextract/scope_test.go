package rustextract

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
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
	whole := nestedModules(parser.MaxSourceBytes / len(nestedModules(1)))
	for _, tc := range []struct{ name, src string }{
		{"one module below the limit", nestedModules(maxModuleDepth + 1)},
		{"a file at the size limit", whole + strings.Repeat("\n", parser.MaxSourceBytes-len(whole))},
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
			if !ok || len(want) > maxModuleDepth || strings.Join(want, "::") != en.Node.Module {
				t.Errorf("%s has the module %q, and the modules around it are %q", decl, en.Node.Module, want)
			}
		}
	})
}

// moduleChains maps the place of each declaration below root to the names
// of the inline modules around it, from the outer one to the inner one.
func moduleChains(root *tree_sitter.Node, src []byte) map[[2]int32][]string {
	out := map[[2]int32][]string{}
	var walk func(n *tree_sitter.Node, around []string)
	walk = func(n *tree_sitter.Node, around []string) {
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
