package goextract

import tree_sitter "github.com/tree-sitter/go-tree-sitter"

// declaredType returns what a data node records for the type node t: the
// type as written, and the module key where its head type resolves.
func (ex *extractor) declaredType(t *tree_sitter.Node) (typ, module string) {
	if t == nil {
		return "", ""
	}
	return t.Utf8Text(ex.src), ex.headTypeModule(t)
}

// headTypeModule returns the module key where the head type of the type
// node t resolves. The head type of `[]*T`, `map[K]*T` and `*T` is `T`. A
// head type with a package qualifier resolves in the module that the
// import names, and each other type in the module of the file.
func (ex *extractor) headTypeModule(t *tree_sitter.Node) string {
	for t != nil {
		switch t.Kind() {
		case "pointer_type", "parenthesized_type":
			t = t.NamedChild(0)
		case "slice_type", "array_type":
			t = t.ChildByFieldName("element")
		case "map_type":
			t = t.ChildByFieldName("value")
		case "generic_type":
			t = t.ChildByFieldName("type")
		case "qualified_type":
			if _, alias, ok := typeRefName(t, ex.src); ok {
				if module, ok := ex.result.Imports[alias]; ok {
					return module
				}
			}
			return ex.result.ImportPath
		default:
			return ex.result.ImportPath
		}
	}
	return ex.result.ImportPath
}

// initializerType returns the type that the initializer value shows, and
// the node of that type: the type of a composite literal, a pointer to it
// for the address of one, and a pointer to T for new(T). Each other
// expression shows no type.
func (ex *extractor) initializerType(value *tree_sitter.Node) (typ string, typeNode *tree_sitter.Node) {
	pointer := ""
	literal := value
	switch value.Kind() {
	case "composite_literal":
	case "unary_expression":
		op, operand := value.ChildByFieldName("operator"), value.ChildByFieldName("operand")
		if op == nil || op.Kind() != "&" || operand == nil || operand.Kind() != "composite_literal" {
			return "", nil
		}
		pointer, literal = "*", operand
	case "call_expression":
		fn, args := value.ChildByFieldName("function"), value.ChildByFieldName("arguments")
		if fn == nil || fn.Kind() != "identifier" || fn.Utf8Text(ex.src) != "new" || args == nil || args.NamedChildCount() != 1 {
			return "", nil
		}
		typeNode = args.NamedChild(0)
		return "*" + ex.exprType(NewTypeEnv(nil), value), typeNode
	default:
		return "", nil
	}
	typeNode = literal.ChildByFieldName("type")
	if typeNode == nil {
		return "", nil
	}
	return pointer + ex.exprType(NewTypeEnv(nil), literal), typeNode
}
