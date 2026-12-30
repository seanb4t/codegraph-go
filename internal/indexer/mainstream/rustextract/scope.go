package rustextract

import (
	"slices"
	"strings"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/parser"
)

// maxModuleDepth is the number of inline modules inside each other that
// the extractor reads. The time to read a declaration grows with the
// square of its depth, so a deeper module is skipped.
const maxModuleDepth = 64

// These limits keep the time and the memory of a file in proportion to its
// size, whatever its author wrote. No code that a person writes reaches
// them. A name that needs more has no path, so it gives no edge.
const (
	// maxPathNames is the number of names in a path. The lookup of a path
	// calls itself for each name, and Go cannot recover from a stack that
	// is full.
	maxPathNames = 128
	// maxImportHops is the number of use declarations that one name can
	// lead through, one after the other.
	maxImportHops = 64
	// maxGlobReads is the number of times that the lookups of one file read
	// a glob import.
	maxGlobReads = 1 << 23
	// maxLeafReads is the number of times that the lookups of one file read
	// a leaf of a use declaration.
	maxLeafReads = 1 << 21
	// maxPathText is the length of all paths of one file together. Each
	// declaration of a module and each use of a name repeats a path, and
	// one name can be as long as the file. A module whose declarations
	// need more than what is left is skipped. A glob import can hold a path
	// two times, so the paths stay below nodeid.MaxText.
	maxPathText = 8 * parser.MaxSourceBytes
)

// scope is a module of the file under extraction: the file itself, or an
// inline `mod` block. It holds the names that the declarations of the
// module give.
type scope struct {
	// node holds the declarations of the module as its children.
	node *tree_sitter.Node
	// parent is the module around an inline module, or nil for the file.
	parent *scope
	// path holds the names of the inline modules from the outer one to
	// this one, with "::" between them. It is "" for the file.
	path string
	// key is the module key of the declarations of the module.
	key string
	// crate is the path that `crate` names, and base the path that the
	// module files below the module have. base is key, but for a root file
	// with no key of its own (rootPaths).
	crate, base string
	// root marks the module of a root file of a crate.
	root bool

	// types and values are the names of the types, and of the functions,
	// tuple structs, constants and statics, that the module declares. Each
	// hides an import of its name: the compiler takes both only when the
	// import gives another kind of name, such as a macro.
	types, values map[string]bool
	// public holds the names of the declarations with a visibility modifier.
	public map[nameKey]bool
	// children holds the inline modules. Of two with one name, the first
	// counts.
	children map[string]*scope
	// modules maps the module files and the crates that the module
	// declares to their full paths. The path "" marks an inline module
	// that the extractor skips.
	modules map[string]string

	// leaves are the leaves of the use declarations of the module, and
	// imported maps a local name to its leaves. A `self` in a list comes
	// first there, because it gives a module. Of the leaves that name skips
	// for one reason, only the first is there.
	// partial marks a module with a leaf that a limit left out (leavesOf). A
	// name that such a module does not know can be the one of that leaf.
	leaves   []useLeaf
	imported map[string][]int
	partial  bool
	// globLeaves holds the leaves that are globs.
	globLeaves []globLeaf
	// places holds the place that a leaf gives in each namespace. open holds
	// the imported names, and reading the leaves, whose lookup has not
	// ended. globs holds the place that the globs of the module give a name,
	// and ownGlobs the one from the modules of this file alone (ownGlobbed).
	places          map[leafKey]kept
	open            map[nameKey]bool
	reading         map[leafKey]bool
	globs, ownGlobs map[nameKey]kept
	// hops is the number of leaves whose lookup has not ended, and deepest
	// its highest value in the lookup that remember runs. leafReads and
	// globReads the numbers of leaves and globs that the lookups read, and
	// pathText the length of the paths of the declarations and of the
	// lookups. cuts counts the lookups that ended early, at a lookup that
	// had not ended or at maxImportHops (kept). Only the scope of the file
	// counts them, for all its modules.
	hops, deepest, leafReads, globReads, pathText, cuts int

	// typeIDs maps each struct, enum and trait to the node of its first
	// declaration, and fields each struct to the environment of its fields.
	typeIDs map[string]string
	fields  map[string]*goextract.TypeEnv
}

// namespace is one of the two namespaces of Rust that a name can be in.
type namespace int

const (
	// typeNames holds the modules, the crates and the types.
	typeNames namespace = iota
	// valueNames holds the functions, the tuple structs, the constants and
	// the statics.
	valueNames
)

// globLeaf is a glob among the leaves of a scope. known marks one whose
// first name the scope knows with no glob.
type globLeaf struct {
	leaf  int
	known bool
}

// kept is the result of a lookup. hops is the number of leaves that the
// lookup read inside each other. cut marks one that ended early, at a lookup
// that had not ended or at maxImportHops.
type kept struct {
	place place
	hops  int
	cut   bool
}

type leafKey struct {
	leaf int
	ns   namespace
}

type nameKey struct {
	name string
	ns   namespace
}

// place is what a name or a path stands for. The zero place is a name
// that the scope does not know.
type place struct {
	kind placeKind
	// scope is the module of a modulePlace, and the module that declares
	// an itemPlace.
	scope *scope
	// path is the name of an itemPlace, or the full path of a pathPlace.
	// For a globPlace, it is the path that counts when no glob gives a
	// declaration, or "" for none. A "::" at its start marks a name that
	// can only be a crate, because an inline module does not know it.
	path string
	// glob is what the globs can give for a globPlace.
	glob *globNames
}

type placeKind int

const (
	noPlace placeKind = iota
	// blockedPlace is a name that the scope knows and that has no path,
	// so nothing else of that name can take its place.
	blockedPlace
	// modulePlace is a module of the file.
	modulePlace
	// itemPlace is a declaration of a module of the file.
	itemPlace
	// pathPlace is a path to another file. With no "::", it is a crate or a
	// name that the scope does not know.
	pathPlace
	// globPlace is a name that a glob of another file can give.
	globPlace
)

// globUse is a globPlace, as the key of its entry in GlobNames.
type globUse struct {
	names   *globNames
	missing string
}

// globNames holds the paths that can give a name through the globs of a
// module, and the namespace of the name.
type globNames struct {
	paths []goextract.GlobPath
	ns    namespace
}

// newScopes returns the scope of the file relPath with the module key key,
// and one scope for each inline module below it, each before the ones that
// it holds.
func newScopes(key, relPath string, root *tree_sitter.Node, src []byte) []*scope {
	crate, base, isRoot := rootPaths(key, relPath)
	var all []*scope
	var add func(s *scope, depth int)
	add = func(s *scope, depth int) {
		all = append(all, s)
		s.typeIDs, s.fields = make(map[string]string), make(map[string]*goextract.TypeEnv)
		s.types, s.values = make(map[string]bool), make(map[string]bool)
		s.children, s.modules = make(map[string]*scope), make(map[string]string)
		s.public = make(map[nameKey]bool)
		s.globs, s.ownGlobs = make(map[nameKey]kept), make(map[nameKey]kept)
		s.readUses(src)
		for i := uint(0); i < s.node.NamedChildCount(); i++ {
			decl := s.node.NamedChild(i)
			if decl.Kind() == "foreign_mod_item" {
				s.declareForeign(decl.ChildByFieldName("body"), src)
				continue
			}
			name := decl.ChildByFieldName("name")
			if name == nil {
				continue
			}
			text := name.Utf8Text(src)
			body, module := decl.ChildByFieldName("body"), modulePath(text)
			if decl.Kind() != "mod_item" || body == nil || depth == maxModuleDepth ||
				!s.fits((len(s.path)+len("::")+len(module))*declarationsIn(body)) {
				s.declare(decl, text, src)
				continue
			}
			child := &scope{
				node: body, parent: s, path: joinRustPath(s.path, module),
				key: s.key + "::" + module, crate: s.crate, base: s.base + "::" + module,
			}
			if s.children[text] == nil {
				s.children[text] = child
			}
			s.publish(decl, text, typeNames)
			add(child, depth+1)
		}
		for i, l := range s.leaves {
			if l.glob {
				s.globLeaves = append(s.globLeaves, globLeaf{leaf: i, known: len(l.path) > 0 && s.knows(l.path[0])})
			}
		}
	}
	add(&scope{node: root, key: key, crate: crate, base: base, root: isRoot}, 0)
	return all
}

// declarationsIn returns the number of declarations in body, the body of a
// module, and in the blocks directly below it, such as an impl block.
func declarationsIn(body *tree_sitter.Node) int {
	total := int(body.NamedChildCount())
	for i := range body.NamedChildCount() {
		if block := body.NamedChild(i).ChildByFieldName("body"); block != nil && block.Kind() == "declaration_list" {
			total += int(block.NamedChildCount())
		}
	}
	return total
}

// fits reports whether the file of s has size bytes left for the text of
// its paths (maxPathText), and takes them.
func (s *scope) fits(size int) bool {
	file := s.file()
	if size > maxPathText-file.pathText {
		return false
	}
	file.pathText += size
	return true
}

// readUses reads the use declarations of s.
func (s *scope) readUses(src []byte) {
	leaves, complete := useLeaves(s.node, src, s.fits)
	s.leaves, s.partial = leaves, !complete
	s.imported, s.places = make(map[string][]int), make(map[leafKey]kept)
	s.open, s.reading = make(map[nameKey]bool), make(map[leafKey]bool)
	for _, self := range []bool{true, false} {
		for i, l := range s.leaves {
			if l.self != self || l.local == "" || l.local == "_" {
				continue
			}
			if !slices.ContainsFunc(s.imported[l.local], func(first int) bool {
				return s.leaves[first].self == self && s.leaves[first].startsWithLocal() == l.startsWithLocal()
			}) {
				s.imported[l.local] = append(s.imported[l.local], i)
			}
		}
	}
}

// startsWithLocal reports whether the path of l starts with the name that l
// gives, as in `use a` and `use a::a`.
func (l useLeaf) startsWithLocal() bool {
	return len(l.path) > 0 && l.path[0] == l.local
}

// publish notes that name, which decl gives in ns, has a visibility
// modifier.
func (s *scope) publish(decl *tree_sitter.Node, name string, ns namespace) {
	if rustVisibility(decl) == "public" {
		s.public[nameKey{name: name, ns: ns}] = true
	}
}

// declareForeign adds the declarations of body, the body of an extern block
// or nil. They have no node, and they hide a name that a glob gives.
func (s *scope) declareForeign(body *tree_sitter.Node, src []byte) {
	if body == nil {
		return
	}
	for i := range body.NamedChildCount() {
		decl := body.NamedChild(i)
		if name := decl.ChildByFieldName("name"); name != nil {
			s.declare(decl, name.Utf8Text(src), src)
		}
	}
}

// declare adds the name that decl gives, which is no inline module that
// has a scope. The first declaration of a module keeps the name.
func (s *scope) declare(decl *tree_sitter.Node, name string, src []byte) {
	module := func(name, path string) {
		if _, ok := s.modules[name]; !ok {
			s.modules[name] = path
		}
		s.publish(decl, name, typeNames)
	}
	switch decl.Kind() {
	case "mod_item":
		if decl.ChildByFieldName("body") != nil {
			module(name, "")
			return
		}
		module(name, joinRustPath(s.base, name))
	case "function_item", "function_signature_item", "const_item", "static_item":
		s.values[name] = true
		s.publish(decl, name, valueNames)
	case "struct_item":
		s.types[name] = true
		s.publish(decl, name, typeNames)
		if body := decl.ChildByFieldName("body"); body != nil && body.Kind() == "ordered_field_declaration_list" {
			s.values[name] = true
			s.publish(decl, name, valueNames)
		}
	case "enum_item", "union_item", "trait_item", "type_item":
		s.types[name] = true
		s.publish(decl, name, typeNames)
	case "extern_crate_declaration":
		local := name
		if alias := decl.ChildByFieldName("alias"); alias != nil {
			local = alias.Utf8Text(src)
		}
		if name == "self" {
			name = s.crate
		}
		if local != "_" {
			module(local, name)
		}
	}
}

// file returns the scope of the file that s is in.
func (s *scope) file() *scope {
	for s.parent != nil {
		s = s.parent
	}
	return s
}

// find returns the place that the path names stands for in s. The first
// name is read as crate, self or super, and else as a name of s. inUse
// marks the path of a use declaration of s.
func (s *scope) find(names []string, ns namespace, inUse bool) place {
	if len(names) == 0 || len(names) > maxPathNames {
		return place{kind: blockedPlace}
	}
	if len(names) > 1 && names[0] == "self" && names[1] == "super" {
		names = names[1:]
	}
	file, rest := s.file(), names[1:]
	switch names[0] {
	case "Self":
		return place{kind: blockedPlace}
	case "":
		// A path that starts with "::" starts with a crate, whatever the
		// file declares.
		if len(rest) == 0 {
			return place{kind: blockedPlace}
		}
		return s.pathTo("", rest)
	case "crate":
		if file.root {
			return file.below(file.crate, rest, ns, inUse)
		}
		return file.absolute(s.crate, rest, ns, inUse)
	case "self":
		return s.below(s.key, rest, ns, inUse)
	case "super":
		around, key := s, s.key
		for rest = names; len(rest) > 0 && rest[0] == "super"; rest = rest[1:] {
			parent, _, ok := strings.CutLast(key, "::")
			if !ok {
				return place{kind: blockedPlace}
			}
			key = parent
			if around != nil {
				around = around.parent
			}
		}
		if around != nil {
			return around.below(key, rest, ns, inUse)
		}
		return s.pathTo(key, rest)
	}
	first := s.name(names[0], namespaceOf(rest, ns), inUse)
	if first.kind == noPlace {
		return s.throughGlobs(names, ns, inUse, s.pathTo("", names))
	}
	return s.then(first, rest, ns, inUse)
}

// absolute returns the place of names below the module key, a full path.
// It reads the part below the file s in the scopes of s.
func (s *scope) absolute(key string, names []string, ns namespace, inUse bool) place {
	p := s.pathTo(key, names)
	switch rest, ok := strings.CutPrefix(p.path, s.key+"::"); {
	case p.path == s.key:
		return place{kind: modulePlace, scope: s}
	case ok:
		return s.below(s.key, strings.Split(rest, "::"), ns, inUse)
	}
	return p
}

// below returns the place of names in the module s, whose path is key. A
// name that s does not know is a declaration of another file with the key
// of s when s is a file, and of another copy of s when it is an inline
// module.
func (s *scope) below(key string, names []string, ns namespace, inUse bool) place {
	if len(names) == 0 {
		return place{kind: modulePlace, scope: s}
	}
	rest := names[1:]
	first := s.name(names[0], namespaceOf(rest, ns), false)
	if first.kind != noPlace {
		return s.then(first, rest, ns, inUse)
	}
	var missing place
	if s.parent != nil {
		missing = s.then(place{kind: itemPlace, scope: s, path: names[0]}, rest, ns, inUse)
	} else {
		missing = s.pathTo(key, names)
	}
	return s.throughGlobs(names, ns, inUse, missing)
}

// then returns the place of names below p. A declaration of the file holds
// no name that has a place.
func (s *scope) then(p place, names []string, ns namespace, inUse bool) place {
	if len(names) == 0 {
		return p
	}
	switch p.kind {
	case modulePlace:
		return p.scope.below(p.scope.key, names, ns, inUse)
	case pathPlace:
		return s.pathTo(p.path, names)
	}
	return place{kind: blockedPlace}
}

// namespaceOf returns the namespace of a name with the names rest after it
// in a path whose last name is in ns.
func namespaceOf(rest []string, ns namespace) namespace {
	if len(rest) > 0 {
		return typeNames
	}
	return ns
}

// pathTo returns the pathPlace of names below path, which can be "". A path
// past one of the limits (maxPathNames, maxPathText) gives a blockedPlace.
func (s *scope) pathTo(path string, names []string) place {
	if path == "" && len(names) == 1 {
		return place{kind: pathPlace, path: names[0]}
	}
	count := len(names)
	if path != "" {
		count += strings.Count(path, "::") + 1
		names = slices.Concat([]string{path}, names)
	}
	size := 0
	for _, name := range names {
		size += len("::") + len(name)
	}
	if count > maxPathNames || !s.fits(size) {
		return place{kind: blockedPlace}
	}
	return place{kind: pathPlace, path: strings.Join(names, "::")}
}

// name returns the place that name has in s: a declaration of s, a module,
// and then an import. inUse marks the first name of a use path of s. A
// `use a` or a `use a::a` gives no such name, because a path that starts
// with a means the module or the crate there. An import whose path leads
// back to the name gives nothing. In a partial scope, a name that nothing
// gives has a blockedPlace.
func (s *scope) name(name string, ns namespace, inUse bool) place {
	switch {
	case ns == valueNames:
		if s.values[name] {
			return place{kind: itemPlace, scope: s, path: name}
		}
	case s.types[name]:
		return place{kind: itemPlace, scope: s, path: name}
	case s.children[name] != nil:
		return place{kind: modulePlace, scope: s.children[name]}
	default:
		if path, ok := s.modules[name]; ok {
			if path == "" {
				return place{kind: blockedPlace}
			}
			return place{kind: pathPlace, path: path}
		}
	}
	key := nameKey{name: name, ns: ns}
	if s.open[key] {
		s.file().cuts++
		return place{}
	}
	s.open[key] = true
	defer delete(s.open, key)
	for _, i := range s.imported[name] {
		l := s.leaves[i]
		if l.self && ns == valueNames || inUse && l.startsWithLocal() {
			continue
		}
		return s.leafPlace(i, ns)
	}
	if s.partial {
		return place{kind: blockedPlace}
	}
	return place{}
}

// remember returns the result of lookup, which results keeps under key. A
// lookup inside another one has another result than the same lookup on its
// own when it ends early. So a result that is cut, or that would go past
// maxImportHops here, is not used inside another lookup: the place of a name
// does not depend on the names that the code uses before it.
func remember[K comparable](s *scope, results map[K]kept, key K, lookup func() place) place {
	file := s.file()
	if r, ok := results[key]; ok && (file.hops == 0 || !r.cut && file.hops+r.hops <= maxImportHops) {
		if r.cut {
			file.cuts++
		}
		file.deepest = max(file.deepest, file.hops+r.hops)
		return r.place
	}
	deepest, cuts := file.deepest, file.cuts
	file.deepest = file.hops
	p := lookup()
	if cut := file.cuts != cuts; !cut || file.hops == 0 {
		results[key] = kept{place: p, hops: file.deepest - file.hops, cut: cut}
	}
	file.deepest = max(deepest, file.deepest)
	return p
}

// leafPlace returns the place that leaf i of s gives in ns, and for a glob
// the module that it names, with a path that modulePath gives. A glob that
// leads back to itself gives the zero place, and a leaf past one of the
// limits (maxImportHops, maxLeafReads) a blockedPlace.
func (s *scope) leafPlace(i int, ns namespace) place {
	key := leafKey{leaf: i, ns: ns}
	return remember(s, s.places, key, func() place { return s.readLeaf(key) })
}

// readLeaf is leafPlace with no kept result for key itself.
func (s *scope) readLeaf(key leafKey) place {
	file := s.file()
	if file.leafReads++; file.leafReads > maxLeafReads {
		return place{kind: blockedPlace}
	}
	if file.hops == maxImportHops {
		file.cuts++
		return place{kind: blockedPlace}
	}
	if s.reading[key] {
		file.cuts++
		return place{}
	}
	s.reading[key] = true
	file.hops++
	file.deepest = max(file.deepest, file.hops)
	l := s.leaves[key.leaf]
	p := s.find(l.path, key.ns, true)
	file.hops--
	delete(s.reading, key)
	if l.glob && p.kind == pathPlace {
		p.path = modulePath(p.path)
	}
	return p
}

// throughGlobs returns the place of names, whose first name s does not know
// and a glob import of s can give. It is missing when no glob gives it.
//
// Pass 1 cannot know the names of a module of another file. So a name in
// code gets a globPlace, which pass 2 reads. The first name of a longer
// path, and each name in a use declaration, gets the declaration of a
// module of this file, or missing.
func (s *scope) throughGlobs(names []string, ns namespace, inUse bool, missing place) place {
	name, rest := names[0], names[1:]
	if inUse || len(rest) > 0 {
		p := s.ownGlobbed(name, namespaceOf(rest, ns))
		if p.kind == noPlace {
			return missing
		}
		return s.then(p, rest, ns, inUse)
	}
	p := s.globbed(name, ns)
	switch {
	case p.kind == noPlace:
		return missing
	case p.kind == globPlace && p.path == "":
		text, ok := s.textOf(missing)
		if !ok {
			return place{kind: blockedPlace}
		}
		p.path = text
		if s.parent != nil && missing.unknown() {
			p.path = "::" + p.path
		}
	}
	return p
}

// globbed returns what the globs of s give for name: the one declaration of
// the modules of this file, a globPlace when a glob names a module of
// another file, a blockedPlace for two declarations, or the zero place.
func (s *scope) globbed(name string, ns namespace) place {
	return remember(s, s.globs, nameKey{name: name, ns: ns}, func() place { return s.fromGlobs(name, ns) })
}

// fromGlobs is globbed with no kept result for name itself.
func (s *scope) fromGlobs(name string, ns namespace) place {
	own, modules, ok := s.readGlobs(name, ns, false)
	ownText := ""
	if ok && len(own) == 1 && len(modules) > 0 {
		ownText, ok = s.textOf(own[0])
	}
	var p place
	switch {
	case !ok, len(own) > 1:
		p.kind = blockedPlace
	case len(own) == 1 && (len(modules) == 0 || own[0].kind == modulePlace || own[0].kind == blockedPlace):
		p = own[0]
	case len(modules) > 0:
		p = place{kind: globPlace, glob: &globNames{ns: ns}}
		if len(own) == 1 {
			p.path = ownText
			p.glob.paths = append(p.glob.paths, goextract.GlobPath{Path: p.path})
		}
		for _, module := range modules {
			// A module sees the private names of the modules around it.
			p.glob.paths = append(p.glob.paths, goextract.GlobPath{
				Path: module + "::" + name, Public: !strings.HasPrefix(s.file().key, module+"::"),
			})
		}
	}
	return p
}

// ownGlobbed is globbed for a name in a path that leads to a module. It
// takes a declaration of a module of this file only.
func (s *scope) ownGlobbed(name string, ns namespace) place {
	return remember(s, s.ownGlobs, nameKey{name: name, ns: ns}, func() place {
		own, _, ok := s.readGlobs(name, ns, true)
		switch {
		case !ok, len(own) > 1:
			return place{kind: blockedPlace}
		case len(own) == 1:
			return own[0]
		}
		return place{}
	})
}

// knows reports whether s has a place for name, the first name of a path,
// with no glob.
func (s *scope) knows(name string) bool {
	_, isModule := s.modules[name]
	return name == "" || !isType(name) || isModule || s.types[name] || s.children[name] != nil || len(s.imported[name]) > 0
}

// readGlobs reads the globs of s, and those of each module of this file
// that they name and that does not give name. own holds the declarations
// and the imports that these modules give for name, and modules the paths
// of the modules of other files. The read ends at the second declaration.
// ok is false past one of the limits: a glob that has no place can give any
// name.
//
// With ownOnly, modules is empty. The read then takes only the globs whose
// first name needs no other glob, so that the lookup of the path of one
// glob does not go through every other one.
func (s *scope) readGlobs(name string, ns namespace, ownOnly bool) (own []place, modules []string, ok bool) {
	queue, seen := []*scope{s}, map[*scope]bool{s: true}
	seenPaths := map[string]bool{}
	file := s.file()
	for next := 0; next < len(queue); next++ {
		around := queue[next]
		for _, l := range around.globLeaves {
			if file.globReads++; file.globReads > maxGlobReads {
				return own, modules, false
			}
			if ownOnly && !l.known {
				continue
			}
			switch g := around.leafPlace(l.leaf, typeNames); g.kind {
			case blockedPlace:
				return own, modules, false
			case pathPlace:
				if ownOnly {
					continue
				}
				if !s.fits(len(g.path) + len("::") + len(name)) {
					return own, modules, false
				}
				if !seenPaths[g.path] {
					seenPaths[g.path] = true
					modules = append(modules, g.path)
				}
			case modulePlace:
				if seen[g.scope] {
					continue
				}
				seen[g.scope] = true
				p, hidden := g.scope.seenFrom(s, name, ns)
				switch {
				case hidden:
				case p.kind == noPlace, ns == valueNames && p.unknown():
					// A path of one name is a crate, which is no value.
					queue = append(queue, g.scope)
				case !slices.Contains(own, p):
					if own = append(own, p); len(own) > 1 {
						return own, modules, true
					}
				}
			}
		}
	}
	return own, modules, true
}

// seenFrom returns the place that name has in s for a glob in the module
// from. hidden reports that s declares the name with no visibility modifier
// and that from is not inside s.
func (s *scope) seenFrom(from *scope, name string, ns namespace) (p place, hidden bool) {
	_, isModule := s.modules[name]
	declared := s.types[name] || s.children[name] != nil || isModule
	if ns == valueNames {
		declared = s.values[name]
	}
	if declared && !s.public[nameKey{name: name, ns: ns}] && !from.inside(s) {
		return place{}, true
	}
	return s.name(name, ns, false), false
}

// inside reports whether s is the module other or a module in it.
func (s *scope) inside(other *scope) bool {
	for ; s != nil; s = s.parent {
		if s == other {
			return true
		}
	}
	return false
}

// text returns p as pass 2 reads it: the name of a declaration of the file
// scope, the path of one of an inline module after goextract.OwnModule, or
// the full path. It is "" for a module and for a name with no path. A
// globPlace has no text of its own (extractor.text).
func (p place) text() string {
	switch p.kind {
	case itemPlace:
		if p.scope.parent == nil {
			return p.path
		}
		return goextract.OwnModule + p.scope.path + "::" + p.path
	case pathPlace:
		return itemPath(p.path)
	}
	return ""
}

// textOf returns the text of p and takes its size from what the file of s
// has left (maxPathText). It reports false when the text does not fit.
// Only textOf calls place.text, because a text repeats the path of a module.
func (s *scope) textOf(p place) (string, bool) {
	size := len(p.path)
	if p.kind == itemPlace {
		size += len(p.scope.path)
	}
	if !s.fits(size) {
		return "", false
	}
	return p.text(), true
}

// noCrate returns p for a name that can name no crate, because it is a
// function or a whole type. When p is one name that an inline module does
// not know, it has no path. In the file scope, it stays a bare name.
func (ex *extractor) noCrate(p place) place {
	if ex.scope.parent == nil {
		return p
	}
	switch {
	case p.unknown():
		return place{kind: blockedPlace}
	case p.kind == globPlace && strings.HasPrefix(p.path, "::"):
		p.path = ""
	}
	return p
}

// text returns p as pass 2 reads it, and "" when the file has no room left
// for it (maxPathText). A globPlace gets an entry in GlobNames, and its
// text is the alias of the entry.
func (ex *extractor) text(p place) string {
	if p.kind != globPlace {
		text, _ := ex.scope.textOf(p)
		return text
	}
	use := globUse{names: p.glob, missing: p.path}
	alias, ok := ex.globAliases[use]
	if !ok {
		alias = goextract.GlobAlias(len(ex.globAliases))
		ex.globAliases[use] = alias
		ex.result.GlobNames[alias] = goextract.GlobName{Paths: p.glob.paths, Type: p.glob.ns == typeNames, Else: p.path}
	}
	return alias
}

// isGlobAlias reports whether path, a result of text, is the alias of an
// entry of GlobNames.
func (ex *extractor) isGlobAlias(path string) bool {
	_, ok := ex.result.GlobNames[path]
	return ok
}

// unknown reports whether p is a path of one name: a crate, or a name that
// the scope does not know.
func (p place) unknown() bool {
	return p.kind == pathPlace && !strings.Contains(p.path, "::")
}
