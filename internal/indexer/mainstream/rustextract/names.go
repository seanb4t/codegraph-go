package rustextract

import (
	"path"
	"slices"
	"strings"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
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
	// glob marks a glob import. Its path is the module that it names.
	glob bool
	// self marks a `self` in a list, which gives a module or a type and
	// never a function.
	self      bool
	line, col int32
}

// useLeaves returns the leaves of the use declarations among the children
// of root, in source order. complete is false when a limit left one out
// (leavesOf).
func useLeaves(root *tree_sitter.Node, src []byte, fits func(size int) bool) (out []useLeaf, complete bool) {
	complete = true
	for i := uint(0); i < root.NamedChildCount(); i++ {
		decl := root.NamedChild(i)
		if decl.Kind() == "use_declaration" {
			leaves, all := leavesOf(decl, src, fits)
			out = append(out, leaves...)
			complete = complete && all
		}
	}
	return out, complete
}

// leavesOf returns the leaves of one use declaration, which can hold
// lists inside lists. It leaves out what is inside more than maxPathNames
// lists, and each path whose size fits refuses: each path in a list repeats
// the path before the list. complete is false when it left one out.
func leavesOf(decl *tree_sitter.Node, src []byte, fits func(size int) bool) (out []useLeaf, complete bool) {
	arg := decl.ChildByFieldName("argument")
	if arg == nil {
		return nil, true
	}
	complete = true
	pos := decl.StartPosition()
	add := func(l useLeaf) {
		if l.written == "" {
			return
		}
		l.line, l.col = int32(pos.Row)+1, int32(pos.Column)
		out = append(out, l)
	}
	// lists is the number of lists around n.
	var walk func(written string, prefix []string, n *tree_sitter.Node, lists int)
	walk = func(written string, prefix []string, n *tree_sitter.Node, lists int) {
		if lists > maxPathNames {
			complete = false
			return
		}
		// under returns the path of c below the lists around it, or the zero
		// leaf when the path does not fit.
		under := func(c *tree_sitter.Node) useLeaf {
			text := c.Utf8Text(src)
			if !fits(len(written) + len(text)) {
				complete = false
				return useLeaf{}
			}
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
			l := useLeaf{written: written, path: prefix, glob: true}
			for i := uint(0); i < n.NamedChildCount(); i++ {
				module := under(n.NamedChild(i))
				l.written, l.path = module.written, module.path
			}
			add(l)
		case "use_list":
			for i := uint(0); i < n.NamedChildCount(); i++ {
				walk(written, prefix, n.NamedChild(i), lists+1)
			}
		case "scoped_use_list":
			if p := n.ChildByFieldName("path"); p != nil {
				l := under(p)
				if l.written == "" {
					return
				}
				written, prefix = l.written, l.path
			} else if len(prefix) == 0 {
				// `use ::{a::b}`: each path of the list starts with a crate.
				written, prefix = "::", []string{""}
			}
			if list := n.ChildByFieldName("list"); list != nil {
				walk(written, prefix, list, lists)
			}
		}
	}
	walk("", nil, arg, 0)
	return out, complete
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

// rootPaths returns the fields crate, base and root of the scope of the
// file relPath with the module key key. The key of a root file is that of its crate. A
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

// bodyNames are the names that a function body gives, or the arguments of
// a macro. They hide the names of the file in the whole function, or in
// all of the arguments, because the extractor does not follow blocks. A
// nil bodyNames holds no name.
type bodyNames struct {
	// parent holds the names around the arguments of a macro. It is nil
	// for a function body, and for a macro at the top level of a module.
	parent *bodyNames
	// values are the names that a pattern binds, and the names of nested
	// functions. They hide an imported function, and no module. A function
	// that the module under extraction declares stays the target of its name.
	values map[string]bool
	// items are the names of the imports, the types, the modules and the type
	// parameters of the body. They hide a name of the module in both
	// namespaces.
	items map[string]bool
	// partial marks a body with an import that leavesOf left out. Each name
	// can be the one of that import, so each name counts as an item.
	partial bool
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

// hasItem reports whether name is, or can be, one of the items of b or of a
// parent.
func (b *bodyNames) hasItem(name string) bool {
	for ; b != nil; b = b.parent {
		if b.partial || b.items[name] {
			return true
		}
	}
	return false
}

// addTypeParameters adds the names of the type parameters of decl.
func (b *bodyNames) addTypeParameters(decl *tree_sitter.Node, src []byte) {
	if params := decl.ChildByFieldName("type_parameters"); params != nil {
		b.add(params, src)
	}
}

// add adds the names that the code at root and below it gives. The
// parameters of a function count, and so do the names of nested functions
// and closures. The name of a function item that is root itself does not,
// and neither do the type parameters of a declaration: they are names of
// that declaration alone (addTypeParameters).
func (b *bodyNames) add(root *tree_sitter.Node, src []byte) {
	walkDescendants(root, func(n *tree_sitter.Node) bool {
		switch n.Kind() {
		case "type_parameters":
			return n.Id() == root.Id()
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
		case "struct_item", "enum_item", "union_item", "trait_item", "type_item", "mod_item", "type_parameter", "const_parameter":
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
			left := maxPathText
			leaves, complete := leavesOf(n, src, func(size int) bool { left -= size; return left >= 0 })
			b.partial = b.partial || !complete
			for _, l := range leaves {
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

// typePath returns the type or the trait that n names inside the function
// under extraction, as pass 2 reads it, and "" when it has no path: a name
// of the body hides the first name, or n is no plain path. An inline
// module that does not know a name has no type of that name.
func (ex *extractor) typePath(n *tree_sitter.Node) string {
	return ex.typeName(pathNames(n, ex.src))
}

// typeName is typePath for the names of a path.
func (ex *extractor) typeName(names []string) string {
	if len(names) == 0 || ex.body.hasItem(names[0]) {
		return ""
	}
	return ex.text(ex.noCrate(ex.scope.find(names, typeNames, false)))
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

// ownType returns the scope and the name of the type that path, a result
// of typePath, names in the file under extraction. The scope is nil when
// path names a type of another file.
func (ex *extractor) ownType(path string) (*scope, string) {
	module, name, ok := strings.CutLast(path, "::")
	if !ok {
		return ex.scopes[0], path
	}
	module, own := strings.CutPrefix(module, goextract.OwnModule)
	switch {
	case !own:
		return nil, name
	case ex.scope.path == module:
		return ex.scope, name
	}
	return ex.byPath[module], name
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
// reference, because it is no part of the type. In the file scope, a type
// of one name that the file does not import stays as written, and so does
// each form that is no path, such as a tuple. The result is "" for a name
// or a path that typePath cannot read.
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
		return ex.typePath(n)
	}
	return n.Utf8Text(ex.src)
}
