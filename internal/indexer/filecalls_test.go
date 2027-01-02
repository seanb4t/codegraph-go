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
		{
			name: "A call in the callback of a test",
			files: map[string]string{
				"a.ts":      "export function run() {}\nexport function go() { run(); }\n",
				"a.test.ts": "import { run } from \"./a\";\nit(\"runs\", () => { run(); });\n",
			},
			want: map[string][]string{"a.ts:go": {"a.ts:run"}, "a.test.ts:a.test.ts": {"a.ts:run"}},
		},
		{
			name: "A call in a callback inside two callbacks",
			files: map[string]string{
				"a.ts": "export function nested() {}\n",
				"a.test.ts": "import { nested } from \"./a\";\n" +
					"describe(\"a\", () => { describe(\"b\", () => { it(\"deep\", async () => { nested(); }); }); });\n",
			},
			want: map[string][]string{"a.test.ts:a.test.ts": {"a.ts:nested"}},
		},
		{
			name: "A plain call at the top level",
			files: map[string]string{
				"a.ts":     "export function boot() {}\n",
				"plain.ts": "import { boot } from \"./a\";\nboot();\n",
			},
			want: map[string][]string{"plain.ts:plain.ts": {"a.ts:boot"}},
		},
		{
			name: "A call in a statement with a condition",
			files: map[string]string{
				"a.ts":     "export function viaIf() {}\n",
				"plain.ts": "import { viaIf } from \"./a\";\nif (process.env.X) { viaIf(); }\n",
			},
			want: map[string][]string{"plain.ts:plain.ts": {"a.ts:viaIf"}},
		},
		{
			name: "A function that the file calls at once",
			files: map[string]string{
				"a.ts":     "export function viaIife() {}\n",
				"plain.ts": "import { viaIife } from \"./a\";\n(() => { viaIife(); })();\n",
			},
			want: map[string][]string{"plain.ts:plain.ts": {"a.ts:viaIife"}},
		},
		{
			name: "The value of a default export",
			files: map[string]string{
				"a.ts":    "export function viaDefault() {}\n",
				"conf.ts": "import { viaDefault } from \"./a\";\nexport default defineConfig({ plugins: [viaDefault()] });\n",
			},
			want: map[string][]string{"conf.ts:conf.ts": {"a.ts:viaDefault"}},
		},
		{
			name: "A default export of a function with no name",
			files: map[string]string{
				"a.ts":    "export function viaDefault() {}\n",
				"conf.ts": "import { viaDefault } from \"./a\";\nexport default function () { viaDefault(); }\n",
			},
			want: map[string][]string{"conf.ts:conf.ts": {"a.ts:viaDefault"}},
		},
		{
			name: "A default export of a function with a name",
			files: map[string]string{
				"a.ts":    "export function viaDefault() {}\n",
				"conf.ts": "import { viaDefault } from \"./a\";\nexport default function conf() { viaDefault(); }\n",
			},
			want: map[string][]string{"conf.ts:conf": {"a.ts:viaDefault"}},
		},
		{
			name: "The value of an export assignment",
			files: map[string]string{
				"a.ts":    "export function viaAssign() {}\n",
				"conf.ts": "import { viaAssign } from \"./a\";\nexport = make(() => viaAssign());\n",
			},
			want: map[string][]string{"conf.ts:conf.ts": {"a.ts:viaAssign"}},
		},
		{
			name: "A function expression as the callback",
			files: map[string]string{
				"a.ts":      "export function viaExpr() {}\n",
				"a.test.ts": "import { viaExpr } from \"./a\";\nit(\"fn\", function () { viaExpr(); });\n",
			},
			want: map[string][]string{"a.test.ts:a.test.ts": {"a.ts:viaExpr"}},
		},
		{
			name: "A callback in a JSX attribute",
			files: map[string]string{
				"a.ts":       "export function jsx() {}\n",
				"b.test.tsx": "import { jsx } from \"./a\";\nrender(<App onClick={() => jsx()} />);\n",
			},
			want: map[string][]string{"b.test.tsx:b.test.tsx": {"a.ts:jsx"}},
		},
		{
			name: "A JavaScript file",
			files: map[string]string{
				"a.js":      "export function run() {}\n",
				"a.test.js": "import { run } from \"./a.js\";\ntest(\"runs\", () => { run(); });\n",
			},
			want: map[string][]string{"a.test.js:a.test.js": {"a.js:run"}},
		},
		{
			name: "A function declared in a callback keeps its calls",
			files: map[string]string{
				"a.ts": "export function inner() {}\n",
				"a.test.ts": "import { inner } from \"./a\";\n" +
					"it(\"helper\", () => { function helper() { inner(); } helper(); });\n",
			},
			want: map[string][]string{"a.test.ts:helper": {"a.ts:inner"}, "a.test.ts:a.test.ts": {"a.test.ts:helper"}},
		},
		{
			name: "A method of a class declared in a callback keeps its calls",
			files: map[string]string{
				"a.ts": "export function klass() {}\nexport function shown() {}\n",
				"a.test.ts": "import { klass, shown } from \"./a\";\n" +
					"it(\"class\", () => { class K { m() { klass(); } } new K().m(); shown(); });\n",
			},
			want: map[string][]string{"a.test.ts:K.m": {"a.ts:klass"}, "a.test.ts:a.test.ts": {"a.test.ts:K.m", "a.ts:shown"}},
		},
		{
			name: "A class expression in a callback",
			files: map[string]string{
				"a.ts": "export function klass() {}\nexport function shown() {}\n",
				"a.test.ts": "import { klass, shown } from \"./a\";\n" +
					"it(\"class\", () => { const K = class { m() { klass(); } }; shown(); });\n",
			},
			want: map[string][]string{"a.test.ts:a.test.ts": {"a.ts:shown"}},
		},
		{
			name: "The base of a class in a callback",
			files: map[string]string{
				"a.ts":      "export function mix(b) { return b; }\nexport function body() {}\n",
				"a.test.ts": "import { mix } from \"./a\";\nit(\"x\", () => { class K extends mix(Object) {} });\n",
			},
			want: map[string][]string{"a.test.ts:a.test.ts": {"a.ts:mix"}},
		},
		{
			name: "A comment between the values of two blank names",
			files: suiteTree("func First() int { return 1 }\n\nfunc Second() int { return 2 }\n\nvar _, /* b */ _ = First(), /* c */ Second()\n",
				""),
			want: map[string][]string{"g/g.go:g/g.go": {"g/g.go:First", "g/g.go:Second"}},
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
		{
			name: "A function in an object of a TypeScript constant",
			files: map[string]string{
				"a.ts":    "export function extra() {}\n",
				"vars.ts": "import { extra } from \"./a\";\nexport const table = { x: () => extra() };\n",
			},
			want: map[string][]string{"vars.ts:table": {"a.ts:extra"}},
		},
		{
			name: "A function in the argument of a call",
			files: map[string]string{
				"a.ts":    "export function viaWrap() {}\n",
				"vars.ts": "import { viaWrap } from \"./a\";\nexport let handler = wrap(() => viaWrap());\n",
			},
			want: map[string][]string{"vars.ts:handler": {"a.ts:viaWrap"}},
		},
		{
			name: "A TypeScript constant that is a function keeps its node",
			files: map[string]string{
				"a.ts":    "export function topArrow() {}\n",
				"misc.ts": "import { topArrow } from \"./a\";\nconst helper = () => { topArrow(); };\n",
			},
			want: map[string][]string{"misc.ts:helper": {"a.ts:topArrow"}},
		},
		{
			name: "A method of an object literal",
			files: map[string]string{
				"a.ts":    "export function viaMethod() {}\n",
				"vars.ts": "import { viaMethod } from \"./a\";\nexport const o = { m() { viaMethod(); } };\n",
			},
			want: map[string][]string{"vars.ts:o": {"a.ts:viaMethod"}},
		},
		{
			name: "A function declared in a function of a constant keeps its calls",
			files: map[string]string{
				"a.ts":    "export function deep() {}\n",
				"vars.ts": "import { deep } from \"./a\";\nexport const t = { x: () => { function h() { deep(); } h(); } };\n",
			},
			want: map[string][]string{"vars.ts:h": {"a.ts:deep"}, "vars.ts:t": {"vars.ts:h"}},
		},
		{
			name: "A function declared in a method of an object literal keeps its calls",
			files: map[string]string{
				"a.ts":    "export function deeper() {}\n",
				"vars.ts": "import { deeper } from \"./a\";\nexport const q = { m() { function h() { deeper(); } h(); } };\n",
			},
			want: map[string][]string{"vars.ts:h": {"a.ts:deeper"}, "vars.ts:q": {"vars.ts:h"}},
		},
		{
			name: "A method of a class declared in a function of a constant keeps its calls",
			files: map[string]string{
				"a.ts":    "export function inClass() {}\n",
				"vars.ts": "import { inClass } from \"./a\";\nexport const u = wrap(() => { class K { k() { inClass(); } } return K; });\n",
			},
			want: map[string][]string{"vars.ts:K.k": {"a.ts:inClass"}},
		},
		{
			name: "A function in the value of a class field",
			files: map[string]string{
				"a.ts":    "export function viaField() {}\nexport function shown() {}\n",
				"vars.ts": "import { viaField, shown } from \"./a\";\nexport class Service { f = () => viaField(); g = shown(); }\n",
			},
			want: map[string][]string{"vars.ts:Service.g": {"a.ts:shown"}},
		},
		{
			name: "A method of an object literal in a class field",
			files: map[string]string{
				"a.ts":    "export function viaField() {}\n",
				"vars.ts": "import { viaField } from \"./a\";\nexport class Service { f = { m() { viaField(); } }; }\n",
			},
			want: map[string][]string{"vars.ts:Service.f": {"a.ts:viaField"}},
		},
		{
			name: "A name of a destructuring pattern",
			files: map[string]string{
				"a.ts":    "export function make(f) { return {}; }\nexport function inner() {}\n",
				"vars.ts": "import { make, inner } from \"./a\";\nexport const { x } = make(() => inner());\n",
			},
			want: map[string][]string{"vars.ts:x": {"a.ts:make"}},
		},
		{
			name: "The base of a class in a function of a constant",
			files: map[string]string{
				"a.ts": "export function mix(b) { return b; }\nexport function body() {}\n",
				"b.ts": "import { mix } from \"./a\";\nexport const make = wrap(() => { class K extends mix(Object) {} return K; });\n",
			},
			want: map[string][]string{"b.ts:make": {"a.ts:mix"}},
		},
		{
			name: "A comment between two function literals",
			files: suiteTree("func First() {}\n\nfunc Second() {}\n\nvar a, b = func() { First() }, /* c */ func() { Second() }\n",
				""),
			want: map[string][]string{"g/g.go:a": {"g/g.go:First"}, "g/g.go:b": {"g/g.go:Second"}},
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
		{
			name: "A constant of the callback",
			files: map[string]string{
				"a.ts":      "export function hidden() {}\nexport function shown() {}\n",
				"a.test.ts": "import { hidden, shown } from \"./a\";\nit(\"hidden\", () => { const hidden = () => {}; hidden(); shown(); });\n",
			},
			want: map[string][]string{"a.test.ts:a.test.ts": {"a.ts:shown"}},
		},
		{
			name: "A parameter of the callback",
			files: map[string]string{
				"a.ts":      "export function param() {}\nexport function shown() {}\n",
				"a.test.ts": "import { param, shown } from \"./a\";\nit(\"param\", (param) => { param(); shown(); });\n",
			},
			want: map[string][]string{"a.test.ts:a.test.ts": {"a.ts:shown"}},
		},
		{
			name: "A parameter without parentheses",
			files: map[string]string{
				"a.ts":      "export function param() {}\nexport function shown() {}\n",
				"a.test.ts": "import { param, shown } from \"./a\";\nit(\"param\", param => { param(); shown(); });\n",
			},
			want: map[string][]string{"a.test.ts:a.test.ts": {"a.ts:shown"}},
		},
		{
			name: "A constant of the callback around it",
			files: map[string]string{
				"a.ts":      "export function outerHidden() {}\nexport function shown() {}\n",
				"a.test.ts": "import { outerHidden, shown } from \"./a\";\ndescribe(\"outer\", () => { const outerHidden = () => {}; it(\"x\", () => { outerHidden(); shown(); }); });\n",
			},
			want: map[string][]string{"a.test.ts:a.test.ts": {"a.ts:shown"}},
		},
		{
			name: "The same name in a second callback is not hidden",
			files: map[string]string{
				"a.ts":      "export function hidden() {}\n",
				"a.test.ts": "import { hidden } from \"./a\";\nit(\"one\", () => { const hidden = () => {}; hidden(); });\nit(\"two\", () => { hidden(); });\n",
			},
			want: map[string][]string{"a.test.ts:a.test.ts": {"a.ts:hidden"}},
		},
		{
			name: "A variable of a loop at the top level",
			files: map[string]string{
				"a.ts":      "export function impl() {}\nexport function shown() {}\n",
				"a.test.ts": "import { impl, shown } from \"./a\";\nfor (const impl of impls) { it(\"x\", () => { impl(); shown(); }); }\n",
			},
			want: map[string][]string{"a.test.ts:a.test.ts": {"a.ts:shown"}},
		},
		{
			name: "A constant of a block at the top level",
			files: map[string]string{
				"a.ts":     "export function blockHidden() {}\nexport function shown() {}\n",
				"plain.ts": "import { blockHidden, shown } from \"./a\";\nif (process.env.X) { const blockHidden = () => {}; blockHidden(); shown(); }\n",
			},
			want: map[string][]string{"plain.ts:plain.ts": {"a.ts:shown"}},
		},
		{
			name: "A parameter of a method of an object literal",
			files: map[string]string{
				"a.ts":    "export function viaParam() {}\nexport function shown() {}\n",
				"vars.ts": "import { viaParam, shown } from \"./a\";\nexport const o = { m(viaParam) { viaParam(); shown(); } };\n",
			},
			want: map[string][]string{"vars.ts:o": {"a.ts:shown"}},
		},
		{
			name: "A constant of a method of an object literal",
			files: map[string]string{
				"a.ts":    "export function viaLocal() {}\nexport function shown() {}\n",
				"vars.ts": "import { viaLocal, shown } from \"./a\";\nexport const o = { m() { const viaLocal = () => {}; viaLocal(); shown(); } };\n",
			},
			want: map[string][]string{"vars.ts:o": {"a.ts:shown"}},
		},
		{
			name: "A constant of a function that a constant holds",
			files: map[string]string{
				"a.ts":    "export function viaLocal() {}\nexport function shown() {}\n",
				"vars.ts": "import { viaLocal, shown } from \"./a\";\nexport const o = { x: () => { const viaLocal = () => {}; viaLocal(); shown(); } };\n",
			},
			want: map[string][]string{"vars.ts:o": {"a.ts:shown"}},
		},
		{
			name: "A var of an inner block",
			files: map[string]string{
				"a.ts":      "export function run() {}\nexport function shown() {}\n",
				"a.test.ts": "import { run, shown } from \"./a\";\nit(\"x\", () => { if (q) { var run = fake; } run(); shown(); });\n",
			},
			want: map[string][]string{"a.test.ts:a.test.ts": {"a.ts:shown"}},
		},
		{
			name: "A var of a loop",
			files: map[string]string{
				"a.ts":      "export function run() {}\nexport function shown() {}\n",
				"a.test.ts": "import { run, shown } from \"./a\";\nit(\"x\", () => { for (var run of fakes) {} run(); shown(); });\n",
			},
			want: map[string][]string{"a.test.ts:a.test.ts": {"a.ts:shown"}},
		},
		{
			name: "A let of an inner block ends with the block",
			files: map[string]string{
				"a.ts":      "export function run() {}\nexport function shown() {}\n",
				"a.test.ts": "import { run, shown } from \"./a\";\nit(\"x\", () => { if (q) { let run = fake; } run(); shown(); });\n",
			},
			want: map[string][]string{"a.test.ts:a.test.ts": {"a.ts:run", "a.ts:shown"}},
		},
		{
			name: "A var of a second callback ends with that callback",
			files: map[string]string{
				"a.ts":      "export function run() {}\nexport function shown() {}\n",
				"a.test.ts": "import { run, shown } from \"./a\";\nit(\"x\", () => { each(() => { if (q) { var run = fake; } }); run(); shown(); });\n",
			},
			want: map[string][]string{"a.test.ts:a.test.ts": {"a.ts:run", "a.ts:shown"}},
		},
	})
}

func TestCallbackAssignments(t *testing.T) {
	const (
		realStub = "func Real() {}\n\nfunc Stub() {}\n\nvar run = Real\n"
		suite    = "g/g_test.go:g/g_test.go"

		configTree = "type Config struct{ Run func() }\n\nfunc Real() {}\n\nfunc Stub() {}\n\nfunc Use() { c := Config{Run: Real}; c.Run() }\n"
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
		{
			name: "A callback sets the variable",
			files: map[string]string{
				"a.ts":      "export function real() {}\nexport function stub() {}\nexport function shown() {}\n",
				"a.test.ts": "import { real, stub, shown } from \"./a\";\nlet run = real;\nbeforeEach(() => { run = stub; });\nit(\"x\", () => { run(); shown(); });\n",
			},
			want: map[string][]string{"a.test.ts:a.test.ts": {"a.ts:shown"}},
		},
		{
			name: "No callback sets the variable",
			files: map[string]string{
				"a.ts":      "export function real() {}\nexport function stub() {}\n",
				"a.test.ts": "import { real } from \"./a\";\nlet run = real;\nit(\"x\", () => { run(); });\n",
			},
			want: map[string][]string{"a.test.ts:a.test.ts": {"a.ts:real"}},
		},
		{
			name: "A function of a constant sets a second variable",
			files: map[string]string{
				"a.ts": "export function real() {}\nexport function stub() {}\n",
				"b.ts": "import { real, stub } from \"./a\";\nlet run = real;\nexport function use() { run(); }\nexport const hooks = { swap: () => { run = stub; stub(); } };\n",
			},
			want: map[string][]string{"b.ts:hooks": {"a.ts:stub"}},
		},
		{
			name: "A method of an object literal sets a second variable",
			files: map[string]string{
				"a.ts": "export function real() {}\nexport function stub() {}\n",
				"b.ts": "import { real, stub } from \"./a\";\nlet run = real;\nexport function use() { run(); }\nexport const hooks = { swap() { run = stub; stub(); } };\n",
			},
			want: map[string][]string{"b.ts:hooks": {"a.ts:stub"}},
		},
		{
			name: "A callback sets a method of an object",
			files: map[string]string{
				"a.ts":      "export class Svc {\n  find() {}\n  use() { this.find(); }\n}\n",
				"a.test.ts": "import { Svc } from \"./a\";\nit(\"x\", () => { const s = new Svc(); s.find = fake; s.use(); });\n",
			},
			want: map[string][]string{"a.test.ts:a.test.ts": {"a.ts:Svc.use"}, "a.ts:Svc.use": {"a.ts:Svc.find"}},
		},
		{
			name: "A callback sets a static method",
			files: map[string]string{
				"a.ts":      "export class Svc {\n  static all() {}\n  use() { Svc.all(); }\n}\n",
				"a.test.ts": "import { Svc } from \"./a\";\nit(\"x\", () => { Svc.all = fake; });\n",
			},
			want: map[string][]string{"a.ts:Svc.use": {"a.ts:Svc.all"}},
		},
		{
			name: "A top-level statement sets a static method",
			files: map[string]string{
				"a.ts":      "export class Svc {\n  static all() {}\n  static kept() {}\n  use() { Svc.all(); Svc.kept(); }\n}\n",
				"a.test.ts": "import { Svc } from \"./a\";\nSvc.all = fake;\n",
			},
			want: map[string][]string{"a.ts:Svc.use": {"a.ts:Svc.kept"}},
		},
		{
			name: "A callback sets a field that holds a function",
			files: map[string]string{
				"a.ts":      "export function real() {}\nexport class Svc {\n  find = real;\n  use() {}\n}\n",
				"a.test.ts": "import { Svc } from \"./a\";\nit(\"x\", () => { const s = new Svc(); s.find = fake; s.find(); s.use(); });\n",
			},
			want: map[string][]string{"a.test.ts:a.test.ts": {"a.ts:Svc.use"}},
		},
		{
			name: "No callback sets a field that holds a function",
			files: map[string]string{
				"a.ts":      "export function real() {}\nexport class Svc {\n  find = real;\n  use() {}\n}\n",
				"a.test.ts": "import { Svc } from \"./a\";\nit(\"x\", () => { const s = new Svc(); s.find(); s.use(); });\n",
			},
			want: map[string][]string{"a.test.ts:a.test.ts": {"a.ts:Svc.use", "a.ts:real"}},
		},
		{
			name: "A loop of a callback sets the variable",
			files: map[string]string{
				"a.ts":      "export function real() {}\nexport function shown() {}\n",
				"a.test.ts": "import { real, shown } from \"./a\";\nlet run = real;\nit(\"x\", () => { for (run of fakes) { run(); shown(); } });\n",
			},
			want: map[string][]string{"a.test.ts:a.test.ts": {"a.ts:shown"}},
		},
		{
			name: "A range loop of a container sets the variable",
			files: suiteTree("func Real() {}\n\nfunc Stub() {}\n\nvar run = Real\n",
				`var _ = Describe("a", func() { for _, run = range []func(){Stub} { run() } })`),
			want: map[string][]string{"g/g_test.go:g/g_test.go": {"g/g_test.go:Describe"}},
		},
		{
			name: "A select of a container sets the variable",
			files: suiteTree("func Real() {}\n\nfunc Stub() {}\n\nvar run = Real\n",
				`var _ = Describe("a", func() { select { case run = <-make(chan func()): run() } })`),
			want: map[string][]string{"g/g_test.go:g/g_test.go": {"g/g_test.go:Describe"}},
		},
		{
			name: "A loop of a named function sets the variable",
			files: map[string]string{
				"a.ts": "export function real() {}\nexport function shown() {}\n",
				"b.ts": "import { real, shown } from \"./a\";\nlet run = real;\nexport function first() { for (run of fakes) { run(); shown(); } }\n",
			},
			want: map[string][]string{"b.ts:first": {"a.ts:shown"}},
		},
		{
			name: "A range loop and a select of named functions set the variables",
			files: suiteTree("func Real() {}\n\nfunc Shown() {}\n\nvar run, next = Real, Real\n\nfunc First(l []func()) { for _, run = range l { run(); Shown() } }\n\nfunc Second(c chan func()) { select { case next = <-c: next(); Shown() } }\n",
				""),
			want: map[string][]string{"g/g.go:First": {"g/g.go:Shown"}, "g/g.go:Second": {"g/g.go:Shown"}},
		},
		{
			name: "A callback replaces a function of an imported module",
			files: map[string]string{
				"a.ts":      "export function run() {}\nexport function go() { run(); }\n",
				"a.test.ts": "import * as a from \"./a\";\nit(\"x\", () => { a.run = fake; });\n",
			},
			want: map[string][]string{"a.ts:go": {"a.ts:run"}},
		},
		{
			name: "A callback replaces a function through a default import",
			files: map[string]string{
				"a.ts":      "export const run = () => {};\nexport function go() { run(); }\n",
				"a.test.ts": "import a from \"./a\";\nit(\"x\", () => { a.run = fake; });\n",
			},
			want: map[string][]string{"a.ts:go": {"a.ts:run"}},
		},
		{
			name: "A callback sets a variable that holds an arrow function",
			files: map[string]string{
				"a.ts":      "export function shown() {}\n",
				"a.test.ts": "import { shown } from \"./a\";\nlet run = () => {};\nbeforeEach(() => { run = fake; });\nit(\"x\", () => { run(); shown(); });\n",
			},
			want: map[string][]string{"a.test.ts:a.test.ts": {"a.ts:shown"}},
		},
		{
			name: "A struct literal of a container sets a field",
			files: suiteTree(configTree,
				`var _ = Describe("a", func() { It("x", func() { c := Config{Run: Stub}; c.Run() }) })`),
			want: map[string][]string{
				suite:        {"g/g_test.go:Describe", "g/g_test.go:It"},
				"g/g.go:Use": {"g/g.go:Real"},
			},
		},
		{
			name: "A nested struct literal in an argument of a container sets a field",
			files: suiteTree(configTree+"\ntype Outer struct{ In []Config }\n\nfunc Take(o *Outer) {}\n",
				`var _ = Describe("a", func() { Take(&Outer{In: []Config{{Run: Stub}}}); var c Config; c.Run() })`),
			want: map[string][]string{
				suite:        {"g/g.go:Take", "g/g_test.go:Describe"},
				"g/g.go:Use": {"g/g.go:Real"},
			},
		},
		{
			name: "A struct literal in a table of a suite sets a field",
			files: suiteTree(configTree,
				`var _ = Describe("a", func(c Config) { c.Run() }, Config{Run: Stub})`),
			want: map[string][]string{
				suite:        {"g/g_test.go:Describe"},
				"g/g.go:Use": {"g/g.go:Real"},
			},
		},
		{
			name: "No struct literal of a container sets the field",
			files: suiteTree(configTree,
				`var _ = Describe("a", func() { It("x", func() { c := Config{}; c.Run() }) })`),
			want: map[string][]string{
				suite:        {"g/g.go:Real", "g/g_test.go:Describe", "g/g_test.go:It"},
				"g/g.go:Use": {"g/g.go:Real"},
			},
		},
		{
			name: "A range loop and a select declare the name of the variable",
			files: suiteTree(realStub+"\nfunc Use() { run() }\n\nfunc Loop(l []func()) { for _, run := range l { run() } }\n\nfunc Wait(c chan func()) { select { case run := <-c: run() } }\n",
				`var _ = Describe("a", func() { for _, run := range []func(){Stub} { run() } })`),
			want: map[string][]string{"g/g.go:Use": {"g/g.go:Real"}, suite: {"g/g_test.go:Describe"}},
		},
	})
}

// TestAssignmentsThroughATypeAssertion covers the write of a variable
// whose target holds a type assertion or a non-null mark.
func TestAssignmentsThroughATypeAssertion(t *testing.T) {
	const (
		decls = "export function real() {}\nexport function stub() {}\nexport function shown() {}\n"
		head  = "import { real, stub, shown } from \"./a\";\nlet run = real;\n"
	)
	var cases []callCase
	for _, write := range []string{
		"(run as any) = stub;",
		"(run satisfies any) = stub;",
		"run! = stub;",
		"(<any>run) = stub;",
		"(/* fake */ run as any) = stub;",
		"for ((run as any) of fakes) {}",
		"[run!] = [stub];",
	} {
		cases = append(cases,
			callCase{
				name:  "A callback: " + write,
				files: map[string]string{"a.ts": decls, "a.test.ts": head + "it(\"x\", () => { " + write + " run(); shown(); });\n"},
				want:  map[string][]string{"a.test.ts:a.test.ts": {"a.ts:shown"}},
			},
			callCase{
				name:  "A named function: " + write,
				files: map[string]string{"a.ts": decls, "b.ts": head + "export function first() { " + write + " run(); shown(); }\n"},
				want:  map[string][]string{"b.ts:first": {"a.ts:shown"}},
			})
	}
	runCallCases(t, cases)
}
