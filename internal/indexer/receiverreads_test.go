package indexer

import (
	"maps"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/query"
	"github.com/seanb4t/codegraph-go/internal/testtree"
)

// readsOf returns the access role of each references edge from src, by
// the qualified name of its target. It fails the test when two such
// edges have one target.
func (g *overloadGraph) readsOf(t *testing.T, src string) map[string]string {
	t.Helper()
	byID := g.byID()
	out := map[string]string{}
	for _, e := range g.edges {
		if e.Kind != goextract.RefKindReferences || e.Source != src {
			continue
		}
		name := e.Target
		if n := byID[e.Target]; n != nil {
			name = n.QualifiedName
		}
		if _, twice := out[name]; twice {
			t.Errorf("two references edges go to %s", name)
		}
		out[name] = e.Metadata[goextract.MetaAccess]
	}
	return out
}

// TestReceiverReadsOfDeclarations checks the references edges that the
// receiver of a call gives: one edge with the access role read from the
// caller to each field and each variable that the receiver names, in the
// file of the declaration and in another file, also for a call whose
// method does not resolve, and no edge for a field that does not exist.
func TestReceiverReadsOfDeclarations(t *testing.T) {
	const mod = "module example.com/p\n\ngo 1.24\n"
	const types = "package p\n\ntype Set struct{}\n\nfunc (s *Set) Inc(n int) {}\n\ntype DB struct {\n\tset *Set\n\tmu  struct{ versions *Set }\n}\n\nvar counter *Set\n"
	const read, readWrite = goextract.AccessRead, goextract.AccessReadWrite
	cases := []struct {
		scenario string
		files    map[string]string
		// caller is the function with the call, in callerFile.
		callerFile, caller string
		// reads is the access role of each references edge of the caller,
		// by the qualified name of its target.
		reads map[string]string
		// calls is the qualified name of the target of the call, or ""
		// for a call with no call edge.
		calls string
	}{
		{
			scenario:   "a call through one field",
			files:      map[string]string{"go.mod": mod, "types.go": types, "use.go": "package p\n\nfunc crossField(d *DB) { d.set.Inc(1) }\n"},
			callerFile: "use.go", caller: "crossField",
			reads: map[string]string{"DB.set": read}, calls: "Set.Inc",
		},
		{
			scenario:   "the field and the call in one file",
			files:      map[string]string{"go.mod": mod, "types.go": types + "\nfunc sameFile(d *DB) { d.set.Inc(1) }\n"},
			callerFile: "types.go", caller: "sameFile",
			reads: map[string]string{"DB.set": read}, calls: "Set.Inc",
		},
		{
			scenario:   "a caller that also writes the field",
			files:      map[string]string{"go.mod": mod, "types.go": types, "use.go": "package p\n\nfunc both(d *DB) {\n\td.set = nil\n\td.set.Inc(1)\n}\n"},
			callerFile: "use.go", caller: "both",
			reads: map[string]string{"DB.set": readWrite}, calls: "Set.Inc",
		},
		{
			scenario:   "a chain",
			files:      map[string]string{"go.mod": mod, "types.go": types, "use.go": "package p\n\nfunc chain(d *DB) { d.mu.versions.Inc(1) }\n"},
			callerFile: "use.go", caller: "chain",
			reads: map[string]string{"DB.mu": read, "DB.mu.versions": read}, calls: "Set.Inc",
		},
		{
			scenario: "a chain that names an embedded struct",
			files: map[string]string{"go.mod": mod, "types.go": "package p\n\ntype Set struct{}\n\nfunc (s *Set) Inc(n int) {}\n\ntype Base struct{ set *Set }\n\ntype DB struct{ Base }\n",
				"use.go": "package p\n\nfunc named(d *DB) { d.Base.set.Inc(1) }\n"},
			callerFile: "use.go", caller: "named",
			reads: map[string]string{"Base": read, "Base.set": read}, calls: "Set.Inc",
		},
		{
			scenario:   "a chain in the file of the struct",
			files:      map[string]string{"go.mod": mod, "types.go": types + "\nfunc chain(d *DB) { d.mu.versions.Inc(1) }\n"},
			callerFile: "types.go", caller: "chain",
			reads: map[string]string{"DB.mu": read, "DB.mu.versions": read}, calls: "Set.Inc",
		},
		{
			scenario:   "a variable",
			files:      map[string]string{"go.mod": mod, "types.go": types, "use.go": "package p\n\nfunc varCall() { counter.Inc(1) }\n"},
			callerFile: "use.go", caller: "varCall",
			reads: map[string]string{"counter": read}, calls: "Set.Inc",
		},
		{
			scenario:   "the method does not resolve",
			files:      map[string]string{"go.mod": mod, "types.go": types, "use.go": "package p\n\nfunc noMethod(d *DB) { d.set.Missing() }\n"},
			callerFile: "use.go", caller: "noMethod",
			reads: map[string]string{"DB.set": read},
		},
		{
			scenario:   "the field does not exist",
			files:      map[string]string{"go.mod": mod, "types.go": types, "use.go": "package p\n\nfunc noField(d *DB) { d.missing.Inc(1) }\n"},
			callerFile: "use.go", caller: "noField",
			reads: map[string]string{},
		},
		{
			scenario:   "two calls through one field",
			files:      map[string]string{"go.mod": mod, "types.go": types, "use.go": "package p\n\nfunc twice(d *DB) {\n\td.set.Inc(1)\n\td.set.Inc(2)\n}\n"},
			callerFile: "use.go", caller: "twice",
			reads: map[string]string{"DB.set": read}, calls: "Set.Inc",
		},
		{
			scenario: "a field of a TypeScript class of another file",
			files: map[string]string{
				"src/types.ts": "export class Counter { bump(n: number) {} }\n\nexport class Holder { counter: Counter }\n",
				"src/use.ts":   "import { Holder } from './types'\n\nfunction fieldCall(h: Holder) { h.counter.bump(1) }\n",
			},
			callerFile: "src/use.ts", caller: "fieldCall",
			reads: map[string]string{"Holder.counter": read}, calls: "Counter.bump",
		},
		{
			scenario: "a field of a TypeScript class through this",
			files: map[string]string{
				"src/types.ts": "export class Counter { bump(n: number) {} }\n\nexport class Holder {\n  counter: Counter\n  run() { this.counter.bump(1) }\n}\n",
			},
			callerFile: "src/types.ts", caller: "Holder.run",
			reads: map[string]string{"Holder.counter": read}, calls: "Counter.bump",
		},
		{
			scenario: "a field of a Java class by its bare name",
			files: map[string]string{
				"p/Counter.java": "package p;\n\nclass Counter { void bump(int n) {} }\n",
				"p/Holder.java":  "package p;\n\nclass Holder {\n  Counter counter;\n  void run() { counter.bump(1); }\n}\n",
			},
			callerFile: "p/Holder.java", caller: "Holder.run",
			reads: map[string]string{"Holder.counter": read}, calls: "Counter.bump",
		},
	}
	for _, c := range cases {
		t.Run(c.scenario, func(t *testing.T) {
			g := indexTree(t, c.files)
			caller := g.qualified(t, c.callerFile, c.caller)
			if got := g.readsOf(t, caller.Id); !maps.Equal(got, c.reads) {
				t.Errorf("%s has the references edges %v, want %v", c.caller, got, c.reads)
			}
			byID := g.byID()
			var calls []string
			for id := range g.callTargets(caller) {
				calls = append(calls, byID[id].QualifiedName)
			}
			switch {
			case c.calls == "" && len(calls) != 0:
				t.Errorf("%s calls %v, want no call edge", c.caller, calls)
			case c.calls != "" && (len(calls) != 1 || calls[0] != c.calls):
				t.Errorf("%s calls %v, want %s", c.caller, calls, c.calls)
			}
		})
	}

	t.Run("the node query lists the caller", func(t *testing.T) {
		root, storeDir := testtree.Write(t, cases[0].files), t.TempDir()
		if _, err := Run(root, storeDir, Options{}); err != nil {
			t.Fatalf("Run: %v", err)
		}
		r, closeFn := openSnapshot(t, storeDir)
		defer closeFn()
		detail, err := query.New(r).NodeDetail("set", "", nil)
		if err != nil {
			t.Fatalf("NodeDetail: %v", err)
		}
		if detail.Definition == nil {
			t.Fatalf("the query for set gives the mode %v, want one definition", detail.Mode)
		}
		accessors := map[string]string{}
		for _, a := range detail.Definition.AccessedBy {
			accessors[a.Node.QualifiedName] = a.Access
		}
		if want := map[string]string{"crossField": read}; !maps.Equal(accessors, want) {
			t.Errorf("the query for set lists the accessors %v, want %v", accessors, want)
		}
	})
}
