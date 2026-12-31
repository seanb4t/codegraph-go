package cgo

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/seanb4t/codegraph-go/internal/parser"
	"github.com/seanb4t/codegraph-go/internal/testtree"
)

func TestParseRefusesADeepTree(t *testing.T) {
	grammars := map[string]func() (*CGoParser, error){
		"c": NewCParser, "cpp": NewCppParser, "csharp": NewCSharpParser, "go": NewGoParser,
		"java": NewJavaParser, "javascript": NewJavaScriptParser, "kotlin": NewKotlinParser,
		"php": NewPHPParser, "python": NewPythonParser, "ruby": NewRubyParser, "rust": NewRustParser,
		"swift": NewSwiftParser, "tsx": NewTSXParser, "typescript": NewTypeScriptParser,
	}
	for language, newParser := range grammars {
		t.Run(language, func(t *testing.T) {
			p, err := newParser()
			if err != nil {
				t.Fatalf("new parser: %v", err)
			}
			defer p.Close()
			parse := func(operands int) error {
				tree, err := p.Parse([]byte(testtree.NestedSource(t, language, operands)), nil)
				if (tree == nil) != (err != nil) {
					t.Fatalf("Parse of %d operands gives the tree %v and the error %v", operands, tree, err)
				}
				_ = tree.Close()
				return err
			}
			if err := parse(5_000); err != nil {
				t.Errorf("Parse below the limit: %v", err)
			}
			if err := parse(11_000); !errors.Is(err, parser.ErrTreeTooDeep) {
				t.Errorf("Parse above the limit gives the error %v, want ErrTreeTooDeep", err)
			}
		})
	}
}

// TestParseDepthLimit parses the two sides of the limit. The statement
// around the sum has four levels, and a sum of one operand has one.
func TestParseDepthLimit(t *testing.T) {
	p, err := NewGoParser()
	if err != nil {
		t.Fatalf("NewGoParser: %v", err)
	}
	defer p.Close()
	const around = 5

	tree, err := p.Parse([]byte(testtree.NestedSource(t, "go", parser.MaxTreeDepth-around)), nil)
	if err != nil {
		t.Fatalf("Parse of %d levels: %v", parser.MaxTreeDepth, err)
	}
	_ = tree.Close()
	if _, err := p.Parse([]byte(testtree.NestedSource(t, "go", parser.MaxTreeDepth-around+1)), nil); !errors.Is(err, parser.ErrTreeTooDeep) {
		t.Errorf("Parse of %d levels gives the error %v, want ErrTreeTooDeep", parser.MaxTreeDepth+1, err)
	}

	source := testtree.NestedSource(t, "go", parser.MaxTreeDepth)
	start := uint(strings.Index(source, "1 +"))
	_, err = p.ParseRange([]byte(source), parser.Range{
		StartByte: start, EndByte: uint(len(source)),
		StartRow: 2, StartCol: 12, EndRow: 3,
	})
	if !errors.Is(err, parser.ErrTreeTooDeep) {
		t.Errorf("ParseRange of a deep range gives the error %v, want ErrTreeTooDeep", err)
	}
}

// TestDeeperThan compares deeperThan with a plain walk, on trees where the
// deepest path is not the first one and where many nodes are not deep.
func TestDeeperThan(t *testing.T) {
	sum := func(operands int) string { return "1" + strings.Repeat(" + 1", operands) }
	wide := strings.Repeat("var a = 1\n", 300)
	for name, body := range map[string]string{
		"empty":                "",
		"one declaration":      "var a = 1\n",
		"many shallow":         wide,
		"deep first":           "var a = " + sum(40) + "\n" + wide,
		"deep last":            wide + "var a = " + sum(40) + "\n",
		"deep between":         wide + "var a = " + sum(40) + "\n" + wide,
		"two deep, second won": "var a = " + sum(40) + "\nvar b = " + sum(41) + "\n",
	} {
		t.Run(name, func(t *testing.T) {
			p, err := NewGoParser()
			if err != nil {
				t.Fatalf("NewGoParser: %v", err)
			}
			defer p.Close()
			tree, err := p.Parse(fmt.Appendf(nil, "package p\n%s", body), nil)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			defer tree.Close()
			root := tree.Inner().(*tree_sitter.Tree).RootNode()
			levels := levelsOf(root)
			if deeperThan(root, levels) {
				t.Errorf("deeperThan(%d) is true for a tree of %d levels", levels, levels)
			}
			if !deeperThan(root, levels-1) {
				t.Errorf("deeperThan(%d) is false for a tree of %d levels", levels-1, levels)
			}
		})
	}
}

func levelsOf(n *tree_sitter.Node) uint {
	deepest := uint(0)
	for i := range n.ChildCount() {
		deepest = max(deepest, levelsOf(n.Child(i)))
	}
	return deepest + 1
}
