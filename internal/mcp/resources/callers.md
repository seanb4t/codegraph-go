# codegraph_callers

List a symbol's reverse callers.

## Arguments

- `symbol` (string, required) — Symbol name.
- `file` (string, optional) — File path. Keeps the definitions of the symbol in the files whose path contains it. Without it, a name with several definitions reports across all of them: the result lists the definitions, and a Definition column names the definition of each row.
- `limit` (integer, optional) — Cap on results returned.
- `path` (string, optional) — Repo path (default: server cwd).
- `signature` (string, optional) — Parameter types that select one overload, for example `"String, Throwable"`. Without it, a name that has several overloads reports across all of them, with the overload each row belongs to.

## Result

Markdown text.

A kind such as `function in tests` means a function in the module `tests` that its file declares, for example `mod tests { ... }` in Rust. The module is no part of the name: query `backslash`, not `tests::backslash`.

## Calls through an interface value

A call through a value of an interface type is not listed as a caller of a method that implements the interface. In Java, C#, PHP and Kotlin such a call is a caller of the method of the interface, when the index knows the type of the value. To find it, query the method of the interface. In Go, TypeScript, TSX, Rust and Swift the index does not store the call. Search the source for the calls of the method there.
