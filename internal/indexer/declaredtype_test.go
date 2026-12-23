package indexer

import (
	"maps"
	"strings"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// declaredCase is one data node of a fixture and what it records: the
// type of its declaration and the module where that type resolves. A node
// that records no type has an empty type and an empty module.
type declaredCase struct {
	scenario        string
	file, kind      string
	name            string
	wantType, wantM string
}

const goDeclaredDB = `package db

import (
	"sync"

	"example.com/m/internal/manifest"
)

type Set struct{}

type Other struct{}

type Size int

type DB struct {
	set      *Set
	Versions *manifest.Set
	mu       sync.Mutex
	byName   map[string]*manifest.Set
}

var written *Set

var addr = &Set{}

var lit = Set{}

var viaNew = new(Set)

var remote = &manifest.Set{}

var pool = NewPool()

var limit = 10

var asserted = source.(*Set)

var alias = written

var first, second = pair()

const size Size = 1

var source any

func NewPool() *Set { return nil }

func pair() (*Set, *Set) { return nil, nil }
`

// TestDeclaredTypeOnDataNodes checks the type and the module that the node
// of a field, a variable or a constant records, one case for each scenario
// of the two requirements, and that the type is no part of the node id.
func TestDeclaredTypeOnDataNodes(t *testing.T) {
	const (
		dbFile   = "internal/db/db.go"
		dbModule = "example.com/m/internal/db"
		manifest = "example.com/m/internal/manifest"
	)
	goFiles := map[string]string{
		"go.mod":                        "module example.com/m\n\ngo 1.24\n",
		"internal/manifest/manifest.go": "package manifest\n\ntype Set struct{}\n",
		dbFile:                          goDeclaredDB,
	}
	groups := []struct {
		language string
		files    map[string]string
		cases    []declaredCase
	}{
		{"go", goFiles, []declaredCase{
			{"a pointer field", dbFile, goextract.KindField, "set", "*Set", dbModule},
			{"a field with a qualified type", dbFile, goextract.KindField, "Versions", "*manifest.Set", manifest},
			{"a field of a library type", dbFile, goextract.KindField, "mu", "sync.Mutex", "sync"},
			{"a field with a map type", dbFile, goextract.KindField, "byName", "map[string]*manifest.Set", manifest},
			{"a variable with a written type", dbFile, goextract.KindVariable, "written", "*Set", dbModule},
			{"a variable with the address of a literal", dbFile, goextract.KindVariable, "addr", "*Set", dbModule},
			{"a variable with a composite literal", dbFile, goextract.KindVariable, "lit", "Set", dbModule},
			{"a variable with new", dbFile, goextract.KindVariable, "viaNew", "*Set", dbModule},
			{"a variable with a literal of an imported type", dbFile, goextract.KindVariable, "remote", "*manifest.Set", manifest},
			{"a constant with a written type", dbFile, goextract.KindConstant, "size", "Size", dbModule},
			{"a variable with a call", dbFile, goextract.KindVariable, "pool", "", ""},
			{"a variable with a literal", dbFile, goextract.KindVariable, "limit", "", ""},
			{"a variable with a type assertion", dbFile, goextract.KindVariable, "asserted", "", ""},
			{"a variable with a name", dbFile, goextract.KindVariable, "alias", "", ""},
			{"the first name of a spec with one call", dbFile, goextract.KindVariable, "first", "", ""},
			{"the second name of a spec with one call", dbFile, goextract.KindVariable, "second", "", ""},
		}},
	}
	for _, group := range groups {
		t.Run(group.language, func(t *testing.T) {
			g := indexTree(t, group.files)
			for _, c := range group.cases {
				t.Run(c.scenario, func(t *testing.T) {
					n := g.node(t, c.file, c.kind, c.name, "")
					if n.DeclaredType != c.wantType || n.DeclaredTypeModule != c.wantM {
						t.Errorf("%s %s records the type %q in the module %q, want %q in %q",
							c.kind, c.name, n.DeclaredType, n.DeclaredTypeModule, c.wantType, c.wantM)
					}
				})
			}
			typed := 0
			for _, n := range g.nodes {
				if n.DeclaredType == "" {
					if n.DeclaredTypeModule != "" {
						t.Errorf("%s %s records the module %q with no type", n.Kind, n.QualifiedName, n.DeclaredTypeModule)
					}
					continue
				}
				typed++
				switch n.Kind {
				case goextract.KindField, goextract.KindVariable, goextract.KindConstant:
				default:
					t.Errorf("%s %s records the type %q", n.Kind, n.QualifiedName, n.DeclaredType)
				}
				if n.DeclaredTypeModule == "" {
					t.Errorf("%s %s records the type %q with no module", n.Kind, n.QualifiedName, n.DeclaredType)
				}
				if strings.HasPrefix(n.DeclaredType, goextract.DeferredTypePrefix) || n.DeclaredType == n.Id {
					t.Errorf("%s %s records %q, which is no type as written", n.Kind, n.QualifiedName, n.DeclaredType)
				}
			}
			if typed == 0 {
				t.Errorf("no node of the %s fixture records a type", group.language)
			}
		})
	}

	t.Run("the id of the node", func(t *testing.T) {
		before := indexTree(t, goFiles).node(t, dbFile, goextract.KindField, "set", "")
		changed := maps.Clone(goFiles)
		changed[dbFile] = strings.Replace(goDeclaredDB, "set      *Set", "set      *Other", 1)
		after := indexTree(t, changed).node(t, dbFile, goextract.KindField, "set", "")
		if after.DeclaredType != "*Other" {
			t.Fatalf("the changed field records the type %q, want *Other", after.DeclaredType)
		}
		if before.Id != after.Id {
			t.Errorf("the field id changes with its type: %s, then %s", before.Id, after.Id)
		}
	})
}
