package cli

import (
	"strings"
	"testing"
)

// twoOpens is a module with one copy of Open for a build with cgo and one
// for a build without it. Each copy has one caller in its own build.
var twoOpens = map[string]string{
	"go.mod":        "module example.com/a\n\ngo 1.24\n",
	"open_cgo.go":   "//go:build cgo\npackage a\nfunc Open() {}\nfunc useCgo() { Open() }\n",
	"open_nocgo.go": "//go:build !cgo\npackage a\nfunc Open() {}\nfunc useNoCgo() { Open() }\n",
}

// loginTests is a module with one test of Login behind a tag and one with
// no constraint.
var loginTests = map[string]string{
	"go.mod":         "module example.com/a\n\ngo 1.24\n",
	"login.go":       "package a\n\nfunc Login() {}\n",
	"login_test.go":  "package a\n\nimport \"testing\"\n\n\n\n\n\nfunc TestUnit(t *testing.T) { Login() }\n",
	"test/a_test.go": "//go:build integration\n\npackage test\nimport (\"testing\"; a \"example.com/a\")\nfunc TestLogin(t *testing.T) { a.Login() }\n",
}

// TestBuildConstraintRows compares whole outputs of the commands that show
// the build constraint of a file, in the plain, styled, JSON and quiet form,
// and of the same commands for files with no constraint.
func TestBuildConstraintRows(t *testing.T) {
	const definitions = `2 definitions named "Open": open_cgo.go:3 [cgo], open_nocgo.go:3 [!cgo]` + "\n"
	copies := func(symbol string) string {
		return `{"name":"` + symbol + `","kind":"function","filePath":"open_cgo.go","startLine":3,"definition":"open_cgo.go:3","build":"cgo"},` +
			`{"name":"` + symbol + `","kind":"function","filePath":"open_nocgo.go","startLine":3,"definition":"open_nocgo.go:3","build":"!cgo"}`
	}
	plainOpens := map[string]string{
		"go.mod":   "module example.com/a\n\ngo 1.24\n",
		"a.go":     "package a\n\nfunc Open() {}\n",
		"lib/a.go": "package lib\n\nfunc Open() {}\nfunc use() { Open() }\n",
	}

	for _, tc := range []struct {
		name  string
		files map[string]string
		args  []string
		want  string
	}{
		{
			name:  "two copies",
			files: twoOpens,
			args:  []string{"callers", "Open"},
			want: "Open has 2 caller(s):\n" + definitions +
				"  useCgo (function) open_cgo.go:4 (definition open_cgo.go:3)\n" +
				"  useNoCgo (function) open_nocgo.go:4 (definition open_nocgo.go:3)\n",
		},
		{
			name:  "two copies in the callees",
			files: twoOpens,
			args:  []string{"callees", "Open"},
			want:  "Open calls 0 callee(s):\n" + definitions,
		},
		{
			name:  "two copies in the impact",
			files: twoOpens,
			args:  []string{"impact", "Open"},
			want: "Open impact (depth=2): 4 node(s), 2 edge(s)\n" + definitions +
				"  Open (function) open_cgo.go:3 (definition open_cgo.go:3)\n" +
				"  useCgo (function) open_cgo.go:4\n" +
				"  Open (function) open_nocgo.go:3 (definition open_nocgo.go:3)\n" +
				"  useNoCgo (function) open_nocgo.go:4\n",
		},
		{
			name:  "JSON",
			files: twoOpens,
			args:  []string{"callers", "Open", "--json"},
			want: `{"symbol":"Open","callers":[` +
				`{"name":"useCgo","kind":"function","filePath":"open_cgo.go","startLine":4,"definition":"open_cgo.go:3"},` +
				`{"name":"useNoCgo","kind":"function","filePath":"open_nocgo.go","startLine":4,"definition":"open_nocgo.go:3"}],` +
				`"definitions":[` + copies("Open") + `]}` + "\n",
		},
		{
			name:  "files with no constraint",
			files: plainOpens,
			args:  []string{"callers", "Open"},
			want: "Open has 1 caller(s):\n" + `2 definitions named "Open": a.go:3, lib/a.go:3` + "\n" +
				"  use (function) lib/a.go:4 (definition lib/a.go:3)\n",
		},
		{
			name:  "files with no constraint in JSON",
			files: plainOpens,
			args:  []string{"callers", "Open", "--json"},
			want: `{"symbol":"Open","callers":[{"name":"use","kind":"function","filePath":"lib/a.go","startLine":4,"definition":"lib/a.go:3"}],` +
				`"definitions":[{"name":"Open","kind":"function","filePath":"a.go","startLine":3,"definition":"a.go:3"},` +
				`{"name":"Open","kind":"function","filePath":"lib/a.go","startLine":3,"definition":"lib/a.go:3"}]}` + "\n",
		},
		{
			name:  "a test behind a tag",
			files: loginTests,
			args:  []string{"affected", "login.go"},
			want: "2 affected test(s):\n  TestUnit (function) login_test.go:9\n" +
				"  TestLogin (function) test/a_test.go:5 [integration]\n",
		},
		{
			name:  "affected in JSON",
			files: loginTests,
			args:  []string{"affected", "login.go", "--json"},
			want: `{"files":["login.go"],"affectedTests":[{"name":"TestUnit","kind":"function","filePath":"login_test.go","startLine":9},` +
				`{"name":"TestLogin","kind":"function","filePath":"test/a_test.go","startLine":5,"build":"integration"}]}` + "\n",
		},
		{
			name:  "affected with quiet",
			files: loginTests,
			args:  []string{"affected", "login.go", "--quiet"},
			want:  "login_test.go\ntest/a_test.go\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := initTree(t, tc.files)
			run := func(args ...string) string {
				t.Helper()
				out, _, err := execCmd(append(args, "-p", dir)...)
				if err != nil {
					t.Fatalf("%v: %v", args, err)
				}
				return out
			}
			if got := run(tc.args...); got != tc.want {
				t.Errorf("%v:\n%s\nwant:\n%s", tc.args, got, tc.want)
			}
			if tc.args[len(tc.args)-1][0] == '-' {
				return
			}
			styled := run(append(tc.args, "--color=always")...)
			if got := stripInstallSGR(styled); got != tc.want || styled == tc.want {
				t.Errorf("styled %v:\n%q\nwant with colors:\n%q", tc.args, styled, tc.want)
			}
		})
	}
}

// TestNodeListShowsTheBuild checks that node shows the build constraint of a
// definition that it only lists, in the plain and in the styled form.
func TestNodeListShowsTheBuild(t *testing.T) {
	dir := initTree(t, map[string]string{
		"go.mod":         "module example.com/a\n\ngo 1.24\n",
		"read_darwin.go": "package a\n\nfunc Read() {\n" + strings.Repeat("\tprintln()\n", 2000) + "}\n",
		"read_linux.go":  "package a\n\nfunc Read() {}\n",
	})
	for _, color := range []string{"never", "always"} {
		out, _, err := execCmd("node", "Read", "-p", dir, "--color="+color)
		if err != nil {
			t.Fatalf("node --color=%s: %v", color, err)
		}
		if want := " (function) — read_linux.go:3 [linux]\n"; !strings.Contains(stripInstallSGR(out), want) {
			t.Errorf("node --color=%s ends with\n%s\nwant it to hold %q", color, out[max(0, len(out)-400):], want)
		}
	}
}
