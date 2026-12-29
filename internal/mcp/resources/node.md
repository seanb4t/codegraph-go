# codegraph_node

Show a symbol's signature, calls, and callers, or a line-numbered file read.

## Arguments

- `file` (string, optional) — File path — disambiguates symbol, or selects file-mode when symbol is omitted.
- `line` (integer, optional) — Line number — narrows an overloaded symbol to the definition containing (or nearest) this line.
- `path` (string, optional) — Repo path (default: server cwd).
- `signature` (string, optional) — Parameter types that select one overload, for example `"String, Throwable"`. Without it, a name that has several overloads lists each overload as a definition.
- `symbol` (string, optional) — Symbol name to look up (omit for a file-mode read).

## Result

Markdown text.

A line ``**Build:** `integration` `` after the location means that the Go file of the definition has a build constraint, and gives the whole constraint as one expression. A build takes the file only when the expression is true for it. A file with no such line is in each build. An entry under **Other definitions** has the constraint in brackets after its location, for example `open_linux.go:3 [linux]`. The constraint can come from a `//go:build` line, `// +build` lines, `import "C"` or a file name such as `open_linux.go`.

A line `**Module:** tests` after the location means that the file declares the definition in the module `tests`, for example `mod tests { ... }` in Rust. The module is no part of the name: query `backslash`, not `tests::backslash`.
