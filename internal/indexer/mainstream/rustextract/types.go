// Package rustextract walks a Rust file's tree-sitter syntax tree into the
// shared codegraph vocabulary (goextract.FileResult/ExtractedNode/IntraEdge/
// UnresolvedRef, goextract.Kind*/RefKind*), mirroring
// internal/indexer/goextract's shape (D-01) rather than redefining its own
// copy of that vocabulary.
//
// This is a MAINSTREAM-tier extractor (LANG-06, D-04): full structural
// extraction, but best-effort cross-reference resolution — not the
// priority-4 full-import-resolution bar. Every
// resolution gap named below is a deliberate, documented tier boundary, not
// a bug.
//
// Node-kind mapping decisions:
//
//   - struct_item -> goextract.KindStruct.
//   - enum_item -> goextract.KindStruct (documented gap: this vocabulary has
//     no distinct "enum" kind; an enum's own variants are never extracted as
//     separate symbols, mirroring the project's existing "reuse an existing
//     Kind rather than mint a new one" discipline).
//   - trait_item -> goextract.KindInterface.
//   - A function_item of a module -> goextract.KindFunction. A module is
//     the file or an inline `mod foo { ... }` block, and each has a scope
//     of its own (scope.go). A function_item nested inside an impl_item's
//     own declaration_list body -> goextract.KindMethod (QualifiedName
//     "ImplType.fnname"). A node in an inline block holds the path of the
//     block in Node.Module. An item in a function body is not walked.
//   - A struct's own fields give no node, as in every other extractor of
//     this project. The extractor reads their types, for the type of a field
//     expression.
//   - use_declaration of the file scope -> goextract.RefKindImports, one ref
//     per leaf path (handling the plain/aliased/grouped-brace/wildcard
//     shapes). One in an inline module gives no ref. The use,
//     extern crate and mod declarations of a module also fill its scope.
//     A path that starts with a name of the scope, or with crate, self,
//     super or the name of a crate, stands for its full module path. A call and the trait of an impl block get that path as
//     their alias, and FileResult.Imports maps it to itself. The type of a
//     value gets it in its own text, with no alias. A declaration of the
//     module comes before an import of its name, and both come before a
//     glob import. A glob name that a module of another file can give gets
//     a GlobAlias, and FileResult.GlobNames holds the paths that pass 2
//     tries. A re-export of another file and a use declaration in a
//     function body are not followed. The module path of a file comes from its Cargo.toml (extract/rustmanifest.go). The gaps of the Rust entry
//     in capability/matrix.go name each limit.
//   - impl_item: the "type" field's struct/enum gets each of the impl
//     block's own function_item children extracted as KindMethod nodes,
//     attached via a same-file contains IntraEdge when the impl'd type is
//     declared in this same file. Otherwise the method has no owner: the
//     bare name of its type names nothing in another file.
//     When the impl_item ALSO carries a "trait" field (`impl Trait for
//     Type`), one RefKindEmbeds unresolved ref (Type -> Trait) is emitted,
//     undistinguished from a "some other embed" shape at parse time (Pattern
//     2) — resolve.go promotes it to "implements" once the target resolves
//     to an interface node, exactly like Java/C#/TS/Python's own extends/
//     implements-shaped refs.
//   - call_expression -> goextract.RefKindCalls. A bare identifier callee
//     that is a function of the file scope, or that the file scope does not
//     know, is an unqualified call (empty PkgAlias). A function of an inline
//     module has the path of the module after goextract.OwnModule as its
//     alias. An imported name has the module of the import as its alias and
//     the last name of the path as its name, and a glob name has a
//     GlobAlias. A name that an inline module does not know has an
//     UnknownAlias. A name that the function body binds or
//     declares hides the import. A field_expression callee
//     (`recv.method()`) classifies its receiver through receiver(), never
//     by its case (D18): a name the body's TypeEnv declares gives its type,
//     or a LocalAlias when the type is unknown; `self` takes its type from
//     the environment; any other identifier is a candidate type for pass 2;
//     another expression gives its exprType, or UnknownAlias(kind). A
//     scoped_identifier callee (`Type::method()`, `Self::method()`,
//     `crate::util::helper()`) gives `Self` the type of the enclosing impl
//     block. Any other path gets its full form as its alias, and as its
//     receiver type when it can name a type, so pass 2 reads it as a type
//     and as a module. UnknownAlias goes to anything else.
//   - macro_invocation: the grammar gives the arguments as a flat list of
//     tokens. The extractor parses arguments in parentheses or brackets
//     again as a Rust expression (macroargs.go), and records the calls there
//     as it records each other call. Arguments that do not parse, and those
//     of a macro that never runs them, give nothing. A name that the
//     arguments declare is known in them alone. At the top level of a module,
//     the file node is the caller.
//
// Explicitly out of scope for this mainstream tier (named for the D-11
// capability matrix, not silently missing):
//   - Macro-generated items (derive macros, function-like macros expanding
//     into new struct/fn/trait declarations) are never extracted — this
//     extractor sees the text of the macro invocation (macro_invocation), not
//     its expansion, since expansion requires a real macro engine this
//     project does not run.
//   - generic_function callees (`foo::<T>()`, turbofish syntax) and
//     macro_invocation callees (`println!()`) are not resolved into calls
//     edges at all: an invocation has no edge to the macro that it invokes.
//   - Trait default-method inheritance (a type implementing a trait that has
//     a default-bodied method, calling that method without overriding it) is
//     not resolved — no conformance-retry pass exists for this tier
//     (Pitfall 3's two-pass retry is a priority-4-only mechanism).
//   - Items in a function body, and items past the limits of scope.go, are
//     not extracted.
package rustextract
