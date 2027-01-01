package tsextract

import (
	tree_sitter "github.com/tree-sitter/go-tree-sitter"
)

// topLevelCode returns the part of the top-level statement stmt whose calls
// and assignments the file makes, or nil for an import and for a
// declaration of a variable, a function, a class or a type. For an export
// with a value, it is the value.
func topLevelCode(stmt *tree_sitter.Node) *tree_sitter.Node {
	if stmt.Kind() == "export_statement" {
		if value := stmt.ChildByFieldName("value"); value != nil {
			return value
		}
		if decl := stmt.ChildByFieldName("declaration"); decl != nil {
			stmt = decl
		}
	}
	switch stmt.Kind() {
	case "import_statement", "lexical_declaration", "variable_declaration",
		"function_declaration", "generator_function_declaration", "class_declaration",
		"abstract_class_declaration", "interface_declaration", "type_alias_declaration":
		return nil
	}
	return stmt
}

// collectFileCode records the calls and the assignments of the top-level
// statements of the file with the file as their source. So a binding that
// such a statement sets does not keep its initializer as its only value.
func (ex *extractor) collectFileCode(root *tree_sitter.Node) {
	for i := uint(0); i < root.NamedChildCount(); i++ {
		if code := topLevelCode(root.NamedChild(i)); code != nil {
			ex.collectUnownedCode(ex.fileID, code)
		}
	}
}

// collectUnownedCode records the calls and the assignments in code, which
// no function or method with a node holds, with the node fromID as their
// source. It goes into each function value. A function declaration and the
// methods of a class declaration have nodes of their own, and a class
// expression is not read. The names that code declares hide the names of
// the module, as in the body of a function.
func (ex *extractor) collectUnownedCode(fromID string, code *tree_sitter.Node) {
	ex.env = ex.bodyEnv(nil, "", code, code)
	defer func() { ex.env = nil }()
	walkDescendants(code, func(n *tree_sitter.Node) bool {
		switch n.Kind() {
		case "function_declaration", "generator_function_declaration",
			"class_declaration", "abstract_class_declaration", "class":
			return false
		case "call_expression":
			ex.recordCall(fromID, n)
		case "assignment_expression", "augmented_assignment_expression", "update_expression":
			ex.captureAssignment(fromID, n)
		}
		return true
	})
}
