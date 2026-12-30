package goextract

import (
	"fmt"
	"strconv"
	"strings"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/seanb4t/codegraph-go/internal/indexer/nodeid"
)

// TypeEnv holds the names that one function body can see and their static
// types (design D17): the parameters, the
// locals, the fields of the enclosing type through a parent environment,
// and the receiver word (`this`, `self`). A name declared with an unknown
// type is in the environment with the type "". A name declared twice with
// different types becomes "", because the extractor does not follow
// control flow.
type TypeEnv struct {
	parent *TypeEnv
	names  map[string][]binding
	// members marks the environment of the members of a type in a
	// language where a bare name never names a member. A lookup from a
	// scope below passes over it, and LookupAbove reads it.
	members bool
	// alloc counts the types.
	alloc *nodeid.Allocator
	// written is the last type that DeclareIn got, and typ is its type
	// name. The variables of one declaration share them.
	written, typ string
}

// binding is one declaration of a name: its type, the byte where the
// declaration starts and the byte where its scope ends. A parameter, a
// field or a receiver word is visible in the whole body: at 0, end
// WholeBody.
type binding struct {
	typ     string
	at, end uint32
}

// WholeBody is the end of a binding that the whole body can see.
const WholeBody = ^uint32(0)

// NewTypeEnv returns an empty environment whose lookups fall back to
// parent. parent can be nil. a counts the long types (DeclareIn).
func NewTypeEnv(a *nodeid.Allocator, parent *TypeEnv) *TypeEnv {
	return &TypeEnv{parent: parent, names: make(map[string][]binding), alloc: a}
}

// NewMemberEnv returns an empty environment for the members of a type
// that code reaches only through the receiver word, as `this.f` in
// TypeScript. Lookup and LookupAt from a scope below do not see its
// names.
func NewMemberEnv(a *nodeid.Allocator) *TypeEnv {
	return &TypeEnv{names: make(map[string][]binding), members: true, alloc: a}
}

// Declare records name with its type as written, or "" for none, visible
// in the whole body.
func (e *TypeEnv) Declare(name, typ string) {
	e.DeclareIn(name, typ, 0, WholeBody)
}

// DeclareIn records a declaration of name at byte at whose scope ends at
// byte end: a local is visible from its declaration to the end of the
// block that holds it. A second declaration with the same span and a
// different type makes the type unknown. A declaration at or after the
// end of its scope is visible nowhere and is dropped.
//
// A type longer than MaxRecordedTypeLen counts for the file. A shorter one
// does not: some extractors make the environment of the fields again for
// each method, so the sum would grow with a class of normal size.
func (e *TypeEnv) DeclareIn(name, typ string, at, end uint32) {
	if e == nil || name == "" || at >= end {
		return
	}
	if typ != e.written {
		e.written, e.typ = typ, TypeName(typ)
	}
	typ = e.typ
	size := 0
	if len(typ) > MaxRecordedTypeLen {
		size = len(typ)
	}
	e.alloc.AddSize(size)
	for i, b := range e.names[name] {
		if b.at == at && b.end == end {
			if b.typ != typ {
				e.names[name][i].typ = ""
			}
			return
		}
	}
	e.names[name] = append(e.names[name], binding{typ: typ, at: at, end: end})
}

// Lookup returns name's type and whether name is declared anywhere in
// the body. When the declarations disagree the type is "".
func (e *TypeEnv) Lookup(name string) (string, bool) {
	for env := e; env != nil; env = env.parent {
		bs, ok := env.names[name]
		if !ok || (env.members && env != e) {
			continue
		}
		typ := bs[0].typ
		for _, b := range bs[1:] {
			if b.typ != typ {
				return "", true
			}
		}
		return typ, true
	}
	return "", false
}

// LookupAbove is Lookup from the scope around the nearest scope that
// declares anchor. With the anchor `this`, it finds a field of the class
// and no parameter or local of a method body.
func (e *TypeEnv) LookupAbove(anchor, name string) (string, bool) {
	for env := e; env != nil; env = env.parent {
		if _, ok := env.names[anchor]; ok {
			return env.parent.Lookup(name)
		}
	}
	return "", false
}

// LookupAt returns the type of the declaration of name that the position
// pos can see: the latest one whose scope holds pos. A local declared
// after pos, or in another block, is not visible, so an import alias
// that a later local shadows still names the import there.
func (e *TypeEnv) LookupAt(name string, pos uint32) (string, bool) {
	for env := e; env != nil; env = env.parent {
		if env.members && env != e {
			continue
		}
		var best *binding
		for i := range env.names[name] {
			b := &env.names[name][i]
			if b.at <= pos && pos < b.end && (best == nil || b.at >= best.at) {
				best = b
			}
		}
		if best != nil {
			return best.typ, true
		}
	}
	return "", false
}

// DeclaredAt reports whether e itself, not a parent, declares name in a
// scope that holds pos.
func (e *TypeEnv) DeclaredAt(name string, pos uint32) bool {
	if e == nil {
		return false
	}
	for _, b := range e.names[name] {
		if b.at <= pos && pos < b.end {
			return true
		}
	}
	return false
}

// DeferredType is the type of an expression that is a call: pass 2 fills
// it from the return type of the call at n's position (D17).
func DeferredType(n *tree_sitter.Node) string {
	return fmt.Sprintf("%s%d:%d", DeferredTypePrefix, EndLine(n), EndCol(n))
}

// The prefixes of the deferred types that name a declaration. No Go and
// no TypeScript type as written starts with one. A Java type can start
// with an annotation of such a name, and the fill of pass 2 then finds no
// declaration for it.
const (
	deferredMemberPrefix = "@member "
	deferredVarPrefix    = "@var "
)

// The limits of the deferred forms of one receiver. A receiver with more
// steps, or with a longer form, gets no member form and no variable form:
// its type is the type that the tables of the file give, and it has no
// path. So the forms of a file stay in proportion to its size.
const (
	MaxReceiverSteps   = 32
	MaxReceiverFormLen = 512
)

// MaxRecordedTypeLen is the limit of the type text that a data node
// records. A node whose type is longer records no type, so the recorded
// types of a file stay in proportion to its size.
const MaxRecordedTypeLen = 512

// ReceiverFormFits reports whether a receiver type and a receiver path
// are within MaxReceiverFormLen.
func ReceiverFormFits(typ, path string) bool {
	return len(typ) <= MaxReceiverFormLen && len(path) <= MaxReceiverFormLen
}

// DeferredMember is the type of the field name of the type owner: pass 2
// fills it from the type that the field node records. owner is a type as
// written or a deferred type of any form.
func DeferredMember(owner, name string) string {
	return deferredMemberPrefix + name + " " + owner
}

// DeferredVar is the type that name gives in the module that alias names
// in the file, or in the module of the file for an empty alias: pass 2
// reads the name as a type first and as a variable second.
func DeferredVar(alias, name string) string {
	return deferredVarPrefix + alias + ":" + name
}

// DeferredKind tells the forms of a deferred type apart.
type DeferredKind uint8

const (
	// DeferredCallForm is the return type of a call (DeferredType).
	DeferredCallForm DeferredKind = iota + 1
	// DeferredMemberForm is the type of a field of a type (DeferredMember).
	DeferredMemberForm
	// DeferredVarForm is the type that a name gives (DeferredVar).
	DeferredVarForm
)

// Deferred is a deferred type read back to its parts. A call form has
// Line and Col, where the call ends. A member form has Owner and Name. A
// variable form has Alias and Name.
type Deferred struct {
	Kind        DeferredKind
	Line, Col   int32
	Owner, Name string
	Alias       string
}

// IsDeferred reports whether typ is a deferred type of any form.
func IsDeferred(typ string) bool {
	return strings.HasPrefix(typ, DeferredTypePrefix) ||
		strings.HasPrefix(typ, deferredMemberPrefix) || strings.HasPrefix(typ, deferredVarPrefix)
}

// ReadDeferred reads a deferred type back to its parts. It returns false
// for a type that is no deferred form, and for text that DeferredType,
// DeferredMember and DeferredVar do not write, such as a position with a
// sign or a leading zero.
func ReadDeferred(typ string) (Deferred, bool) {
	if rest, ok := strings.CutPrefix(typ, deferredMemberPrefix); ok {
		name, owner, ok := strings.Cut(rest, " ")
		if !ok || name == "" || owner == "" {
			return Deferred{}, false
		}
		return Deferred{Kind: DeferredMemberForm, Owner: owner, Name: name}, true
	}
	if rest, ok := strings.CutPrefix(typ, deferredVarPrefix); ok {
		alias, name, ok := strings.Cut(rest, ":")
		if !ok || name == "" {
			return Deferred{}, false
		}
		return Deferred{Kind: DeferredVarForm, Alias: alias, Name: name}, true
	}
	pos, ok := strings.CutPrefix(typ, DeferredTypePrefix)
	if !ok {
		return Deferred{}, false
	}
	lineText, colText, ok := strings.Cut(pos, ":")
	if !ok {
		return Deferred{}, false
	}
	line, lineErr := strconv.ParseInt(lineText, 10, 32)
	col, colErr := strconv.ParseInt(colText, 10, 32)
	if lineErr != nil || colErr != nil || line < 0 || col < 0 ||
		strconv.FormatInt(line, 10) != lineText || strconv.FormatInt(col, 10) != colText {
		return Deferred{}, false
	}
	return Deferred{Kind: DeferredCallForm, Line: int32(line), Col: int32(col)}, true
}

// EndLine is the 1-based line where n ends.
func EndLine(n *tree_sitter.Node) int32 {
	return int32(n.EndPosition().Row) + 1
}

// EndCol is the 0-based column where n ends.
func EndCol(n *tree_sitter.Node) int32 {
	return int32(n.EndPosition().Column)
}

// Receiver classifies a bare receiver name without reading its case
// (D18), in the language's lookup order. A declared name with a known
// type gives that type. A declared name with an unknown type cannot
// resolve, which LocalAlias marks. An imported name gives its alias and,
// as a candidate type, the name itself. In Go, pass 2 reads that equal
// pair as a package. In each other language, it tries a type of that name
// in the imported module first and a module-level name second. Any other
// name is a candidate type for pass 2 to find in the caller's own module,
// or to leave unresolved.
func Receiver(env *TypeEnv, imports map[string]string, name string) (pkgAlias, receiverType string) {
	return classifyReceiver(env.Lookup(name))(imports, name)
}

// ReceiverAt is Receiver as seen from byte pos: only a declaration whose
// scope holds pos counts.
func ReceiverAt(env *TypeEnv, imports map[string]string, name string, pos uint32) (pkgAlias, receiverType string) {
	return classifyReceiver(env.LookupAt(name, pos))(imports, name)
}

func classifyReceiver(typ string, declared bool) func(imports map[string]string, name string) (string, string) {
	return func(imports map[string]string, name string) (string, string) {
		if declared {
			if typ == "" {
				return LocalAlias(name), ""
			}
			return "", typ
		}
		if _, ok := imports[name]; ok {
			return name, name
		}
		return "", name
	}
}

// LocalAlias is the PkgAlias of a reference through a variable whose
// type is unknown. It matches no import, so the reference stays
// unresolved instead of matching a same-named symbol by accident.
func LocalAlias(name string) string {
	return "<local:" + name + ">"
}

// ShadowAlias is the PkgAlias of a call to the bare name at byte pos. A
// parameter or a local that pos can see shadows a package or imported
// declaration of the same name, so the call names that binding: the
// result is LocalAlias(name), and the call matches no declaration. With
// no such binding the result is "".
func ShadowAlias(env *TypeEnv, name string, pos uint32) string {
	if _, declared := env.LookupAt(name, pos); declared {
		return LocalAlias(name)
	}
	return ""
}

// UnknownAlias is the PkgAlias of a reference through an expression the
// extractor does not read, named by the expression's syntax kind.
func UnknownAlias(kind string) string {
	return "<" + kind + ">"
}

// OwnModule starts the module path of a declaration in an inline module of
// the file that a reference is in: the declaration f of the module a::b is
// `self::a::b::f`. Pass 2 looks for it in that file only. A
// return type keeps its path as written and can start with it too.
const OwnModule = "self::"

// globPrefix starts each alias of FileResult.GlobNames. A receiver type can
// hold the type arguments as written, and "#" follows no name there but in
// the arguments of a macro: `Wrap<glob::Pattern>` holds no alias.
const globPrefix = "<glob#"

// GlobAlias is the alias of entry n of FileResult.GlobNames. It stands for
// the path of the name in the alias, the receiver type and the argument
// types of a reference, and pass 2 puts a path in its place.
func GlobAlias(n int) string {
	return globPrefix + strconv.Itoa(n) + ">"
}

// CutGlobAlias returns the first GlobAlias in typ and the text around it.
func CutGlobAlias(typ string) (before, alias, after string, ok bool) {
	before, rest, ok := strings.Cut(typ, globPrefix)
	if !ok {
		return typ, "", "", false
	}
	_, after, ok = strings.Cut(rest, ">")
	return before, typ[len(before) : len(typ)-len(after)], after, ok
}
