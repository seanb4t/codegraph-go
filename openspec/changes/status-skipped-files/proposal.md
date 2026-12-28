# Proposal: `status` shows which source files the index skipped

Issue: #603

## Why

The index leaves out Go files that no build of this machine takes, and source files over the size limit. No command says so. `codegraph status` prints the number of indexed files and "Index is up to date". A caller or a test in a skipped file is absent from `callers`, `impact` and `affected`, and the short answer looks complete.

holomush at `4695952df` has 343 skipped Go files on darwin/arm64, and 329 of them are test files. An agent that asks `affected` which tests to run misses each one.

The store has a record of each skipped path with its reason. Only the local web UI reads these records.

This change is the first of two for the issue. It needs no new index, so it can ship alone. The second change, `go-build-tags`, takes the tagged files into the index.

## What Changes

- `codegraph status` prints one line when the index skipped a source file:

  ```
    Skipped:   343 source files (build tag 343); list: codegraph status --skipped
  ```

- The MCP tool `codegraph_status` prints the same facts in one line. It gets no argument.
- `codegraph status --json` gets one object, `skipped`, with the number of skipped source files and the number for each reason.
- The new flag `codegraph status --skipped` lists each skipped source file with its reason. Paths that hold no supported language are counted by reason and not listed. In holomush these are 1,359 files with another extension.
- `codegraph affected` prints a note when the index skipped a test file of any language. The note is also in the field `notes` of `--json`. `--quiet` prints no note.
- A repository with no skipped source file gets the text of today. No line, field or value of today changes.

## Out of scope

- The index itself. No file comes in or goes out, and no store is rebuilt.
- The tag that a file asks for. The store records the system of the index and not the constraint, and this change prints what is recorded.
- Files with an extension that no language uses, and files that an ignore rule excludes. The default output does not mention them.
- Files that are in the index and failed to parse.
- The page of the web UI, which shows the records today.
- A note in `callers`, `callees` and `impact`.
- Tests found by annotation (#612) and tests in top-level callbacks (#613).

## Capabilities

### New Capabilities

- `index-status`: what `codegraph status` and `codegraph_status` report about the index, its counts and the files that it leaves out.

### Modified Capabilities

- `graph-queries`: `affected` says when the index skipped test files.

## Impact

- Code: `internal/query` (the summary of the records, the text and markdown of the status, `affected`), `internal/cli` and `internal/cli/present` (the flag and the styled form), `internal/mcp/resources/status.md`.
- Output: a new line in `status`, `codegraph_status` and `affected`, and a new key `skipped` in `status --json`. Each appears next to the output of today.
- Tokens: at most one line more for each call of `codegraph_status`.
- No new dependency, no change of the store, no new setting.
