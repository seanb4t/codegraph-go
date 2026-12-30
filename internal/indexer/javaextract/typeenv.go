package javaextract

import (
	"slices"
	"strings"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// fieldsOf returns the environment of a class body's fields: each
// field_declaration's declarators with the field's type.
func (ex *extractor) fieldsOf(body *tree_sitter.Node) *goextract.TypeEnv {
	env := goextract.NewTypeEnv(ex.alloc, nil)
	if body == nil {
		return env
	}
	for i := uint(0); i < body.NamedChildCount(); i++ {
		f := body.NamedChild(i)
		if f.Kind() != "field_declaration" {
			continue
		}
		typ := ""
		if t := f.ChildByFieldName("type"); t != nil {
			typ = t.Utf8Text(ex.src)
		}
		for j := uint(0); j < f.NamedChildCount(); j++ {
			if d := f.NamedChild(j); d.Kind() == "variable_declarator" {
				if n := d.ChildByFieldName("name"); n != nil {
					env.Declare(n.Utf8Text(ex.src), typ)
				}
			}
		}
	}
	return env
}

// bodyEnv returns the environment of one method body: `this`, the
// parameters, and every local declared in the body. A `var` local takes
// the type of its initializer when exprType knows it. A class inside the
// body declares its fields in its own body, and each of its methods
// declares its parameters in that method. A record declares its
// components, an enum its constants and its fields, and an interface its
// fields. Inside the body of such a type, `this` has no known type.
func (ex *extractor) bodyEnv(fields *goextract.TypeEnv, typeName string, decl *tree_sitter.Node) *goextract.TypeEnv {
	env := goextract.NewTypeEnv(ex.alloc, fields)
	env.Declare("this", typeName)
	for _, p := range collectParams(decl, ex.src) {
		env.Declare(p.Name, p.Type)
	}
	if body := decl.ChildByFieldName("body"); body != nil {
		ex.declareLocals(env, body)
	}
	return env
}

// initializerEnv returns the environment of the initializer value of a
// field: `this` and every name that the expression declares, such as a
// pattern variable or the parameter of a lambda.
func (ex *extractor) initializerEnv(fields *goextract.TypeEnv, typeName string, value *tree_sitter.Node) *goextract.TypeEnv {
	env := goextract.NewTypeEnv(ex.alloc, fields)
	env.Declare("this", typeName)
	ex.declareLocals(env, value)
	return env
}

// declareLocals declares in env every local name under root.
func (ex *extractor) declareLocals(env *goextract.TypeEnv, root *tree_sitter.Node) {
	walkDescendants(root, func(n *tree_sitter.Node) bool {
		switch n.Kind() {
		case "local_variable_declaration":
			typ := ""
			if t := n.ChildByFieldName("type"); t != nil {
				typ = t.Utf8Text(ex.src)
			}
			for i := uint(0); i < n.NamedChildCount(); i++ {
				d := n.NamedChild(i)
				if d.Kind() != "variable_declarator" {
					continue
				}
				name := d.ChildByFieldName("name")
				if name == nil {
					continue
				}
				t := typ
				if t == "var" {
					t = ""
					if v := d.ChildByFieldName("value"); v != nil {
						t = ex.exprType(env, v)
					}
				}
				env.DeclareIn(name.Utf8Text(ex.src), t, uint32(n.EndByte()), goextract.ScopeEnd(n, "java"))
			}
		case "enhanced_for_statement", "catch_formal_parameter", "resource":
			typ := ""
			if t := n.ChildByFieldName("type"); t != nil {
				typ = t.Utf8Text(ex.src)
			}
			if name := n.ChildByFieldName("name"); name != nil && name.Kind() == "identifier" {
				env.DeclareIn(name.Utf8Text(ex.src), typ, uint32(n.StartByte()), goextract.ScopeEnd(n, "java"))
			}
		case "instanceof_expression":
			scopes := instanceofScopes(n)
			declare := func(name string, _ uint32) {
				for _, s := range scopes {
					env.DeclareIn(name, "", s.at, s.end)
				}
			}
			if name := n.ChildByFieldName("name"); name != nil {
				declare(name.Utf8Text(ex.src), 0)
			}
			if p := n.ChildByFieldName("pattern"); p != nil {
				ex.declarePatternNames(p, declare)
			}
		case "switch_rule", "switch_block_statement_group":
			for i := uint(0); i < n.NamedChildCount(); i++ {
				if label := n.NamedChild(i); label.Kind() == "switch_label" {
					ex.declarePatternNames(label, func(name string, at uint32) {
						env.DeclareIn(name, "", at, uint32(n.EndByte()))
					})
				}
			}
		case "method_declaration", "constructor_declaration", "record_declaration":
			for _, p := range collectParams(n, ex.src) {
				env.DeclareIn(p.Name, p.Type, uint32(n.StartByte()), uint32(n.EndByte()))
			}
		case "enum_body":
			env.DeclareIn("this", "", uint32(n.StartByte()), uint32(n.EndByte()))
			for i := uint(0); i < n.NamedChildCount(); i++ {
				if c := n.NamedChild(i); c.Kind() == "enum_constant" {
					if name := c.ChildByFieldName("name"); name != nil {
						env.DeclareIn(name.Utf8Text(ex.src), "", uint32(n.StartByte()), uint32(n.EndByte()))
					}
				}
			}
		case "class_body", "interface_body", "enum_body_declarations":
			if n.Kind() != "enum_body_declarations" {
				env.DeclareIn("this", "", uint32(n.StartByte()), uint32(n.EndByte()))
			}
			for i := uint(0); i < n.NamedChildCount(); i++ {
				f := n.NamedChild(i)
				if f.Kind() != "field_declaration" && f.Kind() != "constant_declaration" {
					continue
				}
				typ := ""
				if t := f.ChildByFieldName("type"); t != nil {
					typ = t.Utf8Text(ex.src)
				}
				for j := uint(0); j < f.NamedChildCount(); j++ {
					if d := f.NamedChild(j); d.Kind() == "variable_declarator" {
						if name := d.ChildByFieldName("name"); name != nil {
							env.DeclareIn(name.Utf8Text(ex.src), typ, uint32(n.StartByte()), uint32(n.EndByte()))
						}
					}
				}
			}
		case "lambda_expression":
			declare := func(name *tree_sitter.Node) {
				env.DeclareIn(name.Utf8Text(ex.src), "", uint32(n.StartByte()), uint32(n.EndByte()))
			}
			if ps := n.ChildByFieldName("parameters"); ps != nil {
				if ps.Kind() == "identifier" {
					declare(ps)
				}
				for i := uint(0); i < ps.NamedChildCount(); i++ {
					p := ps.NamedChild(i)
					switch p.Kind() {
					case "identifier":
						declare(p)
					case "formal_parameter", "inferred_parameters":
						if name := p.ChildByFieldName("name"); name != nil {
							declare(name)
						}
					}
				}
			}
		}
		return true
	})
}

// A scope is a span of bytes where a name is declared.
type scope struct{ at, end uint32 }

// instanceofScopes returns the scopes of a pattern variable of the
// instanceof expression n. Each one starts after n at the earliest.
//
// In the condition of an if statement, the variable is in scope in the
// rest of the condition and in the body. Under a `!`, it is in scope in
// the rest of the condition and in the else branch and not in the body.
// When that body leaves the statement, it is also in scope after the
// statement, to the end of the scope around it.
//
// In the condition of a loop, the variable is in scope in the rest of the
// loop. Under a `!`, it is in scope in the rest of the condition, and
// after a loop with no break.
//
// Outside a condition, the scope ends with the statement, the declaration
// or the lambda that holds the expression.
func instanceofScopes(n *tree_sitter.Node) []scope {
	at := uint32(n.EndByte())
	negated := false
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "parenthesized_expression", "binary_expression":
		case "unary_expression":
			if op := p.ChildByFieldName("operator"); op != nil && op.Kind() == "!" {
				negated = !negated
			}
		case "if_statement":
			cond, body, alt := p.ChildByFieldName("condition"), p.ChildByFieldName("consequence"), p.ChildByFieldName("alternative")
			if cond == nil || body == nil {
				return []scope{{at, uint32(p.EndByte())}}
			}
			if !negated {
				return []scope{{at, uint32(body.EndByte())}}
			}
			scopes := []scope{{at, uint32(cond.EndByte())}}
			switch {
			case leaves(body):
				scopes = append(scopes, scope{uint32(body.EndByte()), goextract.ScopeEnd(p, "java")})
			case alt != nil:
				scopes = append(scopes, scope{uint32(alt.StartByte()), uint32(alt.EndByte())})
			}
			return scopes
		case "for_statement", "while_statement", "do_statement":
			cond := p.ChildByFieldName("condition")
			if !negated || cond == nil {
				return []scope{{at, uint32(p.EndByte())}}
			}
			scopes := []scope{{at, uint32(cond.EndByte())}}
			if !hasBreak(p) {
				scopes = append(scopes, scope{uint32(p.EndByte()), goextract.ScopeEnd(p, "java")})
			}
			return scopes
		default:
			for ; p != nil; p = p.Parent() {
				if k := p.Kind(); k == "lambda_expression" || strings.HasSuffix(k, "_statement") || strings.HasSuffix(k, "_declaration") {
					return []scope{{at, uint32(p.EndByte())}}
				}
			}
			return []scope{{at, goextract.ScopeEnd(n, "java")}}
		}
	}
	return []scope{{at, goextract.ScopeEnd(n, "java")}}
}

// leaves reports whether the statement n ends with a return, a throw, a
// break, a continue or a yield, so that the code after n does not follow
// it. For a block, the last statement decides.
func leaves(n *tree_sitter.Node) bool {
	if n == nil {
		return false
	}
	switch n.Kind() {
	case "return_statement", "throw_statement", "break_statement", "continue_statement", "yield_statement":
		return true
	case "block":
		for i := int(n.NamedChildCount()) - 1; i >= 0; i-- {
			if c := n.NamedChild(uint(i)); c.Kind() != "line_comment" && c.Kind() != "block_comment" {
				return leaves(c)
			}
		}
	}
	return false
}

// hasBreak reports whether a break statement is under the loop.
func hasBreak(loop *tree_sitter.Node) bool {
	found := false
	walkDescendants(loop, func(n *tree_sitter.Node) bool {
		found = found || n.Kind() == "break_statement"
		return !found
	})
	return found
}

// declarePatternNames calls declare for each variable of the patterns
// under root, a record pattern or a switch label, with its name and the
// byte after its pattern. The guard of a label holds no pattern of that
// label.
func (ex *extractor) declarePatternNames(root *tree_sitter.Node, declare func(name string, at uint32)) {
	walkDescendants(root, func(n *tree_sitter.Node) bool {
		switch n.Kind() {
		case "switch_label", "pattern", "record_pattern", "record_pattern_body":
			return true
		case "type_pattern", "record_pattern_component":
			// The name is the last child, after the type. The component
			// `_` has no name.
			if count := n.NamedChildCount(); count >= 2 {
				if name := n.NamedChild(count - 1); name.Kind() == "identifier" {
					declare(name.Utf8Text(ex.src), uint32(n.EndByte()))
				}
			}
			return true
		}
		return false
	})
}

// exprType returns the static type of expression n when the syntax or the
// environment shows it, a deferred type for a call, and "" otherwise.
func (ex *extractor) exprType(env *goextract.TypeEnv, n *tree_sitter.Node) string {
	switch n.Kind() {
	case "string_literal", "text_block":
		return "String"
	case "decimal_integer_literal", "hex_integer_literal", "octal_integer_literal", "binary_integer_literal":
		if strings.HasSuffix(strings.ToLower(n.Utf8Text(ex.src)), "l") {
			return "long"
		}
		return "int"
	case "decimal_floating_point_literal", "hex_floating_point_literal":
		if strings.HasSuffix(strings.ToLower(n.Utf8Text(ex.src)), "f") {
			return "float"
		}
		return "double"
	case "character_literal":
		return "char"
	case "true", "false":
		return "boolean"
	case "object_creation_expression", "cast_expression":
		if t := n.ChildByFieldName("type"); t != nil {
			return t.Utf8Text(ex.src)
		}
	case "identifier":
		typ, _ := env.LookupAt(n.Utf8Text(ex.src), uint32(n.StartByte()))
		return typ
	case "this":
		typ, _ := env.LookupAt("this", uint32(n.StartByte()))
		return typ
	case "method_invocation":
		return goextract.DeferredType(n)
	case "field_access":
		if obj := n.ChildByFieldName("object"); obj != nil && obj.Kind() == "this" && ex.exprType(env, obj) != "" {
			if f := n.ChildByFieldName("field"); f != nil {
				typ, _ := env.LookupAbove("this", f.Utf8Text(ex.src))
				return typ
			}
		}
	case "parenthesized_expression":
		if n.NamedChildCount() > 0 {
			return ex.exprType(env, n.NamedChild(0))
		}
	}
	return ""
}

// callArgs reads an argument_list.
func (ex *extractor) callArgs(env *goextract.TypeEnv, args *tree_sitter.Node) goextract.CallArgs {
	var ca goextract.CallArgs
	if args == nil {
		return ca
	}
	for i := uint(0); i < args.NamedChildCount(); i++ {
		a := args.NamedChild(i)
		ca.Types = append(ca.Types, ex.exprType(env, a))
	}
	return ca
}

// callReceiver classifies the receiver of a call, the object of the
// method invocation: what it names, its static type and its receiver
// path. Where the body and the class body do not give the type of a
// field, the type is a deferred form that pass 2 fills: the member form
// for a field of a typed value, of `this` or of a class that a name
// gives. The path names each field of the receiver, also where the type
// is known: a field of the enclosing class by its bare name is a member
// of that class. A bare name that neither the body nor the class body
// declares has the path of a name of the package, or of the package that
// an import gives, and keeps its name as a candidate type. A receiver
// past goextract.MaxReceiverSteps or goextract.MaxReceiverFormLen gets
// the result of receiver and no path. Parentheses around the receiver
// change nothing.
func (ex *extractor) callReceiver(env *goextract.TypeEnv, object *tree_sitter.Node) (pkgAlias, receiverType, path string) {
	if object == nil {
		return "", "", ""
	}
	for object.Kind() == "parenthesized_expression" && object.NamedChildCount() > 0 {
		object = object.NamedChild(0)
	}
	// The fields of an access chain, outermost first, down to its root.
	var fields []*tree_sitter.Node
	root := object
	for {
		for root.Kind() == "parenthesized_expression" && root.NamedChildCount() > 0 {
			root = root.NamedChild(0)
		}
		if root.Kind() != "field_access" {
			break
		}
		obj, field := root.ChildByFieldName("object"), root.ChildByFieldName("field")
		if obj == nil || field == nil {
			break
		}
		fields = append(fields, field)
		root = obj
	}
	// plain is the result for a receiver that is past the limits of a
	// deferred form.
	plain := func() (string, string, string) {
		pkgAlias, receiverType := ex.receiver(env, object)
		return pkgAlias, receiverType, ""
	}
	if len(fields) > goextract.MaxReceiverSteps {
		return plain()
	}

	typ, fromThis := "", false
	switch root.Kind() {
	case "this":
		typ, _ = env.LookupAt("this", uint32(root.StartByte()))
		fromThis = true
	case "super":
	case "identifier":
		name, pos := root.Utf8Text(ex.src), uint32(root.StartByte())
		declaredType, declared := env.LookupAt(name, pos)
		_, imported := ex.result.Imports[name]
		switch {
		case env.DeclaredAt(name, pos):
			typ = declaredType
		case declared:
			// A field that the class body declares. The class of the
			// method is the `this` of the whole body.
			typ = declaredType
			if owner, _ := env.LookupAt("this", 0); owner != "" {
				path = goextract.DeferredMember(owner, name)
			}
		case imported:
			path = goextract.DeferredVar(name, name)
		default:
			path = goextract.DeferredVar("", name)
		}
	default:
		typ = ex.exprType(env, root)
	}
	for i, field := range slices.Backward(fields) {
		name := field.Utf8Text(ex.src)
		switch {
		case typ != "":
			owner := path
			if owner == "" {
				owner = typ
			}
			path = goextract.DeferredMember(owner, name)
			known := ""
			if fromThis && i == len(fields)-1 {
				known, _ = env.LookupAbove("this", name)
			}
			if known != "" {
				typ = known
			} else {
				typ = goextract.DeferredMember(typ, name)
			}
		case path != "":
			path = goextract.DeferredMember(path, name)
			typ = path
		}
		if !goextract.ReceiverFormFits(typ, path) {
			return plain()
		}
	}
	if !goextract.ReceiverFormFits(typ, path) {
		return plain()
	}

	switch object.Kind() {
	case "this", "super", "identifier":
		pkgAlias, receiverType = ex.receiver(env, object)
	default:
		if typ != "" {
			receiverType = typ
		} else {
			pkgAlias = goextract.UnknownAlias(object.Kind())
		}
	}
	return pkgAlias, receiverType, path
}

// receiver classifies the object of a member call or field access: what
// it names and its static type (D17, D18).
func (ex *extractor) receiver(env *goextract.TypeEnv, object *tree_sitter.Node) (pkgAlias, receiverType string) {
	switch {
	case object == nil:
		return "", ""
	case object.Kind() == "this":
		typ, _ := env.LookupAt("this", uint32(object.StartByte()))
		if typ == "" {
			// The `this` of a class inside the body. With no alias and no
			// type, the ref would name a member of the class of the method.
			return goextract.UnknownAlias(object.Kind()), ""
		}
		return "", typ
	case object.Kind() == "super":
		return "", ""
	case object.Kind() == "identifier":
		return goextract.ReceiverAt(env, ex.result.Imports, object.Utf8Text(ex.src), uint32(object.StartByte()))
	}
	if typ := ex.exprType(env, object); typ != "" {
		return "", typ
	}
	return goextract.UnknownAlias(object.Kind()), ""
}
