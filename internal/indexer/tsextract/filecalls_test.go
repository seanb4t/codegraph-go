package tsextract

import (
	"runtime/debug"
	"strings"
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/indexer/nodeid"
)

// TestFileCallWalkKeepsAFlatStack walks callbacks that are each inside the
// one before, up to just below parser.MaxTreeDepth, with a stack that is too
// small for a walk that calls itself for each level of the tree.
func TestFileCallWalkKeepsAFlatStack(t *testing.T) {
	const callbacks, maxStack = 1900, 128 << 10
	src := []byte(strings.Repeat("f(() => { ", callbacks) + "inner();" + strings.Repeat(" });", callbacks) + "\n")
	tree, err := newTestParser(t, "ts").Parse(src, nil)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	t.Cleanup(func() { tree.Close() })
	root := tree.Inner().(*tree_sitter.Tree).RootNode()
	result := goextract.NewFileResult("typescript", "a", "a.ts", src)
	ex := &extractor{
		src:      src,
		relPath:  "a.ts",
		language: "typescript",
		fileID:   "file",
		result:   &result,
		alloc:    nodeid.NewAllocator("a.ts"),
	}

	limit := debug.SetMaxStack(maxStack)
	t.Cleanup(func() { debug.SetMaxStack(limit) })
	ex.collectFileCode(root)

	if !hasUnresolved(result, goextract.RefKindCalls, "inner", "") {
		t.Errorf("the walk gives no call of inner in %d references", len(result.Unresolved))
	}
}
