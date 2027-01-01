package goextract

import (
	tree_sitter "github.com/tree-sitter/go-tree-sitter"
)

// collectInitializerCalls records the calls of the initializer value with
// the node fromID as their caller: the variable that value initializes, or
// the file for the blank name. With literals, it reads each function
// literal of the value too.
func (ex *extractor) collectInitializerCalls(fromID string, value *tree_sitter.Node, literals bool) {
	walkDescendants(value, func(n *tree_sitter.Node) bool {
		switch n.Kind() {
		case "func_literal":
			if literals {
				ex.collectLiteral(fromID, n)
			}
			return false
		case "call_expression":
			ex.recordCall(fromID, n)
		}
		return true
	})
}

// collectLiteral records the calls and the assignments of the function
// literal lit, which no function with a node holds, with the node fromID as
// their source. An assignment counts because a call through a variable with
// two values reaches neither. The names that lit and the literals in it
// declare hide the names of the package, as in the body of a function.
func (ex *extractor) collectLiteral(fromID string, lit *tree_sitter.Node) {
	ex.env = ex.bodyEnv(lit)
	defer func() { ex.env = nil }()
	walkDescendants(lit, func(n *tree_sitter.Node) bool {
		switch n.Kind() {
		case "call_expression":
			ex.recordCall(fromID, n)
		case "assignment_statement", "range_clause", "receive_statement":
			ex.captureAssignment(fromID, n)
		}
		return true
	})
}
