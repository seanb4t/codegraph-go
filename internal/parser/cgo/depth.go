package cgo

import tree_sitter "github.com/tree-sitter/go-tree-sitter"

// deeperThan reports whether the tree under root has more than limit
// levels, with root as the first one. It enters a node only when the node
// has enough descendants to reach past the limit, so a tree with few nodes
// costs one call. It is a loop, because a deep tree would fill the stack of
// a function that calls itself.
func deeperThan(root *tree_sitter.Node, limit uint) bool {
	if root == nil {
		return false
	}
	cursor := root.Walk()
	defer cursor.Close()
	for level := uint(1); level <= limit; {
		// The count of a node includes the node itself.
		if level+cursor.Node().DescendantCount()-1 > limit && cursor.GotoFirstChild() {
			level++
			continue
		}
		for !cursor.GotoNextSibling() {
			if !cursor.GotoParent() {
				return false
			}
			level--
		}
	}
	return true
}
