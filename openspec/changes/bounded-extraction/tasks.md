# Tasks

Run each task that uses a hostile input in a container with a memory limit of 3 GB and no swap, one at a time. A test of this change stays below 500 MB.

## 1. The depth of a tree

- [ ] 1.1 Add `MaxTreeDepth` and `ErrTreeTooDeep` to `internal/parser/parser.go`, with the contract of `Parser`, and the check of design D1 to `CGoParser.Parse`. Write the test `TestParseRefusesADeepTree` in `internal/parser/cgo/depth_test.go` first. For each grammar it parses an expression in 11,000 pairs of parentheses, or the deepest form that the grammar has, and expects the error. It parses one of 5,000 levels and expects a tree. It also finds the exact limit: a tree of 10,000 levels passes, and one more level does not. Verify with `mise exec -- go test -count=1 -run TestParseRefusesADeepTree ./internal/parser/cgo/`. Covers: none
- [ ] 1.2 Add the scenario-shaped test `TestDeepFileIsSkipped` to `internal/indexer/limits_test.go`, with one case for each scenario of the requirement and one file for each registered language. A language with no case fails the test. The case with 2,000,000 names runs in a child process with a stack limit of 64 MB, so that the fault of today fails the test and does not end it. Check one time by hand that the child fails without the check. Verify with `mise exec -- go test -count=1 -run TestDeepFileIsSkipped ./internal/indexer/`. Covers: A file that is nested too deeply does not stop a run

## 2. The text of a file

- [ ] 2.1 Add `MaxText`, `ErrTooMuchText` and the two counts of design D2 to `internal/indexer/nodeid/allocator.go`. Tests can set a lower limit. Write `TestDeclareStopsAtTheTextLimit` and `TestFinalizeCountsSharedText` in `internal/indexer/nodeid` first. The first expects that the total of the names stays below the limit plus one name. The second holds one string in many references and expects the error. Verify with `mise exec -- go test -count=1 -run 'TestDeclareStopsAtTheTextLimit|TestFinalizeCountsSharedText' ./internal/indexer/nodeid/`. Covers: none
- [ ] 2.2 Recover the panic in `extract.File` and build the cleared result, and take the mark of an internal error off `ErrTooMuchText` in `goextract.FinalizeIDs`. Write `TestFileKeepsOtherPanics` in `internal/indexer/extract` first. Verify with `mise exec -- go test -count=1 -run TestFileKeepsOtherPanics ./internal/indexer/extract/`. Covers: none
- [ ] 2.3 Add the scenario-shaped test `TestTextLimit` to `internal/indexer/limits_test.go`, with one case for each scenario and one for each registered language: a long owner name with many members, or a long type name with many uses where the language has no members. Each case lowers the limit, so that its source is smaller than 1 MB. A language with no case fails the test. Verify with `mise exec -- go test -count=1 -run TestTextLimit ./internal/indexer/`. Covers: The text that one file gives is bounded

## 3. The scanners

- [ ] 3.1 Move `tree-sitter-ruby` to commit `ad907a69` in `go.mod` and `go.sum` with `go get`, and check that no other line changes. Add `ErrTooManyIndents` and the check of design D3 to the Python parser. Write `TestScannerStateDoesNotEndARun` in `internal/indexer/limits_test.go` first, with one case for each scenario. Each case indexes in a child process, because the fault of today ends the process. Verify with `mise exec -- go test -count=1 -run TestScannerStateDoesNotEndARun ./internal/indexer/`. Covers: The state of a grammar scanner does not end a run
- [ ] 3.2 Add `TestIndentWidths` to `internal/parser/cgo`, for the count of the widths: tabs, a form feed, a carriage return, a backslash line, 380 and 381 widths. Verify with `mise exec -- go test -count=1 -run TestIndentWidths ./internal/parser/cgo/`. Covers: none

## 4. The sync

- [ ] 4.1 Add the scenario-shaped test `TestLimitSyncEquivalence` to `internal/indexer/sync_limits_test.go`, with `runSyncCases` and one case for each scenario, for the depth and for the text. Each case names the nodes and the `calls` edges after the sync, so a sync that changes nothing fails it. The case with no change counts the parses and expects 0. Verify with `mise exec -- go test -count=1 -run TestLimitSyncEquivalence ./internal/indexer/`. Covers: A sync treats a file over a limit as a full index does

## 5. The output

- [ ] 5.1 Read the failed file records in `Engine.SkippedSources`, as design D4 says, and add the failed files to `TestSkippedSourcesProperty`. Add the new scenarios to the tests of the skipped files in `internal/query` and `internal/cli`, for the line, the list, the JSON form, the styled form and the MCP tool. Verify with `mise exec -- go test -count=1 -run 'Skipped' ./internal/query/ ./internal/cli/... ./internal/mcp/`. Covers: Status counts the skipped source files; Status in JSON carries the counts of the skipped source files; Status lists the skipped source files on request
- [ ] 5.2 Add the new scenario of the note to the test of `affected`. Verify with `mise exec -- go test -count=1 -run TestAffectedNotesSkippedTests ./internal/cli/`. Covers: Affected says when the index skipped test files
- [ ] 5.3 Say in `internal/mcp/resources/status.md` that a file whose extraction failed counts as skipped. Verify with `mise exec -- go test -count=1 ./internal/mcp/`. Verify by a read of `internal/mcp/resources/status.md`: a reader learns that a symbol of such a file is in no answer. Covers: none

## 6. Measurements and integration

- [ ] 6.1 Index pebble, ripgrep and holomush, from fresh clones, with the binary of `main` and with that of this branch, one run at a time. Write the time, the peak memory and the counts of nodes and edges into a section `## Measurements` of the design. The counts are the same. Verify by a read of `openspec/changes/bounded-extraction/design.md`: a reader learns what the checks cost on three repositories of normal code, and that the counts of nodes and edges did not change. Covers: none
- [ ] 6.2 Measure the peak memory of the shapes of the issue before and after, and that of one file just below each limit, in the container, and write the numbers into the same section. If one file just below the text limit uses more than 1 GB, lower `MaxText` and bring the numbers to the operator. Verify by a read of `openspec/changes/bounded-extraction/design.md`: a reader learns the largest amount of memory that one file took below the limits, and the memory of each shape of the issue before and after. Covers: none
- [ ] 6.3 Count the depth and the text of each file of the locked corpora with the final code, and check that no file record of them holds a new error. Verify with `mise exec -- task corpora:drift`. Covers: none
- [ ] 6.4 Run `mise exec -- task indexer:revision` after the last edit of an indexer source. Verify with `mise exec -- task indexer:revision:drift`. Covers: none
- [ ] 6.5 Run the suite and then the linters, with one package at a time. Verify with `mise exec -- task test` and `mise exec -- task lint`. Covers: none
- [ ] 6.6 Add the changelog fragment: `task changie -- new --interactive=false -k Fixes -b "One source file that is nested very deeply, or whose names and types are very long, no longer ends an index run or uses gigabytes of memory; codegraph status names the file and the reason."` Verify with `git status --short .changes/unreleased`. Covers: none
