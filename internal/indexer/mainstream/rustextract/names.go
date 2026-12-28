package rustextract

import (
	"path"
	"slices"
	"strings"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
)

// useLeaf is one name that a use declaration gives, or a glob.
type useLeaf struct {
	// written is the path as the source writes it, with the paths of the
	// lists around it.
	written string
	// path holds the names of the path. The path of a `self` in a list is
	// the path of the list. The first name is "" for a path that starts
	// with "::".
	path []string
	// local is the name that the file gives to the path, "_" for `as _`,
	// and "" for a glob.
	local string
	// self marks a `self` in a list, which gives a module or a type and
	// never a function.
	self      bool
	line, col int32
}

// useLeaves returns the leaves of the use declarations at the top level
// of root, in source order.
func useLeaves(root *tree_sitter.Node, src []byte) []useLeaf {
	var out []useLeaf
	for i := uint(0); i < root.NamedChildCount(); i++ {
		decl := root.NamedChild(i)
		if decl.Kind() == "use_declaration" {
			out = append(out, leavesOf(decl, src)...)
		}
	}
	return out
}

// leavesOf returns the leaves of one use declaration, which can hold
// lists inside lists.
func leavesOf(decl *tree_sitter.Node, src []byte) []useLeaf {
	arg := decl.ChildByFieldName("argument")
	if arg == nil {
		return nil
	}
	pos := decl.StartPosition()
	var out []useLeaf
	add := func(l useLeaf) {
		if l.written == "" {
			return
		}
		l.line, l.col = int32(pos.Row)+1, int32(pos.Column)
		out = append(out, l)
	}
	var walk func(written string, prefix []string, n *tree_sitter.Node)
	walk = func(written string, prefix []string, n *tree_sitter.Node) {
		// under returns the path of c below the lists around it.
		under := func(c *tree_sitter.Node) useLeaf {
			text := c.Utf8Text(src)
			l := useLeaf{written: joinRustPath(written, text)}
			if c.Kind() == "self" && len(prefix) > 0 {
				l.path, l.self = prefix, true
			} else if names := pathNames(c, src); names != nil {
				l.path = slices.Concat(prefix, names)
			}
			if len(l.path) > 0 {
				l.local = l.path[len(l.path)-1]
			}
			return l
		}
		switch n.Kind() {
		case "identifier", "crate", "self", "super", "metavariable", "scoped_identifier":
			add(under(n))
		case "use_as_clause":
			p, alias := n.ChildByFieldName("path"), n.ChildByFieldName("alias")
			if p == nil {
				return
			}
			l := under(p)
			if alias != nil {
				l.local = alias.Utf8Text(src)
			}
			add(l)
		case "use_wildcard":
			l := useLeaf{written: written}
			for i := uint(0); i < n.NamedChildCount(); i++ {
				l.written = joinRustPath(written, n.NamedChild(i).Utf8Text(src))
			}
			add(l)
		case "use_list":
			for i := uint(0); i < n.NamedChildCount(); i++ {
				walk(written, prefix, n.NamedChild(i))
			}
		case "scoped_use_list":
			if p := n.ChildByFieldName("path"); p != nil {
				l := under(p)
				written, prefix = l.written, l.path
			} else if len(prefix) == 0 {
				// `use ::{a::b}`: each path of the list starts with a crate.
				written, prefix = "::", []string{""}
			}
			if list := n.ChildByFieldName("list"); list != nil {
				walk(written, prefix, list)
			}
		}
	}
	walk("", nil, arg)
	return out
}

// joinRustPath joins two parts of a path. The prefix "::" starts a path at
// the crates.
func joinRustPath(prefix, seg string) string {
	if prefix == "" || prefix == "::" {
		return prefix + seg
	}
	return prefix + "::" + seg
}

// pathNames returns the names of the path that n is, or nil when n holds
// anything but names, such as type arguments. The first name is "" for a
// path that starts with "::". A path nests to the left, so the walk needs
// no recursion.
func pathNames(n *tree_sitter.Node, src []byte) []string {
	// names is in reverse order until the end of the walk.
	var names []string
	for n.Kind() == "scoped_identifier" || n.Kind() == "scoped_type_identifier" {
		name := n.ChildByFieldName("name")
		if name == nil {
			return nil
		}
		names = append(names, name.Utf8Text(src))
		if n = n.ChildByFieldName("path"); n == nil {
			names = append(names, "")
			slices.Reverse(names)
			return names
		}
	}
	switch n.Kind() {
	case "identifier", "type_identifier", "crate", "self", "super":
		names = append(names, n.Utf8Text(src))
		slices.Reverse(names)
		return names
	}
	return nil
}

// TargetDirs are the directories of a package in which Cargo finds the
// binaries, tests, benches and examples that no manifest declares. The
// crate key of such a directory is the name of the library, "/" and the
// directory.
var TargetDirs = []string{"src/bin", "tests", "benches", "examples"}

// nameTable holds the names that the declarations at the top level of a
// file give, each with the full path that it stands for: a crate, and then
// modules and an item, with "::" between them. Rust has one namespace for
// modules and types and one for functions, so a name has two slots.
type nameTable struct {
	// key is the module key of the file.
	key string
	// crate is the path that `crate` names in the file, and base the path
	// that the child modules of the file have below them. base is key,
	// but for a root file with no key of its own (rootPaths).
	crate, base string
	// root marks a root file of a crate. There `crate` and `self` name the
	// file, so a declaration of it comes first.
	root bool
	// modules holds the module slots. The path "" marks a name with no
	// full path, such as the name of an inline module.
	modules map[string]string
	// leaves holds the leaf slots: a type, a function or a module.
	leaves map[string]string
	// types and values are the names of the types, and of the functions,
	// tuple structs, constants and statics, that the file declares. Each
	// hides an import of its name: the compiler takes both only when the
	// import gives another kind of name, such as a macro.
	types, values map[string]bool
}

// rootPaths returns the fields crate, base and root of the file relPath
// with the module key key. The key of a root file is that of its crate. A
// file of TargetDirs is the exception: `tests/a.rs` and `tests/a/main.rs`
// are root files, but their keys do not say so, because another root file
// can hold `tests/a.rs` as its module.
func rootPaths(key, relPath string) (crate, base string, root bool) {
	crate, module, nested := strings.Cut(key, "::")
	if !nested {
		return key, key, true
	}
	if _, dir, _ := strings.Cut(crate, "/"); !slices.Contains(TargetDirs, dir) {
		return crate, key, false
	}
	file := path.Base(relPath)
	name, rest, deep := strings.Cut(module, "::")
	switch {
	case !deep && file != "mod.rs":
		return crate, crate, true
	case rest == "main" && file == "main.rs":
		dir := joinRustPath(crate, name)
		return dir, dir, true
	}
	return crate, key, false
}

// newNameTable returns the names of the file relPath with the module key
// key. The first declaration that fills a slot keeps it. A use path can
// start with a name that a mod or an extern crate declaration gives,
// wherever that is in the file, so those go first. No glob and no `as _`
// gives a name. A leaf whose path has no full form, as one through an
// inline module, blocks its name, so that no crate of that name takes its
// place.
func newNameTable(key, relPath string, root *tree_sitter.Node, src []byte, leaves []useLeaf) nameTable {
	t := nameTable{
		key: key, modules: make(map[string]string), leaves: make(map[string]string),
		types: make(map[string]bool), values: make(map[string]bool),
	}
	t.crate, t.base, t.root = rootPaths(key, relPath)
	fill := func(slots map[string]string, name, path string) {
		if _, filled := slots[name]; !filled {
			slots[name] = path
		}
	}
	for i := uint(0); i < root.NamedChildCount(); i++ {
		decl := root.NamedChild(i)
		name := decl.ChildByFieldName("name")
		if name == nil {
			continue
		}
		text := name.Utf8Text(src)
		switch decl.Kind() {
		case "mod_item":
			path := ""
			if decl.ChildByFieldName("body") == nil {
				path = joinRustPath(t.base, text)
			}
			fill(t.modules, text, path)
		case "function_item", "const_item", "static_item":
			t.values[text] = true
		case "struct_item":
			t.types[text] = true
			if body := decl.ChildByFieldName("body"); body != nil && body.Kind() == "ordered_field_declaration_list" {
				t.values[text] = true
			}
		case "enum_item", "union_item", "trait_item", "type_item":
			t.types[text] = true
		case "extern_crate_declaration":
			local := text
			if alias := decl.ChildByFieldName("alias"); alias != nil {
				local = alias.Utf8Text(src)
			}
			if text == "self" {
				text = t.crate
			}
			if local != "_" {
				fill(t.modules, local, text)
			}
		}
	}
	// imported holds the path of each leaf that a use path can start with.
	// `use a` and `use a::a` are no such leaves: a path that starts with a
	// means the module or the crate.
	imported := make(map[string][]string)
	for _, l := range leaves {
		if _, ok := imported[l.local]; !ok && !l.self && l.local != "" && l.local != "_" && len(l.path) > 0 && l.path[0] != l.local {
			imported[l.local] = l.path
		}
	}
	// through returns the full path of the use path names. A first name
	// that another leaf gives stands for the path of that leaf. A chain of
	// such leaves has no full path.
	through := func(names []string) (string, bool) {
		if len(names) == 0 {
			return "", false
		}
		first := names[0]
		if _, isModule := t.modules[first]; !isModule && !t.types[first] && imported[first] != nil {
			names = slices.Concat(imported[first], names[1:])
			if first = names[0]; imported[first] != nil {
				return "", false
			}
		}
		return t.full(names, false)
	}
	for _, self := range []bool{true, false} {
		for _, l := range leaves {
			if l.self != self || l.local == "" || l.local == "_" {
				continue
			}
			path, ok := through(l.path)
			switch {
			case !ok:
				fill(t.modules, l.local, "")
			case self:
				fill(t.modules, l.local, path)
			default:
				fill(t.leaves, l.local, path)
			}
		}
	}
	return t
}

// full returns the full path that names stands for in the file, and false
// when it has none. The first name is read as crate, self or super, then
// in the module slots, then, with withLeaves, in the leaf slots, and is
// else the name of a crate. A type of the file comes before both slots.
// With withLeaves, its path has no module, also after `self`, or after
// `crate` in a root file: two root files can have one module key.
func (t nameTable) full(names []string, withLeaves bool) (string, bool) {
	if len(names) == 0 {
		return "", false
	}
	first, rest := names[0], names[1:]
	if withLeaves && len(rest) > 0 && t.types[rest[0]] && t.namesFile(first) {
		return strings.Join(rest, "::"), true
	}
	path := first
	switch first {
	case "crate":
		path = t.crate
		if t.root && len(rest) == 1 && (t.types[rest[0]] || t.values[rest[0]]) {
			path = t.key
		}
	case "self":
		path = t.key
		if len(rest) > 0 && t.modules[rest[0]] == joinRustPath(t.base, rest[0]) {
			path = t.base
		}
	case "super":
		path, rest = t.key, names
	case "Self":
		return "", false
	case "":
		// A path that starts with "::" starts with a crate, whatever the
		// file declares.
		if len(rest) == 0 {
			return "", false
		}
		path, rest = rest[0], rest[1:]
	default:
		if t.types[first] {
			break
		}
		if module, ok := t.modules[first]; ok {
			path = module
		} else if leaf, ok := t.leaves[first]; ok && withLeaves {
			path = leaf
		}
		if path == "" {
			return "", false
		}
	}
	for len(rest) > 0 && rest[0] == "super" {
		parent, _, ok := strings.CutLast(path, "::")
		if !ok {
			return "", false
		}
		path, rest = parent, rest[1:]
	}
	if len(rest) > 0 {
		path += "::" + strings.Join(rest, "::")
	}
	return path, true
}

// namesFile reports whether name, the first name of a path, names the
// module of the file itself.
func (t nameTable) namesFile(name string) bool {
	return name == "self" || name == "crate" && t.root
}

// bodyNames are the names that a function body gives, or the arguments of
// a macro. They hide the names of the file in the whole function, or in
// all of the arguments, because the extractor does not follow blocks. A
// nil bodyNames holds no name.
type bodyNames struct {
	// parent holds the names around the arguments of a macro. It is nil
	// for a function body, and for a macro at the top level of a file.
	parent *bodyNames
	// values are the names that a pattern binds, and the names of nested
	// functions. They hide an imported function, and no module. A function
	// that the file declares stays the target of its name.
	values map[string]bool
	// items are the names of the imports, the types and the modules of the
	// body. They hide both slots.
	items map[string]bool
}

// newBodyNames returns an empty set of names whose lookups fall back to
// parent. parent can be nil.
func newBodyNames(parent *bodyNames) *bodyNames {
	return &bodyNames{parent: parent, values: make(map[string]bool), items: make(map[string]bool)}
}

// hasValue reports whether name is one of the values of b or of a parent.
func (b *bodyNames) hasValue(name string) bool {
	for ; b != nil; b = b.parent {
		if b.values[name] {
			return true
		}
	}
	return false
}

// hasItem reports whether name is one of the items of b or of a parent.
func (b *bodyNames) hasItem(name string) bool {
	for ; b != nil; b = b.parent {
		if b.items[name] {
			return true
		}
	}
	return false
}

// add adds the names that the code at root and below it gives. The
// parameters of a function count, and so do the names of nested functions
// and closures. The name of a function item that is root itself does not.
func (b *bodyNames) add(root *tree_sitter.Node, src []byte) {
	walkDescendants(root, func(n *tree_sitter.Node) bool {
		switch n.Kind() {
		case "parameter", "let_declaration", "let_condition", "for_expression":
			bindPattern(n.ChildByFieldName("pattern"), src, b.values)
		case "match_pattern":
			guard := n.ChildByFieldName("condition")
			if n.NamedChildCount() > 0 && (guard == nil || n.NamedChild(0).Id() != guard.Id()) {
				bindPattern(n.NamedChild(0), src, b.values)
			}
		case "closure_parameters":
			for i := uint(0); i < n.NamedChildCount(); i++ {
				if p := n.NamedChild(i); p.Kind() != "parameter" {
					bindPattern(p, src, b.values)
				}
			}
		case "function_item":
			if name := n.ChildByFieldName("name"); name != nil && n.Id() != root.Id() {
				b.values[name.Utf8Text(src)] = true
			}
		case "struct_item", "enum_item", "union_item", "trait_item", "type_item", "mod_item":
			if name := n.ChildByFieldName("name"); name != nil {
				b.items[name.Utf8Text(src)] = true
			}
		case "extern_crate_declaration":
			local := n.ChildByFieldName("alias")
			if local == nil {
				local = n.ChildByFieldName("name")
			}
			if local != nil {
				b.items[local.Utf8Text(src)] = true
			}
		case "use_declaration":
			for _, l := range leavesOf(n, src) {
				if l.local != "" {
					b.items[l.local] = true
				}
			}
			return false
		}
		return true
	})
}

// bindPattern adds each name that the pattern n binds to names. The name
// of the type in a pattern is no such name.
func bindPattern(n *tree_sitter.Node, src []byte, names map[string]bool) {
	if n == nil {
		return
	}
	walkDescendants(n, func(c *tree_sitter.Node) bool {
		switch c.Kind() {
		case "identifier", "shorthand_field_identifier":
			names[c.Utf8Text(src)] = true
		case "scoped_identifier", "scoped_type_identifier", "generic_type", "generic_pattern", "const_block", "macro_invocation", "closure_expression":
			return false
		case "tuple_struct_pattern":
			typ := c.ChildByFieldName("type")
			for i := uint(0); i < c.NamedChildCount(); i++ {
				if p := c.NamedChild(i); typ == nil || p.Id() != typ.Id() {
					bindPattern(p, src, names)
				}
			}
			return false
		}
		return true
	})
}

// pathIn returns the full path that n names inside the function under
// extraction, and false when it has none: a name of the body hides the
// first name, or n is no plain path. onlyModule reports a path of crate,
// self and super alone, which never names a type.
func (ex *extractor) pathIn(n *tree_sitter.Node) (path string, onlyModule, ok bool) {
	names := pathNames(n, ex.src)
	if len(names) == 0 || ex.body.hasItem(names[0]) {
		return "", false, false
	}
	path, ok = ex.names.full(names, true)
	onlyModule = !slices.ContainsFunc(names, func(name string) bool {
		return name != "crate" && name != "self" && name != "super"
	})
	return itemPath(path), onlyModule, ok
}

// modulePath returns path, the path of a module, with no `r#` before a
// name: the name of a file has none, so no module key has one.
func modulePath(path string) string {
	return strings.ReplaceAll(path, "r#", "")
}

// itemPath returns path with its module as modulePath gives it. The last
// name stays as written, because it can name a declaration, and the node
// of `struct r#type` has the name `r#type`.
func itemPath(path string) string {
	module, item, ok := strings.CutLast(path, "::")
	if !ok {
		return path
	}
	return modulePath(module) + "::" + item
}

// ownTypeName returns the name of the type that path, a full path or one
// name, names in the file under extraction, and false when path names a
// type of another module.
func (ex *extractor) ownTypeName(path string) (string, bool) {
	module, name, ok := strings.CutLast(path, "::")
	if !ok {
		return path, true
	}
	return name, module == ex.names.key
}

// moduleAlias makes module, a full path, an entry of the imports of the
// file with itself as its value, and returns it. So a reference can use
// the path as its alias.
func (ex *extractor) moduleAlias(module string) string {
	module = modulePath(module)
	ex.result.Imports[module] = module
	return module
}

// typeText returns the text of the type n with the full path of its name
// in place of the written one: `&L<u8>` gives `&mylib::text::Line<u8>`
// after `use crate::text::Line as L`. It drops the lifetime of a
// reference, because it is no part of the type. A type of one name that
// the file does not import stays as written, and so does each form that is
// no path, such as a tuple. The result is "" for a path with no full form.
func (ex *extractor) typeText(n *tree_sitter.Node) string {
	if n == nil {
		return ""
	}
	switch n.Kind() {
	case "reference_type":
		inner := ex.typeText(n.ChildByFieldName("type"))
		if inner == "" {
			return ""
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if n.NamedChild(i).Kind() == "mutable_specifier" {
				return "&mut " + inner
			}
		}
		return "&" + inner
	case "generic_type", "generic_type_with_turbofish":
		inner := ex.typeText(n.ChildByFieldName("type"))
		args := n.ChildByFieldName("type_arguments")
		if inner == "" || args == nil {
			return inner
		}
		return inner + args.Utf8Text(ex.src)
	case "type_identifier", "scoped_type_identifier", "scoped_identifier":
		if text := n.Utf8Text(ex.src); text == "Self" {
			return text
		}
		path, _, _ := ex.pathIn(n)
		return path
	}
	return n.Utf8Text(ex.src)
}
