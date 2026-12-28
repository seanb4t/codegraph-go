package rustextract

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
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
	sum := sha256.Sum256(src)
	result := goextract.FileResult{
		ImportPath:  moduleKey,
		RelPath:     relPath,
		Language:    "rust",
		ContentHash: hex.EncodeToString(sum[:]),
		Imports:     make(map[string]string),
	}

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
		src:             src,
		relPath:         relPath,
		fileID:          fileID,
		result:          &result,
		typeNodesByName: make(map[string]string),
		fields:          make(map[string]*goextract.TypeEnv),
		alloc:           nodeid.NewAllocator(relPath),
		ranges:          ranges,
	}

	// The names come first, because a struct field can have an imported
	// type.
	uses := useLeaves(root, src)
	ex.names = newNameTable(moduleKey, relPath, root, src, uses)

	// Types are collected first so an impl block's receiver-type lookup
	// (below) always sees every struct/enum this file declares, regardless
	// of declaration order in the source (mirrors goextract/pyextract's
	// ordering discipline).
	ex.collectTypes(root)
	ex.emitUses(uses)
	ex.collectImpls(root)
	ex.collectFunctions(root)
	ex.collectRootMacros(root)

	goextract.FinalizeIDs(ex.alloc, root, &result)
	return result, nil
}

// extractor carries the per-file state threaded through the tree-walk
// helpers below, mirroring goextract/pyextract's extractor shape.
type extractor struct {
	src             []byte
	relPath         string
	fileID          string
	result          *goextract.FileResult
	typeNodesByName map[string]string
	alloc           *nodeid.Allocator

	// names holds the names that the declarations of the file give.
	names nameTable
	// body holds the names of the function body or the macro arguments
	// under extraction. It is nil outside both.
	body *bodyNames

	// env is the type environment of the function body or the macro
	// arguments under extraction (design D17), or nil outside both.
	env *goextract.TypeEnv

	// fields maps each struct declared in the file to the environment of
	// its fields, for the type of a field expression.
	fields map[string]*goextract.TypeEnv

	// ranges parses the arguments of a macro, or is nil when the parser
	// has no parse of a range.
	ranges parser.RangeParser
	// scratch is a copy of src for these parses, or nil before the first.
	scratch []byte
	// macroDepth counts the macro invocations around the code under
	// extraction whose arguments the extractor reads.
	macroDepth int
}

// --- struct / enum / trait declarations (top-level only) ---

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
	id := ex.alloc.Declare(kind, name, "", decl.StartByte())

	start := decl.StartPosition()
	end := decl.EndPosition()
	vis := rustVisibility(decl)

	ex.result.Nodes = append(ex.result.Nodes, goextract.ExtractedNode{Node: &schema.Node{
		Id:            id,
		Kind:          kind,
		Name:          name,
		QualifiedName: name,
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
	if _, ok := ex.typeNodesByName[name]; !ok {
		ex.typeNodesByName[name] = id
	}
	if decl.Kind() == "struct_item" {
		if _, ok := ex.fields[name]; !ok {
			ex.fields[name] = ex.structFieldsOf(decl)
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
// declarations. The names that the leaves give are in ex.names.
func (ex *extractor) emitUses(leaves []useLeaf) {
	for _, l := range leaves {
		ex.result.Unresolved = append(ex.result.Unresolved, goextract.UnresolvedRef{
			FromID: ex.fileID, Name: l.written, Kind: goextract.RefKindImports, Line: l.line, Col: l.col,
		})
	}
}

// --- impl blocks (top-level only) ---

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

	// implID is "" for a type that the file does not declare.
	implID := ""
	if ex.implOfOwnType(typeNode) {
		implID = ex.typeNodesByName[implType]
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

// implOfOwnType reports whether n, the type of an impl block at the top
// level, can name a type of the file. A type of one name can, also an
// imported one, so the caller looks the name up among the types of the
// file. A type with a path does only when the path is one of this module:
// `std::io::Error` is no type of a file that declares its own `Error`.
func (ex *extractor) implOfOwnType(n *tree_sitter.Node) bool {
	if n.Kind() == "generic_type" {
		n = n.ChildByFieldName("type")
	}
	if n == nil || n.Kind() == "type_identifier" {
		return n != nil
	}
	path, ok := ex.names.full(pathNames(n, ex.src), true)
	if !ok {
		return false
	}
	_, own := ex.ownTypeName(itemPath(path))
	return own
}

// traitRef returns the name of the trait of an impl block and the module
// of its path as an alias. The alias is "" for a name that the file does
// not import. The trait of a path with no full form gets an alias that
// matches no import.
func (ex *extractor) traitRef(n *tree_sitter.Node) (alias, name string, ok bool) {
	name, ok = rustTypeName(n, ex.src)
	if !ok {
		return "", "", false
	}
	if n.Kind() == "generic_type" {
		n = n.ChildByFieldName("type")
	}
	path, _, ok := ex.pathIn(n)
	if !ok {
		return goextract.UnknownAlias(n.Kind()), name, true
	}
	if module, item, ok := strings.CutLast(path, "::"); ok {
		return ex.moduleAlias(module), item, true
	}
	return "", name, true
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
// node of the type, or "" when the file does not declare it.
func (ex *extractor) emitMethod(implType, implID string, decl *tree_sitter.Node) {
	nameNode := decl.ChildByFieldName("name")
	if nameNode == nil {
		return
	}
	name := nameNode.Utf8Text(ex.src)
	qualifiedName := implType + "." + name
	id := ex.alloc.Declare(goextract.KindMethod, qualifiedName, ex.sigKey(decl), decl.StartByte())

	ex.result.Nodes = append(ex.result.Nodes, goextract.ExtractedNode{Node: ex.buildFuncNode(goextract.KindMethod, id, name, qualifiedName, decl)})

	// A method of a type that the file does not declare has no contains
	// edge. The bare name of its type names nothing in another file.
	if implID != "" {
		ex.result.IntraEdges = append(ex.result.IntraEdges, goextract.IntraEdge{Edge: &schema.Edge{
			Source: implID, Target: id, Kind: "contains", Provenance: "ast",
		}})
	}

	if body := decl.ChildByFieldName("body"); body != nil {
		ex.collectBody(id, decl, body)
	}
}

// --- top-level free functions ---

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
	id := ex.alloc.Declare(goextract.KindFunction, name, ex.sigKey(decl), decl.StartByte())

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
	ex.body = newBodyNames(nil)
	ex.body.add(decl, ex.src)
	ex.env = ex.bodyEnv(decl)
	ex.readCalls(fromID, body)
	ex.env, ex.body = nil, nil
}

// readCalls records the calls below body and in each function nested in
// it. A nested function has no node, so its calls have the caller fromID
// too. It sees no variable of the code around it, and it leaves its own
// environment in ex.env.
func (ex *extractor) readCalls(fromID string, body *tree_sitter.Node) {
	nested := ex.collectCalls(fromID, body)
	for len(nested) > 0 {
		inner := nested[0]
		nested = nested[1:]
		if b := inner.ChildByFieldName("body"); b != nil {
			ex.env = ex.bodyEnv(inner)
			nested = append(nested, ex.collectCalls(fromID, b)...)
		}
	}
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
		pkgAlias, receiverType := ex.pathCallee(fn.ChildByFieldName("path"), nameNode.Utf8Text(ex.src))
		args := ex.callArgs(ex.env, call.ChildByFieldName("arguments"))
		ex.result.Unresolved = append(ex.result.Unresolved, goextract.UnresolvedRef{
			FromID: fromID, Name: nameNode.Utf8Text(ex.src), PkgAlias: pkgAlias, Kind: goextract.RefKindCalls, Line: line, Col: col, EndLine: goextract.EndLine(call), EndCol: goextract.EndCol(call),
			ReceiverType: receiverType, ArgCount: args.Count(), HasSpread: args.Spread, ArgTypes: args.Types,
		})
	}
}

// bareCallee returns the alias and the name of a call of the bare name
// name. An imported name gives the module of its path as the alias, and
// the last name of the path. A function of the file, a nested function
// and a name that a pattern binds stay bare. An import, a type and a
// module of the body get an alias that matches no import.
func (ex *extractor) bareCallee(name string) (pkgAlias, callee string) {
	if ex.body.hasItem(name) {
		return goextract.UnknownAlias("use_declaration"), name
	}
	if !ex.body.hasValue(name) && !ex.names.values[name] {
		if module, item, ok := strings.CutLast(ex.names.leaves[name], "::"); ok {
			return ex.moduleAlias(module), item
		}
	}
	return "", name
}

// pathCallee returns the alias and the receiver type of a call of name
// through path. Both are the full path, because the path names a type or a
// module: pass 2 tries the type first. A path of crate, self and super
// alone names a module only. When that module is the file and the file
// declares name, the call is one of the bare name. The variables of the
// body never matter, because no path starts with one.
func (ex *extractor) pathCallee(path *tree_sitter.Node, name string) (pkgAlias, receiverType string) {
	if path == nil {
		return goextract.UnknownAlias("scoped_identifier"), ""
	}
	if path.Utf8Text(ex.src) == "Self" {
		// Self is the type of the enclosing impl block. Outside one it
		// stays the candidate type Self, which no declaration has.
		if implType, _ := ex.env.Lookup("self"); implType != "" {
			return "", implType
		}
		return "", "Self"
	}
	if ex.names.namesFile(path.Utf8Text(ex.src)) && ex.names.values[name] {
		return "", ""
	}
	full, onlyModule, ok := ex.pathIn(path)
	switch {
	case !ok:
		return goextract.UnknownAlias(path.Kind()), ""
	case onlyModule:
		return ex.moduleAlias(full), ""
	}
	return ex.moduleAlias(full), full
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
