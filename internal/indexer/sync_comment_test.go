package indexer

import (
	"testing"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// TestCommentOnlyEditSyncEquivalence appends a comment to one file and
// syncs (#559). The edit changes no declaration, so the store must equal a
// fresh index, and each check names an edge that a fresh index has. In
// each case the sync reads from the store a declaration that a fresh index
// reads from a file, and the two must give the same members and types.
func TestCommentOnlyEditSyncEquivalence(t *testing.T) {
	const (
		javaBase = "package p;\n\npublic class Base {\n    void run(int a) {}\n    void run(String s) {}\n}\n"
		other    = "package p;\n\npublic class Other {\n}\n"
	)
	// overrides counts the methods that the method run of the class in
	// path overrides.
	overrides := func(path string, want int) func(*testing.T, graphstore.Reader) {
		return func(t *testing.T, r graphstore.Reader) {
			t.Helper()
			got := 0
			for _, n := range declaredNodes(t, r, path, goextract.KindMethod, "run") {
				it, err := r.IterateEdges(n.Id)
				if err != nil {
					t.Fatalf("IterateEdges: %v", err)
				}
				for it.Next() {
					if it.Edge().Kind == goextract.EdgeKindOverrides {
						got++
					}
				}
				if err := it.Err(); err != nil {
					t.Fatalf("IterateEdges: %v", err)
				}
				it.Close()
			}
			if got != want {
				t.Errorf("run in %s overrides %d methods, want %d", path, got, want)
			}
		}
	}
	for _, tc := range []struct {
		name     string
		files    map[string]string
		edit     string
		reparsed int
		check    func(*testing.T, graphstore.Reader)
	}{
		{
			// The sync reparses types.go and caller.go, which call
			// Changed, and not method.go. A full index makes M a member of
			// T from method.go.
			name: "a Go method in a file that the sync does not reparse, for a type in a file that it reparses",
			files: map[string]string{
				"go.mod":     "module example.com/m\n\ngo 1.27\n",
				"changed.go": "package m\n\nfunc Changed() {}\n",
				"types.go":   "package m\n\ntype T struct{}\n\nfunc useChanged() { Changed() }\n",
				"method.go":  "package m\n\nfunc (T) M() {}\n",
				"caller.go":  "package m\n\nfunc caller(t T) {\n\tt.M()\n\tChanged()\n}\n",
			},
			edit:     "changed.go",
			reparsed: 3,
			check:    refersToMethodIn(countReader{"caller.go", goextract.KindFunction, "caller"}, goextract.RefKindCalls, "method.go"),
		},
		{
			// The store holds the two overloads of Base.run under an
			// overload set, and no contains edge from Base to either.
			name: "a method that overrides an overload of a class that the sync does not reparse",
			files: map[string]string{
				"p/Base.java":  javaBase,
				"p/Sub.java":   "package p;\n\npublic class Sub extends Base {\n    void run(int a) {}\n}\n",
				"p/Other.java": other,
			},
			edit:     "p/Other.java",
			reparsed: 1,
			check:    overrides("p/Sub.java", 1),
		},
		{
			// A full index does not know the arity of a Java method, so it
			// pairs Sub.run with the one run of Mid. The stored nodes hold
			// the arity, with which Sub.run pairs with Base.run.
			name: "an override that the arity of a stored method would change",
			files: map[string]string{
				"p/Base.java":  "package p;\n\npublic class Base {\n    void run() {}\n}\n",
				"p/Mid.java":   "package p;\n\npublic class Mid extends Base {\n    void run(int a) {}\n}\n",
				"p/Sub.java":   "package p;\n\npublic class Sub extends Mid {\n    void run() {}\n}\n",
				"p/Other.java": other,
			},
			edit:     "p/Other.java",
			reparsed: 1,
			check:    overrides("p/Sub.java", 1),
		},
		{
			// The call of from is ambiguous, so its target is the overload
			// set. The view of a sync holds the stored node of the set,
			// and the view of a full index holds no node for a set.
			name: "a call on the result of an ambiguous call to a stored overload set",
			files: map[string]string{
				"p/Fluent.java": "package p;\n\npublic class Fluent<E> {\n    public static <E> Fluent<E> from(Iterable<E> it) { return null; }\n    public static <E> Fluent<E> from(E[] it) { return null; }\n    public Object toSet() { return null; }\n}\n",
				"p/Caller.java": "package p;\n\npublic class Caller {\n    Object use(Iterable<String> r) {\n        return Fluent.from(r).toSet();\n    }\n}\n",
			},
			edit:     "p/Caller.java",
			reparsed: 1,
			check:    refersToMethodIn(countReader{"p/Caller.java", goextract.KindMethod, "use"}, goextract.RefKindCalls, "p/Fluent.java"),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, closeGraph := openIndexed(t, tc.files)
			tc.check(t, g)
			closeGraph()
			runInheritSteps(t, tc.files, []inheritStep{
				{"a comment", map[string]*string{tc.edit: new(tc.files[tc.edit] + "\n// a comment\n")}, tc.check},
			}, map[string]int{"a comment": tc.reparsed})
		})
	}
}
