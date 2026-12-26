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

const tsDeclaredHolder = `import { Remote } from "./remote";
import { Counter as Local } from "./counter";
import * as ns from "./counter";

class Counter {}

function make(): any { return null; }

class Holder {
  counter: Counter;
  inferred = new Counter();
  remote: Remote;
  renamed: Local[];
  spaced: ns.Counter;
  count = 0;
}

const annotated: Counter = make();
const inferred = new Counter();
const viaAlias = new Local();
const viaSpace = new ns.Counter();
const called = make();
const limit = 10;
const loose = make() as Counter;
const { left, right }: Holder = make();
`

const jsDeclaredHolder = `import { Remote } from "./remote";
import { Counter as Local } from "./counter";

class Counter {}

function make() { return null; }

class Holder {
  inferred = new Counter();
  remote = new Remote();
  count = 0;
}

const inferred = new Counter();
const viaAlias = new Local();
const called = make();
const limit = 10;
const { left, right } = make();
`

const javaDeclaredHolder = `package p;

import q.Remote;

public class Holder {
    Counter counter;
    static Counter typed = new Counter();
    Counter[] many;
    Remote remote;
    q.Remote qualified;
    int count;
}
`

// TestDeclaredTypeOnDataNodes checks the type and the module that the node
// of a field, a variable or a constant records, and that the type is no
// part of the node id.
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
		{"typescript", map[string]string{
			"src/counter.ts": "export class Counter {}\n",
			"src/remote.ts":  "export class Remote {}\n",
			"src/holder.ts":  tsDeclaredHolder,
		}, []declaredCase{
			{"a field with an annotation", "src/holder.ts", goextract.KindField, "counter", "Counter", "src/holder"},
			{"a field with a new initializer", "src/holder.ts", goextract.KindField, "inferred", "Counter", "src/holder"},
			{"a field of a type that the file imports", "src/holder.ts", goextract.KindField, "remote", "Remote", "src/remote"},
			{"a field of a type under another local name", "src/holder.ts", goextract.KindField, "renamed", "Counter[]", "src/counter"},
			{"a field of a type of a namespace import", "src/holder.ts", goextract.KindField, "spaced", "ns.Counter", "src/counter"},
			{"a field with a literal", "src/holder.ts", goextract.KindField, "count", "", ""},
			{"a constant with an annotation", "src/holder.ts", goextract.KindConstant, "annotated", "Counter", "src/holder"},
			{"a constant with a new initializer", "src/holder.ts", goextract.KindConstant, "inferred", "Counter", "src/holder"},
			{"a constant with new of another local name", "src/holder.ts", goextract.KindConstant, "viaAlias", "Counter", "src/counter"},
			{"a constant with new through a namespace import", "src/holder.ts", goextract.KindConstant, "viaSpace", "Counter", "src/counter"},
			{"a constant with a call", "src/holder.ts", goextract.KindConstant, "called", "", ""},
			{"a constant with a literal", "src/holder.ts", goextract.KindConstant, "limit", "", ""},
			{"a constant with an as expression", "src/holder.ts", goextract.KindConstant, "loose", "", ""},
			{"the first name of a destructuring declarator", "src/holder.ts", goextract.KindConstant, "left", "", ""},
			{"the second name of a destructuring declarator", "src/holder.ts", goextract.KindConstant, "right", "", ""},
		}},
		{"javascript", map[string]string{
			"src/counter.js": "export class Counter {}\n",
			"src/remote.js":  "export class Remote {}\n",
			"src/holder.js":  jsDeclaredHolder,
		}, []declaredCase{
			{"a field with a new initializer", "src/holder.js", goextract.KindField, "inferred", "Counter", "src/holder"},
			{"a field with new of a type that the file imports", "src/holder.js", goextract.KindField, "remote", "Remote", "src/remote"},
			{"a field with a literal", "src/holder.js", goextract.KindField, "count", "", ""},
			{"a constant with a new initializer", "src/holder.js", goextract.KindConstant, "inferred", "Counter", "src/holder"},
			{"a constant with new of another local name", "src/holder.js", goextract.KindConstant, "viaAlias", "Counter", "src/counter"},
			{"a constant with a call", "src/holder.js", goextract.KindConstant, "called", "", ""},
			{"a constant with a literal", "src/holder.js", goextract.KindConstant, "limit", "", ""},
			{"the first name of a destructuring declarator", "src/holder.js", goextract.KindConstant, "left", "", ""},
		}},
		{"java", map[string]string{
			"p/Counter.java": "package p;\n\npublic class Counter {}\n",
			"q/Remote.java":  "package q;\n\npublic class Remote {}\n",
			"p/Holder.java":  javaDeclaredHolder,
		}, []declaredCase{
			{"an instance field", "p/Holder.java", goextract.KindField, "counter", "Counter", "p"},
			{"a static field with an initializer", "p/Holder.java", goextract.KindField, "typed", "Counter", "p"},
			{"a field with an array type", "p/Holder.java", goextract.KindField, "many", "Counter[]", "p"},
			{"a field of a type that the file imports", "p/Holder.java", goextract.KindField, "remote", "Remote", "q"},
			{"a field of a type with a package qualifier", "p/Holder.java", goextract.KindField, "qualified", "q.Remote", "q"},
			{"a field of a built-in type", "p/Holder.java", goextract.KindField, "count", "int", "p"},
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
				if goextract.IsDeferred(n.DeclaredType) || n.DeclaredType == n.Id {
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

// TestTypesThatRecordNothing checks the declarations whose node records no
// type: a type past the length limit, a type whose qualifier names no
// import of the file, and a TypeScript type that names no type. A type at
// the limit and a union type record their text.
func TestTypesThatRecordNothing(t *testing.T) {
	atLimit := strings.Repeat("T", goextract.MaxRecordedTypeLen)
	past := atLimit + "T"
	groups := []struct {
		language string
		files    map[string]string
		cases    []declaredCase
	}{
		{"go", map[string]string{
			"go.mod": "module example.com/m\n\ngo 1.24\n",
			"p/p.go": "package p\n\nimport \"example.com/dep/v2\"\n\nvar atLimit " + atLimit + "\n\nvar past " + past + "\n\n" +
				"var first, second " + past + "\n\nvar lit = " + past + "{}\n\ntype DB struct {\n\tdb *dep.DB\n\tlong " + past + "\n\tsent chan dep.DB\n}\n\n" +
				"var table = [...]dep.DB{}\n",
		}, []declaredCase{
			{"a type at the limit", "p/p.go", goextract.KindVariable, "atLimit", atLimit, "example.com/m/p"},
			{"a type past the limit", "p/p.go", goextract.KindVariable, "past", "", ""},
			{"the second name of a type past the limit", "p/p.go", goextract.KindVariable, "second", "", ""},
			{"a literal of a type past the limit", "p/p.go", goextract.KindVariable, "lit", "", ""},
			{"a field of a type past the limit", "p/p.go", goextract.KindField, "long", "", ""},
			{"a qualifier that names no import", "p/p.go", goextract.KindField, "db", "", ""},
			{"a channel of a type whose qualifier names no import", "p/p.go", goextract.KindField, "sent", "", ""},
			{"an array literal of a type whose qualifier names no import", "p/p.go", goextract.KindVariable, "table", "", ""},
		}},
		{"typescript", map[string]string{
			"src/h.ts": "import { " + past + " as Short } from \"./other\";\n" +
				"export class Counter {}\nfunction make(): any { return null }\nexport class Holder {\n" +
				"  renamed: Short;\n  made = new Short();\n" +
				"  atLimit: " + atLimit + ";\n  past: " + past + ";\n  qualified: NodeJS.Counter;\n" +
				"  indexed: Counter[\"x\"];\n  object: { items: Counter[] };\n" +
				"  conditional: string extends object ? string : Counter;\n  query: typeof make;\n" +
				"  union: Counter | null;\n  handler: (n: number) => void;\n  frozen: readonly Counter[];\n  names: readonly string[];\n}\n",
		}, []declaredCase{
			{"a type at the limit", "src/h.ts", goextract.KindField, "atLimit", atLimit, "src/h"},
			{"a type past the limit", "src/h.ts", goextract.KindField, "past", "", ""},
			{"a qualifier that names no import", "src/h.ts", goextract.KindField, "qualified", "", ""},
			{"a short local name of a name past the limit", "src/h.ts", goextract.KindField, "renamed", "", ""},
			{"new of a short local name of a name past the limit", "src/h.ts", goextract.KindField, "made", "", ""},
			{"an indexed access type", "src/h.ts", goextract.KindField, "indexed", "", ""},
			{"an object type", "src/h.ts", goextract.KindField, "object", "", ""},
			{"a conditional type", "src/h.ts", goextract.KindField, "conditional", "", ""},
			{"a type query", "src/h.ts", goextract.KindField, "query", "", ""},
			{"a union type", "src/h.ts", goextract.KindField, "union", "Counter | null", "src/h"},
			{"a function type", "src/h.ts", goextract.KindField, "handler", "", ""},
			{"a readonly array type", "src/h.ts", goextract.KindField, "frozen", "readonly Counter[]", "src/h"},
			{"a readonly array of a predefined type", "src/h.ts", goextract.KindField, "names", "readonly string[]", "src/h"},
		}},
		{"java", map[string]string{
			"p/H.java": "package p;\n\nclass H {\n  " + atLimit + " atLimit;\n  " + past + " past;\n}\n",
		}, []declaredCase{
			{"a type at the limit", "p/H.java", goextract.KindField, "atLimit", atLimit, "p"},
			{"a type past the limit", "p/H.java", goextract.KindField, "past", "", ""},
		}},
	}
	for _, group := range groups {
		t.Run(group.language, func(t *testing.T) {
			g := indexTree(t, group.files)
			for _, c := range group.cases {
				t.Run(c.scenario, func(t *testing.T) {
					n := g.node(t, c.file, c.kind, c.name, "")
					if n.DeclaredType != c.wantType || n.DeclaredTypeModule != c.wantM {
						t.Errorf("%s %s records the type %.40q in the module %q, want %.40q in %q",
							c.kind, c.name, n.DeclaredType, n.DeclaredTypeModule, c.wantType, c.wantM)
					}
				})
			}
		})
	}
}
