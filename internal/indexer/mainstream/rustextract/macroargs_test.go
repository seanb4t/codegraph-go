package rustextract

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	tree_sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/parser"
)

// span is the place of a call: the 1-based lines and the 0-based columns
// of its start and its end.
type span struct {
	line, col, endLine, endCol int32
}

// spanOf returns the place of the first text in src.
func spanOf(t *testing.T, src, text string) span {
	t.Helper()
	at := strings.Index(src, text)
	if at < 0 {
		t.Fatalf("the source does not hold %q", text)
	}
	place := func(offset int) (line, col int32) {
		before := src[:offset]
		return int32(strings.Count(before, "\n")) + 1, int32(offset - strings.LastIndex(before, "\n") - 1)
	}
	var s span
	s.line, s.col = place(at)
	s.endLine, s.endCol = place(at + len(text))
	return s
}

// callSpans maps the name of each call reference of result to its places.
func callSpans(result goextract.FileResult) map[string][]span {
	out := map[string][]span{}
	for _, u := range result.Unresolved {
		if u.Kind == goextract.RefKindCalls {
			out[u.Name] = append(out[u.Name], span{u.Line, u.Col, u.EndLine, u.EndCol})
		}
	}
	return out
}

func TestMacroArgumentReferencePositions(t *testing.T) {
	const (
		lines = "fn run() {\n    assert_eq!(\n        first(1,\n            2), \"é\", second(),\n    );\n}\n"
		inner = "fn run() {\n    println!(\"{}\", format!(\"{}\",\n        deep(1)));\n}\n"
		limit = "fn run() { assert_eq!(free(), 1); }\n"
	)
	tests := []struct {
		name, src string
		// want maps the name of each call to its text.
		want map[string]string
	}{
		{"an invocation of three lines", lines, map[string]string{"first": "first(1,\n            2)", "second": "second()"}},
		{"a macro inside a macro", inner, map[string]string{"deep": "deep(1)"}},
		{"a file at the size limit", limit + strings.Repeat("\n", parser.MaxSourceBytes-len(limit)), map[string]string{"free": "free()"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Extract(newTestParser(t), "mylib", "src/lib.rs", []byte(tt.src))
			if err != nil || result.Err != nil {
				t.Fatalf("Extract: %v, %v", err, result.Err)
			}
			want := map[string][]span{}
			for name, text := range tt.want {
				want[name] = []span{spanOf(t, tt.src, text)}
			}
			if diff := cmp.Diff(want, callSpans(result), cmp.AllowUnexported(span{})); diff != "" {
				t.Errorf("places of the calls (-want +got):\n%s", diff)
			}
		})
	}
}

// wholeParser is a parser with no parse of a range.
type wholeParser struct{ parser.Parser }

// issueCrate is the crate of issue 478.
const issueCrate = `pub struct Line { end: usize }
impl Line { pub fn width(&self) -> usize { self.end } }
pub fn free() -> usize { 1 }
pub fn plain_free() -> usize { free() }
pub fn macro_free() { assert_eq!(free(), 1); }
pub fn macro_method(l: &Line) { println!("{}", l.width()); }
`

// FuzzMacroArguments checks that the read of macro arguments only adds
// references: the extractor gives each reference that it gives without the
// read, and each other one lies in the arguments of a macro invocation. It
// also checks that no input makes the extractor fail.
func FuzzMacroArguments(f *testing.F) {
	for _, src := range []string{
		issueCrate,
		"fn a() { println!(\"{}\", format!(\"{}\", b(1))); }\n",
		"fn a() { let v = json!({ \"size\": b() }); tracing::info!(%id, size = b()); }\n",
		"fn a() { select! { v = b() => v } run! { b() } }\n",
		"fn a() { check!(b(); }\n",
		"fn b() {}\ncheck!(b())",
		"struct L; impl L { fn w(&self) {} }\nfn a(l: &L) { run!(l.w(), |l: &P| l.w()); l.w(); }\n",
		"struct L; impl L { fn w(&self) {} }\nfn a(l: &L) { run!({ fn i(l: &P) { l.w(); } }); l.w(); }\n",
		"use crate::u::h;\nfn a() { run!(|h| h(1)); h(2); }\n",
		"use crate::u::h;\nfn a() { h(1); }\ncheck!(|h| h(1));\n",
	} {
		f.Add([]byte(src))
	}
	p := newTestParser(f)
	f.Fuzz(func(t *testing.T, src []byte) {
		extract := func(p parser.Parser) goextract.FileResult {
			result, err := Extract(p, "mylib", "src/lib.rs", src)
			if err != nil || result.Err != nil {
				t.Fatalf("Extract: %v, %v", err, result.Err)
			}
			return result
		}
		// without counts the references of the extraction that reads no
		// macro arguments.
		without := map[string]int{}
		for _, u := range extract(wholeParser{p}).Unresolved {
			without[fmt.Sprintf("%+v", u)]++
		}
		var added []goextract.UnresolvedRef
		for _, u := range extract(p).Unresolved {
			if key := fmt.Sprintf("%+v", u); without[key] > 0 {
				without[key]--
			} else {
				added = append(added, u)
			}
		}
		for key, n := range without {
			if n > 0 {
				t.Errorf("the read of macro arguments loses %s", key)
			}
		}
		if len(added) == 0 {
			return
		}
		args := macroArgSpans(t, p, src)
		for _, u := range added {
			if !inSpan(args, span{u.Line, u.Col, u.EndLine, u.EndCol}) {
				t.Errorf("the read of macro arguments adds %+v, which is in no macro arguments", u)
			}
		}
	})
}

// macroArgSpans returns the places of the token trees of the macro
// invocations in the parse of all of src.
func macroArgSpans(t *testing.T, p parser.Parser, src []byte) []span {
	t.Helper()
	tree, err := p.Parse(src, nil)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	defer tree.Close()
	var out []span
	walkDescendants(tree.Inner().(*tree_sitter.Tree).RootNode(), func(n *tree_sitter.Node) bool {
		if parent := n.Parent(); n.Kind() == "token_tree" && parent != nil && parent.Kind() == "macro_invocation" {
			start := n.StartPosition()
			out = append(out, span{int32(start.Row) + 1, int32(start.Column), goextract.EndLine(n), goextract.EndCol(n)})
		}
		return true
	})
	return out
}

// inSpan reports whether one of the places outer holds s.
func inSpan(outer []span, s span) bool {
	for _, o := range outer {
		if (o.line < s.line || o.line == s.line && o.col <= s.col) &&
			(s.endLine < o.endLine || s.endLine == o.endLine && s.endCol <= o.endCol) {
			return true
		}
	}
	return false
}
