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
// declaration src, each as "file qualified name", in order.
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
	}
	for _, c := range cases {
		t.Run(c.scenario, func(t *testing.T) {
			runInheritSteps(t, c.files, c.steps, nil)
		})
	}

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
