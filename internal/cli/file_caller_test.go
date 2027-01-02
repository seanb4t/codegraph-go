package cli

import "testing"

// TestScriptAndGoFileCallerOutput covers the output of the requirements "A
// TypeScript, JavaScript or Go file that is a caller has the row of a file"
// and "Affected lists a test file whose calls no named function makes". Each
// case compares the whole output of one command.
func TestScriptAndGoFileCallerOutput(t *testing.T) {
	const note = "codegraph follows calls only, and not each call through an import of a directory or of a package name, so it can miss a test"
	script := map[string]string{
		"a.ts":      "export function run() {}\nexport function go() { run(); }\n",
		"a.test.ts": "import { run } from \"./a\";\nit(\"runs\", () => { run(); });\n",
	}
	product := map[string]string{
		"a.ts":     "export function boot() {}\n",
		"plain.ts": "import { boot } from \"./a\";\nsetup(() => { boot(); });\n",
	}
	suite := map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.27\n",
		"g/g.go": "package g\n\nfunc Value(x int) int { return x }\n",
		"g/g_test.go": "package g\n\nvar _ = Describe(\"a\", func() { It(\"x\", func() { Value(3) }) })\n\n" +
			"func Describe(text string, body func()) bool { return true }\n\nfunc It(text string, body func()) {}\n",
	}
	for _, tc := range []struct {
		name  string
		files map[string]string
		args  []string
		want  string
	}{
		{"callers lists the file", script, []string{"callers", "run"},
			"run has 2 caller(s):\n  a.test.ts (file) a.test.ts:1\n  go (function) a.ts:2\n"},
		{"the JSON row of the file", script, []string{"callers", "run", "--json"},
			`{"symbol":"run","callers":[{"name":"a.test.ts","kind":"file","filePath":"a.test.ts","startLine":1},` +
				`{"name":"go","kind":"function","filePath":"a.ts","startLine":2}]}` + "\n"},
		{"callees of the file", script, []string{"callees", "a.test.ts"},
			"a.test.ts calls 1 callee(s):\n  run (function) a.ts:1\n"},
		{"impact reaches the file", script, []string{"impact", "run"},
			"run impact (depth=2): 3 node(s), 2 edge(s)\n  a.test.ts (file) a.test.ts:1\n  go (function) a.ts:2\n  run (function) a.ts:1\n"},
		{"callers lists a Go file", suite, []string{"callers", "Value"},
			"Value has 1 caller(s):\n  g/g_test.go (file) g/g_test.go:1\n"},
		{"callees of a variable", map[string]string{
			"a.ts":    "export function extra() {}\n",
			"vars.ts": "import { extra } from \"./a\";\nexport const table = { x: () => extra() };\n",
		}, []string{"callees", "table"},
			"table calls 1 callee(s):\n  extra (function) a.ts:1\n"},
		{"affected lists the test file", script, []string{"affected", "a.ts"},
			"1 affected test(s):\n  a.test.ts (file) a.test.ts:1\nnote: " + note + "\n"},
		{"affected gives the JSON row of the test file", script, []string{"affected", "a.ts", "--json"},
			`{"files":["a.ts"],"affectedTests":[{"name":"a.test.ts","kind":"file","filePath":"a.test.ts","startLine":1}],"notes":["` + note + `"]}` + "\n"},
		{"affected lists no product file", product, []string{"affected", "a.ts"},
			"no test files found\nnote: " + note + "\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := indexedWithSkipped(t, tc.files)
			got, _, err := execCmd(append(tc.args, "-p", dir)...)
			if err != nil {
				t.Fatalf("%v: %v", tc.args, err)
			}
			if got != tc.want {
				t.Errorf("%v:\n%s\nwant:\n%s", tc.args, got, tc.want)
			}
		})
	}
}
