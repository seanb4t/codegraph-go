package tsextract

import (
	"cmp"
	"slices"
	"sort"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
)

// localNames holds each name that a scope inside the module declares,
// with the span of that scope: a parameter, a binding of a block or of a
// function, a function, a class or an enum that a block declares, and the
// name of a function or class expression. A name that the module itself declares
// is not in it. A name is in its scope from the start of the scope, also
// before its declaration.
type localNames struct {
	spans map[string][]localSpan
}

// localSpan is one scope that declares a name, from byte at to byte end.
// outer is the index of the nearest span of the same name around it, or
// -1 for none.
type localSpan struct {
	at, end uint32
	outer   int
}

// add records that the scope from at to end declares name.
func (l *localNames) add(name string, at, end uint32) {
	if name == "" || at >= end {
		return
	}
	l.spans[name] = append(l.spans[name], localSpan{at: at, end: end})
}

// seal orders the spans of each name and links each span to the one
// around it. The spans are scopes of one tree, so two of them are nested
// or apart.
func (l *localNames) seal() {
	for name, spans := range l.spans {
		slices.SortFunc(spans, func(a, b localSpan) int {
			return cmp.Or(cmp.Compare(a.at, b.at), cmp.Compare(b.end, a.end))
		})
		spans = slices.CompactFunc(spans, func(a, b localSpan) bool { return a.at == b.at && a.end == b.end })
		var open []int
		for i := range spans {
			for len(open) > 0 && spans[open[len(open)-1]].end <= spans[i].at {
				open = open[:len(open)-1]
			}
			spans[i].outer = -1
			if len(open) > 0 {
				spans[i].outer = open[len(open)-1]
			}
			open = append(open, i)
		}
		l.spans[name] = spans
	}
}

// declaredAt reports whether a scope that holds byte pos declares name.
func (l *localNames) declaredAt(name string, pos uint32) bool {
	spans := l.spans[name]
	for i := sort.Search(len(spans), func(i int) bool { return spans[i].at > pos }) - 1; i >= 0; i = spans[i].outer {
		if pos < spans[i].end {
			return true
		}
	}
	return false
}

// collectLocals fills ex.locals from the tree of the file.
func (ex *extractor) collectLocals(root *tree_sitter.Node) {
	// scope is where a node declares its names: the block and the
	// function around it. module is set for a statement of the module
	// itself, whose names are not local.
	type scope struct {
		blockAt, blockEnd uint32
		fnAt, fnEnd       uint32
		module            bool
	}
	type item struct {
		n  *tree_sitter.Node
		in scope
	}
	names := func(pattern *tree_sitter.Node, at, end uint32) {
		for _, id := range patternIdentifiers(pattern) {
			ex.locals.add(id.Utf8Text(ex.src), at, end)
		}
	}
	whole := scope{blockEnd: uint32(root.EndByte()), fnEnd: uint32(root.EndByte()), module: true}
	stack := []item{{root, whole}}
	for len(stack) > 0 {
		it := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		n, in := it.n, it.in
		at, end := uint32(n.StartByte()), uint32(n.EndByte())
		inner := in
		inner.module = in.module && (n.Kind() == "program" || n.Kind() == "export_statement" || n.Kind() == "ambient_declaration")

		switch n.Kind() {
		case "function_declaration", "generator_function_declaration", "class_declaration", "abstract_class_declaration", "enum_declaration":
			if name := n.ChildByFieldName("name"); name != nil && !in.module {
				ex.locals.add(name.Utf8Text(ex.src), in.blockAt, in.blockEnd)
			}
		case "function_expression", "generator_function", "class":
			if name := n.ChildByFieldName("name"); name != nil {
				ex.locals.add(name.Utf8Text(ex.src), at, end)
			}
		case "lexical_declaration", "variable_declaration", "using_declaration":
			if in.module {
				break
			}
			declAt, declEnd := in.blockAt, in.blockEnd
			if n.Kind() == "variable_declaration" {
				declAt, declEnd = in.fnAt, in.fnEnd
			}
			for i := uint(0); i < n.NamedChildCount(); i++ {
				if d := n.NamedChild(i); d.Kind() == "variable_declarator" {
					if name := d.ChildByFieldName("name"); name != nil {
						names(name, declAt, declEnd)
					}
				}
			}
		case "for_in_statement":
			left, kind := n.ChildByFieldName("left"), n.ChildByFieldName("kind")
			switch {
			case left == nil || kind == nil:
			case kind.Kind() != "var":
				names(left, at, end)
			case !in.module:
				// A `var` of a loop belongs to the function.
				names(left, in.fnAt, in.fnEnd)
			}
		case "catch_clause":
			if p := n.ChildByFieldName("parameter"); p != nil {
				names(p, at, end)
			}
		}

		switch n.Kind() {
		case "arrow_function", "function_expression", "function_declaration", "generator_function",
			"generator_function_declaration", "method_definition":
			params, _ := collectParams(n, ex.src)
			for _, p := range params {
				ex.locals.add(p.Name, at, end)
			}
			for _, name := range ex.paramPatternNames(n) {
				ex.locals.add(name, at, end)
			}
			inner.blockAt, inner.blockEnd, inner.fnAt, inner.fnEnd = at, end, at, end
		case "internal_module", "module":
			inner.blockAt, inner.blockEnd, inner.fnAt, inner.fnEnd = at, end, at, end
		case "statement_block", "for_statement", "for_in_statement", "catch_clause", "switch_body", "class_static_block":
			inner.blockAt, inner.blockEnd = at, end
		}

		for i := int(n.NamedChildCount()) - 1; i >= 0; i-- {
			if c := n.NamedChild(uint(i)); c != nil {
				stack = append(stack, item{c, inner})
			}
		}
	}
	ex.locals.seal()
}
