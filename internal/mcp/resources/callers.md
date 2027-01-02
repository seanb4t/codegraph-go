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

## Go files with a build constraint

A location such as `open_nocgo.go:3 [!cgo]` in the list of definitions means that the Go file has the build constraint `!cgo`: only a build in which the expression is true takes the file. Two files with opposite constraints can declare one name, and the list then shows both copies.

A caller is listed for the one copy that is in the build of its own file. That build is the default build of the machine that made the index, with the fewest changes that the constraint of the file needs. So a caller in a file with no constraint is listed only for the copy of that machine, for example `open_darwin.go` and not `open_linux.go`. Before you change another copy, look at the callers of each copy.

## A caller of the kind `file`

A call can be outside each named function: at the top level of a file, or in a callback such as that of `it()` or of a Ginkgo suite. In Go, TypeScript, TSX, JavaScript and Rust, the caller of such a call is then a file. It has the kind `file`, its name is its path, and its line is 1. A file with many such calls of one symbol has one row. When a variable holds the function that makes the call, the row is the variable.

## Calls through an interface value

A call through a value of an interface type is not listed as a caller of a method that implements the interface. In Java, C#, PHP and Kotlin such a call is a caller of the method of the interface, when the index knows the type of the value. To find it, query the method of the interface. In Go, TypeScript, TSX, Rust and Swift the index does not store the call. Search the source for the calls of the method there.
