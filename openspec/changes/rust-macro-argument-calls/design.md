# Design: Rust calls in macro arguments

## Context

See `proposal.md` for the reason. The Rust grammar gives the arguments of a macro invocation as a `token_tree`: a flat list of tokens with no expression nodes. `collectCalls` in `internal/indexer/mainstream/rustextract/rustextract.go` records `call_expression` nodes only, so it finds nothing there.

The extractor gets a `parser.Parser` and the bytes of one file. `Parser` has two methods, `Parse` and `Close`, and the CGo parser is its one implementation outside tests. The tree-sitter binding can limit a parse to byte ranges of a source (`SetIncludedRanges`), and the nodes of such a parse keep their positions in the whole source.

A prototype ran on ripgrep 16.0.0 and on serde_json 1.0.157. `explore.md` holds its numbers as A2 to A9.

## Goals / Non-Goals

**Goals:**

- A call in macro arguments gets the edge that the same call outside a macro gets.
- No guess: arguments that are not Rust give nothing.
- No call edge of today changes its target or goes away.

**Non-Goals:**

- A macro engine. The extractor reads the text of the invocation and never its expansion.
- A change to pass 2 or to the sync.
- The receivers of unknown type (#514) and the imports (#344).

## Decisions

### D1: A second parse of the byte range of the arguments

For a macro invocation that D3 selects, the extractor parses the bytes of its `token_tree` again as Rust, with the parse limited to that byte range. Arguments in parentheses or brackets are an expression, and the grammar accepts an expression at the top level of a file only as a statement. So the range holds one more byte after the closing delimiter, and that byte is a semicolon.

The extractor keeps one copy of the file for these parses. It makes the copy at the first macro invocation of a file, with the length of the file. For each parse it writes the semicolon at the byte after the token tree, parses the range, and puts the old byte back. The bytes inside the range are never changed.

A token tree that ends at the last byte of the file has no byte after it. For that one invocation the extractor parses a second copy that is one byte longer. So a file of exactly `MaxSourceBytes` bytes stays inside the size limit of D2 for each other invocation.

If the root of the tree has an error or a missing node, the extractor drops the whole tree. It never uses a part of a tree with an error.

The nodes of the tree have their byte offsets, lines and columns in the file. The extractor reads node text from the unchanged file bytes, and each reference has the position of its call in the file. No position needs a mapping.

Alternatives:

- A scan of the tokens for `name(` and `.name(`. It finds a name in a string format, a pattern or a type, and it has no receiver expression to type. It guesses.
- A copy of the arguments with newlines and spaces before it, parsed as a whole source. It gives the same edges. On ripgrep a full index takes 36% longer with it, against 6% to 11% for the range parse.
- A parse of the arguments alone, with each position moved by an offset. Each consumer of a node position needs the offset, also the deferred types that pass 2 matches by position.

### D2: An optional interface for the range parse

`internal/parser/parser.go` gets a type `Range` (start and end byte, start and end row and column) and an interface `RangeParser` with one method, `ParseRange(source []byte, r Range) (*Tree, error)`. `CGoParser` implements it:

- It refuses a source over `MaxSourceBytes` with `ErrSourceTooLarge`, before the C parser sees a byte.
- It refuses a range that is not inside the source.
- It sets the included range, parses with no old tree, and sets the parser back to whole sources before it returns, also after a parse that fails.

The extractor asks the parser for this interface. With a parser that lacks it, the extractor reads no macro arguments and the rest of the extraction is the same.

Alternatives:

- A third method of `Parser`. Each of the fifteen test stubs of the interface needs it, and each other language has no use for it.
- A tree-sitter parser of its own in the Rust extractor. It goes around the parser seam and its size limit.

### D3: Which invocations the extractor reads

The extractor reads a `macro_invocation` node that meets these three conditions:

- Its `token_tree` starts with `(` or `[`.
- The last segment of the macro name is not in the skip list of the requirement `A macro that does not run its arguments gives no edge`.
- It is at most the eighth invocation on the way from the body. An invocation in a body is the first.

The skip list is a fixed set in the package. It holds the macros whose arguments can look like a call and are none: a configuration predicate, tokens that become text or a token stream, a pattern, and assembly operands. A macro that takes only literals needs no entry.

The extractor finds invocations in two places: where the call walk of a function or method body meets one (D4), and at the top level of the file (D6). The call walk goes into closures and into nested functions of a body today, so it meets the invocations there too.

### D4: The call walk reads the parsed arguments

`collectCalls` gets one more case: at a `macro_invocation` that D3 selects, it walks the tree of D1 with the same visitor and the same caller, in the environment of D5. `recordCall` is not changed. A macro invocation inside the arguments is a `macro_invocation` node of the parsed tree, so the same case reads it, one level deeper.

The token tree of the first parse holds no `call_expression` and no `macro_invocation`, so no call is recorded twice.

A reference from macro arguments is an ordinary call reference. Pass 2 resolves it as each other one, and the edge gets the provenance `ast`.

### D5: The names that the arguments declare

`bodyEnv` in `internal/indexer/mainstream/rustextract/typeenv.go` walks a body and declares each closure parameter, `let` binding and `for` pattern whose pattern is one name. That declaration walk moves into one method that takes an environment and a node. `bodyEnv` calls it on the body of the function, where it finds no name in macro arguments, because a token tree holds no closure, no `let` and no `for` node.

At a `macro_invocation` that D3 selects, the call walk makes a child of the current environment, with `goextract.NewTypeEnv` and the current environment as the parent. It calls the declaration walk on the parsed tree with the child, and then it reads the calls of that tree with the child. The child is current for that tree only. A macro invocation inside the arguments gets a child of that child.

So a name that the arguments declare is known to the calls in those arguments and to no other call. It hides a name of the body there, as a closure parameter does in Rust. No lookup outside the arguments changes, so each plain call keeps the receiver type that it has today.

The call walk meets the invocations in a closure and in a nested function too (D3), and it declares their names in the same way. The stop of `bodyEnv` at a nested function hides none of them.

The call walk parses each invocation one time and closes the tree after it read the calls. The extractor keeps no tree.

Alternatives:

- No declaration from the arguments, as in the prototype. `goextract.Receiver` then takes a name that is not declared as a candidate type, and a call on a local with the name of a type gets a wrong edge.
- The names of the arguments in the one scope of the body. `TypeEnv.Lookup` gives no type for a name with two declarations that disagree. A closure parameter in macro arguments with the name of a typed parameter then takes the edge of a plain call away.
- A declaration with the byte span of the token tree (`DeclareIn`) and a lookup by position (`LookupAt`). Each lookup of the Rust extractor then changes, also for a plain call.

### D6: A macro at the top level of a file

After the functions, the extractor goes over the children of the root. A child that is a `macro_invocation`, or an `expression_statement` that holds only one, is read as D3 and D4 say, with the id of the file node as the caller. The environment of the file is empty, and each invocation gets its child environment as D5 says. There is no `self` type.

The file node exists for each file, and a `contains` edge and an `imports` edge already have it as their source. Pass 2 takes the file of a reference from its file result, so it needs no change for a caller that is a file node. The prototype shows `callers`, `callees`, `impact` and `node` with a file as the caller (A9 of `explore.md`).

### D7: The capability matrix and the rebuild

The Rust entry of `internal/indexer/capability/matrix.go` gets one gap line for macro arguments: what is read, and each limit of the section `Not covered`. `docs/LANGUAGE-CAPABILITY-MATRIX.md` mirrors it.

The indexer revision of #492 is a hash of the indexer sources, so `task indexer:revision` gives a new number for this change. The first sync of an older store then rebuilds it one time. The change adds no rebuild flag of its own.

## Risks / Trade-offs

- [A macro of a project reads `name(args)` as something that is no call, such as a definition] → The extractor writes a call edge that no code runs. The operator accepted this with the choice to read every macro that parses (O1 of `explore.md`). The skip list holds the known macros of this kind, and each new edge of two corpora was a true call.
- [A full index of a Rust repository takes longer] → One more parse of a small range for each invocation. The prototype measures 6% to 11% on ripgrep. A file with no macro invocation pays nothing.
- [The parser stays limited to a range after a range parse] → `ParseRange` sets the parser back before it returns. I3 tests it.
- [A file as a caller surprises a consumer of `callers`] → The row has the kind `file`, which each row already carries. The changelog fragment names it.

## Migration Plan

The implementation starts after the implementation of #492 is on `main`. The change lands with a new indexer revision, and the first sync of each store rebuilds it. A rollback is the revert of the change with another new revision.

## Requirement map

| Requirement | Decision |
|---|---|
| A Rust call in macro arguments gets its call edge | D1, D2, D3, D4 |
| Macro arguments that are not Rust give no edge | D1, D3 |
| A macro that does not run its arguments gives no edge | D3 |
| A name that macro arguments declare is a local | D5 |
| A call in a macro at the top level of a file has the file as its caller | D6 |

## Reuse

- The parser seam and its size limit: `Parser` and `MaxSourceBytes` in `internal/parser/parser.go`, `Parse` in `internal/parser/cgo/parser_cgo.go`. `RangeParser` follows them.
- The call walk and the call reference: `collectCalls` and `recordCall` in `internal/indexer/mainstream/rustextract/rustextract.go`. The macro case uses both as they are.
- The environment walk: `bodyEnv` in `internal/indexer/mainstream/rustextract/typeenv.go`. Its declaration walk becomes one method, which `bodyEnv`, the macro case of D4 and the file root of D6 call. No second copy of the closure, `let` and `for` rules exists.
- The scope of an invocation: `NewTypeEnv` with a parent in `internal/indexer/goextract/typeenv.go`.
- The weekly fuzz run: `.github/workflows/fuzz.yml` and the task `test:fuzz`.
- The code of D1, D3 and D6 goes into `internal/indexer/mainstream/rustextract/macroargs.go` (new).
- A pipeline test of a Rust file: `indexTree` as `internal/indexer/rustself_test.go` uses it.
- A sync test that compares with a fresh index: `internal/indexer/sync_cinclude_test.go`.
- A native fuzz target with a seed corpus: `internal/graphstore/keyenc_fuzz_test.go`.
- The matrix entry and its mirror: `internal/indexer/capability/matrix.go`, `docs/LANGUAGE-CAPABILITY-MATRIX.md`.

## Invariants

- I1: Each reference from macro arguments has the line and the column of its call in the file. Enforced: `internal/indexer/mainstream/rustextract/rustextract.go`. Test: `TestMacroArgumentReferencePositions`.
- I2: Reading macro arguments only adds references. Each reference that the extractor gives with a parser that lacks `RangeParser`, it gives with the CGo parser too, and each added reference lies inside the token tree of a macro invocation. Enforced: `internal/indexer/mainstream/rustextract/rustextract.go`. Test: `FuzzMacroArguments`.
- I3: After a range parse, the parser parses whole sources again. Enforced: `internal/parser/cgo/parser_cgo.go`. Test: `TestCGoParseRange`.
- I4: A range parse never gives a source over the size limit to the C parser. Enforced: `internal/parser/cgo/parser_cgo.go`. Test: `TestCGoParseRange`.
- I5: A sync leaves the same nodes and edges as a fresh index of the same tree, also for a call edge whose source is a file node. Enforced: `internal/indexer/sync.go`. Test: `TestRustMacroCallSyncEquivalence`.
- I6: The extractor does not fail on any bytes. Arguments that do not parse add no reference. Enforced: `internal/indexer/mainstream/rustextract/rustextract.go`. Test: `FuzzMacroArguments`.

## Not covered

- Arguments that are no Rust expression: the field syntax of `tracing` (`%id`, `?value`), an object in `json!`, and each other private syntax of a macro. They give no edge.
- Arguments in braces, such as `select! { ... }` and `lazy_static! { ... }`. They hold items and arms more often than expressions. On both corpora they add no edge (A8 of `explore.md`).
- A macro outside the skip list that reads `name(args)` as something that is no call. The extractor writes a call edge for it.
- The first argument of `matches!` and of the two assertion forms of it. It is an expression, and the extractor reads none of these invocations.
- A macro in a `const` or `static` initializer, and a macro in an inline `mod` block. A plain call there gets no edge today.
- A closure parameter, a `let` binding or a `for` pattern that is no single name, such as `|(i, item)|` or `|&item|`. The extractor declares no name for it, inside a macro as outside one.
- A call on the result of a function whose written return type is `Self`. Pass 2 finds no type of that name, inside a macro as outside one.
- An invocation that ends at the last byte of a file of exactly `MaxSourceBytes` bytes. The range parse refuses the longer copy, and that invocation gives no edge.
- A call to an imported name and a method call on a receiver of unknown type. They resolve no better inside a macro than outside one.
- A path that only a macro can write, such as `$crate::name`, and a name that a macro builds from parts.
