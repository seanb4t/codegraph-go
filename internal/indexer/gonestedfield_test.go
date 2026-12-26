package indexer

import (
	"testing"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/query"
	"github.com/seanb4t/codegraph-go/internal/schema"
	"github.com/seanb4t/codegraph-go/internal/testtree"
)

// TestGoNestedFieldNodes checks the field nodes of a Go struct with no
// name that is the type of a field, or that the type of a field points
// to: the qualified name of each, the field that contains it, and the
// type that it records.
func TestGoNestedFieldNodes(t *testing.T) {
	const file = "a.go"
	root, storeDir := testtree.Write(t, map[string]string{
		"go.mod": "module x\n\ngo 1.24\n",
		file: `package x

type Set struct{}

type DB struct {
	mu struct {
		versions *Set
		log      struct {
			queue *Set
		}
	}
	ptr *struct {
		target *Set
	}
	left, right struct{ side *Set }
	plain *Set
}
`,
	}), t.TempDir()
	if _, err := Run(root, storeDir, Options{}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	g := readGraph(t, storeDir)

	fields := make(map[string]*schema.Node)
	for _, n := range g.nodes {
		if n.Kind == goextract.KindField {
			if fields[n.QualifiedName] != nil {
				t.Errorf("two field nodes have the qualified name %s", n.QualifiedName)
			}
			fields[n.QualifiedName] = n
		}
	}
	owners := make(map[string]string)
	for _, e := range g.edges {
		if e.Kind == goextract.RefKindContains {
			owners[e.Target] = e.Source
		}
	}
	db := g.node(t, file, goextract.KindStruct, "DB", "")

	cases := []struct {
		scenario             string
		qualified, name      string
		owner                string
		wantType, wantModule string
	}{
		{"an outer field records no type", "DB.mu", "mu", "", "", ""},
		{"one level", "DB.mu.versions", "versions", "DB.mu", "*Set", "x"},
		{"an inner field that is an outer field", "DB.mu.log", "log", "DB.mu", "", ""},
		{"two levels", "DB.mu.log.queue", "queue", "DB.mu.log", "*Set", "x"},
		{"a pointer to a struct with no name records no type", "DB.ptr", "ptr", "", "", ""},
		{"a field behind a pointer", "DB.ptr.target", "target", "DB.ptr", "*Set", "x"},
		{"the first name of two with one struct", "DB.left.side", "side", "DB.left", "*Set", "x"},
		{"the second name of two with one struct records no type", "DB.right", "right", "", "", ""},
		{"a field of a named type", "DB.plain", "plain", "", "*Set", "x"},
	}
	for _, c := range cases {
		t.Run(c.scenario, func(t *testing.T) {
			n := fields[c.qualified]
			if n == nil {
				t.Fatalf("the index holds no field node %s", c.qualified)
			}
			if n.Name != c.name {
				t.Errorf("%s has the name %q, want %q", c.qualified, n.Name, c.name)
			}
			wantOwner := db.Id
			if c.owner != "" {
				outer := fields[c.owner]
				if outer == nil {
					t.Fatalf("the index holds no field node %s", c.owner)
				}
				wantOwner = outer.Id
			}
			if owners[n.Id] != wantOwner {
				t.Errorf("%s is contained by %s, want %s", c.qualified, g.describe(owners[n.Id]), g.describe(wantOwner))
			}
			if n.DeclaredType != c.wantType || n.DeclaredTypeModule != c.wantModule {
				t.Errorf("%s records the type %q in the module %q, want %q in %q",
					c.qualified, n.DeclaredType, n.DeclaredTypeModule, c.wantType, c.wantModule)
			}
		})
	}

	t.Run("the first name of two owns the fields of their struct", func(t *testing.T) {
		if n := fields["DB.right.side"]; n != nil {
			t.Errorf("the index holds the field node %s, want the fields of the struct under DB.left only", n.QualifiedName)
		}
	})

	t.Run("a search for the inner name", func(t *testing.T) {
		r, closeFn := openSnapshot(t, storeDir)
		defer closeFn()
		found, err := query.New(r).Search("versions", "", 0)
		if err != nil {
			t.Fatalf("Search: %v", err)
		}
		for _, loc := range found {
			if loc.Name == "versions" && loc.Kind == goextract.KindField {
				return
			}
		}
		t.Errorf("a search for versions lists %v, want the field versions", found)
	})
}
