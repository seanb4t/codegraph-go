package rustextract

import (
	"fmt"
	"slices"
	"strings"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/indexer/nodeid"
	"github.com/seanb4t/codegraph-go/internal/parser"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// Extract walks a single Rust file's parsed syntax tree and produces its
// Pass-1 intermediate, reproducing goextract.Extract's exact skip/error
// contract (05-PATTERNS.md's "Per-file skip/error contract"): a parse
// failure or unexpected tree shape sets FileResult.Err and Extract itself
// returns a nil error, so one bad file never aborts a caller's batch. This
// is the front-line mitigation (threat T-05-DoS) for tree-sitter-rust's
// external raw-string C scanner — parser.MaxSourceBytes is enforced by
// p.Parse BEFORE any backend-specific parsing runs.
//
// moduleKey is computed entirely at discovery time by languages_rust.go's
// LanguageSpec.ModuleKey (crate name + Cargo-convention module path) —
// Extract never overrides FileResult.ImportPath.
func Extract(p parser.Parser, moduleKey, relPath string, src []byte) (goextract.FileResult, error) {
	result := goextract.NewFileResult("rust", moduleKey, relPath, src)

	tree, err := p.Parse(src, nil)
	if err != nil {
		result.Err = err
		return result, nil
	}
	defer tree.Close()

	native, ok := tree.Inner().(*tree_sitter.Tree)
	if !ok || native == nil {
		result.Err = fmt.Errorf("rustextract: parser returned an unexpected tree type for %s", relPath)
		return result, nil
	}
	root := native.RootNode()
	if root == nil {
		result.Err = fmt.Errorf("rustextract: parser returned an empty tree for %s", relPath)
		return result, nil
	}

	fileID := nodeid.NodeID(goextract.KindFile, relPath, relPath)
	result.Nodes = append(result.Nodes, goextract.ExtractedNode{Node: &schema.Node{
		Id:            fileID,
		Kind:          goextract.KindFile,
		Name:          relPath,
		QualifiedName: relPath,
		FilePath:      relPath,
		Language:      "rust",
		StartLine:     1,
		EndLine:       int32(root.EndPosition().Row) + 1,
	}})

	// A parser with no parse of a range gives each reference but those of
	// the macro arguments.
	ranges, _ := p.(parser.RangeParser)
	ex := &extractor{
		src:     src,
		relPath: relPath,
		fileID:  fileID,
		result:  &result,
		alloc:   nodeid.NewAllocator(relPath),
		ranges:  ranges,
	}

	// The names come first, because a struct field can have an imported
	// type. Then come the types of every module, so an impl block finds its
	// type in whatever module and order the source declares it (mirrors
	// goextract/pyextract's ordering discipline).
	ex.scopes = newScopes(moduleKey, relPath, root, src)
	ex.byPath = make(map[string]*scope, len(ex.scopes))
	for _, s := range slices.Backward(ex.scopes) {
		ex.byPath[s.path] = s
	}
	ex.globAliases, result.GlobNames = make(map[globUse]string), make(map[string]goextract.GlobName)
	ex.inEachScope(ex.collectTypes)
	ex.emitUses(ex.scopes[0].leaves)
	ex.inEachScope(ex.collectImpls)
	ex.inEachScope(ex.collectFunctions)
	ex.inEachScope(ex.collectRootMacros)
	if ex.err != nil {
		result = goextract.NewFileResult("rust", moduleKey, relPath, src)
		result.Err = ex.err
		return result, nil
	}

	goextract.FinalizeIDs(ex.alloc, root, &result)
	return result, nil
}

// extractor carries the per-file state threaded through the tree-walk
// helpers below, mirroring goextract/pyextract's extractor shape.
type extractor struct {
	src     []byte
	relPath string
	fileID  string
	result  *goextract.FileResult
	alloc   *nodeid.Allocator

	// scopes holds the scope of the file and then those of its inline
	// modules. scope is the one of the code under extraction.
	scopes []*scope
	scope  *scope
	// byPath maps the path of a module to its scope. Of two modules with
	// one path, the first counts.
	byPath map[string]*scope
	// globAliases maps each entry of result.GlobNames to its alias.
	globAliases map[globUse]string
	// body holds the names of the function body or the macro arguments
	// under extraction. It is nil outside both.
	body *bodyNames
	// implParams holds the type parameters of the impl block under
	// extraction. It is nil outside one.
	implParams *bodyNames

	// env is the type environment of the function body or the macro
	// arguments under extraction (design D17), or nil outside both.
	env *goextract.TypeEnv

	// ranges parses the arguments of a macro, or is nil when the parser
	// has no parse of a range.
	ranges parser.RangeParser
	// scratch is a copy of src for these parses, or nil before the first.
	scratch []byte
	// err is the reason to give the file no symbols, or nil.
	err error
	// macroDepth counts the macro invocations around the code under
	// extraction whose arguments the extractor reads.
	macroDepth int
}

// inEachScope calls collect with the declarations of the file and of each
// inline module.
func (ex *extractor) inEachScope(collect func(module *tree_sitter.Node)) {
	for _, s := range ex.scopes {
		ex.scope = s
		collect(s.node)
	}
}

// --- struct / enum / trait declarations (items of a module only) ---

func (ex *extractor) collectTypes(root *tree_sitter.Node) {
	for i := uint(0); i < root.NamedChildCount(); i++ {
		decl := root.NamedChild(i)
		switch decl.Kind() {
		case "struct_item":
			ex.emitTypeItem(goextract.KindStruct, decl)
		case "enum_item":
			ex.emitTypeItem(goextract.KindStruct, decl)
		case "trait_item":
			ex.emitTypeItem(goextract.KindInterface, decl)
		}
	}
}

func (ex *extractor) emitTypeItem(kind string, decl *tree_sitter.Node) {
	nameNode := decl.ChildByFieldName("name")
	if nameNode == nil {
		return
	}
	name := nameNode.Utf8Text(ex.src)
	id := ex.alloc.Declare(kind, nodeid.ScopedName(ex.scope.path, name), "", decl.StartByte())

	start := decl.StartPosition()
	end := decl.EndPosition()
	vis := rustVisibility(decl)

	ex.result.Nodes = append(ex.result.Nodes, goextract.ExtractedNode{Node: &schema.Node{
		Id:            id,
		Kind:          kind,
		Name:          name,
		QualifiedName: name,
		Module:        ex.scope.path,
		FilePath:      ex.relPath,
		Language:      "rust",
		StartLine:     int32(start.Row) + 1,
		EndLine:       int32(end.Row) + 1,
		StartCol:      int32(start.Column),
		EndCol:        int32(end.Column),
		Visibility:    vis,
		IsExported:    vis == "public",
	}})
	ex.result.IntraEdges = append(ex.result.IntraEdges, goextract.IntraEdge{Edge: &schema.Edge{
		Source: ex.fileID, Target: id, Kind: "contains", Provenance: "ast",
	}})
	// A method declared outside its type's body names the type, not a
	// declaration, so it attaches to the first copy of a repeated type,
	// the copy that a reference to the name resolves to.
	if _, ok := ex.scope.typeIDs[name]; !ok {
		ex.scope.typeIDs[name] = id
	}
	if decl.Kind() == "struct_item" {
		if _, ok := ex.scope.fields[name]; !ok {
			ex.scope.fields[name] = ex.structFieldsOf(decl)
		}
	}
}

// rustVisibility reports "public" when decl carries a visibility_modifier
// child (pub, pub(crate), pub(super), ...), "private" otherwise — Rust's
// own default-private-unless-pub rule.
func rustVisibility(decl *tree_sitter.Node) string {
	for i := uint(0); i < decl.NamedChildCount(); i++ {
		if decl.NamedChild(i).Kind() == "visibility_modifier" {
			return "public"
		}
	}
	return "private"
}

// --- use declarations (top-level only) ---

// emitUses emits one RefKindImports ref for each leaf of the use
// declarations. The names that the leaves give are in the scope.
func (ex *extractor) emitUses(leaves []useLeaf) {
	for _, l := range leaves {
		ex.result.Unresolved = append(ex.result.Unresolved, goextract.UnresolvedRef{
			FromID: ex.fileID, Name: l.written, Kind: goextract.RefKindImports, Line: l.line, Col: l.col,
		})
	}
}

// --- impl blocks (items of a module only) ---

func (ex *extractor) collectImpls(root *tree_sitter.Node) {
	for i := uint(0); i < root.NamedChildCount(); i++ {
		decl := root.NamedChild(i)
		if decl.Kind() != "impl_item" {
			continue
		}
		ex.emitImpl(decl)
	}
}

func (ex *extractor) emitImpl(impl *tree_sitter.Node) {
	typeNode := impl.ChildByFieldName("type")
	if typeNode == nil {
		return
	}
	implType, ok := rustTypeName(typeNode, ex.src)
	if !ok {
		return
	}

	ex.implParams = newBodyNames(nil)
	defer func() { ex.implParams = nil }()
	ex.implParams.addTypeParameters(impl, ex.src)

	// implID is "" for a type with no node in the file: one of another
	// file, a union or a type alias.
	implID := ""
	if own := ex.implOwnType(typeNode); own.kind == itemPlace {
		implID = own.scope.typeIDs[own.path]
	}

	if traitNode := impl.ChildByFieldName("trait"); traitNode != nil {
		if alias, traitName, ok := ex.traitRef(traitNode); ok {
			if implID != "" {
				pos := traitNode.StartPosition()
				ex.result.Unresolved = append(ex.result.Unresolved, goextract.UnresolvedRef{
					FromID: implID, Name: traitName, PkgAlias: alias, Kind: goextract.RefKindEmbeds,
					Line: int32(pos.Row) + 1, Col: int32(pos.Column),
				})
			}
		}
	}

	body := impl.ChildByFieldName("body")
	if body == nil {
		return
	}
	for i := uint(0); i < body.NamedChildCount(); i++ {
		fn := body.NamedChild(i)
		if fn.Kind() == "function_item" {
			ex.emitMethod(implType, implID, fn)
		}
	}
}

// implOwnType returns the place of n, the type of an impl block, when it is
// a type of the file, and the zero place for each other type:
// `std::io::Error` is no type of a file that declares its own `Error`, and
// neither is a type parameter of the block (implParams).
func (ex *extractor) implOwnType(n *tree_sitter.Node) place {
	if n.Kind() == "generic_type" {
		n = n.ChildByFieldName("type")
	}
	if n == nil {
		return place{}
	}
	names := pathNames(n, ex.src)
	if len(names) == 1 && ex.implParams.hasItem(names[0]) {
		return place{}
	}
	switch p := ex.scope.find(names, typeNames, false); p.kind {
	case itemPlace:
		return p
	case globPlace:
		// Code that compiles has one glob with the name, so a type that a
		// module of the file gives is the type.
		if s, name := ex.ownType(p.path); s != nil && s.types[name] {
			return place{kind: itemPlace, scope: s, path: name}
		}
	}
	return place{}
}

// traitRef returns the name of the trait of an impl block and the module
// of its path as an alias. The alias is "" for a trait of the file scope,
// and there for a name that the file does not import. The trait of a path
// with no full form gets an alias that matches no import.
func (ex *extractor) traitRef(n *tree_sitter.Node) (alias, name string, ok bool) {
	name, ok = rustTypeName(n, ex.src)
	if !ok {
		return "", "", false
	}
	if n.Kind() == "generic_type" {
		n = n.ChildByFieldName("type")
	}
	path := ex.typePath(n)
	if path == "" {
		return goextract.UnknownAlias(n.Kind()), name, true
	}
	if ex.isGlobAlias(path) {
		return path, name, true
	}
	if module, item, ok := strings.CutLast(path, "::"); ok {
		return ex.moduleAlias(module), item, true
	}
	return "", path, true
}

// rustTypeName extracts a simple type-reference name from the shapes a
// struct/enum/trait reference can take in an impl block's "type"/"trait"
// fields: a bare type_identifier, or the innermost name of a
// generic_type/scoped_type_identifier/scoped_identifier wrapper.
func rustTypeName(n *tree_sitter.Node, src []byte) (string, bool) {
	switch n.Kind() {
	case "type_identifier":
		return n.Utf8Text(src), true
	case "generic_type":
		if t := n.ChildByFieldName("type"); t != nil {
			return rustTypeName(t, src)
		}
		return "", false
	case "scoped_type_identifier", "scoped_identifier":
		if name := n.ChildByFieldName("name"); name != nil {
			return name.Utf8Text(src), true
		}
		return "", false
	default:
		return "", false
	}
}

// emitMethod emits the method decl of the type implType. implID is the
// node of the type, or "" when the file has none.
func (ex *extractor) emitMethod(implType, implID string, decl *tree_sitter.Node) {
	nameNode := decl.ChildByFieldName("name")
	if nameNode == nil {
		return
	}
	name := nameNode.Utf8Text(ex.src)
	qualifiedName := implType + "." + name
	id := ex.alloc.Declare(goextract.KindMethod, nodeid.ScopedName(ex.scope.path, qualifiedName), ex.sigKey(decl), decl.StartByte())

	ex.result.Nodes = append(ex.result.Nodes, goextract.ExtractedNode{Node: ex.buildFuncNode(goextract.KindMethod, id, name, qualifiedName, decl)})

	// A method of a type with no node in the file has no contains edge. The
	// bare name of its type names nothing in another file.
	if implID != "" {
		ex.result.IntraEdges = append(ex.result.IntraEdges, goextract.IntraEdge{Edge: &schema.Edge{
			Source: implID, Target: id, Kind: "contains", Provenance: "ast",
		}})
	}

	if body := decl.ChildByFieldName("body"); body != nil {
		ex.collectBody(id, decl, body)
	}
}

// --- free functions (items of a module only) ---

func (ex *extractor) collectFunctions(root *tree_sitter.Node) {
	for i := uint(0); i < root.NamedChildCount(); i++ {
		decl := root.NamedChild(i)
		if decl.Kind() == "function_item" {
			ex.emitFunction(decl)
		}
	}
}

func (ex *extractor) emitFunction(decl *tree_sitter.Node) {
	nameNode := decl.ChildByFieldName("name")
	if nameNode == nil {
		return
	}
	name := nameNode.Utf8Text(ex.src)
	id := ex.alloc.Declare(goextract.KindFunction, nodeid.ScopedName(ex.scope.path, name), ex.sigKey(decl), decl.StartByte())

	ex.result.Nodes = append(ex.result.Nodes, goextract.ExtractedNode{Node: ex.buildFuncNode(goextract.KindFunction, id, name, name, decl)})
	ex.result.IntraEdges = append(ex.result.IntraEdges, goextract.IntraEdge{Edge: &schema.Edge{
		Source: ex.fileID, Target: id, Kind: "contains", Provenance: "ast",
	}})

	if body := decl.ChildByFieldName("body"); body != nil {
		ex.collectBody(id, decl, body)
	}
}

func (ex *extractor) buildFuncNode(kind, id, name, qualifiedName string, decl *tree_sitter.Node) *schema.Node {
	start := decl.StartPosition()
	end := decl.EndPosition()

	var signature, returnType string
	if params := decl.ChildByFieldName("parameters"); params != nil {
		signature = params.Utf8Text(ex.src)
	}
	if rt := decl.ChildByFieldName("return_type"); rt != nil {
		returnType = rt.Utf8Text(ex.src)
	}
	vis := rustVisibility(decl)

	n := &schema.Node{
		Id:            id,
		Kind:          kind,
		Name:          name,
		QualifiedName: qualifiedName,
		Module:        ex.scope.path,
		FilePath:      ex.relPath,
		Language:      "rust",
		StartLine:     int32(start.Row) + 1,
		EndLine:       int32(end.Row) + 1,
		StartCol:      int32(start.Column),
		EndCol:        int32(end.Column),
		Signature:     signature,
		ReturnType:    returnType,
		Visibility:    vis,
		IsExported:    vis == "public",
	}
	params, _ := collectParams(decl, ex.src)
	goextract.FillSignature(n, params, returnType)
	return n
}

// --- calls ---

// collectBody records the calls in the body of the function item decl,
// whose node has the id fromID.
func (ex *extractor) collectBody(fromID string, decl, body *tree_sitter.Node) {
	ex.body = newBodyNames(ex.implParams)
	ex.body.addTypeParameters(decl, ex.src)
	ex.body.add(decl, ex.src)
	ex.env = ex.bodyEnv(decl)
	ex.readCalls(fromID, body)
	ex.env, ex.body = nil, nil
}

// readCalls records the calls below body and in each function nested in
// it. A nested function has no node, so its calls have the caller fromID
// too. It sees no variable of the code around it, and it leaves its own
// environment in ex.env. Its type parameters, and those of an impl block or
// a trait around it, are names of the nested function alone.
func (ex *extractor) readCalls(fromID string, body *tree_sitter.Node) {
	around := ex.body
	defer func() { ex.body = around }()
	// blocks holds the names of each impl block and trait, which all of its
	// functions share.
	blocks := make(map[uintptr]*bodyNames)
	nested := ex.collectCalls(fromID, body)
	for len(nested) > 0 {
		inner := nested[0]
		nested = nested[1:]
		if b := inner.ChildByFieldName("body"); b != nil {
			outer := around
			if block := blockOf(inner); block != nil {
				if blocks[block.Id()] == nil {
					blocks[block.Id()] = newBodyNames(around)
					blocks[block.Id()].addTypeParameters(block, ex.src)
				}
				outer = blocks[block.Id()]
			}
			ex.body = newBodyNames(outer)
			ex.body.addTypeParameters(inner, ex.src)
			ex.env = ex.bodyEnv(inner)
			nested = append(nested, ex.collectCalls(fromID, b)...)
		}
	}
}

// blockOf returns the impl block or the trait that declares the function
// item fn, or nil.
func blockOf(fn *tree_sitter.Node) *tree_sitter.Node {
	list := fn.Parent()
	if list == nil || list.Kind() != "declaration_list" {
		return nil
	}
	if block := list.Parent(); block != nil && (block.Kind() == "impl_item" || block.Kind() == "trait_item") {
		return block
	}
	return nil
}

// collectCalls records the calls in body, also those in the arguments of
// its macros, and returns the functions nested in it, whose calls it
// leaves out. A function that macro arguments declare is not among them:
// readMacro reads it.
func (ex *extractor) collectCalls(fromID string, body *tree_sitter.Node) (nested []*tree_sitter.Node) {
	walkDescendants(body, func(n *tree_sitter.Node) bool {
		switch n.Kind() {
		case "function_item":
			nested = append(nested, n)
			return false
		case "call_expression":
			ex.recordCall(fromID, n)
		case "macro_invocation":
			ex.readMacro(fromID, n)
		}
		return true
	})
	return nested
}

func (ex *extractor) recordCall(fromID string, call *tree_sitter.Node) {
	fn := call.ChildByFieldName("function")
	if fn == nil {
		return
	}
	pos := call.StartPosition()
	line := int32(pos.Row) + 1
	col := int32(pos.Column)

	switch fn.Kind() {
	case "identifier":
		pkgAlias, name := ex.bareCallee(fn.Utf8Text(ex.src))
		args := ex.callArgs(ex.env, call.ChildByFieldName("arguments"))
		ex.result.Unresolved = append(ex.result.Unresolved, goextract.UnresolvedRef{
			FromID: fromID, Name: name, PkgAlias: pkgAlias, Kind: goextract.RefKindCalls, Line: line, Col: col, EndLine: goextract.EndLine(call), EndCol: goextract.EndCol(call),
			ArgCount: args.Count(), HasSpread: args.Spread, ArgTypes: args.Types,
		})
	case "field_expression":
		field := fn.ChildByFieldName("field")
		value := fn.ChildByFieldName("value")
		if field == nil {
			return
		}
		pkgAlias, receiverType := ex.receiver(ex.env, value)
		args := ex.callArgs(ex.env, call.ChildByFieldName("arguments"))
		ex.result.Unresolved = append(ex.result.Unresolved, goextract.UnresolvedRef{
			FromID: fromID, Name: field.Utf8Text(ex.src), PkgAlias: pkgAlias, Kind: goextract.RefKindCalls, Line: line, Col: col, EndLine: goextract.EndLine(call), EndCol: goextract.EndCol(call),
			ReceiverType: receiverType, ArgCount: args.Count(), HasSpread: args.Spread, ArgTypes: args.Types,
		})
	case "scoped_identifier":
		nameNode := fn.ChildByFieldName("name")
		if nameNode == nil {
			return
		}
		pkgAlias, receiverType, name := ex.pathCallee(fn.ChildByFieldName("path"), nameNode.Utf8Text(ex.src))
		args := ex.callArgs(ex.env, call.ChildByFieldName("arguments"))
		ex.result.Unresolved = append(ex.result.Unresolved, goextract.UnresolvedRef{
			FromID: fromID, Name: name, PkgAlias: pkgAlias, Kind: goextract.RefKindCalls, Line: line, Col: col, EndLine: goextract.EndLine(call), EndCol: goextract.EndCol(call),
			ReceiverType: receiverType, ArgCount: args.Count(), HasSpread: args.Spread, ArgTypes: args.Types,
		})
	}
}

// bareCallee returns the alias and the name of a call of the bare name
// name. An imported name gives the module of its path as the alias, and
// the last name of the path. A function of the file scope stays bare, and
// so does a nested function or a name that a pattern binds there. In an
// inline module, such a name and one that the module does not know get an
// alias that matches no import, and so does an import, a type or a module
// of the body.
func (ex *extractor) bareCallee(name string) (pkgAlias, callee string) {
	if ex.body.hasItem(name) {
		return goextract.UnknownAlias("use_declaration"), name
	}
	p := place{kind: pathPlace, path: name}
	if !ex.body.hasValue(name) || ex.scope.values[name] {
		p = ex.scope.find([]string{name}, valueNames, false)
	}
	return ex.callee(ex.noCrate(p), name, "identifier")
}

// callee returns the alias and the name of a call of the function p that
// the source calls name. A place with no path gets the alias of the syntax
// kind, which matches no import.
func (ex *extractor) callee(p place, name, kind string) (pkgAlias, callee string) {
	path := ex.text(p)
	switch {
	case path == "":
		return goextract.UnknownAlias(kind), name
	case ex.isGlobAlias(path):
		return path, name
	}
	if module, item, ok := strings.CutLast(path, "::"); ok {
		return ex.moduleAlias(module), item
	}
	return "", path
}

// pathCallee returns the alias, the receiver type and the name of a call
// of name through path. When path is a module of the file, the call is one
// of a function of that module. The alias and the receiver type are else
// both the full path, because the path names a type or a module: pass 2
// tries the type first. A path of crate, self and super alone names a
// module only, and so does one name that an inline module does not know.
// The variables of the body never matter, because no path starts with one.
func (ex *extractor) pathCallee(path *tree_sitter.Node, name string) (pkgAlias, receiverType, callee string) {
	if path == nil {
		return goextract.UnknownAlias("scoped_identifier"), "", name
	}
	if path.Utf8Text(ex.src) == "Self" {
		// Self is the type of the enclosing impl block. Outside one it
		// stays the candidate type Self, which no declaration has.
		if implType, _ := ex.env.Lookup("self"); implType != "" {
			return "", implType, name
		}
		return "", "Self", name
	}
	// The path of the call is names and then name.
	names := pathNames(path, ex.src)
	if len(names) == 0 || len(names) >= maxPathNames || ex.body.hasItem(names[0]) {
		return goextract.UnknownAlias(path.Kind()), "", name
	}
	p := ex.scope.find(names, typeNames, false)
	if p.kind == modulePlace {
		pkgAlias, callee = ex.callee(ex.scope.find(append(names, name), valueNames, false), name, path.Kind())
		return pkgAlias, "", callee
	}
	full := ex.text(p)
	switch {
	case full == "":
		return goextract.UnknownAlias(path.Kind()), "", name
	case ex.isGlobAlias(full):
		return full, full, name
	case !slices.ContainsFunc(names, isType), ex.scope.parent != nil && p.unknown():
		return ex.moduleAlias(full), "", name
	}
	return ex.moduleAlias(full), full, name
}

// isType reports whether name, a name of a path, can name a type.
func isType(name string) bool {
	return name != "crate" && name != "self" && name != "super"
}

// walkDescendants performs an iterative (stack-based, non-recursive)
// pre-order walk of n's descendants, mirroring goextract/pyextract's own
// walkDescendants (T-02-04 depth guard).
func walkDescendants(root *tree_sitter.Node, visit func(*tree_sitter.Node) bool) {
	stack := make([]*tree_sitter.Node, 0, 64)
	stack = append(stack, root)
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if !visit(n) {
			continue
		}
		count := n.ChildCount()
		for i := int(count) - 1; i >= 0; i-- {
			if c := n.Child(uint(i)); c != nil {
				stack = append(stack, c)
			}
		}
	}
}
