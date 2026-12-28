package symbols

import (
	"fmt"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/indexer/nodeid"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// TestPickKeepsModulesApart checks that Pick takes the first copy of each
// declaration, and that the declarations of two modules are no copies of
// each other. Each case runs for several names, because the ids of a name
// decide whether a wrong group shows in the result.
func TestPickKeepsModulesApart(t *testing.T) {
	const file, key = "src/lib.rs", "()"
	copyOf := func(module, name string, n int) Candidate {
		id := nodeid.DeclID(goextract.KindFunction, nodeid.ScopedName(module, name), file, key)
		if n > 1 {
			id = nodeid.OrdinalID(goextract.KindFunction, nodeid.ScopedName(module, name), file, key, n)
		}
		return CandidateOf(&schema.Node{Id: id, Kind: goextract.KindFunction, Name: name, QualifiedName: name, Module: module, FilePath: file})
	}
	type decl struct {
		module string
		n      int
	}
	cases := []struct {
		name  string
		cands []decl
		// firsts are the first copies of the groups. Pick takes the one
		// with the lowest id.
		firsts []decl
	}{
		{"the file and a module", []decl{{"", 1}, {"a", 1}}, []decl{{"", 1}, {"a", 1}}},
		{"two modules with two copies each", []decl{{"a", 2}, {"b", 2}, {"b", 1}, {"a", 1}}, []decl{{"a", 1}, {"b", 1}}},
		{"two copies in one module", []decl{{"a", 2}, {"a", 1}}, []decl{{"a", 1}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for i := range 16 {
				name := fmt.Sprintf("f%d", i)
				var cands []Candidate
				for _, d := range c.cands {
					cands = append(cands, copyOf(d.module, name, d.n))
				}
				want := copyOf(c.firsts[0].module, name, 1).ID
				for _, d := range c.firsts[1:] {
					want = min(want, copyOf(d.module, name, 1).ID)
				}
				if got := Pick(cands); got != want {
					t.Errorf("Pick(%s) = %s, want %s", name, got, want)
				}
			}
		})
	}
}
