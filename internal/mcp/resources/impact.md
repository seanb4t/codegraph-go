# codegraph_impact

Depth-bounded reverse blast radius of a symbol.

## Arguments

- `symbol` (string, required) — Symbol name.
- `file` (string, optional) — File path. Keeps the definitions of the symbol in the files whose path contains it. Without it, a name with several definitions reports across all of them: the result lists the definitions, and a Definition column names the definition of each row.
- `depth` (integer, optional) — BFS depth (default 2, max 50).
- `path` (string, optional) — Repo path (default: server cwd).
- `signature` (string, optional) — Parameter types that select one overload, for example `"String, Throwable"`. Without it, a name that has several overloads reports across all of them, with the overload each row belongs to.

## Result

Markdown text.

A kind such as `function in tests` means a function in the module `tests` that its file declares, for example `mod tests { ... }` in Rust. The module is no part of the name: query `backslash`, not `tests::backslash`.

## A caller of the kind `file`

A call can be outside each named function: at the top level of a file, or in a callback such as that of `it()` or of a Ginkgo suite. In Go, TypeScript, TSX, JavaScript and Rust, the caller of such a call is then a file. It has the kind `file`, its name is its path, and its line is 1. A file with many such calls of one symbol has one row, and the walk continues from it. When a variable holds the function that makes the call, the row is the variable.

## Calls through an interface value

The walk does not continue from a method that implements an interface to a call through a value of the interface type. In Java, C#, PHP and Kotlin such a call is a caller of the method of the interface, when the index knows the type of the value. To find what depends on it, query the method of the interface. In Go, TypeScript, TSX, Rust and Swift the index does not store the call. Search the source for the calls of the method there.
