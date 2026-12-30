package rustextract

import (
	"slices"
	"strconv"
	"strings"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// enclosingImplType returns the type an impl block implements, for a
// function item inside it, or "". It is "" too for a type that the file
// does not declare, and for a type that a function body declares, because
// no type of the file has the methods.
func (ex *extractor) enclosingImplType(decl *tree_sitter.Node) string {
	for p := decl.Parent(); p != nil; p = p.Parent() {
		if p.Kind() == "impl_item" {
			t := p.ChildByFieldName("type")
			if t == nil {
				return ""
			}
			name, ok := rustTypeName(t, ex.src)
			inModule := p.Parent().Id() == ex.scope.node.Id()
			if !ok || !inModule && ex.body.hasItem(name) {
				return ""
			}
			return ex.text(ex.implOwnType(t))
		}
		if p.Kind() == "function_item" {
			return ""
		}
	}
	return ""
}

// structFieldsOf returns the environment of a struct item's fields. A
// field of a tuple struct has its index as its name.
func (ex *extractor) structFieldsOf(structItem *tree_sitter.Node) *goextract.TypeEnv {
	env := goextract.NewTypeEnv(ex.alloc, nil)
	body := structItem.ChildByFieldName("body")
	if body == nil {
		return env
	}
	ex.body = newBodyNames(nil)
	defer func() { ex.body = nil }()
	ex.body.addTypeParameters(structItem, ex.src)
	if body.Kind() == "ordered_field_declaration_list" {
		index := 0
		goextract.ForEachChild(body, func(c *tree_sitter.Node, field string) {
			if field == "type" {
				env.Declare(strconv.Itoa(index), ex.typeText(c))
				index++
			}
		})
		return env
	}
	for i := uint(0); i < body.NamedChildCount(); i++ {
		f := body.NamedChild(i)
		if f.Kind() != "field_declaration" {
			continue
		}
		name, typ := f.ChildByFieldName("name"), f.ChildByFieldName("type")
		if name != nil {
			env.Declare(name.Utf8Text(ex.src), ex.typeText(typ))
		}
	}
	return env
}

// bodyEnv returns the environment of one function body: self, the
// parameters, and every let binding. A field of the type is not in it,
// because Rust code names a field only through a value (fieldType).
func (ex *extractor) bodyEnv(decl *tree_sitter.Node) *goextract.TypeEnv {
	implType := ex.enclosingImplType(decl)
	env := goextract.NewTypeEnv(ex.alloc, nil)
	env.Declare("self", implType)
	if params := decl.ChildByFieldName("parameters"); params != nil {
		for i := uint(0); i < params.NamedChildCount(); i++ {
			ex.declareParam(env, params.NamedChild(i))
		}
	}
	if body := decl.ChildByFieldName("body"); body != nil {
		ex.declareLocals(env, body)
	}
	return env
}

// declareLocals declares in env each closure parameter, let binding and
// for pattern below root that is one name. It leaves out the functions
// nested there, because each has an environment of its own.
func (ex *extractor) declareLocals(env *goextract.TypeEnv, root *tree_sitter.Node) {
	walkDescendants(root, func(n *tree_sitter.Node) bool {
		switch n.Kind() {
		case "function_item", "closure_expression":
			if n.Kind() == "closure_expression" {
				if ps := n.ChildByFieldName("parameters"); ps != nil {
					for i := uint(0); i < ps.NamedChildCount(); i++ {
						p := ps.NamedChild(i)
						if p.Kind() == "identifier" {
							declareLocal(env, p.Utf8Text(ex.src), "")
						} else {
							ex.declareParam(env, p)
						}
					}
				}
				return true
			}
			return false
		case "let_declaration":
			pat := n.ChildByFieldName("pattern")
			if pat == nil {
				return true
			}
			if pat.Kind() == "mut_pattern" && pat.NamedChildCount() > 0 {
				pat = pat.NamedChild(0)
			}
			if pat.Kind() != "identifier" {
				return true
			}
			typ := ""
			if t := n.ChildByFieldName("type"); t != nil {
				typ = ex.typeText(t)
			} else if v := n.ChildByFieldName("value"); v != nil {
				typ = ex.exprType(env, v)
			}
			declareLocal(env, pat.Utf8Text(ex.src), typ)
		case "for_expression":
			if pat := n.ChildByFieldName("pattern"); pat != nil && pat.Kind() == "identifier" {
				declareLocal(env, pat.Utf8Text(ex.src), "")
			}
		}
		return true
	})
}

// declareLocal declares name with the type typ in env. The environment of
// macro arguments covers all of them, also a use of name before its
// declaration, which means the name around the invocation. So env first
// gets the type that name has around it. When the two types disagree, the
// type is unknown, as it is for two declarations in one function body.
func declareLocal(env *goextract.TypeEnv, name, typ string) {
	if around, ok := env.Lookup(name); ok {
		env.Declare(name, around)
	}
	env.Declare(name, typ)
}

// declareParam declares the name of the parameter p of a function or a
// closure with its type. A pattern of another form declares nothing.
func (ex *extractor) declareParam(env *goextract.TypeEnv, p *tree_sitter.Node) {
	if p.Kind() != "parameter" {
		return
	}
	if pat := p.ChildByFieldName("pattern"); pat != nil && pat.Kind() == "identifier" {
		declareLocal(env, pat.Utf8Text(ex.src), ex.typeText(p.ChildByFieldName("type")))
	}
}

// exprType returns the static type of expression n when the syntax or the
// environment shows it, a deferred type for a call, and "" otherwise. A
// path call such as `Foo::new()` is a call: pass 2 resolves it.
func (ex *extractor) exprType(env *goextract.TypeEnv, n *tree_sitter.Node) string {
	switch n.Kind() {
	case "string_literal", "raw_string_literal":
		return "str"
	case "char_literal":
		return "char"
	case "boolean_literal":
		return "bool"
	case "struct_expression":
		return ex.typeText(n.ChildByFieldName("name"))
	case "call_expression", "macro_invocation":
		if n.Kind() == "macro_invocation" {
			return ""
		}
		return goextract.DeferredType(n)
	case "identifier":
		typ, _ := env.Lookup(n.Utf8Text(ex.src))
		return typ
	case "self":
		typ, _ := env.Lookup("self")
		return typ
	case "reference_expression", "unary_expression":
		if v := n.ChildByFieldName("value"); v != nil {
			return ex.exprType(env, v)
		}
		if n.NamedChildCount() > 0 {
			return ex.exprType(env, n.NamedChild(n.NamedChildCount()-1))
		}
	case "type_cast_expression":
		return ex.typeText(n.ChildByFieldName("type"))
	case "field_expression":
		return ex.fieldType(env, n)
	case "parenthesized_expression":
		if n.NamedChildCount() > 0 {
			return ex.exprType(env, n.NamedChild(0))
		}
	}
	return ""
}

// fieldType returns the type of the field expression n: the type of the
// field in the struct of the file that is the type of its value. A chain
// of fields nests to the left, so the walk needs no recursion for it. Self
// is the type of the enclosing impl block.
func (ex *extractor) fieldType(env *goextract.TypeEnv, n *tree_sitter.Node) string {
	// fields is in reverse order.
	var fields []string
	for n.Kind() == "field_expression" {
		value, field := n.ChildByFieldName("value"), n.ChildByFieldName("field")
		if value == nil || field == nil {
			return ""
		}
		fields = append(fields, field.Utf8Text(ex.src))
		n = value
	}
	typ := ex.exprType(env, n)
	for _, field := range slices.Backward(fields) {
		owner, _, _ := strings.Cut(typ, "<")
		if before, alias, _, ok := goextract.CutGlobAlias(typ); ok && before == owner {
			owner = ex.result.GlobNames[alias].Else
		}
		if owner == "Self" {
			owner, _ = env.Lookup("self")
		}
		s, name := ex.ownType(owner)
		if s == nil {
			return ""
		}
		typ, _ = s.fields[name].Lookup(field)
	}
	return typ
}

// callArgs reads an arguments node.
func (ex *extractor) callArgs(env *goextract.TypeEnv, args *tree_sitter.Node) goextract.CallArgs {
	var ca goextract.CallArgs
	if args == nil {
		return ca
	}
	for i := uint(0); i < args.NamedChildCount(); i++ {
		a := args.NamedChild(i)
		if a.Kind() == "attribute_item" {
			continue
		}
		ca.Types = append(ca.Types, ex.exprType(env, a))
	}
	return ca
}

// receiver classifies the value of a field call (D17, D18). A name with
// no type in the environment is a value of an unknown type when the body
// binds or declares it, or when it is a value of the module and no type of
// it, such as a constant. It is else read as a type through the names of
// the module, as a unit struct is. The value is never a module, so it gets
// no module alias.
func (ex *extractor) receiver(env *goextract.TypeEnv, value *tree_sitter.Node) (pkgAlias, receiverType string) {
	if value == nil {
		return "", ""
	}
	switch value.Kind() {
	case "identifier":
		name := value.Utf8Text(ex.src)
		typ, declared := env.Lookup(name)
		ownValue := ex.scope.values[name] && !ex.scope.types[name]
		if !declared && !ownValue && !ex.body.hasValue(name) {
			typ = ex.typeName([]string{name})
		}
		if typ == "" {
			return goextract.LocalAlias(name), ""
		}
		return "", typ
	case "self":
		typ, _ := env.Lookup("self")
		if typ == "" {
			return goextract.LocalAlias("self"), ""
		}
		return "", typ
	}
	if typ := ex.exprType(env, value); typ != "" {
		return "", typ
	}
	return goextract.UnknownAlias(value.Kind()), ""
}
