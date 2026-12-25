package indexer

import (
	"maps"
	"slices"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// declRef names one declaration of a fixture.
type declRef struct{ path, kind, name string }

// edgeTargetsOf returns the targets of the edges of kind from the
// declaration src, each as "file qualified name", sorted.
func edgeTargetsOf(t *testing.T, r graphstore.Reader, src declRef, kind string) []string {
	t.Helper()
	srcs := declaredNodes(t, r, src.path, src.kind, src.name)
	if len(srcs) != 1 {
		t.Fatalf("%d %s %s in %s, want 1", len(srcs), src.kind, src.name, src.path)
	}
	it, err := r.IterateEdges(srcs[0].Id)
	if err != nil {
		t.Fatalf("IterateEdges: %v", err)
	}
	defer it.Close()
	var out []string
	for it.Next() {
		e := it.Edge()
		if e.Kind != kind {
			continue
		}
		n, err := r.GetNode(e.Target)
		if err != nil {
			t.Fatalf("GetNode(%s): %v", e.Target, err)
		}
		out = append(out, n.FilePath+" "+n.QualifiedName)
	}
	if err := it.Err(); err != nil {
		t.Fatalf("IterateEdges: %v", err)
	}
	slices.Sort(out)
	return out
}

// callsOnly returns a step check: the call edges of caller go to the
// declarations want, each as "file qualified name", and to no other.
// With no want, caller has no call edge.
func callsOnly(caller declRef, want ...string) func(*testing.T, graphstore.Reader) {
	return func(t *testing.T, r graphstore.Reader) {
		t.Helper()
		slices.Sort(want)
		if got := edgeTargetsOf(t, r, caller, goextract.RefKindCalls); !slices.Equal(got, want) {
			t.Errorf("%s calls %v, want %v", caller.name, got, want)
		}
	}
}

// readsOnly returns a step check: the references edges of caller go to
// the declarations want, each as "file qualified name", and to no other.
func readsOnly(caller declRef, want ...string) func(*testing.T, graphstore.Reader) {
	return func(t *testing.T, r graphstore.Reader) {
		t.Helper()
		slices.Sort(want)
		if got := edgeTargetsOf(t, r, caller, goextract.RefKindReferences); !slices.Equal(got, want) {
			t.Errorf("%s refers to %v, want %v", caller.name, got, want)
		}
	}
}

// both returns a step check that runs each of checks.
func both(checks ...func(*testing.T, graphstore.Reader)) func(*testing.T, graphstore.Reader) {
	return func(t *testing.T, r graphstore.Reader) {
		t.Helper()
		for _, check := range checks {
			check(t, r)
		}
	}
}

// TestReceiverDeclarationSyncEquivalence edits the declaration of a
// field, of a variable or of a type while the file with the call stays
// as it is. After each sync the store must equal a fresh index, and the
// call through the field or the variable has the edge that the step
// names.
func TestReceiverDeclarationSyncEquivalence(t *testing.T) {
	const (
		pkg   = "package p\n\n"
		set   = "type Set struct{}\n\nfunc (s *Set) Inc(n int) {}\n"
		other = "type Other struct{}\n\nfunc (o *Other) Inc(n int) {}\n"
		use   = pkg + "func use(d *DB) { d.set.Inc(1) }\n"
		chain = pkg + "func use(d *DB) { d.mu.versions.Inc(1) }\n"
		byVar = pkg + "func use() { counter.Inc(1) }\n"
		base  = pkg + "type Base struct{}\n\nfunc (b *Base) Inc(n int) {}\n"
	)
	caller := declRef{"use.go", goextract.KindFunction, "use"}
	javaCaller := declRef{"p/Use.java", goextract.KindMethod, "run"}
	tsCaller := declRef{"src/use.ts", goextract.KindFunction, "use"}
	const (
		tsUse = "import { DB } from \"./db\";\nexport function use(d: DB) { d.set.inc(1) }\n"
		tsDB  = "import { Set1 } from \"./set\";\nexport class DB { set: Set1 = new Set1() }\n"
	)

	cases := []struct {
		scenario string
		files    map[string]string
		steps    []inheritStep
	}{
		{
			scenario: "the type of a field changes",
			files: map[string]string{
				"use.go":   use,
				"types.go": pkg + set + "\n" + other + "\ntype DB struct{ set *Set }\n",
			},
			steps: []inheritStep{
				{name: "to Other", files: map[string]*string{"types.go": text(pkg + set + "\n" + other + "\ntype DB struct{ set *Other }\n")},
					check: callsOnly(caller, "types.go Other.Inc")},
				{name: "back to Set", files: map[string]*string{"types.go": text(pkg + set + "\n" + other + "\ntype DB struct{ set *Set }\n")},
					check: callsOnly(caller, "types.go Set.Inc")},
			},
		},
		{
			scenario: "the type of a field changes to a type that has the method",
			files: map[string]string{
				"use.go":   use,
				"types.go": pkg + "type Set struct{}\n\n" + other + "\ntype DB struct{ set *Set }\n",
			},
			steps: []inheritStep{
				{name: "an edit that keeps the field", files: map[string]*string{"types.go": text(pkg + "type Set struct{}\n\n" + other + "\ntype DB struct{ set *Set }\n\ntype Unused struct{}\n")},
					check: both(callsOnly(caller), readsOnly(caller, "types.go DB.set"))},
				{name: "to Other", files: map[string]*string{"types.go": text(pkg + "type Set struct{}\n\n" + other + "\ntype DB struct{ set *Other }\n")},
					check: callsOnly(caller, "types.go Other.Inc")},
			},
		},
		{
			scenario: "an embedded struct is removed",
			files: map[string]string{
				"use.go":   use,
				"types.go": pkg + set + "\ntype Base struct{ set *Set }\n\ntype DB struct{ Base }\n",
			},
			steps: []inheritStep{
				{name: "DB drops Base", files: map[string]*string{"types.go": text(pkg + set + "\ntype Base struct{ set *Set }\n\ntype DB struct{}\n")},
					check: both(callsOnly(caller), readsOnly(caller))},
				{name: "DB embeds Base again", files: map[string]*string{"types.go": text(pkg + set + "\ntype Base struct{ set *Set }\n\ntype DB struct{ Base }\n")},
					check: callsOnly(caller, "types.go Set.Inc")},
			},
		},
		{
			scenario: "an embedded struct of another file is removed",
			files: map[string]string{
				"use.go":  use,
				"set.go":  pkg + set,
				"base.go": pkg + "type Base struct{ set *Set }\n",
				"db.go":   pkg + "type DB struct{ Base }\n",
			},
			steps: []inheritStep{
				{name: "DB drops Base", files: map[string]*string{"db.go": text(pkg + "type DB struct{}\n")},
					check: both(callsOnly(caller), readsOnly(caller))},
				{name: "DB embeds Base again", files: map[string]*string{"db.go": text(pkg + "type DB struct{ Base }\n")},
					check: both(callsOnly(caller, "set.go Set.Inc"), readsOnly(caller, "base.go Base.set"))},
			},
		},
		{
			scenario: "a superclass is removed",
			files: map[string]string{
				"p/Counter.java": "package p;\n\nclass Counter { void bump(int n) {} }\n",
				"p/Base.java":    "package p;\n\nclass Base { protected Counter counter; }\n",
				"p/Holder.java":  "package p;\n\nclass Holder extends Base {}\n",
				"p/Use.java":     "package p;\n\nclass Use { void run(Holder h) { h.counter.bump(1); } }\n",
			},
			steps: []inheritStep{
				{name: "Holder drops Base", files: map[string]*string{"p/Holder.java": text("package p;\n\nclass Holder {}\n")},
					check: both(callsOnly(javaCaller), readsOnly(javaCaller))},
				{name: "Holder extends Base again", files: map[string]*string{"p/Holder.java": text("package p;\n\nclass Holder extends Base {}\n")},
					check: callsOnly(javaCaller, "p/Counter.java Counter.bump")},
			},
		},
		{
			scenario: "a field that the call waits on is added",
			files: map[string]string{
				"use.go":   use,
				"types.go": pkg + set + "\ntype DB struct{}\n",
			},
			steps: []inheritStep{
				{name: "an edit that adds no field", files: map[string]*string{"types.go": text(pkg + set + "\ntype DB struct{}\n\ntype Unused struct{}\n")},
					check: callsOnly(caller)},
				{name: "DB gains set", files: map[string]*string{"types.go": text(pkg + set + "\ntype DB struct{ set *Set }\n")},
					check: both(callsOnly(caller, "types.go Set.Inc"), readsOnly(caller, "types.go DB.set"))},
			},
		},
		{
			scenario: "the field is removed",
			files: map[string]string{
				"use.go":   use,
				"types.go": pkg + set + "\ntype DB struct{ set *Set }\n",
			},
			steps: []inheritStep{
				{name: "DB loses set", files: map[string]*string{"types.go": text(pkg + set + "\ntype DB struct{}\n")},
					check: both(callsOnly(caller), readsOnly(caller))},
			},
		},
		{
			scenario: "a variable is added in another file",
			files: map[string]string{
				"use.go": byVar,
				"set.go": pkg + set,
			},
			steps: []inheritStep{
				{name: "an edit that adds no variable", files: map[string]*string{"set.go": text(pkg + set + "\ntype Unused struct{}\n")},
					check: callsOnly(caller)},
				{name: "a new file declares counter", files: map[string]*string{"a.go": text(pkg + "var counter *Set\n")},
					check: both(callsOnly(caller, "set.go Set.Inc"), readsOnly(caller, "a.go counter"))},
				{name: "the file goes away", files: map[string]*string{"a.go": nil},
					check: both(callsOnly(caller), readsOnly(caller))},
			},
		},
		{
			scenario: "the type in the middle of a chain changes",
			files: map[string]string{
				"use.go":   chain,
				"types.go": pkg + set + "\n" + other + "\ntype DB struct {\n\tmu struct{ versions *Set }\n}\n",
			},
			steps: []inheritStep{
				{name: "versions to Other", files: map[string]*string{"types.go": text(pkg + set + "\n" + other + "\ntype DB struct {\n\tmu struct{ versions *Other }\n}\n")},
					check: callsOnly(caller, "types.go Other.Inc")},
				{name: "mu to a named struct", files: map[string]*string{"types.go": text(pkg + set + "\n" + other + "\ntype Mu struct{ versions *Set }\n\ntype DB struct{ mu Mu }\n")},
					check: both(callsOnly(caller, "types.go Set.Inc"), readsOnly(caller, "types.go DB.mu", "types.go Mu.versions"))},
			},
		},
		{
			scenario: "the type that a field names is declared later",
			files: map[string]string{
				"use.go":   use,
				"types.go": pkg + "type DB struct{ set *Set }\n",
			},
			steps: []inheritStep{
				{name: "an edit that declares no Set", files: map[string]*string{"types.go": text(pkg + "type DB struct{ set *Set }\n\ntype Unused struct{}\n")},
					check: both(callsOnly(caller), readsOnly(caller, "types.go DB.set"))},
				{name: "a new file declares Set", files: map[string]*string{"set.go": text(pkg + set)},
					check: callsOnly(caller, "set.go Set.Inc")},
				{name: "the file goes away", files: map[string]*string{"set.go": nil},
					check: both(callsOnly(caller), readsOnly(caller, "types.go DB.set"))},
			},
		},
		{
			scenario: "a struct gains an embedded struct of another file",
			files: map[string]string{
				"use.go":   use,
				"set.go":   pkg + set,
				"base.go":  pkg + "type Base struct{ set *Set }\n",
				"types.go": pkg + "type DB struct{}\n",
			},
			steps: []inheritStep{
				{name: "an edit that embeds nothing", files: map[string]*string{"types.go": text(pkg + "type DB struct{}\n\ntype Unused struct{}\n")},
					check: callsOnly(caller)},
				{name: "DB embeds Base", files: map[string]*string{"types.go": text(pkg + "type DB struct{ Base }\n")},
					check: both(callsOnly(caller, "set.go Set.Inc"), readsOnly(caller, "base.go Base.set"))},
			},
		},
		{
			scenario: "the type of a field drops the struct with the method",
			files: map[string]string{
				"use.go":   use,
				"types.go": pkg + "type DB struct{ set *Set }\n",
				"set.go":   pkg + "type Set struct{ Base }\n",
				"base.go":  base,
			},
			steps: []inheritStep{
				{name: "Set drops Base", files: map[string]*string{"set.go": text(pkg + "type Set struct{}\n")},
					check: both(callsOnly(caller), readsOnly(caller, "types.go DB.set"))},
			},
		},
		{
			scenario: "the type of a field gains the struct with the method",
			files: map[string]string{
				"use.go":   use,
				"types.go": pkg + "type DB struct{ set *Set }\n",
				"set.go":   pkg + "type Set struct{}\n",
				"base.go":  base,
			},
			steps: []inheritStep{
				{name: "an edit that embeds nothing", files: map[string]*string{"set.go": text(pkg + "type Set struct{}\n\ntype Unused struct{}\n")},
					check: callsOnly(caller)},
				{name: "Set embeds Base", files: map[string]*string{"set.go": text(pkg + "type Set struct{ Base }\n")},
					check: callsOnly(caller, "base.go Base.Inc")},
			},
		},
		{
			scenario: "a supertype of the caller has a method of the same name",
			files: map[string]string{
				"p/Other.java": "package p;\n\nclass Other { void bump(int n) {} }\n",
				"p/Base.java":  "package p;\n\nclass Base { void bump(int n) {} }\n",
				"p/Use.java":   "package p;\n\nclass Use extends Base { void run(int n) { counter.bump(n); } }\n",
			},
			steps: []inheritStep{
				{name: "Base gains the field", files: map[string]*string{"p/Base.java": text("package p;\n\nclass Base {\n  protected Other counter;\n  void bump(int n) {}\n}\n")},
					check: callsOnly(javaCaller, "p/Other.java Other.bump")},
				{name: "Base loses the field", files: map[string]*string{"p/Base.java": text("package p;\n\nclass Base { void bump(int n) {} }\n")},
					check: callsOnly(javaCaller, "p/Base.java Base.bump")},
			},
		},
		{
			scenario: "the type of a field gains a method that its embedded struct has",
			files: map[string]string{
				"use.go":   use,
				"types.go": pkg + "type DB struct{ set *Set }\n",
				"set.go":   pkg + "type Set struct{ Base }\n",
				"base.go":  base,
			},
			steps: []inheritStep{
				{name: "Set gains Inc", files: map[string]*string{"set.go": text(pkg + "type Set struct{ Base }\n\nfunc (s *Set) Inc(n int) {}\n")},
					check: callsOnly(caller, "set.go Set.Inc")},
				{name: "Set loses Inc", files: map[string]*string{"set.go": text(pkg + "type Set struct{ Base }\n")},
					check: callsOnly(caller, "base.go Base.Inc")},
			},
		},
		{
			scenario: "an embedded struct of another package gains the method",
			files: map[string]string{
				"use.go":    use,
				"types.go":  pkg + "type DB struct{ set *Set }\n",
				"set.go":    pkg + "import \"example.com/syncfixture/b\"\n\ntype Set struct{ b.Base }\n",
				"b/base.go": "package b\n\ntype Base struct{}\n",
			},
			steps: []inheritStep{
				{name: "Base gains Inc", files: map[string]*string{"b/base.go": text("package b\n\ntype Base struct{}\n\nfunc (b *Base) Inc(n int) {}\n")},
					check: callsOnly(caller, "b/base.go Base.Inc")},
				{name: "Base loses Inc", files: map[string]*string{"b/base.go": text("package b\n\ntype Base struct{}\n")},
					check: callsOnly(caller)},
			},
		},
		{
			scenario: "a struct of another package that the type of a field embeds is declared later",
			files: map[string]string{
				"use.go":   use,
				"types.go": pkg + "type DB struct{ set *Set }\n",
				"set.go":   pkg + "import \"example.com/syncfixture/b\"\n\ntype Set struct{ b.Base }\n",
				"b/doc.go": "package b\n",
			},
			steps: []inheritStep{
				{name: "Base is declared", files: map[string]*string{"b/base.go": text("package b\n\ntype Base struct{}\n\nfunc (b *Base) Inc(n int) {}\n")},
					check: callsOnly(caller, "b/base.go Base.Inc")},
				{name: "Base is removed", files: map[string]*string{"b/base.go": nil},
					check: callsOnly(caller)},
			},
		},
		{
			scenario: "a struct gains the embedded struct that a receiver names",
			files: map[string]string{
				"use.go":  pkg + "func use(d *DB) { d.Base.set.Inc(1) }\n",
				"set.go":  pkg + set,
				"base.go": pkg + "type Base struct{ set *Set }\n",
				"db.go":   pkg + "type DB struct{}\n",
			},
			steps: []inheritStep{
				{name: "DB embeds Base", files: map[string]*string{"db.go": text(pkg + "type DB struct{ Base }\n")},
					check: callsOnly(caller, "set.go Set.Inc")},
				{name: "DB drops Base", files: map[string]*string{"db.go": text(pkg + "type DB struct{}\n")},
					check: callsOnly(caller)},
			},
		},
		{
			scenario: "a struct drops the embedded struct whose method a call names",
			files: map[string]string{
				"use.go":  pkg + "func use(d *DB) { d.Base.Inc(1) }\n",
				"base.go": pkg + "type Base struct{}\n\nfunc (b *Base) Inc(n int) {}\n",
				"db.go":   pkg + "type DB struct{ Base }\n",
			},
			steps: []inheritStep{
				{name: "DB drops Base", files: map[string]*string{"db.go": text(pkg + "type DB struct{}\n")},
					check: callsOnly(caller)},
				{name: "DB embeds Base again", files: map[string]*string{"db.go": text(pkg + "type DB struct{ Base }\n")},
					check: callsOnly(caller, "base.go Base.Inc")},
			},
		},
		{
			scenario: "a struct two levels up drops its embedded struct",
			files: map[string]string{
				"use.go":   use,
				"types.go": pkg + "type DB struct{ set *Set }\n",
				"set.go":   pkg + "type Set struct{ Mid }\n",
				"mid.go":   pkg + "type Mid struct{ Base }\n",
				"base.go":  base,
			},
			steps: []inheritStep{
				{name: "Mid drops Base", files: map[string]*string{"mid.go": text(pkg + "type Mid struct{}\n")},
					check: callsOnly(caller)},
				{name: "Mid embeds Base again", files: map[string]*string{"mid.go": text(pkg + "type Mid struct{ Base }\n")},
					check: callsOnly(caller, "base.go Base.Inc")},
			},
		},
		{
			scenario: "a superclass in another file gains the method",
			files: map[string]string{
				"src/use.ts":  tsUse,
				"src/db.ts":   tsDB,
				"src/set.ts":  "import { Base } from \"./base\";\nexport class Set1 extends Base {}\n",
				"src/base.ts": "export class Base {}\n",
			},
			steps: []inheritStep{
				{name: "Base gains inc", files: map[string]*string{"src/base.ts": text("export class Base { inc(n: number) {} }\n")},
					check: both(callsOnly(tsCaller, "src/base.ts Base.inc"), readsOnly(tsCaller, "src/db.ts DB.set"))},
				{name: "Base loses inc", files: map[string]*string{"src/base.ts": text("export class Base {}\n")},
					check: callsOnly(tsCaller)},
			},
		},
		{
			scenario: "a class between the type of a field and its base gains the method",
			files: map[string]string{
				"src/use.ts":  tsUse,
				"src/db.ts":   tsDB,
				"src/set.ts":  "import { Mid } from \"./mid\";\nexport class Set1 extends Mid {}\n",
				"src/mid.ts":  "import { Base } from \"./base\";\nexport class Mid extends Base {}\n",
				"src/base.ts": "export class Base { inc(n: number) {} }\n",
			},
			steps: []inheritStep{
				{name: "Mid gains inc", files: map[string]*string{"src/mid.ts": text("import { Base } from \"./base\";\nexport class Mid extends Base { inc(n: number) {} }\n")},
					check: callsOnly(tsCaller, "src/mid.ts Mid.inc")},
				{name: "Mid loses inc", files: map[string]*string{"src/mid.ts": text("import { Base } from \"./base\";\nexport class Mid extends Base {}\n")},
					check: callsOnly(tsCaller, "src/base.ts Base.inc")},
			},
		},
		{
			scenario: "the class of a field drops its base",
			files: map[string]string{
				"src/use.ts":  tsUse,
				"src/db.ts":   tsDB,
				"src/set.ts":  "import { Base } from \"./base\";\nexport class Set1 extends Base {}\n",
				"src/base.ts": "export class Base { inc(n: number) {} }\n",
			},
			steps: []inheritStep{
				{name: "Set1 drops Base", files: map[string]*string{"src/set.ts": text("export class Set1 {}\n")},
					check: callsOnly(tsCaller)},
				{name: "Set1 extends Base again", files: map[string]*string{"src/set.ts": text("import { Base } from \"./base\";\nexport class Set1 extends Base {}\n")},
					check: callsOnly(tsCaller, "src/base.ts Base.inc")},
			},
		},
		{
			scenario: "the type of a field of a class changes",
			files: map[string]string{
				"src/use.ts":   tsUse,
				"src/db.ts":    tsDB,
				"src/set.ts":   "export class Set1 { inc(n: number) {} }\n",
				"src/other.ts": "export class Other { inc(n: number) {} }\n",
			},
			steps: []inheritStep{
				{name: "to Other", files: map[string]*string{"src/db.ts": text("import { Other } from \"./other\";\nexport class DB { set: Other = new Other() }\n")},
					check: callsOnly(tsCaller, "src/other.ts Other.inc")},
				{name: "back to Set1", files: map[string]*string{"src/db.ts": text(tsDB)},
					check: callsOnly(tsCaller, "src/set.ts Set1.inc")},
			},
		},
		{
			scenario: "a superclass of the type of a field gains an overload",
			files: map[string]string{
				"p/Base.java":    "package p;\n\nclass Base { void bump(String s) {} }\n",
				"p/Counter.java": "package p;\n\nclass Counter extends Base {}\n",
				"p/Holder.java":  "package p;\n\nclass Holder { Counter counter; }\n",
				"p/Use.java":     "package p;\n\nclass Use { void run(Holder h) { h.counter.bump(1); } }\n",
			},
			steps: []inheritStep{
				{name: "Base gains bump(int)", files: map[string]*string{"p/Base.java": text("package p;\n\nclass Base {\n  void bump(String s) {}\n  void bump(int n) {}\n}\n")},
					check: func(t *testing.T, r graphstore.Reader) {
						t.Helper()
						if got := edgeTargetsOf(t, r, javaCaller, goextract.RefKindCalls); len(got) != 1 || got[0] != "p/Base.java Base.bump" {
							t.Errorf("run calls %v, want one method bump of Base", got)
						}
					}},
				{name: "Base loses every bump", files: map[string]*string{"p/Base.java": text("package p;\n\nclass Base {}\n")},
					check: callsOnly(javaCaller)},
			},
		},
		{
			scenario: "the struct that the type of a field embeds moves to another package",
			files: map[string]string{
				"use.go":    use,
				"types.go":  pkg + "type DB struct{ set *Set }\n",
				"set.go":    pkg + "import \"example.com/syncfixture/b\"\n\ntype Set struct{ b.Base }\n",
				"b/base.go": "package b\n\ntype Base struct{}\n\nfunc (b *Base) Inc(n int) {}\n",
				"c/base.go": "package c\n\ntype Base struct{}\n\nfunc (b *Base) Inc(n int) {}\n",
			},
			steps: []inheritStep{
				{name: "Set embeds c.Base", files: map[string]*string{"set.go": text(pkg + "import \"example.com/syncfixture/c\"\n\ntype Set struct{ c.Base }\n")},
					check: callsOnly(caller, "c/base.go Base.Inc")},
				{name: "Set embeds b.Base", files: map[string]*string{"set.go": text(pkg + "import \"example.com/syncfixture/b\"\n\ntype Set struct{ b.Base }\n")},
					check: callsOnly(caller, "b/base.go Base.Inc")},
			},
		},
		{
			scenario: "the embedded struct that gives a field moves to another package",
			files: map[string]string{
				"use.go":    pkg + "func use(d *DB) { d.Set.Inc(1) }\n",
				"db.go":     pkg + "import \"example.com/syncfixture/b\"\n\ntype DB struct{ b.Base }\n",
				"b/base.go": "package b\n\ntype Base struct{ Set *Set }\n\ntype Set struct{}\n\nfunc (s *Set) Inc(n int) {}\n",
				"c/base.go": "package c\n\ntype Base struct{ Set *Set }\n\ntype Set struct{}\n\nfunc (s *Set) Inc(n int) {}\n",
			},
			steps: []inheritStep{
				{name: "DB embeds c.Base", files: map[string]*string{"db.go": text(pkg + "import \"example.com/syncfixture/c\"\n\ntype DB struct{ c.Base }\n")},
					check: callsOnly(caller, "c/base.go Set.Inc")},
				{name: "DB embeds b.Base", files: map[string]*string{"db.go": text(pkg + "import \"example.com/syncfixture/b\"\n\ntype DB struct{ b.Base }\n")},
					check: callsOnly(caller, "b/base.go Set.Inc")},
			},
		},
		{
			scenario: "the superclass that gives a field moves to another module",
			files: map[string]string{
				"src/use.ts": tsUse,
				"src/db.ts":  "import { Base } from \"./b\";\nexport class DB extends Base {}\n",
				"src/b.ts":   "export class Set1 { inc(n: number) {} }\nexport class Base { set: Set1 = new Set1() }\n",
				"src/c.ts":   "export class Set1 { inc(n: number) {} }\nexport class Base { set: Set1 = new Set1() }\n",
			},
			steps: []inheritStep{
				{name: "DB extends Base of c", files: map[string]*string{"src/db.ts": text("import { Base } from \"./c\";\nexport class DB extends Base {}\n")},
					check: callsOnly(tsCaller, "src/c.ts Set1.inc")},
				{name: "DB extends Base of b", files: map[string]*string{"src/db.ts": text("import { Base } from \"./b\";\nexport class DB extends Base {}\n")},
					check: callsOnly(tsCaller, "src/b.ts Set1.inc")},
			},
		},
		{
			scenario: "one struct of a file gains the embedded struct that another struct of the file has",
			files: map[string]string{
				"use.go":   pkg + "func use(d *DB) { d.set.Inc(1) }\n",
				"set.go":   pkg + set,
				"base.go":  pkg + "type Base struct{ set *Set }\n",
				"types.go": pkg + "type A struct{ Base }\n\ntype DB struct{}\n",
			},
			steps: []inheritStep{
				{name: "DB embeds Base", files: map[string]*string{"types.go": text(pkg + "type A struct{ Base }\n\ntype DB struct{ Base }\n")},
					check: callsOnly(caller, "set.go Set.Inc")},
				{name: "A drops Base", files: map[string]*string{"types.go": text(pkg + "type A struct{}\n\ntype DB struct{ Base }\n")},
					check: callsOnly(caller, "set.go Set.Inc")},
				{name: "A takes Base from DB", files: map[string]*string{"types.go": text(pkg + "type A struct{ Base }\n\ntype DB struct{}\n")},
					check: callsOnly(caller)},
			},
		},
		{
			scenario: "a class loses the import of its superclass beside a class of that name in its package",
			files: map[string]string{
				"p/Use.java":     "package p;\n\nclass Use {\n  void run(Holder h) {\n    h.counter.bump(1);\n  }\n}\n",
				"p/Holder.java":  "package p;\n\nimport q.Base;\n\nclass Holder extends Base {}\n",
				"p/Base.java":    "package p;\n\nclass Base {\n  Counter counter;\n}\n",
				"p/Counter.java": "package p;\n\nclass Counter {\n  void bump(int n) {}\n}\n",
				"q/Base.java":    "package q;\n\npublic class Base {\n  public Counter counter;\n}\n",
				"q/Counter.java": "package q;\n\npublic class Counter {\n  public void bump(int n) {}\n}\n",
			},
			steps: []inheritStep{
				{name: "Holder extends Base of p", files: map[string]*string{"p/Holder.java": text("package p;\n\nclass Holder extends Base {}\n")},
					check: callsOnly(javaCaller, "p/Counter.java Counter.bump")},
				{name: "Holder extends Base of q", files: map[string]*string{"p/Holder.java": text("package p;\n\nimport q.Base;\n\nclass Holder extends Base {}\n")},
					check: callsOnly(javaCaller, "q/Counter.java Counter.bump")},
			},
		},
		{
			scenario: "an imported class arrives in a package under an indexed package",
			files: map[string]string{
				"p/Use.java":                 "package p;\n\nimport com.acme.util.Holder;\n\nclass Use {\n  void run(Holder h) {\n    h.counter.bump(1);\n  }\n}\n",
				"com/acme/Kit.java":          "package com.acme;\n\npublic class Kit {}\n",
				"com/acme/util/Counter.java": "package com.acme.util;\n\npublic class Counter {\n  public void bump(int n) {}\n}\n",
			},
			steps: []inheritStep{
				{name: "Holder arrives", files: map[string]*string{"com/acme/util/Holder.java": text("package com.acme.util;\n\npublic class Holder {\n  public Counter counter;\n}\n")},
					check: callsOnly(javaCaller, "com/acme/util/Counter.java Counter.bump")},
				{name: "Holder leaves", files: map[string]*string{"com/acme/util/Holder.java": nil},
					check: callsOnly(javaCaller)},
			},
		},
		{
			scenario: "the outer class of a type that a parameter qualifies arrives",
			files: map[string]string{
				"p/Use.java":     "package p;\n\nclass Use {\n  void run(Outer.Node n) {\n    n.counter.bump(1);\n  }\n}\n",
				"p/Counter.java": "package p;\n\nclass Counter {\n  void bump(int n) {}\n}\n",
			},
			steps: []inheritStep{
				{name: "Outer arrives", files: map[string]*string{"p/Outer.java": text("package p;\n\nclass Outer {\n  static class Node {\n    Counter counter;\n  }\n}\n")},
					check: callsOnly(javaCaller, "p/Counter.java Counter.bump")},
				{name: "Outer leaves", files: map[string]*string{"p/Outer.java": nil},
					check: callsOnly(javaCaller)},
			},
		},
		{
			scenario: "a struct gains the embedded struct that a receiver names through a struct between them",
			files: map[string]string{
				"use.go":  pkg + "func use(d *DB) { d.Base.set.Inc(1) }\n",
				"set.go":  pkg + set,
				"base.go": pkg + "type Base struct{ set *Set }\n",
				"mid.go":  pkg + "type Mid struct{ Base }\n",
				"db.go":   pkg + "type DB struct{}\n",
			},
			steps: []inheritStep{
				{name: "DB embeds Mid", files: map[string]*string{"db.go": text(pkg + "type DB struct{ Mid }\n")},
					check: callsOnly(caller, "set.go Set.Inc")},
				{name: "DB drops Mid", files: map[string]*string{"db.go": text(pkg + "type DB struct{}\n")},
					check: callsOnly(caller)},
			},
		},
		{
			scenario: "a struct above the embedded struct that a receiver names drops the struct with the method",
			files: map[string]string{
				"use.go":  pkg + "func use(d *DB) { d.Base.Inc(1) }\n",
				"db.go":   pkg + "type DB struct{ Base }\n",
				"base.go": pkg + "type Base struct{ Mid }\n",
				"mid.go":  pkg + "type Mid struct{ Root }\n",
				"root.go": pkg + "type Root struct{}\n\nfunc (r *Root) Inc(n int) {}\n",
			},
			steps: []inheritStep{
				{name: "Mid drops Root", files: map[string]*string{"mid.go": text(pkg + "type Mid struct{}\n")},
					check: callsOnly(caller)},
				{name: "Mid embeds Root", files: map[string]*string{"mid.go": text(pkg + "type Mid struct{ Root }\n")},
					check: callsOnly(caller, "root.go Root.Inc")},
			},
		},
		{
			scenario: "the type of a field loses its export",
			files: map[string]string{
				"src/use.ts":  tsUse,
				"src/db.ts":   tsDB,
				"src/set.ts":  "import { Base } from \"./base\";\nexport class Set1 extends Base {}\n",
				"src/base.ts": "export class Base { inc(n: number) {} }\n",
			},
			steps: []inheritStep{
				{name: "Set1 loses its export", files: map[string]*string{"src/set.ts": text("import { Base } from \"./base\";\nclass Set1 extends Base {}\n")},
					check: callsOnly(tsCaller)},
				{name: "Set1 is exported again", files: map[string]*string{"src/set.ts": text("import { Base } from \"./base\";\nexport class Set1 extends Base {}\n")},
					check: callsOnly(tsCaller, "src/base.ts Base.inc")},
			},
		},
	}
	for _, c := range cases {
		t.Run(c.scenario, func(t *testing.T) {
			runInheritSteps(t, c.files, c.steps, nil)
		})
	}

	t.Run("only a change of a method or a type reparses the file that reads the field", func(t *testing.T) {
		const setFile = pkg + "type Set struct{}\n\nfunc (s *Set) Inc(n int) {}\n"
		files := map[string]string{
			"use.go":   pkg + "func use(d *DB) { _ = d.set }\n",
			"types.go": pkg + "type DB struct{ set *Set }\n",
			"iface.go": pkg + "type Incer interface{ Inc(n int) }\n",
			"set.go":   setFile,
		}
		runInheritSteps(t, files, []inheritStep{
			{name: "a function arrives", files: map[string]*string{"set.go": text(setFile + "\nfunc unused() {}\n")},
				check: readsOnly(caller, "types.go DB.set")},
			{name: "a method arrives", files: map[string]*string{"set.go": text(setFile + "\nfunc unused() {}\n\nfunc (s *Set) Dec(n int) {}\n")},
				check: readsOnly(caller, "types.go DB.set")},
		}, map[string]int{"a function arrives": 1, "a method arrives": 2})
	})

	t.Run("a second declaration of a variable is added", func(t *testing.T) {
		files := map[string]string{
			"use.go":   byVar,
			"types.go": pkg + set + "\n" + other,
			"a.go":     pkg + "var counter *Set\n",
		}
		// The call has one edge, to the method Inc of one of the two
		// types, whichever declaration the fresh index chooses.
		oneInc := func(t *testing.T, r graphstore.Reader) {
			t.Helper()
			got := edgeTargetsOf(t, r, caller, goextract.RefKindCalls)
			if len(got) != 1 || (got[0] != "types.go Set.Inc" && got[0] != "types.go Other.Inc") {
				t.Errorf("use calls %v, want one method Inc", got)
			}
		}
		runInheritSteps(t, files, []inheritStep{
			{name: "an edit that adds no variable", files: map[string]*string{"types.go": text(pkg + set + "\n" + other + "\ntype Unused struct{}\n")},
				check: callsOnly(caller, "types.go Set.Inc")},
			{name: "a new file declares counter again", files: map[string]*string{"b.go": text(pkg + "var counter *Other\n")}, check: oneInc},
			{name: "the first declaration goes away", files: map[string]*string{"a.go": nil},
				check: both(callsOnly(caller, "types.go Other.Inc"), readsOnly(caller, "b.go counter"))},
		}, nil)
	})

	t.Run("the declaration that a call used is removed", func(t *testing.T) {
		files := map[string]string{
			"use.go": byVar,
			"set.go": pkg + set,
			"a.go":   pkg + "var counter *Set\n",
			"b.go":   pkg + "var counter *Set\n",
		}
		// The fresh index says which of the two variables the call reads.
		tree := maps.Clone(files)
		tree["go.mod"] = "module example.com/syncfixture\n\ngo 1.26\n"
		g := indexTree(t, tree)
		var read []string
		for _, e := range g.edges {
			if n := g.byID()[e.Target]; e.Kind == goextract.RefKindReferences && n != nil && n.Name == "counter" {
				read = append(read, n.FilePath)
			}
		}
		if len(read) != 1 {
			t.Fatalf("use reads the variable counter of %v, want one file", read)
		}
		used, left := read[0], "a.go"
		if used == "a.go" {
			left = "b.go"
		}
		runInheritSteps(t, files, []inheritStep{
			{name: "the file of the variable goes away", files: map[string]*string{used: nil},
				check: both(callsOnly(caller, "set.go Set.Inc"), readsOnly(caller, left+" counter"))},
		}, nil)
	})
}
