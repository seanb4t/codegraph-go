package indexer

import (
	"testing"

	"github.com/seanb4t/codegraph-go/internal/indexer/discover"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/testtree"
)

// isMemberOrVarForm reports whether typ is a deferred form for a field
// or a variable. The form for a call is no such form.
func isMemberOrVarForm(typ string) bool {
	d, ok := goextract.ReadDeferred(typ)
	return ok && d.Kind != goextract.DeferredCallForm
}

// TestDeferredFormsStayOnReceivers checks where pass 1 writes the deferred
// forms for a field and a variable. Each fixture holds a call through a
// field of another file, the same expression as an argument of a call,
// and a write through it. The receiver of the call carries a form. No
// argument type and no reference other than a call carries one.
func TestDeferredFormsStayOnReceivers(t *testing.T) {
	cases := []struct {
		language string
		files    map[string]string
		// use is the file with the three expressions, method the method
		// of the call through the field, and written the field of the
		// write.
		use, method, written string
	}{
		{
			language: "go",
			files: map[string]string{
				"go.mod":   "module example.com/p\n\ngo 1.24\n",
				"types.go": "package p\n\ntype Set struct{ count int }\n\nfunc (s *Set) Inc(n int) {}\n\ntype DB struct{ set *Set }\n",
				"use.go":   "package p\n\nfunc take(s *Set) {}\n\nfunc use(d *DB) {\n\td.set.Inc(1)\n\ttake(d.set)\n\td.set.count = 1\n}\n",
			},
			use: "use.go", method: "Inc", written: "count",
		},
		{
			language: "typescript",
			files: map[string]string{
				"src/types.ts": "export class Counter {\n  count = 0\n  bump(n: number) {}\n}\n\nexport class Holder { counter: Counter }\n",
				"src/use.ts":   "import { Holder } from './types'\n\nfunction take(c: unknown) {}\n\nfunction use(h: Holder) {\n  h.counter.bump(1)\n  take(h.counter)\n  h.counter.count = 1\n}\n",
			},
			use: "src/use.ts", method: "bump", written: "count",
		},
		{
			language: "java",
			files: map[string]string{
				"p/Types.java": "package p;\n\nclass Counter {\n  int count;\n  void bump(int n) {}\n}\n\nclass Holder { Counter counter; }\n",
				"p/Use.java":   "package p;\n\nclass Use {\n  void take(Counter c) {}\n  void use(Holder h) {\n    h.counter.bump(1);\n    take(h.counter);\n    h.counter.count = 1;\n  }\n}\n",
			},
			use: "p/Use.java", method: "bump", written: "count",
		},
	}
	for _, c := range cases {
		t.Run(c.language, func(t *testing.T) {
			found, _, err := discover.Discover(testtree.Write(t, c.files))
			if err != nil {
				t.Fatalf("Discover: %v", err)
			}
			results, err := Extract(found, 1)
			if err != nil {
				t.Fatalf("Extract: %v", err)
			}
			var receivers, arguments, writes int
			for _, r := range results {
				for _, n := range r.Nodes {
					if isMemberOrVarForm(n.Node.DeclaredType) {
						t.Errorf("the node %s of %s records the type %q", n.Node.QualifiedName, r.RelPath, n.Node.DeclaredType)
					}
				}
				for _, ref := range r.Unresolved {
					for i, typ := range ref.ArgTypes {
						if isMemberOrVarForm(typ) {
							t.Errorf("argument %d of the %s reference %s in %s has the type %q", i, ref.Kind, ref.Name, r.RelPath, typ)
						}
					}
					if isMemberOrVarForm(ref.PkgAlias) || isMemberOrVarForm(ref.Name) {
						t.Errorf("the %s reference %s in %s has the alias %q", ref.Kind, ref.Name, r.RelPath, ref.PkgAlias)
					}
					if r.RelPath != c.use {
						continue
					}
					switch {
					case ref.Kind == goextract.RefKindCalls && ref.Name == c.method:
						receivers++
						if !isMemberOrVarForm(ref.ReceiverType) || !isMemberOrVarForm(ref.ReceiverPath) {
							t.Errorf("the call of %s has the receiver type %q and the path %q, want a form for a field in both", ref.Name, ref.ReceiverType, ref.ReceiverPath)
						}
					case ref.Kind == goextract.RefKindCalls && ref.Name == "take":
						arguments++
						if len(ref.ArgTypes) != 1 || ref.ArgTypes[0] != "" {
							t.Errorf("the call of take has the argument types %q, want one unknown type", ref.ArgTypes)
						}
						if ref.ReceiverType != "" || ref.ReceiverPath != "" {
							t.Errorf("the call of take has the receiver type %q and the path %q, want none", ref.ReceiverType, ref.ReceiverPath)
						}
					case ref.Kind != goextract.RefKindCalls:
						if ref.Name == c.written {
							writes++
						}
						if isMemberOrVarForm(ref.ReceiverType) || ref.ReceiverPath != "" {
							t.Errorf("the %s reference %s has the receiver type %q and the path %q, want no form and no path", ref.Kind, ref.Name, ref.ReceiverType, ref.ReceiverPath)
						}
					}
				}
			}
			if receivers != 1 || arguments != 1 || writes == 0 {
				t.Errorf("the fixture gives %d calls of %s, %d calls of take and %d references to %s; want 1, 1 and at least 1", receivers, c.method, arguments, writes, c.written)
			}
		})
	}
}
