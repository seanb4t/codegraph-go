package goextract

import (
	"strconv"
	"strings"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
)

// structName returns the name of the struct type that the Go type text
// typ names, the key of extractor.fields: no pointer mark and no type
// arguments, so Gen for *Gen[T].
func structName(typ string) string {
	name := TypeName(typ)
	if i := strings.IndexByte(name, '['); i > 0 {
		name = name[:i]
	}
	return name
}

// structFieldsOf returns the environment of a struct_type's fields, so a
// method body can type `s.field` through its receiver. A field whose type
// is a struct with no name, or a pointer to one, gets the type
// namelessStructType, and the fields of that struct go into ex.fields
// under it. Each struct_type is walked one time, also when its
// declaration names several fields.
func (ex *extractor) structFieldsOf(structType *tree_sitter.Node) *TypeEnv {
	env := NewTypeEnv(nil)
	list := FirstNamedChildOfKind(structType, "field_declaration_list")
	if list == nil {
		return env
	}
	for i := uint(0); i < list.NamedChildCount(); i++ {
		fd := list.NamedChild(i)
		if fd.Kind() != "field_declaration" {
			continue
		}
		typ := ""
		if t := fd.ChildByFieldName("type"); t != nil {
			typ = t.Utf8Text(ex.src)
			if nested := namelessStruct(t); nested != nil {
				typ = namelessStructType(nested)
				ex.fields[typ] = ex.structFieldsOf(nested)
			}
		}
		for j := uint(0); j < fd.NamedChildCount(); j++ {
			if c := fd.NamedChild(j); c.Kind() == "field_identifier" {
				env.Declare(c.Utf8Text(ex.src), typ)
			}
		}
	}
	return env
}

// namelessStructPrefix starts the type of a field whose type is a struct
// with no name. No Go type has a name with `#`, so pass 2 finds no type
// for it.
const namelessStructPrefix = "#struct@"

// namelessStruct returns the struct type with no name that the type node
// t is, or that t points to, and nil for each other type.
func namelessStruct(t *tree_sitter.Node) *tree_sitter.Node {
	if t == nil {
		return nil
	}
	if t.Kind() == "pointer_type" && t.NamedChildCount() > 0 {
		t = t.NamedChild(0)
	}
	if t.Kind() != "struct_type" {
		return nil
	}
	return t
}

// namelessStructType is the type of a field whose type is the struct_type
// n, a struct with no name: a key of extractor.fields, from the byte
// where n starts.
func namelessStructType(n *tree_sitter.Node) string {
	return namelessStructPrefix + strconv.FormatUint(uint64(n.StartByte()), 10)
}

// IsNamelessStruct reports whether typ is the type of a Go field whose
// type is a struct with no name (namelessStructType). The type is known,
// and no node has its name.
func IsNamelessStruct(typ string) bool {
	return strings.HasPrefix(typ, namelessStructPrefix)
}

// elementTypes returns the index type and the element type of the Go type
// text typ when typ is a slice, an array or a map: int and T for []T and
// [4]T, K and V for map[K]V. Both are "" for any other type.
func elementTypes(typ string) (index, elem string) {
	typ = TypeName(typ)
	open := 0
	if strings.HasPrefix(typ, "map[") {
		open = len("map")
	} else if !strings.HasPrefix(typ, "[") {
		return "", ""
	}
	depth := 0
	for i := open; i < len(typ); i++ {
		switch typ[i] {
		case '[':
			depth++
		case ']':
			depth--
		}
		if depth > 0 {
			continue
		}
		elem = strings.TrimSpace(typ[i+1:])
		if open == 0 {
			return "int", elem
		}
		return strings.TrimSpace(typ[open+1 : i]), elem
	}
	return "", ""
}

// rangeTypes returns the types of the first and the second variable of a
// range over a value of the Go type text typ: the index and the element
// of a slice or an array, the key and the value of a map, and the element
// of a channel. A type is "" when the text does not show it.
func rangeTypes(typ string) (first, second string) {
	typ = TypeName(typ)
	for _, prefix := range []string{"<-chan ", "chan "} {
		if elem, ok := strings.CutPrefix(typ, prefix); ok {
			return elem, ""
		}
	}
	return elementTypes(typ)
}

// bodyEnv returns the environment of one function or method body: the
// receiver, the parameters, and every local declared in the body. A
// short variable declaration takes the type of its right-hand side when
// exprType knows it.
func (ex *extractor) bodyEnv(decl *tree_sitter.Node) *TypeEnv {
	env := NewTypeEnv(nil)
	if recv := decl.ChildByFieldName("receiver"); recv != nil {
		if pd := FirstNamedChildOfKind(recv, "parameter_declaration"); pd != nil {
			typ := ""
			if t := pd.ChildByFieldName("type"); t != nil {
				typ = t.Utf8Text(ex.src)
			}
			if name := pd.ChildByFieldName("name"); name != nil {
				// A Go field is reached through the receiver only, so the
				// fields are not bare names of the body.
				env.Declare(name.Utf8Text(ex.src), typ)
			}
		}
	}
	params, _ := collectParams(decl, ex.src)
	for _, p := range params {
		env.Declare(p.Name, paramBodyType(p))
	}
	body := decl.ChildByFieldName("body")
	if body == nil {
		return env
	}
	walkDescendants(body, func(n *tree_sitter.Node) bool {
		switch n.Kind() {
		case "var_spec":
			typ := ""
			if t := n.ChildByFieldName("type"); t != nil {
				typ = t.Utf8Text(ex.src)
			}
			var names []string
			for i := uint(0); i < n.NamedChildCount(); i++ {
				if c := n.NamedChild(i); c.Kind() == "identifier" {
					names = append(names, c.Utf8Text(ex.src))
				}
			}
			values := n.ChildByFieldName("value")
			for i, name := range names {
				t := typ
				if t == "" && values != nil && uint(i) < values.NamedChildCount() {
					t = ex.exprType(env, values.NamedChild(uint(i)))
				}
				env.DeclareIn(name, t, uint32(n.EndByte()), ScopeEnd(n, "go"))
			}
		case "short_var_declaration":
			left, right := n.ChildByFieldName("left"), n.ChildByFieldName("right")
			if left == nil {
				return true
			}
			for i := uint(0); i < left.NamedChildCount(); i++ {
				id := left.NamedChild(i)
				if id.Kind() != "identifier" {
					continue
				}
				t := ""
				if right != nil && right.NamedChildCount() == left.NamedChildCount() {
					t = ex.exprType(env, right.NamedChild(i))
				}
				// The scope of `x := f(x)` starts after the statement: the
				// right side still sees an outer x or an import alias x.
				env.DeclareIn(id.Utf8Text(ex.src), t, uint32(n.EndByte()), ScopeEnd(n, "go"))
			}
		case "range_clause":
			left := n.ChildByFieldName("left")
			if left == nil {
				return true
			}
			// The right side is read before the variables are declared:
			// in `for _, m := range m` it names the outer m.
			var types [2]string
			if right := n.ChildByFieldName("right"); right != nil {
				types[0], types[1] = rangeTypes(ex.exprType(env, right))
			}
			for i := uint(0); i < left.NamedChildCount(); i++ {
				id := left.NamedChild(i)
				if id.Kind() != "identifier" {
					continue
				}
				typ := ""
				if i < uint(len(types)) {
					typ = types[i]
				}
				env.DeclareIn(id.Utf8Text(ex.src), typ, uint32(n.EndByte()), ScopeEnd(n, "go"))
			}
		case "func_literal":
			params, _ := collectParams(n, ex.src)
			for _, p := range params {
				env.DeclareIn(p.Name, paramBodyType(p), uint32(n.StartByte()), uint32(n.EndByte()))
			}
		}
		return true
	})
	return env
}

// paramBodyType returns the type that the parameter p has inside the body:
// a variadic parameter `p ...T` is a []T there.
func paramBodyType(p Param) string {
	if p.Variadic && p.Type != "" {
		return "[]" + p.Type
	}
	return p.Type
}

// exprType returns the static type of expression n when the syntax or the
// environment shows it, a deferred type for a call, and "" otherwise.
func (ex *extractor) exprType(env *TypeEnv, n *tree_sitter.Node) string {
	switch n.Kind() {
	case "interpreted_string_literal", "raw_string_literal":
		return "string"
	case "int_literal":
		return "int"
	case "float_literal":
		return "float64"
	case "rune_literal":
		return "rune"
	case "true", "false":
		return "bool"
	case "composite_literal", "type_assertion_expression":
		if t := n.ChildByFieldName("type"); t != nil {
			return t.Utf8Text(ex.src)
		}
	case "unary_expression":
		if op := n.ChildByFieldName("operand"); op != nil && op.Kind() == "composite_literal" {
			return ex.exprType(env, op)
		}
	case "call_expression":
		if fn := n.ChildByFieldName("function"); fn != nil && fn.Kind() == "identifier" && fn.Utf8Text(ex.src) == "new" {
			if args := n.ChildByFieldName("arguments"); args != nil && args.NamedChildCount() > 0 {
				return args.NamedChild(0).Utf8Text(ex.src)
			}
		}
		return DeferredType(n)
	case "identifier":
		typ, _ := env.LookupAt(n.Utf8Text(ex.src), uint32(n.StartByte()))
		return typ
	case "selector_expression":
		operand, field := n.ChildByFieldName("operand"), n.ChildByFieldName("field")
		if operand != nil && field != nil {
			if typ := ex.exprType(env, operand); typ != "" {
				if fields := ex.fields[structName(typ)]; fields != nil {
					t, _ := fields.Lookup(field.Utf8Text(ex.src))
					return t
				}
			}
		}
	case "index_expression":
		if operand := n.ChildByFieldName("operand"); operand != nil {
			_, elem := elementTypes(ex.exprType(env, operand))
			return TypeName(elem)
		}
	case "slice_expression":
		if operand := n.ChildByFieldName("operand"); operand != nil {
			if index, elem := elementTypes(ex.exprType(env, operand)); index == "int" {
				return "[]" + elem
			}
		}
	case "parenthesized_expression":
		if n.NamedChildCount() > 0 {
			return ex.exprType(env, n.NamedChild(0))
		}
	}
	return ""
}

// callArgs reads an argument_list. A `...` after the last argument spreads
// it.
func (ex *extractor) callArgs(env *TypeEnv, args *tree_sitter.Node) CallArgs {
	var ca CallArgs
	if args == nil {
		return ca
	}
	for i := uint(0); i < args.ChildCount(); i++ {
		c := args.Child(i)
		if !c.IsNamed() {
			if c.Kind() == "..." {
				ca.Spread = true
			}
			continue
		}
		if c.Kind() == "variadic_argument" {
			ca.Spread = true
			typ := ""
			if c.NamedChildCount() > 0 {
				typ = ex.exprType(env, c.NamedChild(0))
			}
			ca.Types = append(ca.Types, typ)
			continue
		}
		ca.Types = append(ca.Types, ex.exprType(env, c))
	}
	return ca
}

// receiver classifies the operand of a selector: what it names and its
// static type (D17, D18).
func (ex *extractor) receiver(env *TypeEnv, operand *tree_sitter.Node) (pkgAlias, receiverType string) {
	switch {
	case operand == nil:
		return "", ""
	case operand.Kind() == "identifier":
		return ReceiverAt(env, ex.result.Imports, operand.Utf8Text(ex.src), uint32(operand.StartByte()))
	}
	if typ := ex.exprType(env, operand); typ != "" {
		return "", typ
	}
	return UnknownAlias(operand.Kind()), ""
}
