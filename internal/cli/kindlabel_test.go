package cli

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

// TestKindLabelRows checks the rows of a tree with one caller in a module
// and one with none: the plain row, the styled row, which without its
// colors is the plain one, and the JSON entry.
func TestKindLabelRows(t *testing.T) {
	dir := initTree(t, map[string]string{
		"Cargo.toml": "[package]\nname = \"mylib\"\n",
		"src/lib.rs": "fn escape() {}\n" +
			"pub fn plain() { escape(); }\n" +
			"mod tests { fn backslash() { super::escape(); slash(); } fn slash() {} }\n",
		"tests/t.rs": "mod inner { fn deep() { mylib::plain(); } }\n",
	})
	run := func(t *testing.T, args ...string) string {
		t.Helper()
		out, _, err := execCmd(append(args, "-p", dir)...)
		if err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		return out
	}

	const (
		plainEntry     = `{"name":"plain","kind":"function","filePath":"src/lib.rs","startLine":2}`
		backslashEntry = `{"name":"backslash","kind":"function","filePath":"src/lib.rs","startLine":3,"module":"tests"}`
		slashEntry     = `{"name":"slash","kind":"function","filePath":"src/lib.rs","startLine":3,"module":"tests"}`
		escapeEntry    = `{"name":"escape","kind":"function","filePath":"src/lib.rs","startLine":1}`
	)
	for _, tc := range []struct {
		args        string
		plain, json string
	}{
		{"search plain", "plain (function) src/lib.rs:2\n", "[" + plainEntry + "]\n"},
		{"search backslash", "backslash (function in tests) src/lib.rs:3\n", "[" + backslashEntry + "]\n"},
		{"callers escape", "escape has 2 caller(s):\n  backslash (function in tests) src/lib.rs:3\n  plain (function) src/lib.rs:2\n",
			`{"symbol":"escape","callers":[` + backslashEntry + "," + plainEntry + "]}\n"},
		{"callees backslash", "backslash calls 2 callee(s):\n  escape (function) src/lib.rs:1\n  slash (function in tests) src/lib.rs:3\n",
			`{"symbol":"backslash","callees":[` + escapeEntry + "," + slashEntry + "]}\n"},
		{"impact slash", "slash impact (depth=2): 2 node(s), 1 edge(s)\n  backslash (function in tests) src/lib.rs:3\n  slash (function in tests) src/lib.rs:3\n",
			`{"symbol":"slash","depth":2,"nodeCount":2,"edgeCount":1,"affected":[` + backslashEntry + "," + slashEntry + "]}\n"},
	} {
		t.Run(tc.args, func(t *testing.T) {
			args := strings.Fields(tc.args)
			if got := run(t, args...); got != tc.plain {
				t.Errorf("plain:\n%s\nwant:\n%s", got, tc.plain)
			}
			styled := run(t, append(args, "--color=always")...)
			if got := stripInstallSGR(styled); got != tc.plain || got == styled {
				t.Errorf("styled:\n%q\nwant the plain rows with colors:\n%q", styled, tc.plain)
			}
			if got := run(t, append(args, "--json")...); got != tc.json {
				t.Errorf("JSON:\n%s\nwant:\n%s", got, tc.json)
			}
		})
	}

	t.Run("search --full", func(t *testing.T) {
		if got, want := run(t, "search", "backslash", "--full"), "backslash (function in tests) src/lib.rs:3\n"; !strings.HasPrefix(got, want) {
			t.Errorf("plain:\n%s\nwant the first row %q", got, want)
		} else if styled := run(t, "search", "backslash", "--full", "--color=always"); stripInstallSGR(styled) != got || styled == got {
			t.Errorf("styled:\n%q\nwant the plain rows with colors:\n%q", styled, got)
		}
		if got, want := run(t, "search", "backslash", "--full", "--json"), `"qualifiedName":"backslash","module":"tests",`; !strings.Contains(got, want) {
			t.Errorf("JSON:\n%s\nwant it to hold %s", got, want)
		}
		if got := run(t, "search", "plain", "--full", "--json"); strings.Contains(got, `"module"`) {
			t.Errorf("JSON of a function with no module:\n%s\nwant no field module", got)
		}
	})

	t.Run("a module is no symbol", func(t *testing.T) {
		if got, want := run(t, "search", "tests"), "tests/t.rs (file) tests/t.rs:1\n"; got != want {
			t.Errorf("search tests:\n%s\nwant only the file\n%s", got, want)
		}
		if out, _, err := execCmd("node", "tests", "-p", dir); err == nil {
			t.Errorf("node tests gives no error:\n%s", out)
		}
	})

	t.Run("affected", func(t *testing.T) {
		const row = "1 affected test(s):\n  deep (function in inner) tests/t.rs:1\n"
		plain := run(t, "affected", "src/lib.rs")
		if !strings.HasPrefix(plain, row) {
			t.Errorf("plain:\n%s\nwant the first rows\n%s", plain, row)
		}
		if styled := run(t, "affected", "src/lib.rs", "--color=always"); stripInstallSGR(styled) != plain || styled == plain {
			t.Errorf("styled:\n%q\nwant the plain rows with colors:\n%q", styled, plain)
		}
		const entry = `"affectedTests":[{"name":"deep","kind":"function","filePath":"tests/t.rs","startLine":1,"module":"inner"}]`
		if got := run(t, "affected", "src/lib.rs", "--json"); !strings.Contains(got, entry) {
			t.Errorf("JSON:\n%s\nwant it to hold %s", got, entry)
		}
	})
}

// TestNodeFileOutsideModules checks that `node <name> --file` shows one
// definition, the one outside every inline module. The ids have no known
// order, so the tree has eight pairs.
func TestNodeFileOutsideModules(t *testing.T) {
	var top, tests strings.Builder
	for i := range 8 {
		fmt.Fprintf(&top, "fn f%d() {}\n", i)
		fmt.Fprintf(&tests, "fn f%d() {}\n", i)
	}
	dir := initTree(t, map[string]string{"src/lib.rs": top.String() + "mod tests {\n" + tests.String() + "}\n"})
	for i := range 8 {
		out, _, err := execCmd("node", fmt.Sprintf("f%d", i), "--file", "src/lib.rs", "-p", dir)
		want := fmt.Sprintf("**f%d** (function)\n\n**Location:** src/lib.rs:%d\n", i, i+1)
		if err != nil || !strings.HasPrefix(out, want) || strings.Count(out, "**Location:**") != 1 {
			t.Errorf("node f%d: %v\n%s\nwant one definition that starts with %q", i, err, out, want)
		}
	}
}

// TestRowsInModuleOrder checks the order of rows that differ in their module
// only: the callers of one function, and the definitions of one name.
func TestRowsInModuleOrder(t *testing.T) {
	const modules = "hdbfaceg"
	line := "fn target() {} "
	for _, m := range modules {
		line += fmt.Sprintf("mod %c { fn run() { super::target(); } } ", m)
	}
	dir := initTree(t, map[string]string{"src/lib.rs": line + "\n"})
	for _, symbol := range []string{"target", "run"} {
		out, _, err := execCmd("callers", symbol, "--json", "-p", dir)
		if err != nil {
			t.Fatal(err)
		}
		var got strings.Builder
		for _, m := range regexp.MustCompile(`"module": ?"([a-h])"`).FindAllStringSubmatch(out, -1) {
			got.WriteString(m[1])
		}
		if got.String() != "abcdefgh" {
			t.Errorf("callers %s lists the modules %q, want them in order:\n%s", symbol, got.String(), out)
		}
	}
}
