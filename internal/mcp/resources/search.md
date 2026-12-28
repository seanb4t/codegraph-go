# codegraph_search

Lexically search symbol names/qualified names, returning locations only.

## Arguments

- `query` (string, required) — Search term.
- `kind` (string, optional) — Restrict to one node kind.
- `limit` (integer, optional) — Cap on results returned.
- `path` (string, optional) — Repo path (default: server cwd).

## Result

Markdown text.

A kind such as `function in tests` means a function in the module `tests` that its file declares, for example `mod tests { ... }` in Rust. The module is no part of the name: query `backslash`, not `tests::backslash`.
