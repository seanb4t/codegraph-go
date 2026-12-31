package tsextract

import (
	tree_sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// declaratorType returns the type of the declarator or field definition
// d: its annotation, or else the type of its initializer. With newOnly,
// only a new expression counts as an initializer.
func (ex *extractor) declaratorType(env *goextract.TypeEnv, d *tree_sitter.Node, newOnly bool) string {
	if t := d.ChildByFieldName("type"); t != nil {
		return annotationType(t, ex.src)
	}
	v := d.ChildByFieldName("value")
	if v == nil || (newOnly && v.Kind() != "new_expression") {
		return ""
	}
	return ex.exprType(env, v)
}

// declaredType returns what the data node of the declarator or field
// definition d records: its type, and the module key where the head type
// resolves. A head type that the file imports under another local name is
// written with the name that its module exports. These types record
// nothing: a type past goextract.MaxRecordedTypeLen, a type whose
// qualifier names no import of the file, and a written type that names no
// type and whose text can read as one, such as an object type or an
// indexed access type.
func (ex *extractor) declaredType(d *tree_sitter.Node) (typ, module string) {
	typ, module = ex.exportedType(d)
	if len(typ) > goextract.MaxRecordedTypeLen {
		return "", ""
	}
	return typ, module
}

// exportedType is declaredType with no limit on the result: the text can
// be longer than the written type when the name that the module exports
// is longer than the local name.
func (ex *extractor) exportedType(d *tree_sitter.Node) (typ, module string) {
	typ = ex.declaratorType(goextract.NewTypeEnv(ex.alloc, nil), d, true)
	if typ == "" || len(typ) > goextract.MaxRecordedTypeLen {
		return "", ""
	}
	var written, qualifier, name *tree_sitter.Node
	if t := d.ChildByFieldName("type"); t != nil {
		if t.Kind() == "type_annotation" && t.NamedChildCount() > 0 {
			written = t.NamedChild(0)
			qualifier, name = headType(written)
		}
	} else if v := d.ChildByFieldName("value"); v != nil {
		qualifier, name = headType(v.ChildByFieldName("constructor"))
	}
	switch {
	case qualifier != nil:
		if target, ok := ex.result.Imports[qualifier.Utf8Text(ex.src)]; ok {
			if written == nil && name != nil {
				// The module says where the class of a new expression
				// is, so the type is its name alone.
				typ = name.Utf8Text(ex.src)
			}
			return typ, target
		}
		return "", ""
	case name == nil && written != nil && !plainTypeKinds[readonlyOperand(written).Kind()]:
		return "", ""
	case name != nil:
		local := name.Utf8Text(ex.src)
		origin, imported := ex.namedImportOrigin[local]
		if !imported {
			break
		}
		if origin != local {
			if written == nil {
				typ = origin
			} else {
				typ = string(ex.src[written.StartByte():name.StartByte()]) + origin + string(ex.src[name.EndByte():written.EndByte()])
			}
		}
		return typ, ex.result.Imports[local]
	}
	return typ, ex.result.ImportPath
}

// plainTypeKinds holds the kinds of a written type with no head type
// whose text cannot read as the name of a type.
var plainTypeKinds = map[string]bool{
	"predefined_type": true, "literal_type": true, "union_type": true, "intersection_type": true,
	"tuple_type": true, "array_type": true, "parenthesized_type": true,
}

// readonlyOperand returns the type that the readonly type t wraps, or t
// for each other type.
func readonlyOperand(t *tree_sitter.Node) *tree_sitter.Node {
	if t.Kind() == "readonly_type" && t.NamedChildCount() > 0 {
		return t.NamedChild(0)
	}
	return t
}

// headType returns the name node of the head type of the type or
// constructor expression t, and the node of its qualifier, or nil for
// none. The head type of `T[]`, of `readonly T[]` and of `Map<K, V>` is
// `T`, `T` and `Map`.
func headType(t *tree_sitter.Node) (qualifier, name *tree_sitter.Node) {
	for t != nil {
		switch t.Kind() {
		case "identifier", "type_identifier":
			return nil, t
		case "array_type", "parenthesized_type", "readonly_type":
			t = t.NamedChild(0)
		case "generic_type":
			t = t.ChildByFieldName("name")
		case "nested_type_identifier":
			return t.ChildByFieldName("module"), t.ChildByFieldName("name")
		case "member_expression":
			return t.ChildByFieldName("object"), t.ChildByFieldName("property")
		default:
			return nil, nil
		}
	}
	return nil, nil
}
