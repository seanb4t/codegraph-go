package goextract

import tree_sitter "github.com/tree-sitter/go-tree-sitter"

// declaredType returns what a data node records for the type node t: the
// type as written, and the module key where its head type resolves. It
// returns no type for a type that recordedType refuses.
func (ex *extractor) declaredType(t *tree_sitter.Node) (typ, module string) {
	if t == nil || t.EndByte()-t.StartByte() > MaxRecordedTypeLen {
		return "", ""
	}
	return ex.recordedType(t.Utf8Text(ex.src), t)
}

// recordedType returns the type text typ and the module key where the
// head type of its type node t resolves. It returns no type for a text
// past MaxRecordedTypeLen, and for a head type whose package qualifier is
// no import name of the file.
func (ex *extractor) recordedType(typ string, t *tree_sitter.Node) (string, string) {
	module, ok := ex.headTypeModule(t)
	if !ok || len(typ) > MaxRecordedTypeLen {
		return "", ""
	}
	return typ, module
}

// headTypeModule returns the module key where the head type of the type
// node t resolves. The head type of `[]*T`, `[...]T`, `map[K]*T`,
// `chan T` and `*T` is `T`. A
// head type with a package qualifier resolves in the module that the
// import names, and each other type in the module of the file. It returns
// false for a qualifier that names no import of the file.
func (ex *extractor) headTypeModule(t *tree_sitter.Node) (string, bool) {
	for t != nil {
		switch t.Kind() {
		case "pointer_type", "parenthesized_type":
			t = t.NamedChild(0)
		case "slice_type", "array_type", "implicit_length_array_type":
			t = t.ChildByFieldName("element")
		case "map_type", "channel_type":
			t = t.ChildByFieldName("value")
		case "generic_type":
			t = t.ChildByFieldName("type")
		case "qualified_type":
			if _, alias, ok := typeRefName(t, ex.src); ok {
				if module, ok := ex.result.Imports[alias]; ok {
					return module, true
				}
			}
			return "", false
		default:
			return ex.result.ImportPath, true
		}
	}
	return ex.result.ImportPath, true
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
		return "*" + ex.exprType(NewTypeEnv(ex.alloc, nil), value), typeNode
	default:
		return "", nil
	}
	typeNode = literal.ChildByFieldName("type")
	if typeNode == nil {
		return "", nil
	}
	return pointer + ex.exprType(NewTypeEnv(ex.alloc, nil), literal), typeNode
}
