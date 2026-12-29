package query

import (
	"strings"
	"testing"
)

// TestRenderNodeBuild checks the line with the build constraint of the file
// of a definition, for one definition and for each of two copies.
func TestRenderNodeBuild(t *testing.T) {
	engine := treeEngine(t, map[string]string{
		"go.mod":        "module example.com/a\n\ngo 1.24\n",
		"login.go":      "package a\n\nfunc Login() {}\n",
		"a_test.go":     "//go:build integration\n\npackage a\n\nfunc TestLogin() { Login() }\n",
		"open_cgo.go":   "//go:build cgo\npackage a\nfunc Open() {}\n",
		"open_nocgo.go": "//go:build !cgo\npackage a\nfunc Open() {}\n",
		// The first definition of Read takes the whole budget of node.
		"sub/read.go":    "package sub\n\nfunc Read() {\n" + strings.Repeat("\tprintln()\n", nodeMultiDefBodyBudget/len("\tprintln()\n")) + "}\n",
		"read_darwin.go": "package a\n\nfunc Read() {}\n",
		"read_linux.go":  "package a\n\nfunc Read() {}\n",
	})
	node := func(t *testing.T, symbol string) string {
		t.Helper()
		got, err := engine.Node(symbol, "", nil)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}

	t.Run("a definition in a tagged file", func(t *testing.T) {
		const want = "**TestLogin** (function)\n\n**Location:** a_test.go:5\n**Build:** `integration`\n**Signature:** `()`\n"
		if got := node(t, "TestLogin"); !strings.HasPrefix(got, want) {
			t.Errorf("got\n%s\nwant it to start with\n%s", got, want)
		}
	})

	t.Run("a definition in a file with no constraint", func(t *testing.T) {
		const want = "**Login** (function)\n\n**Location:** login.go:3\n**Signature:** `()`\n"
		if got := node(t, "Login"); !strings.HasPrefix(got, want) {
			t.Errorf("got\n%s\nwant it to start with\n%s", got, want)
		}
	})

	t.Run("two copies", func(t *testing.T) {
		got := node(t, "Open")
		for _, want := range []string{
			"**2 definitions named \"Open\"**\nReturning 2 in full — pick the one you need (no Read required).\n\n",
			"**Open** (function)\n\n**Location:** open_cgo.go:3\n**Build:** `cgo`\n**Signature:** `()`\n\n```go\n3\tfunc Open() {}\n```\n",
			"**Open** (function)\n\n**Location:** open_nocgo.go:3\n**Build:** `!cgo`\n**Signature:** `()`\n\n```go\n3\tfunc Open() {}\n```\n",
		} {
			if !strings.Contains(got, want) {
				t.Errorf("got\n%s\nwant it to hold\n%s", got, want)
			}
		}
	})

	t.Run("definitions in the list of the others", func(t *testing.T) {
		const want = "\n\n**Other definitions**\n- `Read` (function) — read_darwin.go:3 [darwin]\n- `Read` (function) — read_linux.go:3 [linux]\n\n"
		if got := node(t, "Read"); !strings.Contains(got, want) {
			t.Errorf("got\n%s\nwant it to hold\n%s", got, want)
		}
	})
}
