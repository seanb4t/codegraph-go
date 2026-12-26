package rustextract

import (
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
			}
			if list := n.ChildByFieldName("list"); list != nil {
				walk(written, prefix, list)
			}
		}
	}
	walk("", nil, arg)
	return out
}

func joinRustPath(prefix, seg string) string {
	if prefix == "" {
		return seg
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

// nameTable holds the names that the declarations at the top level of a
// file give, each with the full path that it stands for: a crate, and then
// modules and an item, with "::" between them. Rust has one namespace for
// modules and types and one for functions, so a name has two slots.
type nameTable struct {
	// key is the module key of the file.
	key string
	// modules holds the module slots. The path "" marks a name that an
	// inline module gives: no full path starts with it.
	modules map[string]string
	// leaves holds the leaf slots: a type, a function or a module.
	leaves map[string]string
}

// newNameTable returns the names of the file with the module key key. The
// first declaration that fills a slot keeps it. A use path can start with
// a name that a mod or an extern crate declaration gives, wherever that
// is in the file, so those go first. No glob and no `as _` gives a name.
// A leaf whose path has no full form, as one through an inline module,
// blocks its name, so that no crate of that name takes its place.
func newNameTable(key string, root *tree_sitter.Node, src []byte, leaves []useLeaf) nameTable {
	t := nameTable{key: key, modules: make(map[string]string), leaves: make(map[string]string)}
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
				path = joinRustPath(key, text)
			}
			fill(t.modules, text, path)
		case "extern_crate_declaration":
			local := text
			if alias := decl.ChildByFieldName("alias"); alias != nil {
				local = alias.Utf8Text(src)
			}
			if text == "self" {
				text, _, _ = strings.Cut(key, "::")
			}
			if local != "_" {
				fill(t.modules, local, text)
			}
		}
	}
	for _, self := range []bool{true, false} {
		for _, l := range leaves {
			if l.self != self || l.local == "" || l.local == "_" {
				continue
			}
			path, ok := t.full(l.path, false)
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
// else the name of a crate.
func (t nameTable) full(names []string, withLeaves bool) (string, bool) {
	if len(names) == 0 {
		return "", false
	}
	first, rest := names[0], names[1:]
	path := first
	switch first {
	case "crate":
		path, _, _ = strings.Cut(t.key, "::")
	case "self":
		path = t.key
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

// bodyNames are the names that a function body gives. They hide the names
// of the file in the whole function, because the extractor does not
// follow blocks.
type bodyNames struct {
	// values are the names that a pattern binds, and the names of nested
	// functions. They hide a function of the file, and no module.
	values map[string]bool
	// items are the names of the imports, the types and the modules of the
	// body. They hide both slots.
	items map[string]bool
}

// bodyNamesOf returns the names that the function item decl gives inside
// it. The parameters count, and so do the names of nested functions and
// closures.
func bodyNamesOf(decl *tree_sitter.Node, src []byte) bodyNames {
	b := bodyNames{values: make(map[string]bool), items: make(map[string]bool)}
	walkDescendants(decl, func(n *tree_sitter.Node) bool {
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
			if name := n.ChildByFieldName("name"); name != nil && n.Id() != decl.Id() {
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
	return b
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
	if len(names) == 0 || ex.body.items[names[0]] {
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
// after `use crate::text::Line as L`. It drops a lifetime, because it is
// no part of the type. A type of one name that the file does not import
// stays as written, and so does each form that is no path, such as a
// tuple. The result is "" for a path with no full form.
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
