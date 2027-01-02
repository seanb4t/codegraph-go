package goextract

import (
	tree_sitter "github.com/tree-sitter/go-tree-sitter"
)

// collectInitializerCalls records the calls of the initializer value with
// the node fromID as their caller: the variable or the constant that value
// initializes, or the file for the blank name of a variable. With literals,
// it reads each function literal of the value too. For the blank name it
// also records the field writes of each composite literal, which
// captureInitializer records for a name with a node.
func (ex *extractor) collectInitializerCalls(fromID string, value *tree_sitter.Node, literals bool) {
	ex.literals = make(map[uint32]bool)
	defer func() { ex.literals = nil }()
	walkDescendants(value, func(n *tree_sitter.Node) bool {
		switch n.Kind() {
		case "func_literal":
			if literals {
				ex.collectLiteral(fromID, n)
			}
			return false
		case "call_expression":
			ex.recordCall(fromID, n)
		case "composite_literal":
			if fromID == ex.fileID {
				ex.recordLiteralWrites(fromID, n)
			}
		}
		return true
	})
}

// recordLiteralWrites records the field writes of the composite literal n
// and of the literals in its elements, one time each.
func (ex *extractor) recordLiteralWrites(fromID string, n *tree_sitter.Node) {
	if body := n.ChildByFieldName("body"); body != nil && !ex.literals[uint32(body.StartByte())] {
		ex.captureElementWrites(fromID, n, nil)
	}
}

// collectLiteral records the calls, the assignments and the field writes of
// the function literal lit, which no function with a node holds, with the
// node fromID as their source. A write counts because a call through a
// variable or a field with two values reaches neither. The names that lit and the literals in it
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
		case "composite_literal":
			ex.recordLiteralWrites(fromID, n)
		}
		return true
	})
}
