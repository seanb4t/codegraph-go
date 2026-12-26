package indexer

import (
	"slices"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// TestCallOnResultOfAmbiguousCall indexes a call on the result of a call
// that two overloads match. The first call gets an edge to the overload
// set. The second call resolves only if every overload of the set returns
// one type, because the result then has that type whichever overload
// runs.
func TestCallOnResultOfAmbiguousCall(t *testing.T) {
	const caller = "package p;\n\npublic class Caller {\n    Object use(Iterable<String> r) {\n        return Fluent.from(r).toSet();\n    }\n}\n"
	for _, tc := range []struct {
		name   string
		fluent string
		want   []string
	}{
		{
			name:   "every overload returns one type",
			fluent: "package p;\n\npublic class Fluent<E> {\n    public static <E> Fluent<E> from(Iterable<E> it) { return null; }\n    public static <E> Fluent<E> from(E[] it) { return null; }\n    public Object toSet() { return null; }\n}\n",
			want:   []string{"p/Fluent.java Fluent.from", "p/Fluent.java Fluent.toSet"},
		},
		{
			name:   "the overloads return different types",
			fluent: "package p;\n\npublic class Fluent<E> {\n    public static <E> Fluent<E> from(Iterable<E> it) { return null; }\n    public static <E> Other from(E[] it) { return null; }\n    public Object toSet() { return null; }\n}\n",
			want:   []string{"p/Fluent.java Fluent.from"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, closeGraph := openIndexed(t, map[string]string{
				"p/Fluent.java": tc.fluent,
				"p/Other.java":  "package p;\n\npublic class Other {\n    public Object toSet() { return null; }\n}\n",
				"p/Caller.java": caller,
			})
			defer closeGraph()
			got := edgeTargetsOf(t, g, declRef{"p/Caller.java", goextract.KindMethod, "use"}, goextract.RefKindCalls)
			if !slices.Equal(got, tc.want) {
				t.Errorf("use calls %q, want %q", got, tc.want)
			}
		})
	}
}
