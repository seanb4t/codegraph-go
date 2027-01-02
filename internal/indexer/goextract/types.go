package goextract

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/seanb4t/codegraph-go/internal/indexer/nodeid"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// Node kinds the extractors emit (D-06).
const (
	KindFile      = "file"
	KindFunction  = "function"
	KindMethod    = "method"
	KindStruct    = "struct"
	KindInterface = "interface"
	KindTypeAlias = "type_alias"
	KindConstant  = "constant"
	KindVariable  = "variable"

	// KindField is a statically named data member of a type: a Go struct
	// field, a class field, or a Python class or receiver attribute. Its
	// qualified name is "Owner.name", and a contains edge from the owner
	// holds it. It is never a bare-name call candidate.
	KindField = "field"

	// KindRoute is a Phase 5 addition (LANG-07, D-08): a framework-detected
	// HTTP route (path + method), linked to its handler symbol via a
	// heuristic-provenance edge. Additive within SchemaVersion 1 — no
	// pre-existing Kind* constant above is renamed or removed.
	KindRoute = "route"

	// KindOverloadSet is the node that holds two or more overloads of one
	// name under one owner (design D14).
	// It is not a declaration: it has no source text of its own.
	KindOverloadSet = "overload_set"
)

// UnresolvedRef.Kind values. "calls" and "imports" and "embeds" are the
// three cross-file reference kinds named in RES-01/D-04. "contains" is a
// fourth, narrower kind this extractor also emits: a method whose receiver
// type is declared in a DIFFERENT file than the method itself cannot yield
// an IntraEdge (both ids must be known within a single file's walk), so the
// containment is instead recorded here for Pass 2 to resolve once it has
// seen every file's type declarations.
const (
	RefKindCalls    = "calls"
	RefKindImports  = "imports"
	RefKindEmbeds   = "embeds"
	RefKindContains = "contains"
)

// EdgeKindImplements is a Phase 5 addition (RES-02, D-06): resolve.go sets
// this literal on schema.Edge.Kind for two distinct synthesis paths — the
// declared-implements promotion (Pattern 2: a RefKindEmbeds-shaped
// unresolved ref whose resolved target is an interface node) and Go's
// structural method-set match (dispatch.SynthesizeImplements, Pattern 3).
// Named here (not left as a bare string literal, unlike "calls"/"embeds"/
// "contains"/"imports" today) so dispatch/implements.go, the promotion
// check in resolve/types.go, and query/traverse.go's
// BuildImplementsIndex share ONE definition rather than three copies of "implements". Distinct from
// RefKindEmbeds — do not repurpose that constant (D-06/RES-03: additive
// only, no existing edge kind is renamed).
const EdgeKindImplements = "implements"

// New RefKind* constants for D-09's 6 missing RANK_EDGES kinds (01-RESEARCH.md
// §B/§C.1). These four are Pass-1-captured: each language extractor emits an
// UnresolvedRef with one of these Kind values, and Pass 2 (resolve.go)
// resolves the referenced name to a target node id, exactly like the
// existing RefKindCalls/RefKindEmbeds shape. extends/overrides (below) are
// Pass-2 synthesis only and do NOT get a RefKind*/UnresolvedRef.Kind case.
const (
	RefKindReferences   = "references"   // new Pass-1 capture
	RefKindInstantiates = "instantiates" // new Pass-1 capture
	RefKindReturns      = "returns"      // new Pass-1 capture (reuses parsed ReturnType)
	RefKindTypeOf       = "type_of"      // new Pass-1 capture
)

// EdgeKindExtends is a D-09 addition (01-RESEARCH.md §B): resolve.go's
// existing RefKindEmbeds promotion branch (today an unconditional "embeds"
// fallback when the target is not an interface) splits further —
// class/struct-extends-class/struct becomes this kind instead. Pass-2
// SYNTHESIS ONLY; no new UnresolvedRef.Kind case is added for it. Named
// here (mirroring EdgeKindImplements's doc-comment discipline above) so
// resolve.go's promotion check and query/rwr.go's RankEdges share ONE
// definition rather than separate copies of "extends".
const EdgeKindExtends = "extends"

// EdgeKindOverrides is a D-09 addition (01-RESEARCH.md §B): derived at
// Pass-2 by walking already-resolved "contains" (type->method) and
// extends/implements/embeds (type->supertype) edges to find a same-named
// method on a supertype — mirrors synthesizeGoImplements's
// composition-from-already-resolved-edges pattern (resolve.go). Pass-2
// SYNTHESIS ONLY; no new UnresolvedRef.Kind case. Named here so
// resolve.go's synthesis and query/rwr.go's RankEdges share ONE definition
// rather than separate copies of "overrides".
const EdgeKindOverrides = "overrides"

// MethodSpec is a bare (name, parameter-count) signature captured during
// extraction. Go's implicit interface-satisfaction synthesis (RES-02,
// Phase 5 Pattern 3) compares a struct's method set against an
// interface's method-spec set by (Name, Arity), not full type identity —
// D-06's bounded-matching discipline (name+arity), never a full Go type
// checker.
type MethodSpec struct {
	Name  string
	Arity int32
}

// ExtractedNode wraps a fully-formed schema.Node produced during the
// tree-walk. Its id is final once the extractor calls FinalizeIDs, so
// Pass 2 never needs to recompute or rename it.
type ExtractedNode struct {
	Node *schema.Node

	// Scope is the enclosing local scope of a nested declaration, such
	// as the body of the function that declares it, or the zero Range
	// for a module-level declaration or a type member (design D15). A same-file reference resolves to the
	// innermost declaration of its name whose Scope contains it.
	Scope Range
}

// Range is a span of source text in 1-based lines and 0-based columns,
// as nodes and references record positions.
type Range struct {
	StartLine, StartCol, EndLine, EndCol int32
}

// IsZero reports whether r is the zero Range.
func (r Range) IsZero() bool {
	return r == Range{}
}

// Contains reports whether the position (line, col) is inside r.
func (r Range) Contains(line, col int32) bool {
	if line < r.StartLine || line > r.EndLine {
		return false
	}
	if line == r.StartLine && col < r.StartCol {
		return false
	}
	if line == r.EndLine && col >= r.EndCol {
		return false
	}
	return true
}

// Within reports whether r is inside o: o is an outer scope of r.
func (r Range) Within(o Range) bool {
	if r == o {
		return false
	}
	return o.Contains(r.StartLine, r.StartCol) && (o.Contains(r.EndLine, r.EndCol) || (r.EndLine == o.EndLine && r.EndCol == o.EndCol))
}

// IntraEdge wraps a schema.Edge whose source and target ids are BOTH known
// at extraction time — a same-file relationship (file->symbol contains,
// or a method's type->method contains edge when the receiver type is
// declared in the same file). Cross-file relationships are never recorded
// here; they become UnresolvedRefs instead.
type IntraEdge struct {
	Edge *schema.Edge
}

// UnresolvedRef is a reference this file's extraction could not resolve to
// a target node id on its own, because doing so requires information from
// other files (a global symbol index) that Pass 1 — being embarrassingly
// parallel over single files — does not have. Pass 2 (resolve, a later
// plan) builds that global index and turns these into calls/imports/embeds
// (or type->method contains) edges.
type UnresolvedRef struct {
	// FromID is the node id of the enclosing symbol (the calling
	// function/method, the embedding struct/interface, the containing
	// file for an import, or the method itself for a cross-file
	// "contains" ref) that this reference originates from.
	FromID string
	// Name is the referenced identifier (a callee name, an embedded
	// type's name, an import path for "imports" refs, or a receiver
	// type's name for "contains" refs).
	Name string
	// PkgAlias is the local package alias for a qualified reference
	// (pkg.Fn(), pkg.Type embedding) — empty for an unqualified
	// reference.
	PkgAlias string
	// Kind is one of RefKindCalls, RefKindImports, RefKindEmbeds,
	// RefKindContains, RefKindReferences, RefKindInstantiates,
	// RefKindReturns, or RefKindTypeOf. (EdgeKindExtends/EdgeKindOverrides
	// are Pass-2 synthesis only and are never a Kind here.)
	Kind string
	// Line and Col are the 1-based line / 0-based column of the
	// reference's call/use site (D-04).
	Line, Col int32
	// EndLine and EndCol are the 1-based line / 0-based column where a
	// call ends. Every link of a chain such as a.b().c() starts at the
	// same position, so the end is what tells the calls apart: the
	// deferred type of a call expression (DeferredType) names it.
	EndLine, EndCol int32

	// The call-site data of a RefKindCalls ref (design D13 and D17).
	// ReceiverType is the receiver's static type when the extractor knew
	// it. ArgTypes has one entry per argument, "" for an unknown type. A
	// type that is the return type of another call in the same body is
	// deferred: it is DeferredTypePrefix plus the "line:col" where that
	// call ends, and pass 2 fills it (D17). ReceiverType can also be a
	// DeferredMember or a DeferredVar form, for a receiver whose type a
	// field or a variable gives. ArgLabels are the argument
	// labels or keyword-argument names, one per argument, "" for an
	// unlabeled one; empty when no argument is labeled.
	ReceiverType string
	ArgCount     int32
	HasSpread    bool
	ArgTypes     []string
	ArgLabels    []string

	// ReceiverPath is the receiver expression of a RefKindCalls ref as
	// the fields and the variables that it names: a DeferredMember or a
	// DeferredVar form, also where ReceiverType holds the type that a
	// table of the file gives. It is "" for a receiver that names no
	// field and no variable, for a local or a parameter, and for a
	// receiver past the limits of a deferred form. Pass 2 reads each node that it names, for
	// the references edges of the call, and for the type of a receiver
	// whose ReceiverType names no type.
	ReceiverPath string

	// Access is the role of a RefKindReferences ref that reads or writes
	// a data symbol: AccessRead, AccessWrite or AccessReadWrite. It is ""
	// for a ref whose extractor does not record the role. The resolver
	// copies it to the edge's "access" metadata.
	Access string

	// Binding marks the references ref of a data symbol's initializer
	// whose whole value is the referenced name, as `var f = pkg.F`: the
	// symbol starts out bound to that name. The resolver records it as
	// "binding": "init" on the edge.
	Binding bool
	// Value is the name a write assigns, when the assigned value is a
	// name: a bare identifier or a selector. It is nil for a write whose
	// value is anything else, such as a function literal or a call, and
	// for a read. The resolver records what it resolves to as "binds" on
	// the edge.
	Value *ValueRef
	// Callback marks a write in a function value outside each function and
	// method with a node, such as the callback of a test. Only the
	// TypeScript and JavaScript extractor sets it. The resolver keeps the
	// edge of such a write to a method, or to a function of another module,
	// without its role.
	Callback bool
	// ImplicitReceiver marks a bare name that may be a member of
	// ReceiverType, the enclosing type, through its supertypes. When the
	// type has no such member, the name resolves as a bare name.
	ImplicitReceiver bool
	// Super marks a RefKindCalls ref whose receiver is the calling
	// object as a supertype sees it: `super.m()` in TypeScript and
	// JavaScript, `super().m()` in Python. Its target is a member of a
	// supertype of the type that owns the calling method.
	Super bool
	// Quoted marks a C or C++ include whose path is a string literal, as
	// `#include "add.h"`. An angle-bracket or macro include is not quoted.
	Quoted bool
	// Member marks a Go ref to a member of a value, as `x.f` or the key
	// of a keyed composite-literal element, and not to a name of a
	// package. ReceiverType is the value's type, or "" when the
	// extractor does not know it.
	Member bool
}

// ValueRef is a name used as a value: Name, and PkgAlias and
// ReceiverType as an UnresolvedRef records them.
type ValueRef struct {
	Name, PkgAlias, ReceiverType string
}

// The metadata keys and values of a data reference and of a call that
// goes through a data symbol. The extractors and the resolver write them.
const (
	// MetaAccess is the role of a references edge: AccessRead,
	// AccessWrite or AccessReadWrite.
	MetaAccess = "access"
	// MetaBinds is on a write: the ids of the values it assigns, sorted
	// and comma-separated. BindsUnknown stands for a value that is not a
	// resolved name.
	MetaBinds    = "binds"
	BindsUnknown = "unknown"
	// MetaBinding is BindingInit on the reference from a data symbol to
	// the name its initializer holds.
	MetaBinding = "binding"
	BindingInit = "init"
	// MetaVia is on a call through data symbols: each binding path, the
	// data symbol ids from the called one to the last, joined by ">". In
	// Go, each path ends with "@" and the analysis context that
	// establishes it. Several paths are sorted and comma-separated.
	MetaVia = "via"
	// MetaContext is on a call through a Go data symbol: the analysis
	// contexts that establish the target, sorted and comma-separated.
	MetaContext = "binding_context"
	// MetaDirect is "true" on a call that is both direct and through a
	// data symbol.
	MetaDirect = "direct"
	// MetaInclude is IncludeQuoted on the imports edge of a C or C++
	// include, which goes from one file node to another.
	MetaInclude   = "include"
	IncludeQuoted = "quoted"
	// MetaReceiver is ReceiverUnknown on a Go write through a receiver
	// of unknown type. Such a write goes to every field it can reach, so
	// the edge says that the source may write the field.
	MetaReceiver    = "receiver"
	ReceiverUnknown = "unknown"
)

// The access roles of a references edge, in its MetaAccess metadata.
const (
	AccessRead      = "read"
	AccessWrite     = "write"
	AccessReadWrite = "read_write"
)

// IsWriteAccess reports whether the access role a writes the symbol.
func IsWriteAccess(a string) bool {
	return a == AccessWrite || a == AccessReadWrite
}

// IsInitBinding reports whether e goes from a data symbol to the name
// that its initializer holds.
func IsInitBinding(e *schema.Edge) bool {
	return e.Metadata[MetaBinding] == BindingInit
}

// IsDataKind reports whether a node of kind holds a value: a call
// through it is a read, never a call of it.
func IsDataKind(kind string) bool {
	switch kind {
	case KindVariable, KindConstant, KindField:
		return true
	}
	return false
}

// IsGoTestFile reports whether path is a Go test file.
func IsGoTestFile(path string) bool {
	return strings.HasSuffix(path, "_test.go")
}

// UnknownWrite returns the edge that records a module-level write of a
// value with no name to the data symbol id, from the file fileID. No
// later write is then the symbol's only value.
func UnknownWrite(fileID, id string) IntraEdge {
	return IntraEdge{Edge: &schema.Edge{
		Source: fileID, Target: id, Kind: RefKindReferences, Provenance: "ast",
		Metadata: map[string]string{MetaAccess: AccessWrite, MetaBinds: BindsUnknown},
	}}
}

// BindInitializer records what the initializer value of the data symbol
// id binds, after the extractor captured the value's reads from index
// before in r.Unresolved. whole is false for a name that a destructuring
// target binds: it takes a part of the value, so no name is its value.
// named reports that the whole value is one name, and mayHoldFunction
// that a value with no name can be a function. A named value binds the
// symbol to the name's ref, which the capture appended last. A part of a
// value, or a value with no name that can be a function, is a write of
// an unknown value.
func BindInitializer(r *FileResult, a *nodeid.Allocator, fileID, id string, before int, whole, named, mayHoldFunction bool) {
	switch {
	case whole && named:
		if len(r.Unresolved) > before {
			r.Unresolved[len(r.Unresolved)-1].Binding = true
		}
	case !whole || mayHoldFunction:
		a.AddRecord(0)
		r.IntraEdges = append(r.IntraEdges, UnknownWrite(fileID, id))
	}
}

// MergeAccess returns the role of one edge that carries both a and b. An
// empty role adds nothing.
func MergeAccess(a, b string) string {
	switch {
	case a == "" || a == b:
		return b
	case b == "":
		return a
	}
	return AccessReadWrite
}

// DeferredTypePrefix starts a type that pass 2 fills from another call's
// return type: "@call 12:8" names the call that ends at line 12, column
// 8.
const DeferredTypePrefix = "@call "

// ErrInternal marks an extraction failure that is a defect of the
// indexer, not of the source file. Run and Sync fail on it instead of
// skipping the file.
var ErrInternal = errors.New("goextract: internal error")

// CallArgs is the argument data of one call site, as the extractors
// build it for an UnresolvedRef. The types and Labels have one entry per
// argument.
type CallArgs struct {
	Spread bool
	Labels []string
	types  []string
}

// Types returns the type of each argument, "" for an unknown one.
func (c CallArgs) Types() []string {
	return c.types
}

// AddType adds the type of the next argument. It counts for the file
// (nodeid.Allocator.AddArgument) here and not in AddRef, because one call can
// have many arguments, and the type of an expression such as x[0] can be a
// new string for each of them.
func (c *CallArgs) AddType(a *nodeid.Allocator, typ string) {
	a.AddArgument(len(typ))
	c.types = append(c.types, typ)
}

// Count is the number of arguments.
func (c CallArgs) Count() int32 {
	return int32(len(c.types))
}

// GlobName is a name that glob imports can give. Pass 2 takes the one
// declaration that Paths give, Else when they give none, and no
// declaration when they give two.
type GlobName struct {
	Paths []GlobPath
	// Type marks a name that means a type. Any other one is called.
	Type bool
	// Else is the path that counts when no glob gives the name, or "". A
	// "::" at its start marks the name of a crate, which is no type.
	Else string
}

// GlobPath is one path that can give the name. Public marks a path where
// only a declaration with a visibility modifier counts.
type GlobPath struct {
	Path   string
	Public bool
}

// FileResult is the complete Pass-1 intermediate for one Go source file:
// every node it declares, every intra-file edge those nodes participate
// in, and every cross-file reference Pass 2 must resolve.
//
// Err is non-nil when this file was SKIPPED (e.g. parser.ErrSourceTooLarge
// or any other single-file extraction failure) — a skip is recorded here,
// never surfaced as Extract's own return error, so one bad file never
// aborts the run (RESEARCH Pitfall 4 / threat T-02-03).
type FileResult struct {
	ImportPath string
	RelPath    string
	Language   string

	// ModuleKeyDeclared reports that ImportPath is the module the file's
	// source declares (a Java or Kotlin package, a C# or PHP namespace),
	// not the key discovery computed from its path.
	ModuleKeyDeclared bool

	Nodes      []ExtractedNode
	IntraEdges []IntraEdge
	Unresolved []UnresolvedRef

	// Imports maps each import_spec's effective local alias (explicit
	// alias, "." for dot imports, "_" for blank imports, or the default
	// last-path-segment name) to its import path.
	Imports map[string]string

	// GlobNames holds the names that a Rust glob import of a module in
	// another file can give, by the alias (GlobAlias) that stands for the
	// name in Unresolved.
	GlobNames map[string]GlobName

	// InterfaceMethods records, per interface node this file declares, the
	// method specs declared directly in that interface's own body (Phase 5
	// RES-02/Pattern 3). Embedded interfaces (`type A interface { B }`)
	// are NOT flattened here — dispatch.SynthesizeImplements composes an
	// interface's transitive method set itself, via the "embeds" edges
	// Pass 2 already resolves between two interface nodes.
	InterfaceMethods map[string][]MethodSpec

	// MethodArity maps a method node's id to its declared parameter count
	// (Phase 5 RES-02/Pattern 3). Keyed by the method's OWN node id (not
	// scoped by struct or file) because Pass 2 resolves a struct's full,
	// possibly cross-file, method set via "contains" edges — exactly like
	// TestResolve_CrossFileMethodContainment — so dispatch synthesis looks
	// arity up post-resolution, by method id, not at extraction time.
	MethodArity map[string]int32

	// ContentHash is hex(sha256(source bytes)) — SHA-256 per D-02a, never
	// MD5 — computed regardless of whether extraction below it succeeds.
	ContentHash string

	// MtimeUnixNs and SizeBytes carry the on-disk file's stat info at
	// extraction time (Phase 4 D-01a), copied verbatim from the
	// DiscoveredFile that produced this result. Pass 2 stamps these onto
	// the committed schema.File record so Sync's stat pre-filter has
	// something cheap to compare against on a later invocation.
	MtimeUnixNs int64
	SizeBytes   int64

	// Err is set instead of returning a non-nil error from Extract when
	// this specific file could not be parsed/extracted.
	Err error

	// BuildConstraint is the whole build constraint of a Go file as one
	// expression (gobuild.Constraint). It is empty for a file with none and
	// for every other language.
	BuildConstraint string

	// SyntaxErrors is true when the parser recovered from a syntax error:
	// the result holds what the parser could read.
	SyntaxErrors bool
}

// NewFileResult returns the result of a file with no symbols: what a sync
// must know about a file whose extraction fails.
func NewFileResult(language, moduleKey, relPath string, src []byte) FileResult {
	sum := sha256.Sum256(src)
	return FileResult{
		ImportPath:  moduleKey,
		RelPath:     relPath,
		Language:    language,
		ContentHash: hex.EncodeToString(sum[:]),
		Imports:     make(map[string]string),
	}
}

// AddRef appends ref to r.Unresolved and counts it with its names and types
// (nodeid.Allocator.AddRecord). CallArgs.AddType counted ArgTypes. A Value
// that an extractor sets later counts in nodeid.Allocator.Finalize.
func (r *FileResult) AddRef(a *nodeid.Allocator, ref UnresolvedRef) {
	size := len(ref.Name) + len(ref.PkgAlias) + len(ref.ReceiverType) + len(ref.ReceiverPath)
	for _, label := range ref.ArgLabels {
		size += len(label)
	}
	if v := ref.Value; v != nil {
		size += len(v.Name) + len(v.PkgAlias) + len(v.ReceiverType)
	}
	a.AddRecord(size)
	r.Unresolved = append(r.Unresolved, ref)
}

// RewriteIDs replaces each node id r holds with rewrite(id): node ids,
// intra-file edge endpoints, the origin of each unresolved reference, and
// the keys of InterfaceMethods and MethodArity. nodeid.Allocator.Finalize
// calls it to turn provisional ids into final ones.
func (r *FileResult) RewriteIDs(rewrite func(id string) string) {
	for _, en := range r.Nodes {
		en.Node.Id = rewrite(en.Node.Id)
	}
	for _, ie := range r.IntraEdges {
		ie.Edge.Source = rewrite(ie.Edge.Source)
		ie.Edge.Target = rewrite(ie.Edge.Target)
	}
	for i := range r.Unresolved {
		r.Unresolved[i].FromID = rewrite(r.Unresolved[i].FromID)
	}
	if len(r.InterfaceMethods) > 0 {
		m := make(map[string][]MethodSpec, len(r.InterfaceMethods))
		for id, specs := range r.InterfaceMethods {
			m[rewrite(id)] = specs
		}
		r.InterfaceMethods = m
	}
	if len(r.MethodArity) > 0 {
		m := make(map[string]int32, len(r.MethodArity))
		for id, arity := range r.MethodArity {
			m[rewrite(id)] = arity
		}
		r.MethodArity = m
	}
}

// FinalizeIDs fills the scope of each declaration from the syntax tree
// under root, then turns the provisional ids that a's Declare returned
// into final ids in r. A provisional id that is left, or a node whose
// Nested flag disagrees with its Scope, is a defect of the extractor: r
// keeps no symbols and records the error as ErrInternal, which fails
// the run.
func FinalizeIDs(a *nodeid.Allocator, root *tree_sitter.Node, r *FileResult) {
	FillScopes(root, r.Nodes)
	err := a.Finalize(r)
	if err == nil {
		err = checkNesting(r.Nodes)
	}
	if err != nil {
		r.Nodes, r.IntraEdges, r.Unresolved = nil, nil, nil
		r.InterfaceMethods, r.MethodArity = nil, nil
		r.Err = fmt.Errorf("%w: %w", ErrInternal, err)
	}
}

// checkNesting reports the first node whose Nested flag and Scope
// disagree. FillScopes sets both together: a nested declaration has the
// scope it is visible in, and sameFile drops a nested candidate whose
// scope does not hold the reference.
func checkNesting(nodes []ExtractedNode) error {
	for _, en := range nodes {
		if en.Node != nil && en.Node.Nested != (en.Scope != Range{}) {
			return fmt.Errorf("%s %q: nested is %v but the scope is %+v", en.Node.Kind, en.Node.QualifiedName, en.Node.Nested, en.Scope)
		}
	}
	return nil
}
