package indexer

import (
	"slices"
	"strings"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// TestCommentOnlyEditSyncEquivalence appends a comment to one file and
// syncs. The edit changes no declaration, so the store must equal a fresh
// index, and each check names an edge that a fresh index has. In
// each case the sync reads from the store a declaration that a fresh index
// reads from a file, and the two must give the same members and types.
func TestCommentOnlyEditSyncEquivalence(t *testing.T) {
	const (
		javaBase = "package p;\n\npublic class Base {\n    void run(int a) {}\n    void run(String s) {}\n}\n"
		other    = "package p;\n\npublic class Other {\n}\n"
	)
	// targets returns a check: the edges of kind from the declaration src
	// go to want, each a "file qualified name".
	targets := func(src declRef, kind string, want ...string) func(*testing.T, graphstore.Reader) {
		return func(t *testing.T, r graphstore.Reader) {
			t.Helper()
			if got := edgeTargetsOf(t, r, src, kind); !slices.Equal(got, want) {
				t.Errorf("the %s edges of %s in %s go to %q, want %q", kind, src.name, src.path, got, want)
			}
		}
	}
	run := func(path string) declRef { return declRef{path, goextract.KindMethod, "run"} }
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
			check:    targets(run("p/Sub.java"), goextract.EdgeKindOverrides, "p/Base.java Base.run"),
		},
		{
			// Mid.run has another parameter count, so Sub.run overrides
			// Base.run. The sync reads the three methods from the store.
			name: "an override over an overload of a class between the two",
			files: map[string]string{
				"p/Base.java":  "package p;\n\npublic class Base {\n    void run() {}\n}\n",
				"p/Mid.java":   "package p;\n\npublic class Mid extends Base {\n    void run(int a) {}\n}\n",
				"p/Sub.java":   "package p;\n\npublic class Sub extends Mid {\n    void run() {}\n}\n",
				"p/Other.java": other,
			},
			edit:     "p/Other.java",
			reparsed: 1,
			check: func(t *testing.T, r graphstore.Reader) {
				t.Helper()
				targets(run("p/Sub.java"), goextract.EdgeKindOverrides, "p/Base.java Base.run")(t, r)
				targets(run("p/Mid.java"), goextract.EdgeKindOverrides)(t, r)
			},
		},
		{
			// Python pairs an override by name. The stored nodes hold the
			// parameter counts 1 and 2, which must not reach the pairing.
			name: "an override with another parameter count in a language without overloads",
			files: map[string]string{
				"base.py":  "class Base:\n    def run(self):\n        pass\n",
				"sub.py":   "from base import Base\n\n\nclass Sub(Base):\n    def run(self, a):\n        pass\n",
				"other.py": "x = 1\n",
			},
			edit:     "other.py",
			reparsed: 1,
			check:    targets(run("sub.py"), goextract.EdgeKindOverrides, "base.py Base.run"),
		},
		{
			// The call of from is ambiguous, so its target is the overload
			// set, and both overloads return Fluent. The sync reads the
			// set from the store, and a full index declares it.
			name: "a call on the result of an ambiguous call to a stored overload set",
			files: map[string]string{
				"p/Fluent.java": "package p;\n\npublic class Fluent<E> {\n    public static <E> Fluent<E> from(Iterable<E> it) { return null; }\n    public static <E> Fluent<E> from(E[] it) { return null; }\n    public Object toSet() { return null; }\n}\n",
				"p/Caller.java": "package p;\n\npublic class Caller {\n    Object use(Iterable<String> r) {\n        return Fluent.from(r).toSet();\n    }\n}\n",
			},
			edit:     "p/Caller.java",
			reparsed: 1,
			check: targets(declRef{"p/Caller.java", goextract.KindMethod, "use"}, goextract.RefKindCalls,
				"p/Fluent.java Fluent.from", "p/Fluent.java Fluent.toSet"),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, closeGraph := openIndexed(t, tc.files)
			tc.check(t, g)
			closeGraph()
			comment := "\n// a comment\n"
			if strings.HasSuffix(tc.edit, ".py") {
				comment = "\n# a comment\n"
			}
			runInheritSteps(t, tc.files, []inheritStep{
				{"a comment", map[string]*string{tc.edit: new(tc.files[tc.edit] + comment)}, tc.check},
			}, map[string]int{"a comment": tc.reparsed})
		})
	}
}
