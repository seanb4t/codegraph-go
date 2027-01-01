package indexer

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// callCase is a tree and each calls edge of its graph, from "file:name" to
// "file:name". A file node has its path as its name. A case names every
// edge, so a second caller of one call fails it.
type callCase struct {
	name  string
	files map[string]string
	want  map[string][]string
}

func runCallCases(t *testing.T, cases []callCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if diff := cmp.Diff(tc.want, edgesByName(indexTree(t, tc.files), goextract.RefKindCalls)); diff != "" {
				t.Errorf("calls edges (-want +got):\n%s", diff)
			}
		})
	}
}

// suiteFuncs declares the functions of Ginkgo that the trees call.
const suiteFuncs = `
func Describe(text string, body func()) bool { return true }
func Context(text string, body func())       {}
func BeforeEach(body func())                 {}
func It(text string, body any)               {}
`

// suiteTree returns the package g with the declarations src in g/g.go. A suite
// that is not empty goes into g/g_test.go, with suiteFuncs below it.
func suiteTree(src, suite string) map[string]string {
	files := map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.27\n",
		"g/g.go": "package g\n\n" + src,
	}
	if suite != "" {
		files["g/g_test.go"] = "package g\n\n" + suite + suiteFuncs
	}
	return files
}

func TestTopLevelCalls(t *testing.T) {
	runCallCases(t, []callCase{
		{
			name: "A Ginkgo suite",
			files: suiteTree("func Value(x int) int { return x }\n",
				`var _ = Describe("a", func() { It("x", func() { Value(3) }) })`),
			want: map[string][]string{
				"g/g_test.go:g/g_test.go": {"g/g.go:Value", "g/g_test.go:Describe", "g/g_test.go:It"},
			},
		},
		{
			name: "A literal inside a second container",
			files: suiteTree("func Nested() {}\n",
				`var _ = Describe("a", func() { Context("deep", func() { It("y", func() { Nested() }) }) })`),
			want: map[string][]string{
				"g/g_test.go:g/g_test.go": {"g/g.go:Nested", "g/g_test.go:Context", "g/g_test.go:Describe", "g/g_test.go:It"},
			},
		},
		{
			name:  "A plain call as the value",
			files: suiteTree("func Register() int { return 1 }\n\nvar _ = Register()\n", ""),
			want:  map[string][]string{"g/g.go:g/g.go": {"g/g.go:Register"}},
		},
		{
			name: "An interface check gives no call",
			files: suiteTree("type T struct{}\n\ntype I interface{ M() }\n\nfunc (T) M() {}\n\nvar _ I = (*T)(nil)\n\n"+
				"func Register() int { return 1 }\n\nvar _ = Register()\n", ""),
			want: map[string][]string{"g/g.go:g/g.go": {"g/g.go:Register"}},
		},
		{
			name: "A blank name beside a named variable",
			files: suiteTree("func Register() int { return 1 }\n\nfunc Second() int { return 2 }\n\n"+
				"var _, second = Register(), Second()\n", ""),
			want: map[string][]string{
				"g/g.go:g/g.go": {"g/g.go:Register"},
				"g/g.go:second": {"g/g.go:Second"},
			},
		},
		{
			name:  "A function of the package keeps its calls",
			files: suiteTree("func InInit() int { return 1 }\n\nfunc init() { InInit() }\n", ""),
			want:  map[string][]string{"g/g.go:init": {"g/g.go:InInit"}},
		},
	})
}

func TestVariableFunctionCalls(t *testing.T) {
	runCallCases(t, []callCase{
		{
			name:  "A function in a map of a Go variable",
			files: suiteTree("func Other() {}\n\nvar hooks = map[string]func(){\"o\": func() { Other() }}\n", ""),
			want:  map[string][]string{"g/g.go:hooks": {"g/g.go:Other"}},
		},
		{
			name: "A function in a field of a Go struct value",
			files: suiteTree("func Run() error { return nil }\n\ntype Command struct{ RunE func() error }\n\n"+
				"var cmd = &Command{RunE: func() error { return Run() }}\n", ""),
			want: map[string][]string{"g/g.go:cmd": {"g/g.go:Run"}},
		},
		{
			name:  "A Go variable whose value is a function literal",
			files: suiteTree("func Direct() {}\n\nvar fn = func() { Direct() }\n", ""),
			want:  map[string][]string{"g/g.go:fn": {"g/g.go:Direct"}},
		},
		{
			name: "A Go declaration with more names than values",
			files: suiteTree("func Twice() {}\n\nfunc Pair(f func()) (int, int) { return 1, 2 }\n\n"+
				"var a, b = Pair(func() { Twice() })\n", ""),
			want: map[string][]string{"g/g.go:a": {"g/g.go:Pair"}, "g/g.go:b": {"g/g.go:Pair"}},
		},
		{
			name: "A function value in an initializer that calls nothing",
			files: suiteTree("func Other() {}\n\nvar keep = map[string]func(){\"o\": Other}\n\n"+
				"var hooks = map[string]func(){\"o\": func() { Other() }}\n", ""),
			want: map[string][]string{"g/g.go:hooks": {"g/g.go:Other"}},
		},
	})
}

// TestCallbackNames has a call in each case that no local name hides, so an
// empty graph fails it.
func TestCallbackNames(t *testing.T) {
	runCallCases(t, []callCase{
		{
			name: "A Go local of the function literal around it",
			files: suiteTree("func Hidden(x int) int { return x }\n\nfunc Shown() {}\n", `
var _ = Describe("hidden", func() { Hidden := func(x int) int { return x }; It("h", func() { Hidden(1) }) })
var _ = Describe("shown", func() { Shown() })
`),
			want: map[string][]string{
				"g/g_test.go:g/g_test.go": {"g/g.go:Shown", "g/g_test.go:Describe", "g/g_test.go:It"},
			},
		},
		{
			name: "A Go parameter of the function literal",
			files: suiteTree("func Param(x int) int { return x }\n\nfunc Shown() {}\n", `
var _ = Describe("param", func() { It("p", func(Param func(int) int) { Param(2) }) })
var _ = Describe("shown", func() { Shown() })
`),
			want: map[string][]string{
				"g/g_test.go:g/g_test.go": {"g/g.go:Shown", "g/g_test.go:Describe", "g/g_test.go:It"},
			},
		},
		{
			name: "A local of the function that a variable holds",
			files: suiteTree("func Other() {}\n\nfunc Shown() {}\n\nvar hooks = map[string]func(){\n"+
				"\t\"o\": func() { Other := func() {}; Other() },\n\t\"s\": func() { Shown() },\n}\n", ""),
			want: map[string][]string{"g/g.go:hooks": {"g/g.go:Shown"}},
		},
	})
}

func TestCallbackAssignments(t *testing.T) {
	const (
		realStub = "func Real() {}\n\nfunc Stub() {}\n\nvar run = Real\n"
		suite    = "g/g_test.go:g/g_test.go"
	)
	runCallCases(t, []callCase{
		{
			name: "A Ginkgo container sets the variable",
			files: suiteTree(realStub,
				`var _ = Describe("a", func() { BeforeEach(func() { run = Stub }); It("x", func() { run() }) })`),
			want: map[string][]string{suite: {"g/g_test.go:BeforeEach", "g/g_test.go:Describe", "g/g_test.go:It"}},
		},
		{
			name:  "No Ginkgo container sets the variable",
			files: suiteTree(realStub, `var _ = Describe("a", func() { It("x", func() { run() }) })`),
			want:  map[string][]string{suite: {"g/g.go:Real", "g/g_test.go:Describe", "g/g_test.go:It"}},
		},
		{
			name: "A function of a variable sets a second variable",
			files: suiteTree(realStub+"\nfunc Use() { run() }\n\n"+
				"var hooks = map[string]func(){\"swap\": func() { run = Stub }, \"stub\": func() { Stub() }}\n", ""),
			want: map[string][]string{"g/g.go:hooks": {"g/g.go:Stub"}},
		},
		{
			name: "A literal in the value of an assignment",
			files: suiteTree(realStub+"\nvar other = Real\n\nfunc Use() { other() }\n\n"+
				"var hooks = map[string]func(){\"swap\": func() { run = func() { other = Stub; Stub() } }}\n", ""),
			want: map[string][]string{"g/g.go:hooks": {"g/g.go:Stub"}},
		},
	})
}
