# Proposal: record Rust calls that appear in macro arguments

Issue: #478

## Why

`codegraph callers`, `callees` and `impact` miss each Rust call that is written inside the arguments of a macro, such as `assert_eq!(free(), 1)`. The grammar keeps macro arguments as a flat list of tokens, so the extractor finds no call there. A Rust test usually calls the code under test inside `assert!` or `assert_eq!`, so a tested function can show no test as its caller. An agent that trusts the output then changes a function without its callers.

A prototype on the code of 2026-12-27, which resolves Rust imports (#344), adds 178 call edges to ripgrep 16.0.0 (1,717 to 1,895) and 91 to serde_json 1.0.157 (514 to 605). No edge goes away or changes its target.

- In ripgrep, 87 of the new edges have a file as the caller. rust-analyzer finds 1,361 callers inside `rgtest!` at the top level of a file. For 1,324 of them, `callers` now lists the file that holds them.
- rust-analyzer confirms 172 of the 178 edges. The other 6 are calls in code that a `#[cfg]` attribute turns off on the machine that made the answer key. A read of the source confirms them.

## What Changes

- The Rust extractor reads the arguments of a macro invocation as Rust. A call there gets the same call edge as a call outside a macro, with the same rules for its receiver and its arguments, and with the provenance `ast`.
- This holds for each macro whose arguments are in parentheses or brackets and parse as Rust with no error, also for a macro that the project declares. A macro inside the arguments of a macro is read too.
- The extractor reads no arguments that do not parse as Rust, no arguments in braces, and no arguments of a macro that never runs them, such as `cfg!`, `stringify!` and `quote!`, or that holds a pattern, such as `matches!`. It never guesses from tokens.
- A name that is declared inside macro arguments, such as a closure parameter, is a local for the calls there. It hides an import of the same name there, and nowhere else.
- A function that is declared inside macro arguments is read too. Its calls have the same caller as the other calls of the invocation, as the calls of a nested function have today.
- A macro invocation that is an item at the top level of a file has no function around it. A call in its arguments gets the file as its caller. `codegraph callers` can then list a file, which it does not do for any language today.
- The capability matrix names what the extractor reads in macro arguments and what it does not read.

Out of scope:

- The real case of the issue, `unwrap_begin` in ripgrep. Its callers write `msgs[0].unwrap_begin()`, and the type of `msgs[0]` is unknown, so the call gets no edge after this change either. Issue #514 covers a method call on a receiver of unknown type.
- The imports that the extractor does not follow: a glob import (#512), a path through a re-export (#513) and a `use` declaration in a function body. A call in macro arguments resolves through each other import as the same call outside a macro does.
- The wrong and missing edges of names in a function body that #579 and #582 list. They are the same inside a macro as outside one.
- `affected`. It lists only tests in Go test files (#590), so it lists no Rust test before or after this change.
- A macro in a `const` or `static` initializer, and a macro in an inline `mod` block. A plain call there gets no edge today.
- The items that a macro generates, and an edge from an invocation to the macro that it invokes.
- A change to the rules of pass 2. A call in macro arguments resolves as the same call outside a macro does.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `graph-index`: new requirements for the calls in the arguments of a Rust macro, for the arguments that the extractor does not read, for the names and the functions that macro arguments declare, and for the caller of a call in a macro at the top level of a file.

## Impact

- `internal/parser`, `internal/parser/cgo`: an optional interface for a parse of one byte range of a source, which the CGo parser implements. The `Parser` interface keeps its two methods.
- `internal/indexer/mainstream/rustextract`: the second parse of macro arguments, the skip list, the scopes of the names that the arguments declare, and the calls of a macro at the top level of a file.
- `internal/indexer`: no change to pass 2 or to the sync. A call edge can have a file node as its source.
- `internal/schema/extractor_revision_gen.go`: the indexer revision grows from the 19 of `main`, so each store is rebuilt one time.
- `internal/indexer/capability/matrix.go`, `docs/LANGUAGE-CAPABILITY-MATRIX.md`: the Rust rows.
- `corpora/observations.json`, `docs/CORPUS-MEASUREMENT.md`: no change, because no locked corpus has a Rust file. The recorded counts of pydantic, which has some, come from a run outside the locked set.
- A full index of a Rust repository takes longer, because each macro invocation costs one more parse of its arguments. The prototype uses 21% more CPU time on ripgrep and 16% more on serde_json.
- No new dependency.
