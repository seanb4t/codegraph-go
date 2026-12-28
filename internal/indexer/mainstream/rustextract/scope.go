package rustextract

import (
	"slices"
	"strings"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// maxModuleDepth is the number of inline modules inside each other that
// the extractor reads. The time to read a declaration grows with the
// square of its depth, so a deeper module is skipped.
const maxModuleDepth = 64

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
	// children holds the inline modules. Of two with one name, the first
	// counts.
	children map[string]*scope
	// modules maps the module files and the crates that the module
	// declares to their full paths. The path "" marks an inline module
	// below the depth limit.
	modules map[string]string

	// leaves are the leaves of the use declarations of the module, and
	// imported maps a local name to its leaves. A `self` in a list comes
	// first there, because it gives a module.
	leaves   []useLeaf
	imported map[string][]int
	// places holds the place that a leaf gives in each namespace, and open
	// the imported names whose lookup has not ended.
	places map[leafKey]place
	open   map[nameKey]bool

	// typeIDs maps each type to the node of its first declaration, and
	// fields each struct to the environment of its fields.
	typeIDs map[string]string
	fields  map[string]*goextract.TypeEnv
}

// namespace is one of the two namespaces of Rust that a name can be in.
type namespace int

const (
	// typeNames holds the modules, the crates and the types.
	typeNames namespace = iota
	// valueNames holds the functions, the constants and the statics.
	valueNames
)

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
	path string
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
	// pathPlace is a path to another file. With no "::", it is a name
	// that the scope does not know: a crate, or in the file scope a name
	// that no declaration of the file gives.
	pathPlace
)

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
		s.readUses(src)
		for i := uint(0); i < s.node.NamedChildCount(); i++ {
			decl := s.node.NamedChild(i)
			name := decl.ChildByFieldName("name")
			if name == nil {
				continue
			}
			text := name.Utf8Text(src)
			body := decl.ChildByFieldName("body")
			if decl.Kind() != "mod_item" || body == nil || depth == maxModuleDepth {
				s.declare(decl, text, src)
				continue
			}
			module := modulePath(text)
			child := &scope{
				node: body, parent: s, path: joinRustPath(s.path, module),
				key: s.key + "::" + module, crate: s.crate, base: s.base + "::" + module,
			}
			if s.children[text] == nil {
				s.children[text] = child
			}
			add(child, depth+1)
		}
	}
	add(&scope{node: root, key: key, crate: crate, base: base, root: isRoot}, 0)
	return all
}

// readUses reads the use declarations of s.
func (s *scope) readUses(src []byte) {
	s.leaves = useLeaves(s.node, src)
	s.imported, s.places, s.open = make(map[string][]int), make(map[leafKey]place), make(map[nameKey]bool)
	for _, self := range []bool{true, false} {
		for i, l := range s.leaves {
			if l.self == self && l.local != "" && l.local != "_" {
				s.imported[l.local] = append(s.imported[l.local], i)
			}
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
	}
	switch decl.Kind() {
	case "mod_item":
		if decl.ChildByFieldName("body") != nil {
			module(name, "")
			return
		}
		module(name, joinRustPath(s.base, name))
	case "function_item", "const_item", "static_item":
		s.values[name] = true
	case "struct_item":
		s.types[name] = true
		if body := decl.ChildByFieldName("body"); body != nil && body.Kind() == "ordered_field_declaration_list" {
			s.values[name] = true
		}
	case "enum_item", "union_item", "trait_item", "type_item":
		s.types[name] = true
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
	if len(names) == 0 {
		return place{kind: blockedPlace}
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
		return place{kind: pathPlace, path: strings.Join(rest, "::")}
	case "crate":
		if file.root {
			return file.below(file.crate, rest, ns)
		}
		return file.absolute(s.crate, rest, ns)
	case "self":
		return s.below(s.key, rest, ns)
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
			return around.below(key, rest, ns)
		}
		return place{kind: pathPlace, path: joinNames(key, rest)}
	}
	first := s.name(names[0], namespaceOf(rest, ns), inUse)
	if first.kind == noPlace {
		return place{kind: pathPlace, path: strings.Join(names, "::")}
	}
	return first.then(rest, ns)
}

// absolute returns the place of names below the module key, a full path.
// It reads the part below the file s in the scopes of s.
func (s *scope) absolute(key string, names []string, ns namespace) place {
	path := joinNames(key, names)
	switch rest, ok := strings.CutPrefix(path, s.key+"::"); {
	case path == s.key:
		return place{kind: modulePlace, scope: s}
	case ok:
		return s.below(s.key, strings.Split(rest, "::"), ns)
	}
	return place{kind: pathPlace, path: path}
}

// below returns the place of names in the module s, whose path is key. A
// name that s does not know is a declaration of another file with the key
// of s when s is a file, and of another copy of s when it is an inline
// module.
func (s *scope) below(key string, names []string, ns namespace) place {
	if len(names) == 0 {
		return place{kind: modulePlace, scope: s}
	}
	rest := names[1:]
	first := s.name(names[0], namespaceOf(rest, ns), false)
	if first.kind == noPlace {
		if s.parent == nil {
			return place{kind: pathPlace, path: joinNames(key, names)}
		}
		first = place{kind: itemPlace, scope: s, path: names[0]}
	}
	return first.then(rest, ns)
}

// then returns the place of names below p. A declaration of the file holds
// no name that has a place.
func (p place) then(names []string, ns namespace) place {
	if len(names) == 0 {
		return p
	}
	switch p.kind {
	case modulePlace:
		return p.scope.below(p.scope.key, names, ns)
	case pathPlace:
		return place{kind: pathPlace, path: joinNames(p.path, names)}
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

func joinNames(path string, names []string) string {
	return strings.Join(slices.Insert(slices.Clone(names), 0, path), "::")
}

// name returns the place that name has in s: a declaration of s, a module,
// and then an import. inUse marks the first name of a use path of s. A
// `use a` or a `use a::a` gives no such name, because a path that starts
// with a means the module or the crate there. An import whose path leads
// back to the name gives nothing.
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
		return place{}
	}
	s.open[key] = true
	defer delete(s.open, key)
	for _, i := range s.imported[name] {
		l := s.leaves[i]
		if l.self && ns == valueNames || inUse && len(l.path) > 0 && l.path[0] == name {
			continue
		}
		return s.leafPlace(i, ns)
	}
	return place{}
}

// leafPlace returns the place that leaf i of s gives in ns.
func (s *scope) leafPlace(i int, ns namespace) place {
	key := leafKey{leaf: i, ns: ns}
	p, ok := s.places[key]
	if !ok {
		p = s.find(s.leaves[i].path, ns, true)
		s.places[key] = p
	}
	return p
}

// text returns p as pass 2 reads it: the name of a declaration of the file
// scope, the path of one of an inline module after goextract.OwnModule, or
// the full path. It is "" for a module and for a name with no path.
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

// unknown reports whether p is one name that no scope knows.
func (p place) unknown() bool {
	return p.kind == pathPlace && !strings.Contains(p.path, "::")
}
