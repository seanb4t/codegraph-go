package indexer

import (
	"slices"
	"strings"
	"testing"

	gocmp "github.com/google/go-cmp/cmp"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

const (
	// depDecl declares the exported names of the package dep, the function
	// that V holds and a method of T.
	depDecl = `package dep

type T string

func (t T) Own() {}

type S struct{}

type I interface{ Own() }

func F(s string) string { return s }

func impl(s string) string { return s }

var V = impl

var D = 1
`
	// depMethods gives a method the name of each exported declaration of
	// depDecl. Only and Hidden are names that no other declaration has. The
	// type dep has the name of the package, and Box has a field.
	depMethods = `package dep

type Bus struct{}

func (b *Bus) T(s string) string { return s }
func (b *Bus) S(s string) string { return s }
func (b *Bus) I(s string) string { return s }
func (b *Bus) F(s string) string { return s }
func (b *Bus) V(s string) string { return s }
func (b *Bus) D(s string) string { return s }
func (b *Bus) Only(s string) string { return s }

type Box struct{ Size int }

type dep struct{}

func (d dep) F(s string) string { return s }
func (d dep) D(s string) string { return s }
func (d dep) Hidden(s string) string { return s }
`
)

// TestGoPackageSelectorReachesNoMethod checks that a selector on an
// imported Go package reaches a declaration of the package and never a
// method, and that a selector on a value still reaches the method.
func TestGoPackageSelectorReachesNoMethod(t *testing.T) {
	const imports = "package m\n\nimport \"example.com/m/dep\"\n\n"
	cases := []struct {
		name string
		main string
		want []string
	}{
		{
			name: "a conversion to a defined type",
			main: imports + "func run(s string) { _ = dep.T(s) }\n",
			want: []string{"calls dep/decl.go:T"},
		},
		{
			name: "a conversion to a struct",
			main: imports + "func run(s struct{}) { _ = dep.S(s) }\n",
			want: []string{"calls dep/decl.go:S"},
		},
		{
			name: "a conversion to an interface",
			main: imports + "func run(s dep.T) { _ = dep.I(s) }\n",
			want: []string{"calls dep/decl.go:I"},
		},
		{
			name: "a conversion in parentheses",
			main: imports + "func run(s string) { _ = (dep.T)(s) }\n",
			want: []string{"calls dep/decl.go:T"},
		},
		{
			name: "a conversion through an import alias",
			main: "package m\n\nimport other \"example.com/m/dep\"\n\nfunc run(s string) { _ = other.T(s) }\n",
			want: []string{"calls dep/decl.go:T"},
		},
		{
			name: "a method call on the converted value",
			main: imports + "func run(s string) {\n\tt := dep.T(s)\n\tt.Own()\n}\n",
			want: []string{"calls dep/decl.go:T", "calls dep/decl.go:T.Own"},
		},
		{
			name: "a function",
			main: imports + "func run(s string) { dep.F(s) }\n",
			want: []string{"calls dep/decl.go:F"},
		},
		{
			name: "a variable that holds a function",
			main: imports + "func run(s string) { dep.V(s) }\n",
			want: []string{"calls dep/decl.go:impl", "references dep/decl.go:V"},
		},
		{
			name: "a variable bound to a variable of the package",
			main: imports + "var h = dep.V\n\nfunc run(s string) { h(s) }\n",
			want: []string{"calls dep/decl.go:impl", "references main.go:h"},
		},
		{
			name: "a read of a variable",
			main: imports + "func run() int { return dep.D }\n",
			want: []string{"references dep/decl.go:D"},
		},
		{
			name: "a name that only a method has",
			main: imports + "func run(s string) { dep.Only(s) }\n",
		},
		{
			name: "a method of a type with the name of the package",
			main: imports + "func run(s string) { dep.Hidden(s) }\n",
		},
		{
			name: "a field of a type with the name of the import",
			main: "package m\n\nimport Box \"example.com/m/dep\"\n\nfunc run() any { return Box.Box{Size: 1} }\n",
			want: []string{"instantiates dep/methods.go:Box", "references dep/methods.go:Box.Size"},
		},
		{
			name: "a local that shadows the package",
			main: "package m\n\nimport \"example.com/m/dep\"\n\nfunc run(s string) {\n\tdep := &dep.Bus{}\n\tdep.T(s)\n}\n",
			want: []string{"calls dep/methods.go:Bus.T", "instantiates dep/methods.go:Bus"},
		},
		{
			name: "a parameter that shadows the package",
			main: imports + "func run(dep *dep.Bus, s string) { dep.T(s) }\n",
			want: []string{"calls dep/methods.go:Bus.T"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := indexTree(t, map[string]string{
				"go.mod": goMod, "dep/decl.go": depDecl, "dep/methods.go": depMethods, "main.go": tc.main,
			})
			var got []string
			for _, line := range edgeLines(g, goextract.RefKindCalls, goextract.RefKindReferences, goextract.RefKindInstantiates) {
				if kind, target, ok := strings.Cut(line, " main.go:run -> "); ok {
					got = append(got, kind+" "+target)
				}
			}
			slices.Sort(got)
			if diff := gocmp.Diff(tc.want, got); diff != "" {
				t.Errorf("edges of run (-want +got):\n%s", diff)
			}
		})
	}
}

// TestGoPackageSelectorSyncEquivalence checks a sync after the type or the
// method that has the name of a package selector changes in another file.
func TestGoPackageSelectorSyncEquivalence(t *testing.T) {
	const (
		typeFile   = "package dep\n\ntype T string\n"
		methodFile = "package dep\n\ntype Bus struct{}\n\nfunc (b *Bus) T(s string) string { return s }\n"
		noMethod   = "package dep\n\ntype Bus struct{}\n"
		mainFile   = "package m\n\nimport \"example.com/m/dep\"\n\nfunc run(s string) { _ = dep.T(s) }\n"
	)
	callEdges := []string{goextract.RefKindCalls}
	cases := []syncCase{
		{
			name:  "The type appears beside the method",
			files: map[string]string{"dep/bus.go": methodFile},
			steps: []syncStep{edit("dep/type.go", typeFile)},
			check: edges(callEdges, "calls main.go:run -> dep/type.go:T"),
		},
		{
			name:  "The type goes away and the method stays",
			files: map[string]string{"dep/bus.go": methodFile, "dep/type.go": typeFile},
			steps: []syncStep{edit("dep/type.go", "package dep\n")},
			check: edges(callEdges),
		},
		{
			name:  "The type moves to another file",
			files: map[string]string{"dep/bus.go": methodFile, "dep/type.go": typeFile},
			steps: []syncStep{edit("dep/type.go", "package dep\n"), edit("dep/moved.go", typeFile)},
			check: edges(callEdges, "calls main.go:run -> dep/moved.go:T"),
		},
		{
			name:  "The method appears beside the type",
			files: map[string]string{"dep/bus.go": noMethod, "dep/type.go": typeFile},
			steps: []syncStep{edit("dep/bus.go", methodFile)},
			check: edges(callEdges, "calls main.go:run -> dep/type.go:T"),
		},
		{
			name:  "The method goes away and the type stays",
			files: map[string]string{"dep/bus.go": methodFile, "dep/type.go": typeFile},
			steps: []syncStep{edit("dep/bus.go", noMethod)},
			check: edges(callEdges, "calls main.go:run -> dep/type.go:T"),
		},
		{
			name:  "A function replaces the type",
			files: map[string]string{"dep/bus.go": methodFile, "dep/type.go": typeFile},
			steps: []syncStep{edit("dep/type.go", "package dep\n\nfunc T(s string) string { return s }\n")},
			check: edges(callEdges, "calls main.go:run -> dep/type.go:T"),
		},
		{
			name: "A function that a literal holds appears beside the method",
			files: map[string]string{
				"dep/bus.go": methodFile,
				"main.go":    "package m\n\nimport \"example.com/m/dep\"\n\ntype O struct{ H func(string) string }\n\nfunc run(s string) {\n\to := O{H: dep.T}\n\to.H(s)\n}\n",
			},
			steps: []syncStep{edit("dep/func.go", "package dep\n\nfunc T(s string) string { return s }\n")},
			check: edges(callEdges, "calls main.go:run -> dep/func.go:T"),
		},
	}
	for _, tc := range cases {
		tc.files["go.mod"] = goMod
		if tc.files["main.go"] == "" {
			tc.files["main.go"] = mainFile
		}
	}
	runSyncCases(t, cases)
}
