# codegraph_status

Report index health and counts.

## Arguments

- `path` (string, optional) — Repo path (default: server cwd).

## Result

Markdown text.

## Files that the index skipped

The line `**Files skipped:**` gives the number of source files that the index left out, for their size or for a Go file name that the go command ignores, such as `_draft.go`. The line is missing when there is no such file, and when an old index does not record the files that it skipped. No tool knows a symbol, a call or a test in a skipped file, so a caller there is in no answer. The command `codegraph status --skipped` lists the files.
