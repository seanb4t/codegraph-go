package resolve

import (
	"path"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/seanb4t/codegraph-go/internal/bfs"
	"github.com/seanb4t/codegraph-go/internal/indexer/dispatch"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/indexer/symbols"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// resolver resolves the calls of pass 2 against candidate sets (design D3
// ): the overloads of a name under a
// receiver's type, the functions of a module, or the members of the
// calling method's own type. It selects as the language does, by arity
// and then by argument type, and it routes an undecidable call to the
// name's overload set (D14).
type resolver struct {
	view symbols.View
	h    symbols.Hierarchy

	// callTargets maps a file and a call position to the node the call
	// resolved to, for the deferred types of D17.
	callTargets map[callPos]string

	// fileNodes indexes the declarations of the file fileNodesPath by
	// name, for the same-file lookup by lexical scope (D15). It holds one
	// file at a time: a lookup in another file replaces it.
	fileNodes     map[string][]goextract.ExtractedNode
	fileNodesPath string
}

// callPos is the file and end position of a call.
type callPos struct {
	file      string
	line, col int32
}

// callOutcome is what resolveCall decides for one call. At most one of
// target, set, deferred and waitName is set. An outcome with none of
// them is a call that does not resolve and names nothing to wait on: a
// receiver whose deferred type did not fill, or a synthetic alias. Such a
// call is counted as unresolved and leaves no trace of its own in
// File.UnresolvedNames.
type callOutcome struct {
	// target is the one candidate the call reaches, or "".
	target string
	// set is the overload set the call reaches when several candidates
	// remain, or nil.
	set *symbols.OverloadSet
	// deferred reports that the call depends on a deferred type that no
	// resolved call fills yet.
	deferred bool
	// waitModule and waitName are the name the file waits on when the
	// call does not resolve, or "" for none.
	waitModule, waitName string
	// waitTypeModule is a second module that can give waitName, or "". A
	// path in Rust can name a module or a type, so the file waits on a
	// function of waitModule and on a method of a type of waitTypeModule.
	waitTypeModule string

	// reads holds the ids of the field and variable nodes that the
	// receiver of the call reads. The call reads them whatever it
	// resolves to.
	reads []string
	// pathWait is the declaration whose absence stopped the read of the
	// receiver, or nil. The file waits on it whatever the call resolves
	// to.
	pathWait *schema.UnresolvedName
	// filled reports that the receiver type of pass 1 was a member or a
	// variable form, or that the receiver path gave the receiver.
	// receiverType replaces that type on the edge: the recorded type as
	// written, or "" when the fill found no type or a node names the
	// value.
	filled       bool
	receiverType string
}

// waitOn is the outcome of a call that does not resolve and that the
// file waits on: a later sync that declares name in module reparses the
// file.
func waitOn(module, name string) callOutcome {
	if name == "" {
		return callOutcome{}
	}
	return callOutcome{waitModule: module, waitName: name}
}

// knownType reports whether the resolver can judge typ: a builtin of
// lang, or a type the graph declares.
func (rs *resolver) knownType(lang, typ string) bool {
	base := baseTypeName(typ)
	return dispatch.Builtin(lang, base) || rs.view.IsTypeName(base)
}

// subtypeOf reports whether a type named arg extends, implements or
// embeds a type named param, through the graph's supertype edges.
func (rs *resolver) subtypeOf(arg, param string) bool {
	for _, id := range rs.view.TypesNamed(arg) {
		found := rs.h.WalkSupertypes(id, func(sup string) bool {
			s := rs.view.Node(sup)
			return s != nil && s.Name == param
		})
		if found {
			return true
		}
	}
	return false
}

// recordTarget remembers where a call resolved, for deferred types. The
// key is the call's end position, which is unique per link of a chain.
func (rs *resolver) recordTarget(file string, ref goextract.UnresolvedRef, target string) {
	if ref.EndLine == 0 {
		// A reference with no end, such as a route handler, is never
		// the operand of another call.
		return
	}
	rs.callTargets[callPos{file: file, line: ref.EndLine, col: ref.EndCol}] = target
}

// parseDeferredPosition reads the "line:col" of the deferred type of a
// call, as goextract.DeferredType writes it. Text that DeferredType does
// not write, such as a sign or a leading zero, does not parse.
func parseDeferredPosition(typ string) (line, col int32, ok bool) {
	d, ok := goextract.ReadDeferred(typ)
	if !ok || d.Kind != goextract.DeferredCallForm {
		return 0, 0, false
	}
	return d.Line, d.Col, true
}

// isDeferred reports whether typ is a deferred type: the return type of
// a call, the type of a field of a type, or the type that a name
// gives.
func isDeferred(typ string) bool {
	return goextract.IsDeferred(typ)
}

// hasDeferred reports whether the call needs the target of another call
// of its file: its receiver, its receiver path or an argument has a type
// that a call gives.
func hasDeferred(ref goextract.UnresolvedRef) bool {
	if dependsOnCall(ref.ReceiverType) || dependsOnCall(ref.ReceiverPath) {
		return true
	}
	for _, t := range ref.ArgTypes {
		if isDeferred(t) {
			return true
		}
	}
	return false
}

// fillDeferred replaces a deferred type with the type of the call it
// names: the return type of a function or method, the type itself for a
// constructor-like call, or the return type that every overload of a set
// shares. It also returns the module the type is written in, the
// callee's, where the type resolves first. It returns false when the
// call did not resolve, when the declaration has no return type, or when
// the overloads of a set return different types.
//
// The set of an ambiguous call comes from the hierarchy and not from the
// view. The view of a full index holds no node for a set, and the view of
// a sync holds a node only for a set of the store.
func (rs *resolver) fillDeferred(file, typ string) (filled, module string, ok bool) {
	if !isDeferred(typ) {
		return typ, "", true
	}
	line, col, ok := parseDeferredPosition(typ)
	if !ok {
		return "", "", false
	}
	target, ok := rs.callTargets[callPos{file: file, line: line, col: col}]
	if !ok {
		return "", "", false
	}
	if set, ok := rs.h.Set(target); ok {
		// An ambiguous call still has a type when every overload returns
		// the same one.
		members := set.Members()
		typ := members[0].Node.ReturnTypeName
		for _, m := range members {
			if m.Node.ReturnTypeName != typ {
				return "", "", false
			}
		}
		return typ, symbols.ModuleKeyOf(rs.view.ModuleOf(members[0].FilePath), members[0].Node), typ != ""
	}
	n := rs.view.Node(target)
	if n == nil {
		return "", "", false
	}
	module = symbols.ModuleKeyOf(rs.view.ModuleOf(n.FilePath), n)
	switch n.Kind {
	case goextract.KindStruct, goextract.KindInterface, goextract.KindTypeAlias:
		return n.Name, module, true
	case goextract.KindFunction, goextract.KindMethod:
		return n.ReturnTypeName, module, n.ReturnTypeName != ""
	}
	return "", "", false
}

// baseTypeName reduces a type name to the name a type node has: no type
// arguments, no array brackets, no package qualifier. Type arguments are
// in angle brackets, or in square brackets after the name, as in the Go
// type Gen[int].
func baseTypeName(typ string) string {
	t := goextract.TypeName(typ)
	if i := strings.IndexAny(t, "<("); i > 0 {
		t = t[:i]
	}
	t = strings.TrimPrefix(t, "[]")
	for strings.HasSuffix(t, "[]") {
		t = strings.TrimSuffix(t, "[]")
	}
	if i := strings.IndexByte(t, '['); i > 0 {
		t = t[:i]
	}
	if i := strings.LastIndexAny(t, ".:"); i >= 0 {
		t = t[i+1:]
	}
	return strings.TrimSpace(t)
}

// findType finds the type node that typ names from file r, in the
// language's lookup order: the module that the qualifier of typ names
// through an import (qualifierNamesModule), the module the type was
// written in when it came from a deferred fill, the same-file
// declaration whose scope holds the reference, the module an alias
// names, the module a simple-name import names, the caller's own module,
// and the module of a qualifier in each other language. Where a
// qualifier names a module, it decides: a qualifier that names an import
// gives the only module, and a qualifier that names no import gives no
// type. In Java, a qualifier whose first part names no type in reach of
// the file is a package, and it gives the only module too, also for the
// type that a call returns. An import that binds the simple name of a
// type decides in the same way (importBindsType), and the Java import of
// a nested class names a type of the package of its outer class
// (nestedType). A Rust type has rules of its own (findPathType). It
// returns the module the type belongs to, which is also
// the module to wait on when the type is missing: the module where a
// later file can declare it.
func (rs *resolver) findType(r goextract.FileResult, alias, typ, writtenIn string, line, col int32) (symbols.Candidate, string, bool) {
	base := baseTypeName(typ)
	if base == "" {
		return symbols.Candidate{}, "", false
	}
	if aliasIsPath(r.Language) {
		return rs.findPathType(r, typ, writtenIn, line, col)
	}
	waitModule := r.ImportPath
	qualifier := typeQualifier(typ)
	switch {
	case qualifier != "" && qualifierNamesModule(r.Language):
		// A type that the result of a call gives has its qualifier from
		// the file of the callee. File r reads it by its own imports. A
		// Go file of an external test package can name the package of
		// its directory, which is the module of the callee.
		mod, imported := r.Imports[qualifier]
		if !imported && r.Language == "go" && writtenIn != "" && path.Base(writtenIn) == qualifier {
			mod, imported = writtenIn, true
		}
		if imported {
			waitModule = mod
			if c, ok := rs.typeIn(r, mod, base); ok {
				return c, mod, true
			}
		}
		return symbols.Candidate{}, waitModule, false
	case qualifier != "" && r.Language == "java" && !rs.namesType(r, qualifier, line, col):
		if c, ok := rs.typeIn(r, qualifier, base); ok {
			return c, qualifier, true
		}
		// A qualifier of one part that names no package of the index can
		// be a class that no file declares yet. Such a class arrives in
		// the module of the file.
		if strings.Contains(qualifier, ".") || rs.view.HasModule(qualifier) {
			return symbols.Candidate{}, qualifier, false
		}
		return symbols.Candidate{}, waitModule, false
	case writtenIn != "":
		waitModule = writtenIn
		if c, ok := rs.typeIn(r, writtenIn, base); ok {
			return c, writtenIn, true
		}
	}
	if alias == "" && !strings.ContainsAny(goextract.TypeName(typ), ".:") {
		if local := rs.sameFile(r, base, line, col, symbols.IsTypeKind); len(local) > 0 {
			winner := symbols.Pick(local)
			for _, c := range local {
				if c.ID == winner {
					return c, r.ImportPath, true
				}
			}
		}
	}
	if alias != "" {
		if mod, ok := r.Imports[alias]; ok {
			waitModule = mod
			if c, ok := rs.typeIn(r, mod, base); ok {
				return c, mod, true
			}
		}
	}
	if mod, ok := r.Imports[base]; ok {
		waitModule = mod
		if c, ok := rs.typeIn(r, mod, base); ok {
			return c, mod, true
		}
		if importBindsType(r.Language) {
			c, pkg, ok := rs.nestedType(r, mod, base)
			if pkg != "" {
				waitModule = pkg
			}
			return c, waitModule, ok
		}
	}
	if c, ok := rs.typeIn(r, r.ImportPath, base); ok {
		return c, r.ImportPath, true
	}
	if i := strings.LastIndexAny(goextract.TypeName(typ), ".:"); i > 0 {
		qualifier := strings.TrimRight(goextract.TypeName(typ)[:i], ":")
		if mod, ok := r.Imports[qualifier]; ok {
			waitModule = mod
			if c, ok := rs.typeIn(r, mod, base); ok {
				return c, mod, true
			}
		}
	}
	return symbols.Candidate{}, waitModule, false
}

// findPathType is findType for a language whose aliases are full paths
// (aliasIsPath). A type with a path is the type of that name in the module
// of the path. The path of an inline module of the file (goextract.OwnModule)
// names a type of that module. A type of one name is the declaration of the
// file that is in scope. A type that the result of a call gives is a type of the module
// of the callee, writtenIn, and its path is one of that module, because
// another file wrote it (returnModule). No other module is read, so a type
// that the index does not hold gives a miss and never another type of its
// name.
func (rs *resolver) findPathType(r goextract.FileResult, typ, writtenIn string, line, col int32) (symbols.Candidate, string, bool) {
	base, module := baseTypeName(typ), typeQualifier(typ)
	switch {
	case writtenIn != "" && module != "":
		var ok bool
		if module, ok = returnModule(module, writtenIn); !ok {
			return symbols.Candidate{}, writtenIn, false
		}
	case writtenIn != "":
		module = writtenIn
	case module == "":
		return firstCopy(rs.sameFile(r, base, line, col, symbols.IsTypeKind), r.ImportPath)
	default:
		if own, ok := strings.CutPrefix(module, goextract.OwnModule); ok {
			return firstCopy(rs.inModule(r, own, base, symbols.IsTypeKind), ownModuleKey(r, own))
		}
	}
	c, ok := rs.typeIn(r, module, base)
	return c, module, ok
}

// firstCopy returns the declaration among the copies types that a name
// resolves to, module, and whether there is one.
func firstCopy(types []symbols.Candidate, module string) (symbols.Candidate, string, bool) {
	if len(types) == 0 {
		return symbols.Candidate{}, module, false
	}
	winner := symbols.Pick(types)
	i := slices.IndexFunc(types, func(c symbols.Candidate) bool { return c.ID == winner })
	return types[i], module, true
}

// returnModule returns the full path of the module path qualifier, which a
// file of the module writtenIn wrote in a return type. It reads crate, self
// and super. Any other first name needs the imports of that file, so it
// gives false. So does `crate` below the root of a crate that is no
// library: such a file can be a root of its own.
func returnModule(qualifier, writtenIn string) (string, bool) {
	names := strings.Split(strings.ReplaceAll(qualifier, "r#", ""), "::")
	module := writtenIn
	switch names[0] {
	case "crate":
		crate, _, nested := strings.Cut(writtenIn, "::")
		if nested && strings.Contains(crate, "/") {
			return "", false
		}
		module, names = crate, names[1:]
	case "self":
		names = names[1:]
	case "super":
	default:
		return "", false
	}
	for len(names) > 0 && names[0] == "super" {
		parent, _, ok := strings.CutLast(module, "::")
		if !ok {
			return "", false
		}
		module, names = parent, names[1:]
	}
	if len(names) > 0 {
		module += "::" + strings.Join(names, "::")
	}
	return module, true
}

// qualifierNamesModule reports whether the qualifier of a type written in
// lang names a module: a package in Go, and a namespace import in
// TypeScript and JavaScript. In a language such as Java, the qualifier is
// most often a class around the type.
func qualifierNamesModule(lang string) bool {
	switch lang {
	case "go", "typescript", "tsx", "javascript":
		return true
	}
	return false
}

// importBindsType reports whether an import of a file in lang binds the
// simple name of a type, so that the name is no type of the file's own
// module: a single-type import in Java, and a named import in TypeScript
// and JavaScript.
func importBindsType(lang string) bool {
	switch lang {
	case "java", "typescript", "tsx", "javascript":
		return true
	}
	return false
}

// nestedType finds the type name that a Java file names through the
// import target module, when module is a type of a package and no
// package, as in the import of a class inside a class or an enum. The
// nested class is a declaration of the package of its outer type. That
// package is the longest start of module that the index holds, and the
// part after it names the outer type, whose file has its name. It
// returns that package, also when the outer type holds no such type.
// With no outer type it returns no package.
func (rs *resolver) nestedType(r goextract.FileResult, module, name string) (symbols.Candidate, string, bool) {
	if r.Language != "java" {
		return symbols.Candidate{}, "", false
	}
	for pkg := module; ; {
		i := strings.LastIndexByte(pkg, '.')
		if i <= 0 {
			return symbols.Candidate{}, "", false
		}
		outer := pkg[i+1:]
		pkg = pkg[:i]
		if !rs.view.HasModule(pkg) {
			continue
		}
		var types []symbols.Candidate
		for _, c := range rs.view.CandidatesIn(pkg, name) {
			if symbols.IsTypeKind(c.Kind) && strings.TrimSuffix(path.Base(c.FilePath), ".java") == outer {
				types = append(types, c)
			}
		}
		types = rs.inCallerRoot(r, types)
		if len(types) == 0 {
			// With no outer type, module can be a package that the index
			// does not hold yet.
			if !slices.ContainsFunc(rs.view.CandidatesIn(pkg, outer), func(c symbols.Candidate) bool { return symbols.IsTypeKind(c.Kind) }) {
				pkg = ""
			}
			return symbols.Candidate{}, pkg, false
		}
		winner := symbols.Pick(types)
		i = slices.IndexFunc(types, func(c symbols.Candidate) bool { return c.ID == winner })
		return types[i], pkg, true
	}
}

// namesType reports whether the first part of qualifier names a type
// that file r can refer to: one that the file declares or imports, or
// one of its module.
func (rs *resolver) namesType(r goextract.FileResult, qualifier string, line, col int32) bool {
	first, _, _ := strings.Cut(qualifier, ".")
	if _, ok := r.Imports[first]; ok {
		return true
	}
	if len(rs.sameFile(r, first, line, col, symbols.IsTypeKind)) > 0 {
		return true
	}
	_, ok := rs.typeIn(r, r.ImportPath, first)
	return ok
}

// typeQualifier returns the qualifier of the type text typ: `pkg` for
// `*pkg.T[other.A]` and `ns` for `ns.T<A>`. The type arguments are no
// part of it. It returns "" for a type with no qualifier.
func typeQualifier(typ string) string {
	name := goextract.TypeName(typ)
	if i := strings.IndexAny(name, "[<"); i >= 0 {
		name = name[:i]
	}
	i := strings.LastIndexAny(name, ".:")
	if i <= 0 {
		return ""
	}
	return strings.TrimRight(name[:i], ":")
}

// sameFile returns the declarations named name in file r that are
// visible at (line, col), by lexical scope (D15): the declarations in
// the innermost local scope that contains the position, or else the
// file's module-level declarations of that name. Only kinds that want
// accepts count, and no declaration of a module inside the file does.
func (rs *resolver) sameFile(r goextract.FileResult, name string, line, col int32, want func(kind string) bool) []symbols.Candidate {
	var innermost []symbols.Candidate
	var scope goextract.Range
	var moduleLevel []symbols.Candidate
	for _, en := range rs.nodesNamed(r, name) {
		if !want(en.Node.Kind) || en.Node.Module != "" {
			continue
		}
		switch {
		case !en.Node.Nested:
			moduleLevel = append(moduleLevel, symbols.CandidateOf(en.Node))
		case !en.Scope.Contains(line, col):
		case len(innermost) == 0 || en.Scope.Within(scope):
			innermost, scope = []symbols.Candidate{symbols.CandidateOf(en.Node)}, en.Scope
		case en.Scope == scope:
			innermost = append(innermost, symbols.CandidateOf(en.Node))
		}
	}
	if len(innermost) > 0 {
		return innermost
	}
	return moduleLevel
}

// inModule returns the declarations named name in module, a module that
// file r declares inside itself. Only kinds that want accepts count.
func (rs *resolver) inModule(r goextract.FileResult, module, name string, want func(kind string) bool) []symbols.Candidate {
	var out []symbols.Candidate
	for _, en := range rs.nodesNamed(r, name) {
		if en.Node.Module == module && want(en.Node.Kind) {
			out = append(out, symbols.CandidateOf(en.Node))
		}
	}
	return out
}

// ownModuleKey returns the module key of module, a module that file r
// declares inside itself.
func ownModuleKey(r goextract.FileResult, module string) string {
	return r.ImportPath + "::" + module
}

// nodesNamed returns the declarations of file r named name.
func (rs *resolver) nodesNamed(r goextract.FileResult, name string) []goextract.ExtractedNode {
	if rs.fileNodes == nil || rs.fileNodesPath != r.RelPath {
		rs.fileNodesPath = r.RelPath
		rs.fileNodes = make(map[string][]goextract.ExtractedNode, len(r.Nodes))
		for _, en := range r.Nodes {
			if symbols.BareNameCandidate(en.Node.Kind) {
				rs.fileNodes[en.Node.Name] = append(rs.fileNodes[en.Node.Name], en)
			}
		}
	}
	return rs.fileNodes[name]
}

func callableKind(kind string) bool {
	return kind == goextract.KindFunction || kind == goextract.KindMethod
}

// bareCallable reports whether a bare call in lang can name a callable
// of kind. A method needs a receiver, so a bare call names one only in
// a language where the call takes the receiver of its caller.
func bareCallable(lang, kind string) bool {
	return kind == goextract.KindFunction || kind == goextract.KindMethod && implicitThis(lang)
}

// bareTargets returns the candidates of cands that a bare call in lang
// can name: all of them in a language with an implicit receiver, and
// the ones that are no method in each other language.
func bareTargets(lang string, cands []symbols.Candidate) []symbols.Candidate {
	if implicitThis(lang) {
		return cands
	}
	return slices.DeleteFunc(slices.Clone(cands), func(c symbols.Candidate) bool {
		return c.Kind == goextract.KindMethod
	})
}

// namesPackage reports whether the resolver reads the operand of the
// selector ref in lang as a package only: in Go, the name of an import that
// no local shadows. An import with no written name has the last element of
// its path as its name. In each other language, the operand can be a type.
// A field key in a literal is no selector: its receiver type is the type
// of the literal, also when an import has the same name.
func namesPackage(lang string, ref goextract.UnresolvedRef) bool {
	return lang == "go" && !ref.Member && ref.PkgAlias != "" && ref.PkgAlias == ref.ReceiverType
}

// importedNames returns the candidates named name in module, for a
// reference in lang through an import of module. In Go it leaves out the
// methods: a selector on a package names a function, a type, a variable or
// a constant. In each other language it returns every candidate.
func (rs *resolver) importedNames(lang, module, name string) []symbols.Candidate {
	cands := rs.view.CandidatesIn(module, name)
	if lang != "go" {
		return cands
	}
	return bareTargets(lang, cands)
}

// resolveRef resolves a reference that is not a call: an embeds,
// returns, type_of, instantiates, contains or references ref. A bare
// name resolves in the file's lexical scope first (D15), then in the
// module index, but not in Rust (aliasIsPath). An alias names a module
// through the file's imports, or an inline module of the file
// (goextract.OwnModule). When typeOnly is set the reference means a
// type, so a type candidate wins over a function or method of the same
// name, as a Go method's receiver names its type and never a function.
func (rs *resolver) resolveRef(r goextract.FileResult, ref goextract.UnresolvedRef, typeOnly bool) (string, bool) {
	want := func(kind string) bool { return kind != goextract.KindFile && kind != goextract.KindOverloadSet }
	if typeOnly {
		want = symbols.IsTypeKind
	}
	return rs.resolveName(r, ref, want)
}

// resolveName resolves the name of ref as resolveRef does, among the
// declarations whose kind want accepts.
func (rs *resolver) resolveName(r goextract.FileResult, ref goextract.UnresolvedRef, want func(kind string) bool) (string, bool) {
	var cands []symbols.Candidate
	if ref.PkgAlias == "" {
		cands = rs.sameFile(r, ref.Name, ref.Line, ref.Col, want)
		if len(cands) == 0 && !aliasIsPath(r.Language) {
			cands = rs.view.CandidatesIn(r.ImportPath, ref.Name)
		}
	} else {
		mod, ok := r.Imports[ref.PkgAlias]
		if !ok {
			return "", false
		}
		if own, ok := strings.CutPrefix(mod, goextract.OwnModule); ok && aliasIsPath(r.Language) {
			cands = rs.inModule(r, own, ref.Name, want)
		} else {
			cands = rs.importedNames(r.Language, mod, ref.Name)
		}
	}
	var kept []symbols.Candidate
	for _, c := range cands {
		if want(c.Kind) {
			kept = append(kept, c)
		}
	}
	if len(kept) == 0 {
		return "", false
	}
	if len(kept) == 1 {
		return kept[0].ID, true
	}
	if last, ok := lastDefinition(r.Language, kept); ok {
		return last, true
	}
	return symbols.Pick(kept), true
}

// resolveDataRef resolves a references ref. A ref through a receiver of
// known type, as `p.X`, names a member of that type: a field, or a method
// used as a value. It never falls back to a module-level name, so `p.X`
// cannot reach an unrelated declaration named X. A receiver that is both
// an alias and a type name, as `Point.X` or `ns.X`, names a member of
// the type when one exists, and a module-level name of the module the
// alias imports otherwise. In Go, a selector on a package names a
// module-level name only (namesPackage). A bare name with an implicit receiver names a
// member of the enclosing type when one exists, and resolves as a bare
// name otherwise. Every other ref resolves as resolveRef does.
func (rs *resolver) resolveDataRef(r goextract.FileResult, ref goextract.UnresolvedRef) (string, bool) {
	recv := ref.ReceiverType
	if recv == "" || namesPackage(r.Language, ref) {
		return rs.resolveRef(r, ref, false)
	}
	moduleAlias := ref.PkgAlias != "" && ref.PkgAlias == recv
	if owner, _, ok := rs.findType(r, ref.PkgAlias, recv, "", ref.Line, ref.Col); ok {
		ms := rs.ownMembers(r.Language, owner.ID, ref.Name)
		if ref.ImplicitReceiver {
			ms = fieldsOnly(ms)
		}
		switch len(ms) {
		case 0:
		case 1:
			return ms[0].ID, true
		default:
			return symbols.Pick(ms), true
		}
	}
	if moduleAlias || ref.ImplicitReceiver {
		return rs.resolveRef(r, ref, false)
	}
	return "", false
}

// inheritedRef reports whether the references ref names a member of a
// receiver type that the type itself does not declare, in a language
// whose classes have the members of the classes they extend. Such a ref
// resolves through the class hierarchy, so Calls resolves it and Types
// leaves it.
func (rs *resolver) inheritedRef(r goextract.FileResult, ref goextract.UnresolvedRef) bool {
	recv := ref.ReceiverType
	if ref.Kind != goextract.RefKindReferences || recv == "" || !InheritsMembers(r.Language) {
		return false
	}
	owner, _, ok := rs.findType(r, ref.PkgAlias, recv, "", ref.Line, ref.Col)
	return ok && len(rs.view.Members(owner.ID, ref.Name)) == 0
}

// AnyModule is the module key of an unresolved name that a symbol of
// that name in any module can resolve: the exported field that a write
// through a receiver of unknown type can reach, and the type that decides
// whether a receiver is known.
const AnyModule = "*"

// IncludeModule is the module key of the wait of a C or C++ include on a
// path where a new file changes its match (design D2). No path holds a
// NUL byte, so no module key of a symbol equals it.
const IncludeModule = "\x00include"

// isUnknownReceiverWrite reports whether ref is a Go write to a member of
// a receiver of unknown type. A receiver is unknown when it has no type,
// when its type is the deferred type of a call, or when it is a bare name
// that names no type, as a package variable does. A receiver of a type
// of another package, as http.Client, is known, and so is a receiver
// whose type is a struct with no name.
func (rs *resolver) isUnknownReceiverWrite(r goextract.FileResult, ref goextract.UnresolvedRef) bool {
	if !isGoMemberWrite(r, ref) {
		return false
	}
	if recv := ref.ReceiverType; recv == "" || isDeferred(recv) {
		return true
	}
	name, ok := bareReceiver(r, ref)
	return ok && !rs.view.IsTypeName(name)
}

// isGoMemberWrite reports whether ref is a Go write to a member.
func isGoMemberWrite(r goextract.FileResult, ref goextract.UnresolvedRef) bool {
	return r.Language == "go" && ref.Member && goextract.IsWriteAccess(ref.Access)
}

// bareReceiver returns the bare name that is the receiver of the Go write
// ref to a member. The types of the index decide whether the receiver is
// known, so the result of the write depends on this name.
func bareReceiver(r goextract.FileResult, ref goextract.UnresolvedRef) (string, bool) {
	recv := ref.ReceiverType
	if !isGoMemberWrite(r, ref) || recv == "" || isDeferred(recv) || ref.PkgAlias != "" ||
		strings.Contains(recv, ".") || goextract.IsNamelessStruct(recv) {
		return "", false
	}
	return recv, true
}

// unknownReceiverWrites returns the edges of an unknown-receiver write
// that did not resolve: a write of an unknown value to each field the
// write can reach. That is a Go field of the same name in the directory
// of the write, or an exported Go field of that name anywhere.
func (rs *resolver) unknownReceiverWrites(r goextract.FileResult, ref goextract.UnresolvedRef) []*schema.Edge {
	exported := isExported(ref.Name)
	dir := path.Dir(r.RelPath)
	var out []*schema.Edge
	for _, id := range rs.view.GoFieldsNamed(ref.Name) {
		if n := rs.view.Node(id); n == nil || (!exported && path.Dir(n.FilePath) != dir) {
			continue
		}
		out = append(out, &schema.Edge{
			Source: ref.FromID, Target: id, Kind: goextract.RefKindReferences,
			Line: ref.Line, Col: ref.Col, Provenance: "ast",
			Metadata: map[string]string{
				goextract.MetaAccess:   ref.Access,
				goextract.MetaBinds:    goextract.BindsUnknown,
				goextract.MetaReceiver: goextract.ReceiverUnknown,
			},
		})
	}
	return out
}

// isExported reports whether a Go name is exported.
func isExported(name string) bool {
	first, _ := utf8.DecodeRuneInString(name)
	return unicode.IsUpper(first)
}

// dataRefMetadata returns the metadata of the references edge of ref:
// its access role, goextract.BindingInit when ref is the whole initializer of its
// source, and for a write the value it binds, or goextract.BindsUnknown.
func (rs *resolver) dataRefMetadata(r goextract.FileResult, ref goextract.UnresolvedRef, targetID string) map[string]string {
	if (ref.Access == "" && !ref.Binding) || rs.replacesCallable(ref, targetID) {
		return nil
	}
	md := map[string]string{}
	if ref.Access != "" {
		md[goextract.MetaAccess] = ref.Access
	}
	if ref.Binding {
		md[goextract.MetaBinding] = goextract.BindingInit
	}
	if goextract.IsWriteAccess(ref.Access) {
		md[goextract.MetaBinds] = goextract.BindsUnknown
		if v := ref.Value; v != nil && ref.Access == goextract.AccessWrite {
			if id, ok := rs.resolveDataRef(r, valueRef(ref, v)); ok {
				md[goextract.MetaBinds] = id
			}
		}
	}
	return md
}

// replacesCallable reports whether ref is a write in a callback that
// replaces a method, or a function of another module, as a test does. Such
// a write gives its edge no role, so the callers of targetID keep their
// calls. The edge stays, so a sync reparses the file when targetID goes
// away or becomes a field or a variable. A write to a bare name counts,
// because a variable that holds a function has the kind of a function.
func (rs *resolver) replacesCallable(ref goextract.UnresolvedRef, targetID string) bool {
	if !ref.Callback {
		return false
	}
	switch rs.view.Kind(targetID) {
	case goextract.KindMethod:
		return true
	case goextract.KindFunction:
		return ref.PkgAlias != ""
	}
	return false
}

// valueRef returns the reference to v, the value that the write ref binds.
func valueRef(ref goextract.UnresolvedRef, v *goextract.ValueRef) goextract.UnresolvedRef {
	return goextract.UnresolvedRef{
		FromID: ref.FromID, Name: v.Name, PkgAlias: v.PkgAlias, ReceiverType: v.ReceiverType,
		Kind: goextract.RefKindReferences, Line: ref.Line, Col: ref.Col,
	}
}

// membersOf returns the call candidates named name among the members of
// the type ownerID, or of the nearest supertype that declares one. A
// method wins over a field of the same name. With no method, the field
// that ownMembers finds is the candidate, and a call through it becomes
// a read of the field.
func (rs *resolver) membersOf(lang, ownerID, name string) []symbols.Candidate {
	if ms := callMembers(rs.view.Members(ownerID, name)); len(ms) > 0 {
		return ms
	}
	if found := rs.inSupertypes(ownerID, name, callMembers); len(found) > 0 {
		return found
	}
	return fieldsOnly(rs.ownMembers(lang, ownerID, name))
}

// inSupertypes returns the members named name of the nearest supertype of
// ownerID that has one that keep accepts, breadth first. It passes through
// no supertype that the build of the file does not have.
func (rs *resolver) inSupertypes(ownerID, name string, keep func([]symbols.Candidate) []symbols.Candidate) []symbols.Candidate {
	var found []symbols.Candidate
	rs.view.WalkSupertypes(ownerID, rs.h.Supertypes, func(sup string) bool {
		found = keep(rs.view.Members(sup, name))
		return len(found) > 0
	})
	return found
}

// ownMembers returns the members named name of the type ownerID. In a
// language with class inheritance, a type that declares none has the
// members of the one supertype that supplies the name, less the private
// ones, which a subtype cannot reach. When two supertype paths supply
// the name from different types, the type has no member of that name
// here. Go has no such step: an embedded struct's fields are not the
// embedding type's members here.
func (rs *resolver) ownMembers(lang, ownerID, name string) []symbols.Candidate {
	ms := rs.view.Members(ownerID, name)
	if len(ms) > 0 || !InheritsMembers(lang) {
		return ms
	}
	supplier, ok := rs.supplier(lang, ownerID, name, map[string]string{}, map[string]bool{ownerID: true})
	if !ok || supplier == "" {
		return nil
	}
	return inheritableMembers(lang, rs.view.Members(supplier, name))
}

// supplier returns the type that supplies the member name to typeID
// through its supertypes. Each path from typeID ends at the nearest
// type that declares the name, and that path supplies the name only
// when a subtype can reach the declaration. It returns "" when no path
// supplies the name, and false when two paths supply it from different
// types. A diamond that reaches the same type through both paths has
// one supplier. done holds the supplier of each type already settled,
// and onPath the types on the current path, so a supertype cycle ends.
func (rs *resolver) supplier(lang, typeID, name string, done map[string]string, onPath map[string]bool) (string, bool) {
	found := ""
	for _, sup := range rs.h.Supertypes(typeID) {
		if onPath[sup] {
			continue
		}
		var s string
		switch declared := rs.view.Members(sup, name); {
		case len(declared) > 0:
			if len(inheritableMembers(lang, declared)) > 0 {
				s = sup
			}
		default:
			cached, settled := done[sup]
			if !settled {
				onPath[sup] = true
				var ok bool
				cached, ok = rs.supplier(lang, sup, name, done, onPath)
				delete(onPath, sup)
				if !ok {
					return "", false
				}
				done[sup] = cached
			}
			s = cached
		}
		if s == "" {
			continue
		}
		if found != "" && found != s {
			return "", false
		}
		found = s
	}
	return found, true
}

// inheritableMembers returns the members of ms that a subclass written
// in lang reaches.
func inheritableMembers(lang string, ms []symbols.Candidate) []symbols.Candidate {
	var kept []symbols.Candidate
	for _, m := range ms {
		if inheritable(lang, m.Node) {
			kept = append(kept, m)
		}
	}
	return kept
}

// InheritsMembers reports whether a class of lang has the data members of
// the classes it extends.
func InheritsMembers(lang string) bool {
	switch lang {
	case "typescript", "tsx", "javascript", "python", "java":
		return true
	}
	return false
}

// TracksOwners reports whether a sync follows the owner facts of a file
// of lang: its types, their supertypes and their fields. These are the
// languages of InheritsMembers, and Go, whose structs promote the fields
// of the structs that they embed.
func TracksOwners(lang string) bool {
	return lang == "go" || InheritsMembers(lang)
}

// inheritable reports whether a subclass written in lang reaches the
// member n of a base class. A private member is out of reach, and in
// Python a name with two leading underscores and no trailing pair is
// mangled with its class name, so a subclass reaches another attribute.
func inheritable(lang string, n *schema.Node) bool {
	if lang == "python" {
		name := n.GetName()
		return !strings.HasPrefix(name, "__") || strings.HasSuffix(name, "__")
	}
	return n.GetVisibility() != "private"
}

// fieldsOnly returns the fields of ms.
func fieldsOnly(ms []symbols.Candidate) []symbols.Candidate {
	var kept []symbols.Candidate
	for _, m := range ms {
		if m.Kind == goextract.KindField {
			kept = append(kept, m)
		}
	}
	return kept
}

// callMembers returns ms without its fields.
func callMembers(ms []symbols.Candidate) []symbols.Candidate {
	var kept []symbols.Candidate
	for _, m := range ms {
		if m.Kind != goextract.KindField {
			kept = append(kept, m)
		}
	}
	return kept
}

// implicitThis reports whether a bare call in a method body of lang can
// name a method of the enclosing type.
func implicitThis(lang string) bool {
	switch lang {
	case "java", "csharp", "kotlin", "swift", "ruby", "cpp", "c":
		return true
	}
	return false
}

// aliasIsPath reports whether the alias of a reference in lang is the full
// path of a module or a type, as `mylib::text::Line` in Rust. There each
// name of another file comes through an import or a path, also between two
// files with one module key, such as the library root and the binary root
// of a package. So a bare name never leaves its file.
func aliasIsPath(lang string) bool {
	return lang == "rust"
}

// throughPath decides where ref goes, a call in a language whose aliases
// are full paths (aliasIsPath). A path with a receiver type can be a type,
// so a method of that type comes first. The path is else a module, and
// the call reaches a declaration of it that is no method. No type and no
// module have the same path, so at most one reading gives a target. The
// module can be an inline one of the file (goextract.OwnModule).
func (rs *resolver) throughPath(r goextract.FileResult, ref goextract.UnresolvedRef, argTypes []string) callOutcome {
	module, ok := r.Imports[ref.PkgAlias]
	if !ok {
		// A synthetic alias: a path or a name that the file cannot read.
		return callOutcome{}
	}
	typeModule := ""
	if ref.ReceiverType != "" {
		if owner, _, ok := rs.findType(r, ref.PkgAlias, ref.ReceiverType, "", ref.Line, ref.Col); ok {
			if cands := rs.membersOf(r.Language, owner.ID, ref.Name); len(cands) > 0 {
				return rs.choose(r, ref, cands, argTypes, module)
			}
		}
		typeModule = typeQualifier(ref.ReceiverType)
	}
	if own, ok := strings.CutPrefix(module, goextract.OwnModule); ok {
		cands := rs.inModule(r, own, ref.Name, func(kind string) bool { return kind != goextract.KindMethod })
		if len(cands) == 0 {
			return callOutcome{}
		}
		return rs.choose(r, ref, cands, argTypes, ownModuleKey(r, own))
	}
	out := rs.choose(r, ref, bareTargets(r.Language, rs.view.CandidatesIn(module, ref.Name)), argTypes, module)
	if out.waitName != "" {
		out.waitTypeModule = typeModule
	}
	return out
}

// resolveCall decides where ref, a call in file r, goes, and reads its
// receiver path. When allowDeferred is false, a call that needs the
// target of another call comes back as deferred, to be resolved after the
// calls it depends on.
func (rs *resolver) resolveCall(r goextract.FileResult, ref goextract.UnresolvedRef, allowDeferred bool) callOutcome {
	if hasDeferred(ref) && !allowDeferred {
		return callOutcome{deferred: true}
	}
	path := receiverFill{}
	if ref.ReceiverPath != "" {
		path = rs.fillReceiver(r, ref, ref.ReceiverPath)
	}
	out := rs.callTarget(r, ref, path)
	out.reads, out.pathWait = path.read, path.wait()
	return out
}

// callTarget decides where the call ref goes. path is the fill of its
// receiver path, which gives the receiver when pass 1 wrote the same
// form as the type, and when the type that pass 1 wrote names no type.
func (rs *resolver) callTarget(r goextract.FileResult, ref goextract.UnresolvedRef, path receiverFill) callOutcome {
	recv := ref.ReceiverType
	recvWrittenIn := ""
	argTypes := ref.ArgTypes
	if hasDeferred(ref) {
		argTypes = make([]string, len(ref.ArgTypes))
		for i, t := range ref.ArgTypes {
			argTypes[i], _, _ = rs.fillDeferred(r.RelPath, t)
		}
	}
	// onFill decides the call on a receiver that a field or a variable
	// gives.
	onFill := func(f receiverFill) callOutcome {
		out := rs.methodOn(r, ref, f, argTypes)
		out.filled, out.receiverType = true, f.typ
		return out
	}
	if d, ok := goextract.ReadDeferred(recv); ok && d.Kind != goextract.DeferredCallForm {
		f := path
		if recv != ref.ReceiverPath {
			f = rs.fillReceiver(r, ref, recv)
		}
		if !f.ok {
			return callOutcome{filled: true}
		}
		return onFill(f)
	}
	if isDeferred(recv) {
		filled, module, ok := rs.fillDeferred(r.RelPath, recv)
		if !ok {
			// The call it depends on did not resolve to one declaration
			// with a return type: the receiver is unknown, and there is
			// no name to wait on.
			return callOutcome{}
		}
		recv, recvWrittenIn = filled, module
	}

	switch {
	case ref.PkgAlias != "" && aliasIsPath(r.Language):
		return rs.throughPath(r, ref, argTypes)
	case recv != "" && !namesPackage(r.Language, ref):
		owner, module, ok := rs.findType(r, ref.PkgAlias, recv, recvWrittenIn, ref.Line, ref.Col)
		if ok {
			cands := rs.membersOf(r.Language, owner.ID, ref.Name)
			if len(cands) == 0 && ref.PkgAlias != "" && ref.PkgAlias == recv {
				// The alias named a module after all, as `util.parse()`
				// in a language other than Go.
				if mod, ok := r.Imports[ref.PkgAlias]; ok {
					cands = rs.view.CandidatesIn(mod, ref.Name)
					module = mod
				}
			}
			return rs.choose(r, ref, cands, argTypes, module)
		}
		// No type has the name. A variable or a field that the receiver
		// path read comes first, then a name of the module that the
		// alias names, and then a path that read nothing.
		if path.ok && len(path.read) > 0 {
			return onFill(path)
		}
		out := waitOn(module, ref.Name)
		if ref.PkgAlias != "" && ref.PkgAlias == recv {
			if mod, ok := r.Imports[ref.PkgAlias]; ok {
				out = rs.choose(r, ref, rs.view.CandidatesIn(mod, ref.Name), argTypes, mod)
			}
		}
		if out.target == "" && out.set == nil && path.ok {
			return onFill(path)
		}
		return out
	case ref.PkgAlias != "":
		mod, ok := r.Imports[ref.PkgAlias]
		if !ok {
			// A synthetic alias: a receiver whose type is unknown.
			return callOutcome{}
		}
		return rs.choose(r, ref, rs.importedNames(r.Language, mod, ref.Name), argTypes, mod)
	default:
		// A bare name: the innermost same-file declaration in scope, the
		// enclosing type's member, the file's module-level declaration,
		// then the module's cross-file index (D15).
		// A call through a data symbol is a read of it, which Assemble
		// turns into the calls its bindings establish.
		local := rs.sameFile(r, ref.Name, ref.Line, ref.Col, func(kind string) bool {
			if symbols.IsCStructTag(r.Language, kind) {
				return false
			}
			return bareCallable(r.Language, kind) || symbols.IsTypeKind(kind) || goextract.IsDataKind(kind)
		})
		if len(local) > 0 && local[0].Node.Nested {
			return rs.choose(r, ref, local, argTypes, r.ImportPath)
		}
		if implicitThis(r.Language) {
			if owner, ok := rs.h.OwnerOf(ref.FromID); ok {
				if cands := rs.membersOf(r.Language, owner, ref.Name); len(cands) > 0 {
					return rs.choose(r, ref, cands, argTypes, r.ImportPath)
				}
			}
		}
		if len(local) > 0 {
			return rs.definitionOf(rs.choose(r, ref, local, argTypes, r.ImportPath))
		}
		if symbols.LinksIncludes(r.Language) {
			return rs.definitionOf(rs.throughIncludes(r, ref, argTypes))
		}
		if aliasIsPath(r.Language) {
			return waitOn(r.ImportPath, ref.Name)
		}
		return rs.choose(r, ref, bareTargets(r.Language, rs.view.CandidatesIn(r.ImportPath, ref.Name)), argTypes, r.ImportPath)
	}
}

// throughIncludes resolves the bare C or C++ call ref of file r in the
// file, then in the files it includes, one depth at a time (design D3).
// The first depth that declares the name decides, and the candidates of
// all its files go to choose together. In C a struct tag declares no
// name for a call.
func (rs *resolver) throughIncludes(r goextract.FileResult, ref goextract.UnresolvedRef, argTypes []string) callOutcome {
	candidatesIn := func(files []string) []symbols.Candidate {
		var out []symbols.Candidate
		for _, f := range files {
			for _, c := range rs.view.CandidatesIn(rs.view.ModuleOf(f), ref.Name) {
				if symbols.IsCStructTag(r.Language, c.Kind) {
					continue
				}
				out = append(out, c)
			}
		}
		return out
	}
	cands := candidatesIn([]string{r.RelPath})
	if len(cands) == 0 {
		bfs.Levels(r.RelPath, rs.view.IncludesOf, func(level []string) bool {
			cands = candidatesIn(level)
			return len(cands) > 0
		})
	}
	return rs.choose(r, ref, cands, argTypes, r.ImportPath)
}

// definitionOf sends a call that reaches one C or C++ prototype with
// external linkage to its definition in another file, when exactly one
// definition there has the same name and parameter key (design D5).
// Any other outcome comes back unchanged.
func (rs *resolver) definitionOf(out callOutcome) callOutcome {
	p := rs.view.Node(out.target)
	if out.target == "" || p == nil || !p.GetPrototype() || !p.GetIsExported() {
		return out
	}
	match := ""
	for _, id := range rs.view.CDefinitionsNamed(p.GetName()) {
		d := rs.view.Node(id)
		if d.GetFilePath() == p.GetFilePath() || d.GetCParamKey() != p.GetCParamKey() {
			continue
		}
		if match != "" {
			return out
		}
		match = id
	}
	if match == "" {
		return out
	}
	return callOutcome{target: match}
}

// choose picks among cands as the language does: in a last-wins
// language the last definition per file first (D16), then arity, labels
// and argument types (D3). One survivor resolves. Several survivors that
// are overloads of one owner reach their set. Several survivors that are
// not overloads go to lastDefinition, and when that declines, to
// pickSymbol.
func (rs *resolver) choose(r goextract.FileResult, ref goextract.UnresolvedRef, cands []symbols.Candidate, argTypes []string, module string) callOutcome {
	if len(cands) == 0 {
		return waitOn(module, ref.Name)
	}
	cands = rs.inCallerRoot(r, cands)
	callables := make([]symbols.Candidate, 0, len(cands))
	others := make([]symbols.Candidate, 0, len(cands))
	for _, c := range cands {
		switch c.Kind {
		case goextract.KindFunction, goextract.KindMethod:
			callables = append(callables, c)
		case goextract.KindOverloadSet:
			// A set is reached through its members, never as a candidate.
		default:
			others = append(others, c)
		}
	}
	if len(callables) > 1 && symbols.LastWins(r.Language) {
		// A redefinition replaces the earlier one at run time, whatever
		// its parameters (D16): only the last copy in each file is a
		// candidate, before any filter reads its arity.
		callables = lastPerFile(callables)
	}
	if len(callables) > 1 {
		callables = rs.filterCallables(r.Language, ref, callables, argTypes)
	}
	if len(callables) > 1 {
		callables = rs.mostSpecific(r.Language, callables)
	}
	remaining := append(callables, others...)
	switch len(remaining) {
	case 0:
		return waitOn(module, ref.Name)
	case 1:
		return callOutcome{target: remaining[0].ID}
	}
	if set := rs.h.SetFor(remaining); set != nil {
		return callOutcome{set: set}
	}
	if last, ok := lastDefinition(r.Language, remaining); ok {
		return callOutcome{target: last}
	}
	return callOutcome{target: symbols.Pick(remaining)}
}

// inCallerRoot keeps the candidates in the source root of the file of r,
// when one or more are there. A Java source root is the directory that
// holds the package directories, as guava/src beside android/guava/src.
// Two roots can declare the same package, so its module key holds the
// declarations of both, and only the root tells them apart. For any
// other language, or when no candidate is in that root, cands is
// returned unchanged.
func (rs *resolver) inCallerRoot(r goextract.FileResult, cands []symbols.Candidate) []symbols.Candidate {
	if r.Language != "java" || len(cands) < 2 {
		return cands
	}
	root, ok := javaSourceRoot(r.RelPath, r.ImportPath)
	if !ok {
		return cands
	}
	var out []symbols.Candidate
	for _, c := range cands {
		if cr, ok := javaSourceRoot(c.FilePath, rs.view.ModuleOf(c.FilePath)); ok && cr == root {
			out = append(out, c)
		}
	}
	if len(out) == 0 {
		return cands
	}
	return out
}

// javaSourceRoot returns the directory of file without the directories
// of its package, pkg. It returns false when the directory does not end
// in the package path.
func javaSourceRoot(file, pkg string) (string, bool) {
	dir := path.Dir(file)
	if pkg == "" {
		return dir, true
	}
	suffix := strings.ReplaceAll(pkg, ".", "/")
	switch {
	case dir == suffix:
		return ".", true
	case strings.HasSuffix(dir, "/"+suffix):
		return strings.TrimSuffix(dir, "/"+suffix), true
	}
	return "", false
}

// typeIn returns the type named name in moduleKey, as View.TypeIn does,
// from the source root of the file of r when that root has one.
func (rs *resolver) typeIn(r goextract.FileResult, moduleKey, name string) (symbols.Candidate, bool) {
	var types []symbols.Candidate
	for _, c := range rs.view.CandidatesIn(moduleKey, name) {
		if symbols.IsTypeKind(c.Kind) {
			types = append(types, c)
		}
	}
	types = rs.inCallerRoot(r, types)
	if len(types) == 0 {
		return symbols.Candidate{}, false
	}
	winner := symbols.Pick(types)
	for _, c := range types {
		if c.ID == winner {
			return c, true
		}
	}
	return symbols.Candidate{}, false
}

// lastPerFile keeps, per file, the candidate that is last in source
// order.
func lastPerFile(cands []symbols.Candidate) []symbols.Candidate {
	last := make(map[string]symbols.Candidate)
	var order []string
	for _, c := range cands {
		prev, seen := last[c.FilePath]
		if !seen {
			order = append(order, c.FilePath)
			last[c.FilePath] = c
			continue
		}
		if c.Node.StartLine > prev.Node.StartLine || (c.Node.StartLine == prev.Node.StartLine && c.Node.StartCol > prev.Node.StartCol) {
			last[c.FilePath] = c
		}
	}
	out := make([]symbols.Candidate, 0, len(order))
	for _, f := range order {
		out = append(out, last[f])
	}
	return out
}

// lastDefinition applies the runtime rule of Python, Ruby and JavaScript
// to redefinitions in one file (design D16): the last definition of a
// name wins. It returns false for any other language, for candidates in
// several files, and for candidates that are not copies of one
// declaration.
func lastDefinition(lang string, cands []symbols.Candidate) (string, bool) {
	if !symbols.LastWins(lang) {
		return "", false
	}
	first := cands[0]
	last := first
	for _, c := range cands[1:] {
		if c.FilePath != first.FilePath || c.Kind != first.Kind || c.Key != first.Key {
			return "", false
		}
		if c.Node.StartLine > last.Node.StartLine || (c.Node.StartLine == last.Node.StartLine && c.Node.StartCol > last.Node.StartCol) {
			last = c
		}
	}
	return last.ID, true
}

// filterCallables applies the arity filter, then the label filter, then
// the type filter (D3). A candidate that fails a filter is out: when none
// is left, the call is unresolved. The type filter rejects only on two
// known types, so a foreign type cannot drop the right overload.
func (rs *resolver) filterCallables(lang string, ref goextract.UnresolvedRef, cands []symbols.Candidate, argTypes []string) []symbols.Candidate {
	keep := func(in []symbols.Candidate, fits func(symbols.Candidate) bool) []symbols.Candidate {
		var out []symbols.Candidate
		for _, c := range in {
			if fits(c) {
				out = append(out, c)
			}
		}
		return out
	}
	cands = keep(cands, func(c symbols.Candidate) bool { return arityFits(c.Node.Params, ref.ArgCount, ref.HasSpread) })
	if len(ref.ArgLabels) > 0 {
		cands = keep(cands, func(c symbols.Candidate) bool { return labelsFit(lang, c, ref.ArgLabels) })
	}
	cands = keep(cands, func(c symbols.Candidate) bool { return rs.typesFit(lang, c.Node.Params, argTypes, ref.HasSpread) })
	return cands
}

// arityFits reports whether argc arguments can call a function with
// params: at least the required parameters, and at most all of them
// unless one is variadic. A spread argument stands for any number of
// arguments, so with one the call fits when the other argc-1 arguments
// fit in params.
func arityFits(params []*schema.Param, argc int32, spread bool) bool {
	required, variadic := 0, false
	for _, p := range params {
		if p.Variadic {
			variadic = true
			continue
		}
		if !p.Optional && !p.HasDefault {
			required++
		}
	}
	n := int(argc)
	if spread {
		// The spread argument can stand for any number of arguments.
		return variadic || n-1 <= len(params)
	}
	if n < required {
		return false
	}
	return variadic || n <= len(params)
}

// labelsFit checks keyword and labeled arguments. Swift labels are part
// of the qualified name, move(to:by:), and a call's unlabeled argument
// matches a `_` label. In every other language a labeled argument must
// name a parameter.
func labelsFit(lang string, c symbols.Candidate, labels []string) bool {
	if lang == "swift" {
		declared := swiftLabels(c.QualifiedName)
		if declared == nil {
			return true
		}
		if len(labels) > len(declared) {
			return false
		}
		for i, l := range labels {
			switch {
			case l == "" && declared[i] != "_":
				return false
			case l != "" && l != declared[i]:
				return false
			}
		}
		return true
	}
	names := make(map[string]bool, len(c.Node.Params))
	for _, p := range c.Node.Params {
		names[p.Name] = true
	}
	for _, l := range labels {
		if l != "" && !names[l] {
			return false
		}
	}
	return true
}

// swiftLabels returns the labels in a Swift qualified name, or nil when
// the name has none written.
func swiftLabels(qualifiedName string) []string {
	i := strings.IndexByte(qualifiedName, '(')
	if i < 0 || !strings.HasSuffix(qualifiedName, ")") {
		return nil
	}
	inner := qualifiedName[i+1 : len(qualifiedName)-1]
	if inner == "" {
		return []string{}
	}
	return strings.Split(strings.TrimSuffix(inner, ":"), ":")
}

// mostSpecific applies the overload rule the languages share: when one
// candidate's parameter types are each assignable to the matching
// parameter of every other candidate, and not the reverse, that
// candidate wins, as `add(String)` wins over `add(Object)` for a String
// argument. Otherwise every candidate stays.
func (rs *resolver) mostSpecific(lang string, cands []symbols.Candidate) []symbols.Candidate {
	assignable := func(from, to string) bool {
		from, to = unqualified(goextract.TypeName(from)), unqualified(goextract.TypeName(to))
		if from == to {
			return true
		}
		if !rs.knownType(lang, from) || !rs.knownType(lang, to) {
			return false
		}
		return dispatch.Compatible(lang, from, to) || rs.subtypeOf(baseTypeName(from), baseTypeName(to))
	}
	narrower := func(a, b symbols.Candidate) bool {
		if len(a.Node.Params) != len(b.Node.Params) {
			return false
		}
		strict := false
		for i := range a.Node.Params {
			pa, pb := a.Node.Params[i].Type, b.Node.Params[i].Type
			if !assignable(pa, pb) {
				return false
			}
			if !assignable(pb, pa) {
				strict = true
			}
		}
		return strict
	}
	for _, c := range cands {
		wins := true
		for _, o := range cands {
			if o.ID != c.ID && !narrower(c, o) {
				wins = false
				break
			}
		}
		if wins {
			return []symbols.Candidate{c}
		}
	}
	return cands
}

// typesFit reports whether each known argument type is compatible with
// the parameter at its position. Extra arguments compare with the
// variadic parameter's element type. A foreign type on either side
// passes, and so does a deferred argument type that did not fill: an
// unknown type never rejects an overload (D3).
func (rs *resolver) typesFit(lang string, params []*schema.Param, argTypes []string, spread bool) bool {
	for i, arg := range argTypes {
		if arg == "" || isDeferred(arg) {
			continue
		}
		var p *schema.Param
		switch {
		case i < len(params) && !params[i].Variadic:
			p = params[i]
		case len(params) > 0 && params[len(params)-1].Variadic:
			p = params[len(params)-1]
		default:
			return false
		}
		paramType := p.Type
		if p.Variadic {
			paramType = strings.TrimSuffix(strings.TrimSuffix(paramType, "[]"), "...")
		}
		if spread && i == len(argTypes)-1 {
			continue
		}
		a, pt := unqualified(goextract.TypeName(arg)), unqualified(goextract.TypeName(paramType))
		if !rs.canJudge(lang, a, pt) {
			continue
		}
		if dispatch.Compatible(lang, a, pt) || rs.subtypeOf(baseTypeName(a), baseTypeName(pt)) {
			continue
		}
		return false
	}
	return true
}

// unqualified drops the package or namespace prefix of a type name and
// keeps its type arguments: java.util.List<String> is List<String>, and
// loggers.Logger is Logger. A parameter type is written with the
// qualifier its file uses, while a filled deferred type is the bare name
// of a declaration, so the two compare without it.
func unqualified(t string) string {
	base, rest := t, ""
	if i := strings.IndexAny(t, "<(["); i > 0 {
		base, rest = t[:i], t[i:]
	}
	if i := strings.LastIndexAny(base, ".:"); i >= 0 {
		base = base[i+1:]
	}
	return base + rest
}

// canJudge reports whether a mismatch between an argument type and a
// parameter type can reject a candidate. Both must be known, and the
// parameter type must be one the comparison can see the whole of: a
// final type, which nothing extends, or a type of the index whose
// supertype chain is in view, compared with an argument that is final or
// in the index too. A library interface or class as the parameter, such
// as CharSequence or Number, never rejects: a String is a CharSequence
// and an int boxes to a Number through relations the index cannot see.
func (rs *resolver) canJudge(lang, arg, param string) bool {
	if !rs.knownType(lang, arg) || !rs.knownType(lang, param) {
		return false
	}
	ab, pb := baseTypeName(arg), baseTypeName(param)
	if dispatch.Final(lang, pb) {
		return true
	}
	return rs.view.IsTypeName(pb) && (dispatch.Final(lang, ab) || rs.view.IsTypeName(ab))
}

// SynthesizedBySet marks the contains edges of an overload set. They are
// synthesized over the whole graph, as implements and overrides are, so
// a sync keeps, adds or deletes each one.
const SynthesizedBySet = "overload-set"

// newResolver returns a resolver for one file over view and h.
func newResolver(view symbols.View, h symbols.Hierarchy) *resolver {
	return &resolver{view: view, h: h, callTargets: make(map[callPos]string)}
}
