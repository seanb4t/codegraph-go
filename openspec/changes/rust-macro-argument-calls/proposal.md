# Proposal: record Rust calls that appear in macro arguments

Issue: #478

## Why

`codegraph callers`, `callees`, `impact` and `affected` miss each Rust call that is written inside the arguments of a macro, such as `assert_eq!(free(), 1)`. The grammar keeps macro arguments as a flat list of tokens, so the extractor finds no call there. A Rust test usually calls the code under test inside `assert!` or `assert_eq!`, so a tested function can show no test as its caller. An agent that trusts the output then changes a function without its callers.

A prototype adds 41 call edges to ripgrep, about 4% of its call edges, and 79 to serde_json, about 17%. Each new edge that was checked is a true call.

## What Changes

- The Rust extractor reads the arguments of a macro invocation as Rust. A call there gets the same call edge as a call outside a macro, with the same rules for its receiver and its arguments, and with the provenance `ast`.
- This holds for each macro whose arguments are in parentheses or brackets and parse as Rust with no error, also for a macro that the project declares. A macro inside the arguments of a macro is read too.
- The extractor reads no arguments that do not parse as Rust, no arguments in braces, and no arguments of a macro that never runs them, such as `cfg!`, `stringify!` and `quote!`, or that holds a pattern, such as `matches!`. It never guesses from tokens.
- A name that is declared inside macro arguments, such as a closure parameter, is a local for the calls there.
- A macro invocation that is an item at the top level of a file has no function around it. A call in its arguments gets the file as its caller. `codegraph callers` can then list a file, which it does not do for any language today.
- The capability matrix names what the extractor reads in macro arguments and what it does not read.
- The first sync after the upgrade rebuilds each store one time, through the indexer revision of #492.

Out of scope:

- The real case of the issue, `unwrap_begin` in ripgrep. Its callers write `msgs[0].unwrap_begin()`, and the type of `msgs[0]` is unknown, so the call gets no edge after this change either. Issue #514 covers a method call on a receiver of unknown type.
- A call to a name that a `use` declaration imports. It resolves no better inside a macro than outside one. Issue #344 covers the imports.
- A macro in a `const` or `static` initializer, and a macro in an inline `mod` block. A plain call there gets no edge today.
- The items that a macro generates, and an edge from an invocation to the macro that it invokes.
- A change to the rules of pass 2. A call in macro arguments resolves as the same call outside a macro does.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `graph-index`: new requirements for the calls in the arguments of a Rust macro, for the arguments that the extractor does not read, for the names that macro arguments declare, and for the caller of a call in a macro at the top level of a file.

## Impact

- `internal/parser`, `internal/parser/cgo`: an optional interface for a parse of one byte range of a source, which the CGo parser implements. The `Parser` interface keeps its two methods.
- `internal/indexer/mainstream/rustextract`: the second parse of macro arguments, the skip list, the environment of the names that the arguments declare, and the calls of a macro at the top level of a file.
- `internal/indexer`: no change to pass 2 or to the sync. A call edge can have a file node as its source.
- `internal/schema/extractor_revision_gen.go`: the indexer revision grows, so each store is rebuilt one time. The implementation depends on the implementation of #492.
- `internal/indexer/capability/matrix.go`, `docs/LANGUAGE-CAPABILITY-MATRIX.md`: the Rust rows.
- A full index of a Rust repository takes longer, because each macro invocation costs one more parse of its arguments. The prototype measures between 6% and 11% on ripgrep.
- No new dependency.
