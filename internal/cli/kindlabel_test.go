package cli

import (
	"fmt"
	"strings"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/cli/present"
	"github.com/seanb4t/codegraph-go/internal/query"
)

// TestKindLabelRows checks the rows of a tree with one caller in a module
// and one with none: the plain row, the styled row, which without its
// colors is the plain one, and the JSON entry.
func TestKindLabelRows(t *testing.T) {
	dir := initTree(t, map[string]string{
		"Cargo.toml": "[package]\nname = \"mylib\"\n",
		"src/lib.rs": "fn escape() {}\n" +
			"fn plain() { escape(); }\n" +
			"mod tests { fn backslash() { super::escape(); slash(); } fn slash() {} }\n",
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
		if got := run(t, "search", "tests"); got != "" {
			t.Errorf("search tests:\n%s\nwant no row", got)
		}
		if out, _, err := execCmd("node", "tests", "-p", dir); err == nil {
			t.Errorf("node tests gives no error:\n%s", out)
		}
	})

	t.Run("affected", func(t *testing.T) {
		l := query.Location{Name: "t", Kind: "function", FilePath: "src/lib.rs", StartLine: 3, Module: "tests"}
		const want = "t (function in tests) src/lib.rs:3"
		if got := locationRow(l); got != want {
			t.Errorf("plain row = %q, want %q", got, want)
		}
		var b strings.Builder
		if err := present.RenderAffected(query.AffectedResult{AffectedTests: []query.Location{l}}, present.NewPalette(true), &b); err != nil {
			t.Fatal(err)
		}
		if got := stripInstallSGR(b.String()); got != "1 affected test(s):\n  "+want+"\n" {
			t.Errorf("styled rows without colors = %q, want the row %q", got, want)
		}
	})
}

// TestNodeFileOutsideModules checks that `node <name> --file` shows the
// declaration outside every inline module. The ids have no known order, so
// the tree has eight pairs.
func TestNodeFileOutsideModules(t *testing.T) {
	var top, tests strings.Builder
	for i := range 8 {
		fmt.Fprintf(&top, "fn f%d() {}\n", i)
		fmt.Fprintf(&tests, "fn f%d() {}\n", i)
	}
	dir := initTree(t, map[string]string{"src/lib.rs": top.String() + "mod tests {\n" + tests.String() + "}\n"})
	for i := range 8 {
		out, _, err := execCmd("node", fmt.Sprintf("f%d", i), "--file", "src/lib.rs", "-p", dir)
		if want := fmt.Sprintf("**Location:** src/lib.rs:%d\n", i+1); err != nil || !strings.Contains(out, want) {
			t.Errorf("node f%d: %v\n%s\nwant it to hold %q", i, err, out, want)
		}
	}
}
