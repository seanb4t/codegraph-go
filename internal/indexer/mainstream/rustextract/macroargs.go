package rustextract

import (
	"errors"
	"slices"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/parser"
)

// maxMacroDepth is the number of macro invocations that the extractor
// follows from a function body, or from the top level of a module, into the
// arguments of each other.
const maxMacroDepth = 8

// unreadMacros holds the macros whose arguments can look like a call and
// are none: a configuration predicate, tokens that become text or a token
// stream, a pattern, and the operands of assembly.
var unreadMacros = map[string]bool{
	"cfg":                  true,
	"stringify":            true,
	"quote":                true,
	"quote_spanned":        true,
	"parse_quote":          true,
	"parse_quote_spanned":  true,
	"matches":              true,
	"assert_matches":       true,
	"debug_assert_matches": true,
	"asm":                  true,
	"global_asm":           true,
	"naked_asm":            true,
}

// macroArgs returns the token tree of the macro invocation inv when the
// extractor reads it: it is in parentheses or brackets, and the macro is
// none of unreadMacros. It returns nil for each other invocation.
func (ex *extractor) macroArgs(inv *tree_sitter.Node) *tree_sitter.Node {
	name := inv.ChildByFieldName("macro")
	if name != nil && name.Kind() == "scoped_identifier" {
		name = name.ChildByFieldName("name")
	}
	if name == nil || unreadMacros[name.Utf8Text(ex.src)] {
		return nil
	}
	for i := uint(0); i < inv.NamedChildCount(); i++ {
		if args := inv.NamedChild(i); args.Kind() == "token_tree" {
			if open := args.Child(0); open != nil && (open.Kind() == "(" || open.Kind() == "[") {
				return args
			}
		}
	}
	return nil
}

// parseMacroArgs parses the token tree args as a Rust expression. Each
// node of the result has its place in the file. The result is nil for
// arguments that are no Rust expression, also when only a part of them is
// none. The caller closes the tree. Arguments that nest too deeply set
// ex.err, because their calls would be lost with no reason.
//
// At the top level of a source the grammar takes an expression only as a
// statement, so a semicolon stands after the arguments during the parse.
func (ex *extractor) parseMacroArgs(args *tree_sitter.Node) *parser.Tree {
	start, end := args.StartPosition(), args.EndPosition()
	r := parser.Range{
		StartByte: args.StartByte(), EndByte: args.EndByte() + 1,
		StartRow: start.Row, StartCol: start.Column,
		EndRow: end.Row, EndCol: end.Column + 1,
	}
	semicolon := args.EndByte()
	var tree *parser.Tree
	var err error
	if semicolon == uint(len(ex.src)) {
		// The clip makes append copy the file.
		tree, err = ex.ranges.ParseRange(append(slices.Clip(ex.src), ';'), r)
	} else {
		if ex.scratch == nil {
			ex.scratch = slices.Clone(ex.src)
		}
		ex.scratch[semicolon] = ';'
		tree, err = ex.ranges.ParseRange(ex.scratch, r)
		ex.scratch[semicolon] = ex.src[semicolon]
	}
	if errors.Is(err, parser.ErrTreeTooDeep) {
		ex.err = err
	}
	if err != nil {
		return nil
	}
	if native, ok := tree.Inner().(*tree_sitter.Tree); !ok || native.RootNode().HasError() {
		tree.Close()
		return nil
	}
	return tree
}

// readMacro records the calls in the arguments of the macro invocation
// inv with the caller fromID. No node of the parsed arguments leaves it,
// because a node is not valid after its tree closes.
func (ex *extractor) readMacro(fromID string, inv *tree_sitter.Node) {
	if ex.ranges == nil || ex.macroDepth == maxMacroDepth {
		return
	}
	args := ex.macroArgs(inv)
	if args == nil {
		return
	}
	tree := ex.parseMacroArgs(args)
	if tree == nil {
		return
	}
	defer tree.Close()
	root := tree.Inner().(*tree_sitter.Tree).RootNode()

	// A name that the arguments declare is known in them alone, so they
	// get scopes of their own. The names come first, because a written type
	// is read through them.
	body, env := ex.body, ex.env
	ex.body = newBodyNames(body)
	ex.body.add(root, ex.src)
	ex.env = goextract.NewTypeEnv(ex.alloc, env)
	ex.declareLocals(ex.env, root)
	ex.macroDepth++
	ex.readCalls(fromID, root)
	ex.macroDepth--
	ex.body, ex.env = body, env
}

// collectRootMacros records the calls in the arguments of the macros that
// are items of a module. No function is around them, so the file is the
// caller.
// The expression of a statement is its first child, and a comment before
// the semicolon is one more.
func (ex *extractor) collectRootMacros(root *tree_sitter.Node) {
	for i := uint(0); i < root.NamedChildCount(); i++ {
		item := root.NamedChild(i)
		if item.Kind() == "expression_statement" && item.NamedChildCount() > 0 {
			item = item.NamedChild(0)
		}
		if item.Kind() == "macro_invocation" {
			ex.readMacro(ex.fileID, item)
		}
	}
}
