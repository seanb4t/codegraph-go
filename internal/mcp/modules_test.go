package mcp

import (
	"strings"
	"testing"
)

// TestToolTablesNameTheModule checks that each table shows the module of a
// row in the Kind cell and has no column more.
func TestToolTablesNameTheModule(t *testing.T) {
	call := treeServer(t, map[string]string{
		"Cargo.toml": "[package]\nname = \"mylib\"\n",
		"src/lib.rs": "fn escape() {}\nmod tests { fn backslash() { super::escape(); slash(); } fn slash() {} }\n",
	}, "search", "callers", "callees", "impact")

	const header = "| Name | Kind | Location |\n"
	for tool, tc := range map[string]struct {
		args map[string]any
		row  string
	}{
		"codegraph_search":  {map[string]any{"query": "backslash"}, "| `backslash` | function in tests | `src/lib.rs:2` |\n"},
		"codegraph_callers": {map[string]any{"symbol": "escape"}, "| `backslash` | function in tests | `src/lib.rs:2` |\n"},
		"codegraph_callees": {map[string]any{"symbol": "backslash"}, "| `slash` | function in tests | `src/lib.rs:2` |\n"},
		"codegraph_impact":  {map[string]any{"symbol": "escape"}, "| `backslash` | function in tests | `src/lib.rs:2` |\n"},
	} {
		if got := call(tool, tc.args); !strings.Contains(got, header) || !strings.Contains(got, tc.row) {
			t.Errorf("%s:\n%s\nwant the header %q and the row %q", tool, got, header, tc.row)
		}
	}
}
