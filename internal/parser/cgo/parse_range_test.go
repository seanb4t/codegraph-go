package cgo

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_rust "github.com/tree-sitter/tree-sitter-rust/bindings/go"

	"github.com/seanb4t/codegraph-go/internal/parser"
)

// rangeSource holds the call that TestCGoParseRange parses alone. The call
// starts at row 1, column 4 and ends in the next row.
const rangeSource = "fn a() {\n    free(1,\n      2);\n}\n"

// callRange returns the range of the call and its semicolon in
// rangeSource.
func callRange() parser.Range {
	start := strings.Index(rangeSource, "free")
	end := strings.Index(rangeSource, ";") + 1
	return parser.Range{
		StartByte: uint(start), EndByte: uint(end),
		StartRow: 1, StartCol: 4, EndRow: 2, EndCol: 9,
	}
}

// parsedRoot returns the root of the tree that a parse gave, and closes
// the tree at the end of the test.
func parsedRoot(t *testing.T, tree *parser.Tree, err error) *tree_sitter.Node {
	t.Helper()
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	t.Cleanup(func() { tree.Close() })
	return tree.Inner().(*tree_sitter.Tree).RootNode()
}

func TestCGoParseRange(t *testing.T) {
	newParser := func(t *testing.T) *CGoParser {
		t.Helper()
		p, err := NewRustParser()
		if err != nil {
			t.Fatalf("NewRustParser: %v", err)
		}
		t.Cleanup(func() { p.Close() })
		return p
	}
	// wantWhole checks that the parser reads all of rangeSource.
	wantWhole := func(t *testing.T, p *CGoParser) {
		t.Helper()
		tree, err := p.Parse([]byte(rangeSource), nil)
		root := parsedRoot(t, tree, err)
		if got := root.NamedChild(0); got == nil || got.Kind() != "function_item" || got.EndByte() != uint(len(rangeSource)-1) {
			t.Errorf("a whole parse gives %s, want the function item of the whole source", root.ToSexp())
		}
	}
	atLimit := func(size int) []byte {
		return append([]byte(rangeSource), bytes.Repeat([]byte("\n"), size-len(rangeSource))...)
	}

	t.Run("a node has its position in the whole source", func(t *testing.T) {
		tree, err := newParser(t).ParseRange([]byte(rangeSource), callRange())
		root := parsedRoot(t, tree, err)
		if root.HasError() || root.NamedChildCount() != 1 {
			t.Fatalf("the range gives %s, want one statement with no error", root.ToSexp())
		}
		call := root.NamedChild(0).NamedChild(0)
		if call.Kind() != "call_expression" {
			t.Fatalf("the statement holds a %s, want a call_expression", call.Kind())
		}
		if got := call.Utf8Text([]byte(rangeSource)); got != "free(1,\n      2)" {
			t.Errorf("text = %q", got)
		}
		if got, want := call.StartPosition(), (tree_sitter.Point{Row: 1, Column: 4}); got != want {
			t.Errorf("start = %v, want %v", got, want)
		}
		if got, want := call.EndPosition(), (tree_sitter.Point{Row: 2, Column: 8}); got != want {
			t.Errorf("end = %v, want %v", got, want)
		}
	})
	t.Run("a whole parse after a range parse", func(t *testing.T) {
		p := newParser(t)
		tree, err := p.ParseRange([]byte(rangeSource), callRange())
		parsedRoot(t, tree, err)
		wantWhole(t, p)
	})
	t.Run("a whole parse after a range parse that fails", func(t *testing.T) {
		// A parser with no language sets the range, and then its parse fails.
		p := &CGoParser{inner: tree_sitter.NewParser()}
		t.Cleanup(func() { p.Close() })
		if _, err := p.ParseRange([]byte(rangeSource), callRange()); !errors.Is(err, ErrParseFailed) {
			t.Fatalf("ParseRange = %v, want ErrParseFailed", err)
		}
		if err := p.inner.SetLanguage(tree_sitter.NewLanguage(tree_sitter_rust.Language())); err != nil {
			t.Fatal(err)
		}
		wantWhole(t, p)
	})
	t.Run("a source at the size limit", func(t *testing.T) {
		tree, err := newParser(t).ParseRange(atLimit(parser.MaxSourceBytes), callRange())
		if root := parsedRoot(t, tree, err); root.HasError() || root.NamedChildCount() != 1 {
			t.Errorf("the range gives %s, want one statement with no error", root.ToSexp())
		}
	})
	t.Run("a source over the size limit", func(t *testing.T) {
		tree, err := newParser(t).ParseRange(atLimit(parser.MaxSourceBytes+1), callRange())
		if tree != nil || !errors.Is(err, parser.ErrSourceTooLarge) {
			t.Errorf("ParseRange = %v, %v, want no tree and ErrSourceTooLarge", tree, err)
		}
	})
	t.Run("a range that ends after the source", func(t *testing.T) {
		r := callRange()
		r.EndByte = uint(len(rangeSource)) + 1
		if tree, err := newParser(t).ParseRange([]byte(rangeSource), r); tree != nil || err == nil {
			t.Errorf("ParseRange = %v, %v, want no tree and an error", tree, err)
		}
	})
	t.Run("a range that starts after its end", func(t *testing.T) {
		r := callRange()
		r.StartByte = r.EndByte + 1
		if tree, err := newParser(t).ParseRange([]byte(rangeSource), r); tree != nil || err == nil {
			t.Errorf("ParseRange = %v, %v, want no tree and an error", tree, err)
		}
	})
}

var _ parser.RangeParser = (*CGoParser)(nil)
