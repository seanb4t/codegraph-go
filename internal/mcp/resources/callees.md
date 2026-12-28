# codegraph_callees

List a symbol's forward call targets.

## Arguments

- `symbol` (string, required) — Symbol name.
- `file` (string, optional) — File path. Keeps the definitions of the symbol in the files whose path contains it. Without it, a name with several definitions reports across all of them: the result lists the definitions, and a Definition column names the definition of each row.
- `limit` (integer, optional) — Cap on results returned.
- `path` (string, optional) — Repo path (default: server cwd).
- `signature` (string, optional) — Parameter types that select one overload, for example `"String, Throwable"`. Without it, a name that has several overloads reports across all of them, with the overload each row belongs to.

## Result

Markdown text.

A kind such as `function in tests` means a function in the module `tests` that its file declares, for example `mod tests { ... }` in Rust. The module is no part of the name: query `backslash`, not `tests::backslash`.
