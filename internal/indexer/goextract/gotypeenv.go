package goextract

import (
	"slices"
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
	env := NewTypeEnv(ex.alloc, nil)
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
// t is, or that t points to, and nil for each other type. Parentheses
// around a type change nothing.
func namelessStruct(t *tree_sitter.Node) *tree_sitter.Node {
	pointer := false
	for t != nil && t.NamedChildCount() > 0 {
		if t.Kind() == "pointer_type" && !pointer {
			pointer = true
		} else if t.Kind() != "parenthesized_type" {
			break
		}
		t = t.NamedChild(0)
	}
	if t == nil || t.Kind() != "struct_type" {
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
// and no type node has its name: the field owns the fields of the struct.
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
// receiver, the type parameters, the parameters, and every local declared
// in the body. A type parameter is a name with no known type. A short
// variable declaration takes the type of its right-hand side when
// exprType knows it.
func (ex *extractor) bodyEnv(decl *tree_sitter.Node) *TypeEnv {
	env := NewTypeEnv(ex.alloc, nil)
	if tps := decl.ChildByFieldName("type_parameters"); tps != nil {
		walkDescendants(tps, func(n *tree_sitter.Node) bool {
			if n.Kind() != "type_parameter_declaration" {
				return true
			}
			for i := uint(0); i < n.NamedChildCount(); i++ {
				if c := n.NamedChild(i); c.Kind() == "identifier" {
					env.Declare(c.Utf8Text(ex.src), "")
				}
			}
			return false
		})
	}
	if recv := decl.ChildByFieldName("receiver"); recv != nil {
		if pd := FirstNamedChildOfKind(recv, "parameter_declaration"); pd != nil {
			typ := ""
			if t := pd.ChildByFieldName("type"); t != nil {
				typ = t.Utf8Text(ex.src)
				// The type arguments of the receiver type are the type
				// parameters of the method.
				walkDescendants(t, func(n *tree_sitter.Node) bool {
					if n.Kind() == "type_arguments" {
						for i := uint(0); i < n.NamedChildCount(); i++ {
							if c := n.NamedChild(i); c.Kind() == "type_identifier" {
								env.Declare(c.Utf8Text(ex.src), "")
							}
						}
					}
					return true
				})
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
	ex.namedResults(decl, func(name, typ string) { env.Declare(name, typ) })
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
			// A clause with `=` assigns to names and declares none.
			if left == nil || !hasToken(n, ":=") {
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
			ex.namedResults(n, func(name, typ string) {
				env.DeclareIn(name, typ, uint32(n.StartByte()), uint32(n.EndByte()))
			})
		case "type_spec", "type_alias":
			// A value of the type and the type itself have its methods.
			if name := n.ChildByFieldName("name"); name != nil {
				env.DeclareIn(name.Utf8Text(ex.src), name.Utf8Text(ex.src), uint32(n.StartByte()), ScopeEnd(n, "go"))
			}
		case "const_spec":
			for i := uint(0); i < n.NamedChildCount(); i++ {
				if c := n.NamedChild(i); c.Kind() == "identifier" {
					env.DeclareIn(c.Utf8Text(ex.src), "", uint32(n.EndByte()), ScopeEnd(n, "go"))
				}
			}
		case "type_switch_statement":
			// The name is visible in each case, after the value that the
			// switch reads.
			alias, value := n.ChildByFieldName("alias"), n.ChildByFieldName("value")
			if alias == nil || value == nil {
				return true
			}
			ex.declareNames(env, alias, uint32(value.EndByte()), uint32(n.EndByte()))
		case "receive_statement":
			// Only `:=` declares the names. `case v = <-ch` assigns to
			// names that exist.
			left, parent := n.ChildByFieldName("left"), n.Parent()
			if left == nil || parent == nil || !hasToken(n, ":=") {
				return true
			}
			ex.declareNames(env, left, uint32(n.EndByte()), uint32(parent.EndByte()))
		}
		return true
	})
	return env
}

// namedResults calls declare for each named result of the function
// declaration or literal fn, with its type as written.
func (ex *extractor) namedResults(fn *tree_sitter.Node, declare func(name, typ string)) {
	result := fn.ChildByFieldName("result")
	if result == nil || result.Kind() != "parameter_list" {
		return
	}
	for i := uint(0); i < result.NamedChildCount(); i++ {
		pd := result.NamedChild(i)
		if pd.Kind() != "parameter_declaration" {
			continue
		}
		typ := ""
		if t := pd.ChildByFieldName("type"); t != nil {
			typ = t.Utf8Text(ex.src)
		}
		for j := uint(0); j < pd.NamedChildCount(); j++ {
			if c := pd.NamedChild(j); c.Kind() == "identifier" {
				declare(c.Utf8Text(ex.src), typ)
			}
		}
	}
}

// declareNames records each identifier of the expression list as a local
// name with no known type, visible from byte at to byte end.
func (ex *extractor) declareNames(env *TypeEnv, list *tree_sitter.Node, at, end uint32) {
	for i := uint(0); i < list.NamedChildCount(); i++ {
		if c := list.NamedChild(i); c.Kind() == "identifier" {
			env.DeclareIn(c.Utf8Text(ex.src), "", at, end)
		}
	}
}

// hasToken reports whether n has a direct child that is the token kind.
func hasToken(n *tree_sitter.Node, kind string) bool {
	for i := uint(0); i < n.ChildCount(); i++ {
		if c := n.Child(i); !c.IsNamed() && c.Kind() == kind {
			return true
		}
	}
	return false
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
				// One call can have many such arguments, and each one is a
				// new string.
				ex.alloc.AddText(len(elem))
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

// callReceiver classifies the receiver of a call, the operand of its
// selector: what it names, its static type and its receiver path. Where
// the fields table of the file does not give the type of a field, the
// type is a deferred form that pass 2 fills: the member form for a field
// of a typed value, and the variable form for a name of an imported
// package or of this package. The path names each field and variable of
// the receiver, also where the type is known. A bare name that the body
// does not declare has the path of a variable of the package, and keeps
// its name as a candidate type. A receiver past MaxReceiverSteps or
// MaxReceiverFormLen gets the result of receiver and no path. Parentheses
// around the receiver change nothing.
func (ex *extractor) callReceiver(env *TypeEnv, operand *tree_sitter.Node) (pkgAlias, receiverType, path string) {
	if operand == nil {
		return "", "", ""
	}
	for operand.Kind() == "parenthesized_expression" && operand.NamedChildCount() > 0 {
		operand = operand.NamedChild(0)
	}
	// The fields of a selector chain, outermost first, down to its root.
	var fields []*tree_sitter.Node
	root := operand
	for {
		for root.Kind() == "parenthesized_expression" && root.NamedChildCount() > 0 {
			root = root.NamedChild(0)
		}
		if root.Kind() != "selector_expression" {
			break
		}
		inner, field := root.ChildByFieldName("operand"), root.ChildByFieldName("field")
		if inner == nil || field == nil {
			break
		}
		fields = append(fields, field)
		root = inner
	}
	// plain is the result for a receiver that is past the limits of a
	// deferred form.
	plain := func() (string, string, string) {
		pkgAlias, receiverType := ex.receiver(env, operand)
		return pkgAlias, receiverType, ""
	}
	if len(fields) > MaxReceiverSteps {
		return plain()
	}

	typ := ""
	if root.Kind() == "identifier" {
		name := root.Utf8Text(ex.src)
		declaredType, declared := env.LookupAt(name, uint32(root.StartByte()))
		_, imported := ex.result.Imports[name]
		switch {
		case declared:
			typ = declaredType
		case imported && len(fields) > 0:
			// A name of the imported package.
			last := len(fields) - 1
			path = DeferredVar(name, fields[last].Utf8Text(ex.src))
			typ, fields = path, fields[:last]
		case !imported:
			path = DeferredVar("", name)
		}
	} else {
		typ = ex.exprType(env, root)
	}
	for _, field := range slices.Backward(fields) {
		name := field.Utf8Text(ex.src)
		switch {
		case typ != "":
			owner := path
			if owner == "" {
				owner = typ
			}
			path = ""
			if !IsNamelessStruct(owner) {
				path = DeferredMember(owner, name)
			}
			tableType, inTable := "", false
			if !IsDeferred(typ) {
				if table := ex.fields[structName(typ)]; table != nil {
					tableType, inTable = table.Lookup(name)
				}
			}
			switch {
			case inTable:
				typ = tableType
			case IsNamelessStruct(typ):
				// The file holds each field of a struct with no name, so
				// the field has no type. A later step takes its type
				// from the path.
				typ = ""
			default:
				typ = DeferredMember(typ, name)
			}
		case path != "":
			path = DeferredMember(path, name)
			typ = path
		}
		if !ReceiverFormFits(typ, path) {
			return plain()
		}
	}
	if !ReceiverFormFits(typ, path) {
		return plain()
	}

	switch {
	case operand.Kind() == "identifier":
		pkgAlias, receiverType = ReceiverAt(env, ex.result.Imports, operand.Utf8Text(ex.src), uint32(operand.StartByte()))
	case typ != "":
		receiverType = typ
	default:
		pkgAlias = UnknownAlias(operand.Kind())
	}
	return pkgAlias, receiverType, path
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
