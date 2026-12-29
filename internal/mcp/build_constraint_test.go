package mcp

import "testing"

// TestToolsNameTheBuild checks that the tools name the build constraint of
// the file of a definition, as the commands do.
func TestToolsNameTheBuild(t *testing.T) {
	call := treeServer(t, map[string]string{
		"go.mod":        "module example.com/a\n\ngo 1.24\n",
		"open_cgo.go":   "//go:build cgo\npackage a\nfunc Open() {}\nfunc useCgo() { Open() }\n",
		"open_nocgo.go": "//go:build !cgo\npackage a\nfunc Open() {}\n",
	}, "node", "callers")

	requireAll(t, call("codegraph_node", map[string]any{"symbol": "Open"}),
		"**Location:** open_cgo.go:3\n**Build:** `cgo`\n",
		"**Location:** open_nocgo.go:3\n**Build:** `!cgo`\n",
	)
	requireAll(t, call("codegraph_callers", map[string]any{"symbol": "Open"}),
		"\n2 definitions named \"Open\": open_cgo.go:3 [cgo], open_nocgo.go:3 [!cgo]\n",
	)
}
