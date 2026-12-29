package query

import (
	"fmt"
	"strings"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/schema"
)

// TestRenderNodeModule checks that a definition names its module on the
// line after its location, and in the list of the other definitions as a
// row does. A definition with no module keeps its text.
func TestRenderNodeModule(t *testing.T) {
	def := func(line int32, module string) *schema.Node {
		return &schema.Node{
			Id: fmt.Sprint(line), Name: "make", Kind: "function", FilePath: "src/lib.rs",
			StartLine: line, EndLine: line, Module: module, Signature: "()",
		}
	}

	t.Run("one definition", func(t *testing.T) {
		const (
			head = "**make** (function)\n\n**Location:** src/lib.rs:1\n"
			rest = "**Signature:** `()`\n**" + TrailHeader + "**\n**Calls →** \n**Called by ←** \n"
		)
		for module, want := range map[string]string{"": head + rest, "tests": head + "**Module:** tests\n" + rest} {
			if got := RenderNode(&DefinitionDetail{Node: def(1, module)}); got != want {
				t.Errorf("a definition in the module %q:\n%q\nwant\n%q", module, got, want)
			}
		}
	})

	render := func(t *testing.T, defs ...*schema.Node) string {
		t.Helper()
		got, err := RenderNodeMultiDef(NewMultiDefDetail("make", defs, func(n *schema.Node) (*DefinitionDetail, error) {
			return &DefinitionDetail{Node: n, Source: []byte(strings.Repeat("fn make() {}\n", len(defs)))}, nil
		}))
		if err != nil {
			t.Fatal(err)
		}
		return got
	}

	t.Run("two definitions", func(t *testing.T) {
		const want = "**2 definitions named \"make\"**\n" +
			"Returning 2 in full — pick the one you need (no Read required).\n\n" +
			"**make** (function)\n\n**Location:** src/lib.rs:1\n**Signature:** `()`\n\n" +
			"```go\n1\tfn make() {}\n```" +
			"\n\n---\n\n" +
			"**make** (function)\n\n**Location:** src/lib.rs:2\n**Module:** a\n**Signature:** `()`\n\n" +
			"```go\n2\tfn make() {}\n```\n"
		if got := render(t, def(1, ""), def(2, "a")); got != want {
			t.Errorf("got\n%q\nwant\n%q", got, want)
		}
	})

	t.Run("more definitions than are shown in full", func(t *testing.T) {
		defs := make([]*schema.Node, nodeMultiDefHardCap, nodeMultiDefHardCap+2)
		for i := range defs {
			defs[i] = def(int32(i+1), "a")
		}
		defs = append(defs, def(17, ""), def(18, "a::b"))
		const want = "**Other definitions**\n- `make` (function) — src/lib.rs:17\n- `make` (function in a::b) — src/lib.rs:18\n"
		if got := render(t, defs...); !strings.Contains(got, want) {
			t.Errorf("got\n%s\nwant it to hold\n%s", got, want)
		}
	})
}
