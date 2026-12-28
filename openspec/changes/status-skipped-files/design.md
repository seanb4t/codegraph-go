# Design: skipped source files in `status`

## Context

See `proposal.md` for the reason. The walk of the indexer writes one `ExcludedFile` record for each path that it leaves out, with a reason, a detail and a size. `Meta.has_coverage` says that a store has these records. `internal/query/coverage.go` reads them for the local web UI, as counts (`CoverageSummary`) and as pages of rows (`CoverageRows`).

`status` has three forms. `RenderStatusText` and `RenderStatusMarkdown` in `internal/query/render_status.go` give the plain text and the markdown of MCP, and `RenderStatus` in `internal/cli/present/status.go` gives the styled text. All three read one `StatusResult`.

The walk decides an ignore rule and the extension before the build constraint and the size. So a record with the reason build tag or size limit always stands for a file of a supported language that no ignore rule excludes.

## Goals / Non-Goals

**Goals:**

- One line in the default output, and none when nothing is missing.
- One place that decides which records are source files. The line, the list, the JSON form and the note of `affected` read it.

**Non-Goals:**

- New facts in the store.
- A second list for the web UI. Its page shows all records today.

## Decisions

### D1: One summary of the skipped source files

A new file `internal/query/skipped.go` reads the `ExcludedFile` records one time and gives a `SkippedSources`: the number of source files, the number for each reason, the number of skipped test files, the rows, and the number of the other paths for each reason. It sorts the rows by path, because the keys of the store order them by the length of the path first. Whether a reason stands for a source file is a function next to `IsDirectoryExclusion` in `internal/schema/exclusion.go`: build tag and size limit do. It lists each reason of the enum, and a test fails for a reason that it does not know.

`Engine.Status` puts the counts into the new field `Skipped` of `StatusResult`. A store without `Meta.has_coverage` leaves the field nil. The output without `--skipped` then says nothing, and `--skipped` prints the sentence of D2. The check of `has_coverage` stands two times in `internal/query/coverage.go`. It becomes one helper of `Engine` there, which `CoverageSummary`, `CoverageRows` and the new summary call. The rows are in the result only when the caller asks for them, so `codegraph_status` never holds them.

The name of a reason in JSON is the name of the enum value without its prefix, in lower case and with `-`: `build-tag`, `size-limit`, `unsupported-extension`, `dir-dotprefix`. `gitignored` and `dir-gitignored` in the specs of today have this form. In text, `-` is a space.

Alternatives:

- `CoverageSummary` for the line. It also counts the indexed files with a second pass over all `File` records, and it does not separate source files from other paths.
- All skipped paths in the line. In holomush, 1,359 paths of other languages then stand before the 343 Go files.

### D2: The line and the list

The line stands after `Files:`, because it answers how complete that number is. `writeStatLine` prints it in both text forms, with the label `Skipped`. One function gives the text after the label, and all three forms call it. `sortedCounts` gives the order of the reasons, and `pluralize` the word `file` or `files`.

`--skipped` adds two sections at the end: `Skipped Source Files:` with one row for each file, and `Other Skipped Paths:` with one row for each reason, in the order of the line. A section with no row is left out. With no skipped source file, the line `The index skipped no source file.` takes the place of the first section. For a store with no record, the line `The index does not record skipped files; run codegraph index to record them.` takes the place of both. A row is the path, two spaces and the reason. The reason of a build tag is `build tag, not in a <detail> build`, where the detail is the system in the record. The reason of a size limit is `size limit, <n> bytes`, from the size in the record. The styled form cleans each path with `sanitizeControl`, as the other rows do. The plain form prints a path as it is, as each plain output of today does.

The flag is a flag of the CLI only, like `--all-kinds`. The operator chose the name `--skipped` over `--verbose`, because it names what it adds.

Alternatives:

- A new command. The facts are the state of the index, and `status` is the command for that.
- An argument of the MCP tool. An agent can run the command that the line names. An argument costs tokens in each session, because a client sends the schema of each tool.

### D3: The JSON form

`StatusResult` gets the key `skipped` with `sourceFiles` and `byReason`. With `--skipped` it also has `files`, each with `path`, `reason` and `detail`, and `otherPaths` from a reason to a number. The key is absent when the store has no such records. It is present with zero when nothing was skipped, so a script can tell the two apart. With `--skipped`, `files` and `otherPaths` are always in the object, as `[]` and `{}` when they are empty.

The keys are a compatibility surface from the first release on. A later reason is a new key in `byReason`.

### D4: The note of `affected`

`Engine.Affected` reads the number of skipped test files from the `SkippedSources` of D1, and puts the note before the notes about languages. Only `SkippedSources` applies `isTestPath`, the function that knows the names of test files in each language. With a note, `NoTestsText` begins the output with `no test files found` in place of `no test files affected`, as it does today for a note about a language. The note does not depend on the files of the query, because the index cannot know what a skipped file calls. `--quiet` prints no note today, and that covers this one.

Go gets no note about its language here. It has one limit: a Ginkgo test in a function literal is not listed. The help text of `affected` names it, and #613 is about it.

## Risks / Trade-offs

- [The line shows for each Go repository with files for another system, and a reader stops seeing it] → It is one line, and the change `go-build-tags` takes these files in.
- [An agent asks for the list in a repository with thousands of skipped files] → The list comes only on request, and the line gives its length first.
- [The text of a build tag names the system and not the tag] → The record holds no tag. The operator accepted this, because `go-build-tags` removes the case.

## Migration Plan

None. The change reads records that each store of a current version has. A rollback removes the line, the key and the note.

## Requirement map

| Requirement | Decision |
|---|---|
| Status counts the skipped source files | D1, D2 |
| The status tool prints the skipped source files in one line | D2 |
| Status in JSON carries the counts of the skipped source files | D1, D3 |
| Status lists the skipped source files on request | D2, D3 |
| Status claims nothing about an index with no record of skipped files | D1, D3 |
| Affected says when the index skipped test files | D4 |

## Reuse

- `internal/query/skipped.go` (new) follows `internal/query/coverage.go`: it reads the store and never the disk.
- `internal/query/skipped_test.go` (new) follows `internal/query/coverage_test.go`.
- The helper for `has_coverage` replaces the two checks in `internal/query/coverage.go`.
- The test for each reason follows `IsDirectoryExclusion` in `internal/schema/exclusion.go`.
- The line uses `writeStatLine`, `formatNumber` and `sortedCounts` of `internal/query/render_status.go`, `pluralize` of `internal/query/render_markdown.go`, and their copies in `internal/cli/present/status.go`.
- The flag follows `--all-kinds` in `internal/cli/status.go`, and `task docs:cli` writes it into `docs/CLI-REFERENCE.md`.
- The note uses `Notes` of `AffectedResult` in `internal/query/traverse.go`, and the summary uses `isTestPath` in `internal/query/testfile.go`.

## Invariants

- I1: The numbers of `byReason` add up to `sourceFiles`, and `files` has that many rows. Enforced: `internal/query/skipped.go`. Test: `TestSkippedSourcesProperty`.
- I2: Each reason of the enum is either a source file reason or not, and a new reason fails a test until it is placed. Enforced: `internal/schema/exclusion.go`. Test: `TestExclusionReasonsAreClassified`.
- I3: The styled form without its colors equals the plain form, for paths with no control character. Enforced: `internal/cli/present/status.go`. Test: `TestStatusSkippedForms`.

## Not covered

- A file that is in the index and failed to parse. It has a file record, and its failure is no exclusion.
- A test that `callers`, `impact` or `explore` misses. `explore` still prints `no covering tests found` for a symbol whose test file the index skipped. The line of `status` is the only sign there.
- A source file below a directory that the walk does not enter, such as `vendor/` or `.git/`. The index records only the directory, and `Other Skipped Paths:` counts it.
- A note of `affected` about a Ginkgo test in a function literal (#613).
- A skipped file that a query names. `codegraph node` says that it finds no symbol, as today.
- The time between a change on disk and the next sync. The line shows the state of the last walk.
