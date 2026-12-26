package indexer

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// qualified returns the node with the qualified name in file, and fails
// the test unless there is exactly one.
func (g *overloadGraph) qualified(t *testing.T, file, qualifiedName string) *schema.Node {
	t.Helper()
	var found []*schema.Node
	for _, n := range g.nodes {
		if n.FilePath == file && n.QualifiedName == qualifiedName {
			found = append(found, n)
		}
	}
	if len(found) != 1 {
		t.Fatalf("the index holds %d nodes %s in %s, want 1", len(found), qualifiedName, file)
	}
	return found[0]
}

// receiverCase is one call through a declaration: the function that
// makes the call, and the declaration that the call's one edge targets,
// as "file qualified name", or "" for a call that stays unresolved.
type receiverCase struct {
	scenario string
	files    map[string]string
	caller   string // "file function"
	want     string
}

// requireReceiverCase indexes the files of c and checks the call edges
// of its caller.
func requireReceiverCase(t *testing.T, c receiverCase) {
	t.Helper()
	g := indexTree(t, c.files)
	file, name, _ := strings.Cut(c.caller, " ")
	caller := g.qualified(t, file, name)
	targets := g.callTargets(caller)
	if c.want == "" {
		if len(targets) != 0 {
			var got []string
			for id := range targets {
				got = append(got, g.describe(id))
			}
			t.Errorf("%s calls %v, want no call edge", name, got)
		}
		return
	}
	file, name, _ = strings.Cut(c.want, " ")
	g.requireOnlyCall(t, caller, g.qualified(t, file, name))
}

// goLayouts returns the Go package p with the declarations and the
// calling code in two files, and in one file.
func goLayouts(decl, use string) map[string]map[string]string {
	const mod = "module example.com/p\n\ngo 1.24\n"
	return map[string]map[string]string{
		"two files": {"go.mod": mod, "types.go": "package p\n\n" + decl, "use.go": "package p\n\n" + use},
		"one file":  {"go.mod": mod, "use.go": "package p\n\n" + decl + "\n" + use},
	}
}

// goSets declares the two types whose method Inc a case can reach.
const goSets = `type Set struct{}

func (s *Set) Inc(n int) {}

type Other struct{}

func (o *Other) Inc(n int) {}
`

// TestGoReceiverThroughDeclarations checks the Go calls whose receiver is
// a field or a variable that a declaration types: the calls that resolve
// through the recorded type, the ones that stay unresolved, and the
// local names that hide a variable of the package.
func TestGoReceiverThroughDeclarations(t *testing.T) {
	cases := []struct {
		scenario  string
		decl, use string
		caller    string
		// want is the qualified name of the target, in the file of the
		// declarations, or "" for a call that stays unresolved.
		want string
	}{
		{"a field of a struct", goSets + "\ntype DB struct{ set *Set }\n",
			"func crossField(d *DB) { d.set.Inc(1) }\n", "crossField", "Set.Inc"},
		{"a chain through a struct with no name in parentheses", goSets + "\ntype DB struct {\n\tmu (struct{ versions *Set })\n}\n",
			"func paren(d *DB) { d.mu.versions.Inc(1) }\n", "paren", "Set.Inc"},
		{"a chain through a struct with no name", goSets + "\ntype DB struct {\n\tmu struct{ versions *Set }\n}\n",
			"func crossNested(d *DB) { d.mu.versions.Inc(1) }\n", "crossNested", "Set.Inc"},
		{"a variable of the package", goSets + "\nvar counter *Set\n",
			"func varCall() { counter.Inc(1) }\n", "varCall", "Set.Inc"},
		{"a variable with an initializer", goSets + "\nvar counter = &Set{}\n",
			"func varCall() { counter.Inc(1) }\n", "varCall", "Set.Inc"},
		{"a field of a field", goSets + "\ntype Inner struct{ set *Other }\n\ntype DB struct{ inner Inner }\n",
			"func chain(d *DB) { d.inner.set.Inc(1) }\n", "chain", "Other.Inc"},
		{"a value with no such field", goSets + "\ntype DB struct{ set *Set }\n",
			"func noField(d *DB) { d.missing.Inc(1) }\n", "noField", ""},
		{"a variable whose initializer is a call", goSets + "\nfunc NewPool() *Set { return nil }\n\nvar pool = NewPool()\n",
			"func viaCall() { pool.Inc(1) }\n", "viaCall", ""},
		{"a field whose type the index does not hold",
			"import \"sync\"\n\ntype Mutex struct{}\n\nfunc (m *Mutex) Lock() {}\n\ntype DB struct{ mu sync.Mutex }\n",
			"func lock(d *DB) { d.mu.Lock() }\n", "lock", ""},
		{"a variable in parentheses", goSets + "\nvar counter *Set\n",
			"func par() { (counter).Inc(1) }\n", "par", "Set.Inc"},
		{"the second of two variables with initializers", goSets + "\nvar first, second = &Set{}, &Other{}\n",
			"func two() { second.Inc(1) }\n", "two", "Other.Inc"},
		{"a field that an embedded struct promotes", goSets + "\ntype Base struct{ set *Set }\n\ntype DB struct{ Base }\n",
			"func promoted(d *DB) { d.set.Inc(1) }\n", "promoted", "Set.Inc"},
		{"a chain that names the embedded struct", goSets + "\ntype Base struct{ set *Set }\n\ntype DB struct{ Base }\n",
			"func named(d *DB) { d.Base.set.Inc(1) }\n", "named", "Set.Inc"},
		{"a chain that names an embedded struct with a field of its own name",
			goSets + "\ntype Wrap struct{ Wrap *Other }\n\nfunc (w Wrap) Inc(n int) {}\n\ntype DB struct{ Wrap }\n",
			"func named(d *DB) { d.Wrap.Inc(1) }\n", "named", "Wrap.Inc"},
		{"a field that a pointer to an embedded struct promotes", goSets + "\ntype Base struct{ set *Other }\n\ntype DB struct{ *Base }\n",
			"func promoted(d *DB) { d.set.Inc(1) }\n", "promoted", "Other.Inc"},
		{"a method of the same name on a struct that the caller's type embeds",
			goSets + "\ntype progress struct{}\n\nfunc (p *progress) Inc(n int) {}\n\ntype Sites struct {\n\tprogress\n\tworkers *Set\n}\n",
			"func (h *Sites) assemble() { h.workers.Inc(1) }\n", "Sites.assemble", "Set.Inc"},

		// A local name hides a variable of the package.
		{"the name of a type switch", goSets + "\nvar v *Set\n",
			"func pick(x any) {\n\tswitch v := x.(type) {\n\tcase *Other:\n\t\tv.Inc(1)\n\t}\n}\n", "pick", ""},
		{"a named result", goSets + "\nvar s *Set\n",
			"func build() (s *Other) {\n\ts.Inc(1)\n\treturn\n}\n", "build", "Other.Inc"},
		{"a named result of a function literal", goSets + "\nvar s *Set\n",
			"func build() {\n\t_ = func() (s *Other) {\n\t\ts.Inc(1)\n\t\treturn\n\t}\n}\n", "build", "Other.Inc"},
		{"a name that a select case receives", goSets + "\nvar r *Set\n",
			"func recv(ch chan any) {\n\tselect {\n\tcase r := <-ch:\n\t\tr.Inc(1)\n\t}\n}\n", "recv", ""},
		{"a name that a select case assigns", goSets + "\nvar r *Set\n",
			"func assign(ch chan *Set) {\n\tselect {\n\tcase r = <-ch:\n\t\tr.Inc(1)\n\t}\n}\n", "assign", "Set.Inc"},
		{"a local constant", goSets + "\nvar limit *Set\n",
			"func local() {\n\tconst limit = 3\n\tlimit.Inc(1)\n}\n", "local", ""},
		{"a type of the function with the name of a variable of the package", goSets + "\nvar counter *Set\n",
			"func local() {\n\ttype counter struct{ Other }\n\tcounter.Inc(counter{}, 1)\n}\n", "local", ""},
		{"a type parameter with the name of a variable of the package", goSets + "\nvar counter *Set\n",
			"func local[counter interface{ Inc(int) }](c counter) { counter.Inc(c, 1) }\n", "local", ""},
		{"a range clause that assigns to a variable of the package", goSets + "\nvar counter *Set\n",
			"func loop(src func() chan *Set) {\n\tfor counter = range src() {\n\t\tcounter.Inc(1)\n\t}\n}\n", "loop", "Set.Inc"},
		{"a local variable with no known type", goSets + "\nvar counter *Set\n",
			"func local(ch chan any) {\n\tcounter := <-ch\n\tcounter.Inc(1)\n}\n", "local", ""},
	}
	for _, c := range cases {
		layouts := goLayouts(c.decl, c.use)
		for _, layout := range slices.Sorted(maps.Keys(layouts)) {
			t.Run(c.scenario+"/"+layout, func(t *testing.T) {
				declFile := "types.go"
				if layout == "one file" {
					declFile = "use.go"
				}
				rc := receiverCase{scenario: c.scenario, files: layouts[layout], caller: "use.go " + c.caller}
				if c.want != "" {
					rc.want = declFile + " " + c.want
				}
				requireReceiverCase(t, rc)
			})
		}
	}

	const mod = "module example.com/m\n\ngo 1.24\n"
	const set = "type Set struct{}\n\nfunc (s *Set) Inc(n int) {}\n"
	packages := []receiverCase{
		{
			scenario: "a variable of another package",
			files: map[string]string{
				"go.mod":         mod,
				"store/store.go": "package store\n\n" + set + "\nvar Default *Set\n",
				"tool/set.go":    "package tool\n\n" + set,
				"tool/use.go":    "package tool\n\nimport \"example.com/m/store\"\n\nfunc otherPkg() { store.Default.Inc(1) }\n",
			},
			caller: "tool/use.go otherPkg", want: "store/store.go Set.Inc",
		},
		{
			scenario: "a variable of a package that the file imports under an alias",
			files: map[string]string{
				"go.mod":            mod,
				"store/v2/store.go": "package store\n\n" + set + "\nvar Default *Set\n",
				"tool/set.go":       "package tool\n\n" + set,
				"tool/use.go":       "package tool\n\nimport store \"example.com/m/store/v2\"\n\nfunc aliased() { store.Default.Inc(1) }\n",
			},
			caller: "tool/use.go aliased", want: "store/v2/store.go Set.Inc",
		},
		{
			scenario: "a method expression of a type of another package",
			files: map[string]string{
				"go.mod":         mod,
				"store/store.go": "package store\n\n" + set,
				"tool/use.go":    "package tool\n\nimport \"example.com/m/store\"\n\nfunc expr(s *store.Set) { store.Set.Inc(*s, 1) }\n",
			},
			caller: "tool/use.go expr", want: "store/store.go Set.Inc",
		},
		{
			scenario: "a field whose type is in a third package",
			files: map[string]string{
				"go.mod":          mod,
				"manifest/set.go": "package manifest\n\n" + set,
				"db/db.go":        "package db\n\nimport \"example.com/m/manifest\"\n\ntype DB struct{ Versions *manifest.Set }\n",
				"tool/set.go":     "package tool\n\n" + set,
				"tool/use.go":     "package tool\n\nimport \"example.com/m/db\"\n\nfunc third(d *db.DB) { d.Versions.Inc(1) }\n",
			},
			caller: "tool/use.go third", want: "manifest/set.go Set.Inc",
		},
		{
			scenario: "a library type beside a type of the same name",
			files: map[string]string{
				"go.mod":        mod,
				"db/db.go":      "package db\n\nimport \"sync\"\n\ntype DB struct{ mu sync.Mutex }\n",
				"tool/mutex.go": "package tool\n\ntype Mutex struct{}\n\nfunc (m *Mutex) Lock() {}\n",
				"tool/use.go":   "package tool\n\nimport \"example.com/m/db\"\n\nfunc lib(d *db.DB) { d.mu.Lock() }\n",
			},
			caller: "tool/use.go lib",
		},
		{
			scenario: "a variable that two files declare",
			files: map[string]string{
				"go.mod":         mod,
				"set.go":         "package m\n\n" + set,
				"counter_one.go": "package m\n\nvar counter *Set\n",
				"counter_two.go": "package m\n\nvar counter *Set\n",
				"use.go":         "package m\n\nfunc varCall() { counter.Inc(1) }\n",
			},
			caller: "use.go varCall", want: "set.go Set.Inc",
		},
		{
			scenario: "a field of a variable of the package",
			files: map[string]string{
				"go.mod": mod,
				"set.go": "package m\n\n" + set + "\ntype DB struct{ set *Set }\n\nvar store *DB\n",
				"use.go": "package m\n\nfunc viaVar() { store.set.Inc(1) }\n",
			},
			caller: "use.go viaVar", want: "set.go Set.Inc",
		},
		{
			scenario: "a field of the return type of a call",
			files: map[string]string{
				"go.mod": mod,
				"set.go": "package m\n\n" + set + "\ntype DB struct{ set *Set }\n\nfunc Open() *DB { return nil }\n",
				"use.go": "package m\n\nfunc viaCall() { Open().set.Inc(1) }\n",
			},
			caller: "use.go viaCall", want: "set.go Set.Inc",
		},
		{
			scenario: "a type whose package qualifier is no import name of the file",
			files: map[string]string{
				"go.mod":         mod,
				"store/store.go": "package store\n\nimport \"example.com/dep/v2\"\n\ntype DB struct{ db *dep.DB }\n\nfunc (d *DB) Get() {}\n",
				"store/use.go":   "package store\n\nfunc use(d *DB) { d.db.Get() }\n",
			},
			caller: "store/use.go use",
		},
		{
			scenario: "a parameter of a generic type of another package with a qualified type argument",
			files: map[string]string{
				"go.mod":      mod,
				"box/box.go":  "package box\n\ntype Box[K comparable, V any] struct{}\n\nfunc (b *Box[K, V]) Inc(n int) {}\n",
				"item/it.go":  "package item\n\ntype Items []int\n",
				"tool/box.go": "package tool\n\ntype Box[K comparable, V any] struct{}\n\nfunc (b *Box[K, V]) Inc(n int) {}\n",
				"tool/use.go": "package tool\n\nimport (\n\t\"example.com/m/box\"\n\t\"example.com/m/item\"\n)\n\nfunc generic(c *box.Box[string, item.Items]) { c.Inc(1) }\n",
			},
			caller: "tool/use.go generic", want: "box/box.go Box.Inc",
		},
		{
			scenario: "a field of that file whose package qualifier is no import name",
			files: map[string]string{
				"go.mod":         mod,
				"store/store.go": "package store\n\nimport \"example.com/dep/v2\"\n\ntype DB struct{ db *dep.DB }\n\nfunc (d *DB) Get() {}\n\nfunc use(d *DB) { d.db.Get() }\n",
			},
			caller: "store/store.go use",
		},
		{
			scenario: "a parameter whose package qualifier is no import name",
			files: map[string]string{
				"go.mod":         mod,
				"store/store.go": "package store\n\nimport \"example.com/dep/v2\"\n\ntype DB struct{}\n\nfunc (d *DB) Get() {}\n\nfunc use(d *dep.DB) { d.Get() }\n",
			},
			caller: "store/store.go use",
		},
		{
			scenario: "a variable with the name of a method of the package",
			files: map[string]string{
				"go.mod":   mod,
				"p/a.go":   "package p\n\ntype Set struct{}\n\nfunc (s *Set) Inc(n int) {}\n\nvar counter *Set\n",
				"p/b.go":   "package p\n\ntype Stats struct{}\n\nfunc (s *Stats) counter() int { return 0 }\n",
				"p/use.go": "package p\n\nfunc use() { counter.Inc(1) }\n",
			},
			caller: "p/use.go use", want: "p/a.go Set.Inc",
		},
		{
			scenario: "a field of a generic type of another package",
			files: map[string]string{
				"go.mod":      mod,
				"box/box.go":  "package box\n\ntype Box[T any] struct{}\n\nfunc (b *Box[T]) Inc(n int) {}\n",
				"db/db.go":    "package db\n\nimport \"example.com/m/box\"\n\ntype DB struct{ Items *box.Box[int] }\n",
				"tool/box.go": "package tool\n\ntype Box[T any] struct{}\n\nfunc (b *Box[T]) Inc(n int) {}\n",
				"tool/use.go": "package tool\n\nimport \"example.com/m/db\"\n\nfunc generic(d *db.DB) { d.Items.Inc(1) }\n",
			},
			caller: "tool/use.go generic", want: "box/box.go Box.Inc",
		},
	}
	for _, c := range packages {
		t.Run(c.scenario, func(t *testing.T) {
			if c.scenario == "a field of the return type of a call" {
				// The caller also calls Open.
				g := indexTree(t, c.files)
				g.requireOnlyCallAmong(t, g.qualified(t, "use.go", "viaCall"), g.qualified(t, "set.go", "Set.Inc"))
				return
			}
			requireReceiverCase(t, c)
		})
	}

	t.Run("a call that returns a qualified type", func(t *testing.T) {
		const dep = "package dep\n\ntype DB struct{}\n\nfunc (d *DB) Get() {}\n"
		// The package of the callee declares a type of that name too.
		g := indexTree(t, map[string]string{
			"go.mod":    mod,
			"dep/db.go": dep,
			"store/store.go": "package store\n\nimport \"example.com/m/dep\"\n\ntype DB struct{}\n\nfunc (d *DB) Get() {}\n\n" +
				"func Open() *dep.DB { return nil }\n\nfunc use() { Open().Get() }\n",
		})
		want := map[string]bool{g.qualified(t, "store/store.go", "Open").Id: false, g.qualified(t, "dep/db.go", "DB.Get").Id: false}
		if got := g.callTargets(g.qualified(t, "store/store.go", "use")); !maps.Equal(got, want) {
			t.Errorf("use calls %v, want Open and DB.Get of dep", got)
		}
		// The calling file does not import the package of the qualifier,
		// and its own package declares a type of that name.
		g = indexTree(t, map[string]string{
			"go.mod":         mod,
			"dep/db.go":      dep,
			"store/store.go": "package store\n\nimport \"example.com/m/dep\"\n\nfunc Open() *dep.DB { return nil }\n",
			"use/use.go":     "package use\n\nimport \"example.com/m/store\"\n\ntype DB struct{}\n\nfunc (d *DB) Get() {}\n\nfunc use() { store.Open().Get() }\n",
		})
		want = map[string]bool{g.qualified(t, "store/store.go", "Open").Id: false}
		if got := g.callTargets(g.qualified(t, "use/use.go", "use")); !maps.Equal(got, want) {
			t.Errorf("use calls %v, want only Open", got)
		}
		// A file of an external test package names the package of its
		// directory, and the calling file does not import it.
		g = indexTree(t, map[string]string{
			"go.mod":             mod,
			"store/store.go":     "package store\n\ntype DB struct{}\n\nfunc (d *DB) Get() {}\n",
			"store/open_test.go": "package store_test\n\nimport \"example.com/m/store\"\n\nfunc open() *store.DB { return nil }\n",
			"store/use_test.go":  "package store_test\n\nfunc use() { open().Get() }\n",
		})
		want = map[string]bool{g.qualified(t, "store/open_test.go", "open").Id: false, g.qualified(t, "store/store.go", "DB.Get").Id: false}
		if got := g.callTargets(g.qualified(t, "store/use_test.go", "use")); !maps.Equal(got, want) {
			t.Errorf("use calls %v, want open and DB.Get of store", got)
		}
	})

	t.Run("no edge holds a deferred form", func(t *testing.T) {
		g := indexTree(t, packages[2].files)
		calls := 0
		for _, e := range g.edges {
			if e.Kind != goextract.RefKindCalls {
				continue
			}
			calls++
			if goextract.IsDeferred(e.ReceiverType) {
				t.Errorf("the call edge %s -> %s holds the receiver type %q", g.describe(e.Source), g.describe(e.Target), e.ReceiverType)
			}
		}
		if calls == 0 {
			t.Fatal("the index holds no call edge")
		}
	})
}
