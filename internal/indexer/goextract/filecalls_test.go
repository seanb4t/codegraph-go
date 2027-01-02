package goextract

import (
	"runtime/debug"
	"strings"
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/seanb4t/codegraph-go/internal/indexer/nodeid"
)

// TestFileCallWalkKeepsAFlatStack walks function literals that are each
// inside the one before, up to just below parser.MaxTreeDepth, with a stack
// that is too small for a walk that calls itself for each level of the tree.
func TestFileCallWalkKeepsAFlatStack(t *testing.T) {
	const literals, maxStack = 1500, 128 << 10
	src := []byte("package p\n\nvar _ = " + strings.Repeat("f(func() { ", literals) + "inner()" +
		strings.Repeat(" })", literals) + "\n")
	tree, err := newTestParser(t).Parse(src, nil)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	t.Cleanup(func() { tree.Close() })
	root := tree.Inner().(*tree_sitter.Tree).RootNode()
	var value *tree_sitter.Node
	walkDescendants(root, func(n *tree_sitter.Node) bool {
		if value == nil && n.Kind() == "call_expression" {
			value = n
		}
		return value == nil
	})
	if value == nil {
		t.Fatal("the tree has no call")
	}
	result := NewFileResult("go", "p", "p.go", src)
	ex := &extractor{
		src:             src,
		relPath:         "p.go",
		fileID:          "file",
		result:          &result,
		alloc:           nodeid.NewAllocator("p.go"),
		typeNodesByName: map[string]string{},
		fields:          map[string]*TypeEnv{},
	}

	limit := debug.SetMaxStack(maxStack)
	t.Cleanup(func() { debug.SetMaxStack(limit) })
	ex.collectInitializerCalls(ex.fileID, value, true)

	if !hasUnresolved(result, RefKindCalls, "inner", "") {
		t.Errorf("the walk gives no call of inner in %d references", len(result.Unresolved))
	}
}
