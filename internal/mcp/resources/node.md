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

A line `**Module:** tests` after the location means that the file declares the definition in the module `tests`, for example `mod tests { ... }` in Rust. The module is no part of the name: query `backslash`, not `tests::backslash`.
