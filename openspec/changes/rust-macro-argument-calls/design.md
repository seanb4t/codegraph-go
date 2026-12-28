# Design: Rust calls in macro arguments

## Context

See `proposal.md` for the reason. The Rust grammar gives the arguments of a macro invocation as a `token_tree`: a flat list of tokens with no expression nodes. `collectCalls` in `internal/indexer/mainstream/rustextract/rustextract.go` records `call_expression` nodes only, so it finds nothing there.

The extractor gets a `parser.Parser` and the bytes of one file. `Parser` has two methods, `Parse` and `Close`, and the CGo parser is its one implementation outside tests. The tree-sitter binding can limit a parse to byte ranges of a source (`SetIncludedRanges`), and the nodes of such a parse keep their positions in the whole source.

The extractor resolves names since #581. Three parts of that matter here:

- `bodyNames` in `names.go` holds the names that a function gives, in two sets. `values` has each name that a pattern binds and each nested function. `items` has the imports, types and modules of the body. `bareCallee`, `receiver`, `pathIn` and `enclosingImplType` read them, so that such a name hides an import. The sets cover the whole function.
- `TypeEnv` holds the types of the names whose pattern is one name.
- `collectCalls` leaves out the functions nested in a body and returns their nodes. `collectBody` reads each of them after the walk, with an environment of its own.

A prototype of this design ran on 2026-12-27 on the code after #581. It was not committed. The numbers in `explore.md` (A3, A5, A7) are from 2026-12-22, before #581.

| Call edges | before | with the prototype |
|---|---|---|
| ripgrep 16.0.0 | 1,717 | 1,895, of which 87 have a file as the caller |
| serde_json 1.0.157 | 514 | 605, none with a file as the caller |

No pair of a caller and a callee goes away. An edge cites the first of its call sites, so 5 edges of ripgrep and 1 of serde_json now cite an earlier line, inside a macro.

## Goals / Non-Goals

**Goals:**

- A call in macro arguments gets the edge that the same call outside a macro gets.
- No guess: arguments that are not Rust give nothing.
- No call edge of today changes its target or goes away.

**Non-Goals:**

- A macro engine. The extractor reads the text of the invocation and never its expansion.
- A change to pass 2 or to the sync.
- The receivers of unknown type (#514), the imports that the extractor does not follow (#512, #513), and the open cases of names in a function body (#579, #582).

## Decisions

### D1: A second parse of the byte range of the arguments

For a macro invocation that D3 selects, the extractor parses the bytes of its `token_tree` again as Rust, with the parse limited to that byte range. Arguments in parentheses or brackets are an expression, and the grammar accepts an expression at the top level of a file only as a statement. So the range holds one more byte after the closing delimiter, and that byte is a semicolon.

The extractor keeps one copy of the file for these parses. It makes the copy at the first macro invocation of a file, with the length of the file. For each parse it writes the semicolon at the byte after the token tree, parses the range, and puts the old byte back. The bytes inside the range are never changed.

A token tree that ends at the last byte of the file has no byte after it. For that one invocation the extractor parses a second copy that is one byte longer. So a file of exactly `MaxSourceBytes` bytes stays inside the size limit of D2 for each other invocation.

If the root of the tree has an error or a missing node, the extractor drops the whole tree. It never uses a part of a tree with an error.

The nodes of the tree have their byte offsets, lines and columns in the file. The extractor reads node text from the unchanged file bytes, and each reference has the position of its call in the file. No position needs a mapping.

Alternatives:

- A scan of the tokens for `name(` and `.name(`. It finds a name in a string format, a pattern or a type, and it has no receiver expression to type. It guesses.
- A copy of the arguments with newlines and spaces before it, parsed as a whole source. It gives the same edges and costs more: in the prototype of 2026-12-22, a full index of ripgrep took 284 ms with it and 232 ms with the range parse.
- A parse of the arguments alone, with each position moved by an offset. Each consumer of a node position needs the offset, also the deferred types that pass 2 matches by position.

### D2: An optional interface for the range parse

`internal/parser/parser.go` gets a type `Range` (start and end byte, start and end row and column) and an interface `RangeParser` with one method, `ParseRange(source []byte, r Range) (*Tree, error)`. `CGoParser` implements it:

- It refuses a source over `MaxSourceBytes` with `ErrSourceTooLarge`, before the C parser sees a byte.
- It refuses a range that is not inside the source.
- It sets the included range, parses with no old tree, and sets the parser back to whole sources before it returns, also after a parse that fails.
- It hands the binding the source only up to the end of the range. At each read, the Go binding copies the source from the read position to its end. With the whole source, each invocation costs the rest of the file. The prototype then uses 3.8 s of CPU time for one file of 1.2 MB with 20,000 assertions, against 0.9 s with the shorter source and 0.5 s with no macro read.

The extractor asks the parser for this interface. With a parser that lacks it, the extractor reads no macro arguments and the rest of the extraction is the same.

Alternatives:

- A third method of `Parser`. Each test stub of the interface needs it, and each other language has no use for it.
- A tree-sitter parser of its own in the Rust extractor. It goes around the parser seam and its size limit.

### D3: Which invocations the extractor reads

The extractor reads a `macro_invocation` node that meets these three conditions:

- Its `token_tree` starts with `(` or `[`.
- The last segment of the macro name is not in the skip list of the requirement `A macro that does not run its arguments gives no edge`.
- It is at most the eighth invocation on the way from the body. An invocation in a body is the first.

The skip list is a fixed set in the package. It holds the macros whose arguments can look like a call and are none: a configuration predicate, tokens that become text or a token stream, a pattern, and assembly operands. A macro that takes only literals needs no entry.

The extractor finds invocations in two places: where the call walk of a function or method body meets one (D4), and at the top level of the file (D6). The call walk goes into closures, and `collectBody` reads each nested function after it, so an invocation there is met too. An invocation in a function that macro arguments declare is one level deeper than the invocation that holds that function.

### D4: The call walk reads the parsed arguments

`collectCalls` gets one more case: at a `macro_invocation` that D3 selects, it reads the tree of D1 with the same caller, in the scopes of D5. `recordCall` is not changed. A macro invocation inside the arguments is a `macro_invocation` node of the parsed tree, so the same case reads it, one level deeper.

The arguments can declare functions, and `collectCalls` returns their nodes. A node must not be used after its tree is closed, so these functions are read before that:

- The loop of `collectBody` over the nested functions moves into a new method, `readCalls`, together with the call of `collectCalls`. It reads a body and each function nested in it, until none is left, and it returns nothing.
- `collectBody` calls `readCalls` for the body of the function.
- The macro case calls `readCalls` for the root of the parsed tree. It closes the tree after `readCalls` returns.

So no node of a parsed tree leaves the macro case, and the list that the outer walk returns holds only nodes of the tree of the file. The extractor keeps no parsed tree.

A function in macro arguments gets a new environment from `bodyEnv`, as each nested function does. `readCalls` replaces the current environment for it, so the macro case saves the environment and the names around the invocation and puts them back at the end.

The token tree of the first parse holds no `call_expression` and no `macro_invocation`, so no call is recorded twice.

A reference from macro arguments is an ordinary call reference. Pass 2 resolves it as each other one, also through an import, and the edge gets the provenance `ast`.

### D5: The names that the arguments declare

A name that the arguments declare needs a scope in both structures. With `TypeEnv` alone, the call in `run!(|helper| helper(1))` gets a wrong edge through `use crate::util::helper;`, because `bareCallee` reads only `bodyNames`. With `bodyNames` alone, `l.width()` in `run!(|l: &Line| l.width())` gets no edge, because no type is known. So each invocation that D3 selects gets a child of both.

**The names.** `bodyNames` gets a parent and a constructor, `newBodyNames(parent)`, as `goextract.TypeEnv` has. The constructor always makes both maps. A lookup of a value or of an item asks the child and then each parent, and the four readers use it. The walk of `bodyNamesOf` becomes a method that adds the names below a node to a `bodyNames`. `collectBody` calls it for the function item, and the macro case calls it for the root of the parsed tree. The walk adds each name that a pattern of any form binds, each function that the arguments declare, and each `use`, type and module in them.

**The types.** The declaration walk of `bodyEnv` in `typeenv.go` moves into one method that takes an environment and a node. It declares each closure parameter, `let` binding and `for` pattern whose pattern is one name. `bodyEnv` calls it on the body of the function. The macro case calls it on the root of the parsed tree, with a child from `goextract.NewTypeEnv`.

The child covers the whole invocation, and a declaration has no start position. So in `run!(l.width(), |l: &Page| 1)` with the parameter `l: &Line`, the first `l` would get the type `Page` and a wrong edge. To prevent this, the walk first declares each such name in the child with the type that the scopes around the invocation give it, and then with its own type. The first declaration comes before the second and not after the walk, because a later `let` of the arguments can read the name: in `run!(|l: &Page| { let m = l; m.width() })`, `m` would otherwise get the type `Page` for good. In a function body no scope is around the walk, so nothing changes there. `TypeEnv` gives no type for a name with two types that disagree, so the call gets no edge. One scope with both declarations gives the same result outside a macro. In the prototype, this rule changes no edge of ripgrep or serde_json.

The grammar reads `mut cmd: TestCommand` as a parameter with the pattern `cmd` and `mut` beside it. So it counts as one name, and `cmd` gets its type. The closures of `rgtest!` in ripgrep have this form. With no type, `|mut item|` is a pattern of another form: `TypeEnv` does not get the name, but `bodyNames` does, so a call on `item` reaches no type of that name.

The macro case makes the names first, because a written type is read through them. Then it makes the types, reads the calls (D4), and puts the old scopes back. Both scopes are current for that tree only. A macro invocation inside the arguments gets a child of that child.

So a name that the arguments declare is known to the calls in those arguments and to no other call. The walks over the body of the function find no name in macro arguments, because a token tree holds no closure, pattern or item node. No lookup outside the arguments changes, so each plain call keeps the receiver type and the import that it has today.

An invocation in a nested function gets the environment of that nested function as its parent.

Alternatives:

- No declaration from the arguments. `receiver` then takes a name that is not declared as a candidate type, and a call on a local with the name of a type gets a wrong edge. The same holds for a call through an import.
- The names of the arguments in the one scope of the function. `TypeEnv.Lookup` gives no type for a name with two declarations that disagree, and `bodyNames` hides an import in the whole function. So a closure parameter in macro arguments takes the edge of a plain call away.
- A copy of both maps of `bodyNames` for each invocation. Its cost grows with the names of the function, and a copy of a nil map is nil, which D6 cannot use.
- A lookup of `TypeEnv` in `bareCallee`. It misses the patterns that are no single name, the declared functions and the `use` declarations.
- A declaration with the byte span of the token tree (`DeclareIn`) and a lookup by position (`LookupAt`). Each lookup of the Rust extractor then changes, also for a plain call.

### D6: A macro at the top level of a file

After the functions, the extractor goes over the children of the root. A child that is a `macro_invocation`, or an `expression_statement` that holds only one, is read as D3 and D4 say, with the id of the file node as the caller.

No function is around such an invocation, so the extractor has no environment and no names there. The invocation gets scopes of its own as D5 says, with no parent: `NewTypeEnv` and `newBodyNames` make their maps, so no write goes to a nil map. There is no `self` type.

The file node exists for each file, and a `contains` edge and an `imports` edge already have it as their source. Pass 2 takes the file of a reference from its file result, so it needs no change for a caller that is a file node. The prototype shows `callers`, `callees`, `impact` and `node` with a file as the caller.

### D7: The capability matrix and the rebuild

The Rust entry of `internal/indexer/capability/matrix.go` gets one gap line for macro arguments: what is read, and each limit of the section `Not covered`. `docs/LANGUAGE-CAPABILITY-MATRIX.md` mirrors it.

The indexer revision stands for a hash of the indexer sources. `main` has 19, and `task indexer:revision` gives the next number for this change. The first sync of an older store then rebuilds it one time. The change adds no rebuild flag of its own.

## Risks / Trade-offs

- [A macro of a project reads `name(args)` as something that is no call, such as a definition] → The extractor writes a call edge that no code runs. The operator accepted this with the choice to read every macro that parses (O1 of `explore.md`). The skip list holds the known macros of this kind. rust-analyzer or a read of the source confirms each of the 178 new edges of ripgrep. For each new edge of serde_json, a script finds the name of the callee as a call at the cited line.
- [A full index of a Rust repository takes longer] → One more parse of a small range for each invocation. The prototype uses 21% more CPU time on ripgrep and 16% more on serde_json (the median of 15 runs of `codegraph init`). The elapsed time was not measured, because the machine was busy. A file with no macro invocation pays nothing.
- [The parser stays limited to a range after a range parse] → `ParseRange` sets the parser back before it returns. I3 tests it.
- [A file as a caller surprises a consumer of `callers`] → The row has the kind `file`, which each row already carries. The changelog fragment names it.

## Migration Plan

Nothing blocks the implementation: the indexer revision (#492) and the imports (#581) are on `main`. The change lands with a new indexer revision, and the first sync of each store rebuilds it. A rollback is the revert of the change with another new revision.

## Requirement map

| Requirement | Decision |
|---|---|
| A Rust call in macro arguments gets its call edge | D1, D2, D3, D4 |
| Macro arguments that are not Rust give no edge | D1, D3 |
| A macro that does not run its arguments gives no edge | D3 |
| A function that macro arguments declare gives its calls to the caller of the invocation | D4 |
| A name that macro arguments declare is a local | D5 |
| A name that macro arguments bind hides an import in those arguments only | D5 |
| A call in a macro at the top level of a file has the file as its caller | D5, D6 |

## Reuse

- The parser seam and its size limit: `Parser` and `MaxSourceBytes` in `internal/parser/parser.go`, `Parse` in `internal/parser/cgo/parser_cgo.go`. `RangeParser` follows them.
- The call walk, the loop over the nested functions and the call reference: `collectCalls`, `collectBody` and `recordCall` in `internal/indexer/mainstream/rustextract/rustextract.go`. The loop moves into `readCalls`, which `collectBody` and the macro case call. No second copy of it exists.
- The names of a body: `bodyNames`, `bodyNamesOf` and `bindPattern` in `internal/indexer/mainstream/rustextract/names.go`. Their walk becomes one method, which `collectBody` and the macro case call. The parent follows `TypeEnv`.
- The environment walk: `bodyEnv` in `internal/indexer/mainstream/rustextract/typeenv.go`. Its declaration walk becomes one method, which `bodyEnv` and the macro case call. No second copy of the closure, `let` and `for` rules exists.
- The scope of an invocation: `NewTypeEnv` with a parent in `internal/indexer/goextract/typeenv.go`.
- The weekly fuzz run: `.github/workflows/fuzz.yml` and the task `test:fuzz`.
- The code of D1, D3 and D6 goes into `internal/indexer/mainstream/rustextract/macroargs.go` (new).
- A table of Rust trees with each edge that the graph must have: `rustCase`, `runRustCases` and `inLib` in `internal/indexer/rustimports_test.go`. A case names every call edge, so an edge that it does not expect fails it.
- The random edits of Rust files that compare a sync with a fresh index: `propRustDecls` and `TestSyncEqualsFreshIndex` in `internal/indexer/sync_property_test.go`.
- The recorded counts of the locked corpora: `corpora/observations.json`, which `task corpora:measure` writes.
- A sync test that compares with a fresh index: `runSyncCases` in `internal/indexer/sync_cinclude_test.go`, as `TestRustImportSyncEquivalence` in `internal/indexer/rustimports_test.go` uses it.
- A native fuzz target with a seed corpus: `internal/graphstore/keyenc_fuzz_test.go`.
- The matrix entry and its mirror: `internal/indexer/capability/matrix.go`, `docs/LANGUAGE-CAPABILITY-MATRIX.md`.

## Invariants

- I1: Each reference from macro arguments has the line and the column of its call in the file. Enforced: `internal/indexer/mainstream/rustextract/macroargs.go`. Test: `TestMacroArgumentReferencePositions`.
- I2: Reading macro arguments only adds references. Each reference that the extractor gives with a parser that lacks `RangeParser`, it gives with the CGo parser too, and each added reference lies inside the token tree of a macro invocation. Enforced: `internal/indexer/mainstream/rustextract/macroargs.go`. Test: `FuzzMacroArguments`.
- I3: After a range parse, the parser parses whole sources again. Enforced: `internal/parser/cgo/parser_cgo.go`. Test: `TestCGoParseRange`.
- I4: A range parse never gives a source over the size limit to the C parser. Enforced: `internal/parser/cgo/parser_cgo.go`. Test: `TestCGoParseRange`.
- I5: A sync leaves the same nodes and edges as a fresh index of the same tree, also for a call edge whose source is a file node. Enforced: `internal/indexer/sync.go`. Test: `TestRustMacroCallSyncEquivalence` and `TestSyncEqualsFreshIndex`.
- I6: The extractor does not fail on any bytes. Arguments that do not parse add no reference. Enforced: `internal/indexer/mainstream/rustextract/macroargs.go`. Test: `FuzzMacroArguments`.

## Not covered

- Arguments that are no Rust expression: the field syntax of `tracing` (`%id`, `?value`), an object in `json!`, and each other private syntax of a macro. They give no edge.
- Arguments in braces, such as `select! { ... }` and `lazy_static! { ... }`. They hold items and arms more often than expressions. On both corpora they add no edge (A8 of `explore.md`).
- A macro outside the skip list that reads `name(args)` as something that is no call. The extractor writes a call edge for it.
- The first argument of `matches!` and of the two assertion forms of it. It is an expression, and the extractor reads none of these invocations.
- A macro in a `const` or `static` initializer, and a macro in an inline `mod` block. A plain call there gets no edge today.
- The type of a name whose pattern is no single name, such as `|(i, item)|` or `|&item|`. The name hides an import and a type of its name, but a method call on it gets no edge, inside a macro as outside one.
- A name of such a pattern, or of `|mut line|` with no written type, that is also the name of a typed local around it, such as `run!(|(line, n)| line.trim())` in a function with the parameter `line: &Line`. The call resolves with the type of the outer name, inside a macro as outside one (#579).
- A call on a name before a declaration of that name with a type, where the name before it has no known type, such as `run!(l.width(), |l: &Page| 1)` in the body of `for (i, l) in rows()`. The call gets an edge to `Page.width`, inside a macro as outside one.
- A call on a name with a known type, in arguments that declare the name again with another type or with none. It gets no edge, inside a macro as outside one.
- A name that the arguments bind and that is also a function of the file, such as `run!(|free| free(1))` beside `fn free`. The call gets an edge to the function of the file, inside a macro as outside one.
- A call on the result of a function whose written return type is `Self`. Pass 2 finds no type of that name, inside a macro as outside one (#482).
- An invocation that ends at the last byte of a file of exactly `MaxSourceBytes` bytes. The range parse refuses the longer copy, and that invocation gives no edge.
- A call that needs an import that the extractor does not follow, such as a glob import (#512) or a re-export (#513), and a method call on a receiver of unknown type (#514). They resolve no better inside a macro than outside one.
- `affected`. It lists only tests in Go test files (#590), so a Rust file that is a caller is not in its list.
- A path that only a macro can write, such as `$crate::name`, and a name that a macro builds from parts.
