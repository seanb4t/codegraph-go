package tsextract

import (
	"slices"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// fieldsOf returns the environment of a class body's fields: each field
// definition with its annotation or the type of its initializer, and
// each constructor parameter with an accessibility modifier, which
// TypeScript turns into a field. A bare name never names a field, so
// only a lookup through `this` reads the environment.
func (ex *extractor) fieldsOf(body *tree_sitter.Node) *goextract.TypeEnv {
	env := goextract.NewMemberEnv(ex.alloc)
	if body == nil {
		return env
	}
	for i := uint(0); i < body.NamedChildCount(); i++ {
		m := body.NamedChild(i)
		switch m.Kind() {
		case "public_field_definition", "field_definition":
			name := m.ChildByFieldName("name")
			if name == nil {
				continue
			}
			env.Declare(name.Utf8Text(ex.src), ex.declaratorType(env, m, false))
		case "method_definition":
			if n := m.ChildByFieldName("name"); n == nil || n.Utf8Text(ex.src) != "constructor" {
				continue
			}
			ps := m.ChildByFieldName("parameters")
			if ps == nil {
				continue
			}
			for j := uint(0); j < ps.NamedChildCount(); j++ {
				p := ps.NamedChild(j)
				if goextract.FirstNamedChildOfKind(p, "accessibility_modifier") == nil {
					continue
				}
				pat, t := p.ChildByFieldName("pattern"), p.ChildByFieldName("type")
				if pat == nil || pat.Kind() != "identifier" {
					continue
				}
				typ := ""
				if t != nil {
					typ = annotationType(t, ex.src)
				}
				env.Declare(pat.Utf8Text(ex.src), typ)
			}
		}
	}
	return env
}

// bodyEnv returns the environment of one function body: `this`, the
// parameters of sig, and every local declared in body. A `var` of an inner
// block or loop is a local with no known type from the end of that block to
// the end of its function. Inside a function
// of the body that is no arrow function, and inside a class of the body,
// `this` has no known type.
func (ex *extractor) bodyEnv(fields *goextract.TypeEnv, typeName string, sig, body *tree_sitter.Node) *goextract.TypeEnv {
	env := goextract.NewTypeEnv(ex.alloc, fields)
	env.Declare("this", typeName)
	params, _ := collectParams(sig, ex.src)
	for _, p := range params {
		env.Declare(p.Name, p.Type)
	}
	for _, name := range ex.paramPatternNames(sig) {
		env.Declare(name, "")
	}
	if body == nil {
		return env
	}
	// declarePattern records each name that the pattern binds as a local
	// with no known type.
	declarePattern := func(pattern *tree_sitter.Node, at, end uint32) {
		for _, id := range patternIdentifiers(pattern) {
			env.DeclareIn(id.Utf8Text(ex.src), "", at, end)
		}
	}
	// varScopes holds the end of each scope of a `var` around the node of
	// the walk, outermost first.
	varScopes := []uint32{uint32(body.EndByte())}
	walkDescendants(body, func(n *tree_sitter.Node) bool {
		for len(varScopes) > 1 && varScopes[len(varScopes)-1] <= uint32(n.StartByte()) {
			varScopes = varScopes[:len(varScopes)-1]
		}
		varEnd := varScopes[len(varScopes)-1]
		switch n.Kind() {
		case "class_static_block":
			varScopes = append(varScopes, uint32(n.EndByte()))
		case "variable_declarator":
			name := n.ChildByFieldName("name")
			if name == nil {
				return true
			}
			if p := n.Parent(); p != nil && p.Kind() == "variable_declaration" {
				declarePattern(name, goextract.ScopeEnd(n, ex.language), varEnd)
			}
			if name.Kind() != "identifier" {
				declarePattern(name, uint32(n.EndByte()), goextract.ScopeEnd(n, ex.language))
				return true
			}
			env.DeclareIn(name.Utf8Text(ex.src), ex.declaratorType(env, n, false), uint32(n.EndByte()), goextract.ScopeEnd(n, ex.language))
		case "for_in_statement":
			// A loop with no `const`, `let` or `var` assigns to a name
			// and declares none.
			left, kind := n.ChildByFieldName("left"), n.ChildByFieldName("kind")
			if left == nil || kind == nil {
				return true
			}
			declarePattern(left, uint32(n.StartByte()), uint32(n.EndByte()))
			if kind.Kind() == "var" {
				declarePattern(left, uint32(n.EndByte()), varEnd)
			}
		case "catch_clause":
			if p := n.ChildByFieldName("parameter"); p != nil {
				declarePattern(p, uint32(n.StartByte()), uint32(n.EndByte()))
			}
		case "class_body":
			env.DeclareIn("this", "", uint32(n.StartByte()), uint32(n.EndByte()))
		case "arrow_function", "function_expression", "function_declaration", "generator_function",
			"generator_function_declaration", "method_definition":
			if n == body {
				return true
			}
			varScopes = append(varScopes, uint32(n.EndByte()))
			if n.Kind() != "arrow_function" {
				env.DeclareIn("this", "", uint32(n.StartByte()), uint32(n.EndByte()))
			}
			params, _ := collectParams(n, ex.src)
			for _, p := range params {
				env.DeclareIn(p.Name, p.Type, uint32(n.StartByte()), uint32(n.EndByte()))
			}
			for _, name := range ex.paramPatternNames(n) {
				env.DeclareIn(name, "", uint32(n.StartByte()), uint32(n.EndByte()))
			}
		}
		return true
	})
	return env
}

// paramPatternNames returns each name that a destructuring pattern among
// the parameters of sig binds. collectParams gives such a parameter no
// name.
func (ex *extractor) paramPatternNames(sig *tree_sitter.Node) []string {
	list := sig.ChildByFieldName("parameters")
	if list == nil {
		return nil
	}
	var names []string
	for i := uint(0); i < list.NamedChildCount(); i++ {
		pat := list.NamedChild(i)
		if k := pat.Kind(); k == "required_parameter" || k == "optional_parameter" {
			pat = pat.ChildByFieldName("pattern")
		}
		if pat != nil && pat.Kind() == "assignment_pattern" {
			pat = pat.ChildByFieldName("left")
		}
		if pat != nil && pat.Kind() == "rest_pattern" && pat.NamedChildCount() > 0 {
			pat = pat.NamedChild(0)
		}
		if pat == nil || (pat.Kind() != "object_pattern" && pat.Kind() != "array_pattern") {
			continue
		}
		for _, id := range patternIdentifiers(pat) {
			names = append(names, id.Utf8Text(ex.src))
		}
	}
	return names
}

// exprType returns the static type of expression n when the syntax or the
// environment shows it, a deferred type for a call, and "" otherwise.
func (ex *extractor) exprType(env *goextract.TypeEnv, n *tree_sitter.Node) string {
	switch n.Kind() {
	case "string", "template_string":
		return "string"
	case "number":
		return "number"
	case "true", "false":
		return "boolean"
	case "new_expression":
		if c := n.ChildByFieldName("constructor"); c != nil {
			switch c.Kind() {
			case "identifier":
				return c.Utf8Text(ex.src)
			case "member_expression":
				// The qualifier stays, so that pass 2 looks for the
				// class in the module that it imports.
				if o := c.ChildByFieldName("object"); o != nil && o.Kind() == "identifier" && c.ChildByFieldName("property") != nil {
					return c.Utf8Text(ex.src)
				}
			}
		}
	case "as_expression", "satisfies_expression":
		if n.NamedChildCount() > 1 {
			return n.NamedChild(1).Utf8Text(ex.src)
		}
	case "non_null_expression", "parenthesized_expression", "await_expression":
		if n.NamedChildCount() > 0 {
			return ex.exprType(env, n.NamedChild(0))
		}
	case "identifier":
		typ, _ := env.LookupAt(n.Utf8Text(ex.src), uint32(n.StartByte()))
		return typ
	case "this":
		typ, _ := env.LookupAt("this", uint32(n.StartByte()))
		return typ
	case "call_expression":
		return goextract.DeferredType(n)
	case "member_expression":
		if obj := n.ChildByFieldName("object"); obj != nil && obj.Kind() == "this" && ex.exprType(env, obj) != "" {
			if p := n.ChildByFieldName("property"); p != nil {
				typ, _ := env.LookupAbove("this", p.Utf8Text(ex.src))
				return typ
			}
		}
	}
	return ""
}

// callArgs reads an arguments node. A spread_element spreads.
func (ex *extractor) callArgs(env *goextract.TypeEnv, args *tree_sitter.Node) goextract.CallArgs {
	var ca goextract.CallArgs
	if args == nil {
		return ca
	}
	for i := uint(0); i < args.NamedChildCount(); i++ {
		a := args.NamedChild(i)
		if a.Kind() == "spread_element" {
			ca.Spread = true
			ca.AddType(ex.alloc, "")
			continue
		}
		ca.AddType(ex.alloc, ex.exprType(env, a))
	}
	return ca
}

// callReceiver classifies the receiver of a call, the object of its
// member access: what it names, its static type and its receiver path.
// Where the body and the class body do not give the type of a field, the
// type is a deferred form that pass 2 fills: the member form for a field
// of a typed value, of `this` or of a class that a name gives, and the
// variable form for a name of a namespace import. The path names each
// field and variable of the receiver, also where the type is known. A
// bare name that the body does not declare has the path of a variable of
// the module, or of the module that binds it, and keeps its name as a
// candidate type. A receiver past goextract.MaxReceiverSteps or
// goextract.MaxReceiverFormLen gets the result of receiver and no path.
// Parentheses and a non-null assertion around the receiver change
// nothing.
func (ex *extractor) callReceiver(env *goextract.TypeEnv, object *tree_sitter.Node) (pkgAlias, receiverType, path string) {
	if object == nil {
		return "", "", ""
	}
	for (object.Kind() == "parenthesized_expression" || object.Kind() == "non_null_expression") && object.NamedChildCount() > 0 {
		object = object.NamedChild(0)
	}
	// The properties of a member chain, outermost first, down to its root.
	var props []*tree_sitter.Node
	root := object
	for {
		for (root.Kind() == "parenthesized_expression" || root.Kind() == "non_null_expression") && root.NamedChildCount() > 0 {
			root = root.NamedChild(0)
		}
		if root.Kind() != "member_expression" {
			break
		}
		obj, prop := root.ChildByFieldName("object"), root.ChildByFieldName("property")
		if obj == nil || prop == nil {
			break
		}
		props = append(props, prop)
		root = obj
	}
	// plain is the result for a receiver that is past the limits of a
	// deferred form.
	plain := func() (string, string, string) {
		pkgAlias, receiverType := ex.receiver(env, object)
		return pkgAlias, receiverType, ""
	}
	if len(props) > goextract.MaxReceiverSteps {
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
		origin, named := ex.namedImportOrigin[name]
		_, imported := ex.result.Imports[name]
		switch {
		case declared:
			typ = declaredType
		case ex.locals.declaredAt(name, pos):
			// A local name of a scope around the call, which env does
			// not hold, hides the import and the variable of the module.
		case named:
			path = goextract.DeferredVar(name, origin)
		case imported && len(props) > 0:
			// A name of the module that a namespace import binds.
			last := len(props) - 1
			path = goextract.DeferredVar(name, props[last].Utf8Text(ex.src))
			typ, props = path, props[:last]
		case !imported:
			path = goextract.DeferredVar("", name)
		}
	default:
		typ = ex.exprType(env, root)
	}
	for i, prop := range slices.Backward(props) {
		name := prop.Utf8Text(ex.src)
		switch {
		case typ != "":
			owner := path
			if owner == "" {
				owner = typ
			}
			path = goextract.DeferredMember(owner, name)
			known := ""
			if fromThis && i == len(props)-1 {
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

// receiver classifies the object of a member access: what it names and
// its static type (D17, D18). A named import gives its local alias and
// the target module's own name for the symbol, so pass 2 looks the type
// up in that module.
func (ex *extractor) receiver(env *goextract.TypeEnv, object *tree_sitter.Node) (pkgAlias, receiverType string) {
	if object == nil {
		return "", ""
	}
	switch object.Kind() {
	case "this":
		typ, _ := env.LookupAt("this", uint32(object.StartByte()))
		if typ == "" && env.DeclaredAt("this", uint32(object.StartByte())) {
			// A `this` of a function that is no method, or of a function
			// or a class inside the body. With no alias and no type, the
			// ref would name a name of the module.
			return goextract.UnknownAlias(object.Kind()), ""
		}
		return "", typ
	case "super":
		return "", ""
	case "identifier":
		name := object.Utf8Text(ex.src)
		pos := uint32(object.StartByte())
		if _, declared := env.LookupAt(name, pos); !declared {
			origin, named := ex.namedImportOrigin[name]
			_, imported := ex.result.Imports[name]
			if (named || imported) && ex.locals.declaredAt(name, pos) {
				// A local name of a scope around the call hides the
				// import.
				return goextract.LocalAlias(name), ""
			}
			if named {
				return name, origin
			}
		}
		return goextract.ReceiverAt(env, ex.result.Imports, name, uint32(object.StartByte()))
	}
	if typ := ex.exprType(env, object); typ != "" {
		return "", typ
	}
	return goextract.UnknownAlias(object.Kind()), ""
}

// receiverAlias is receiver's alias alone, for the references that carry
// no receiver type.
func (ex *extractor) receiverAlias(object *tree_sitter.Node) string {
	alias, _ := ex.receiver(ex.env, object)
	return alias
}
