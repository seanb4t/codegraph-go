# Tasks

## 1. The summary

- [ ] 1.1 Add the function of design D1 that says whether a reason stands for a source file to `internal/schema/exclusion.go`, and the name of a reason. Add the table test `TestExclusionReasonsAreClassified` to `internal/schema`: it goes over all values of the enum, expects the class and the name of each, and fails for a value that is not in the table. Verify with `mise exec -- go test -count=1 -run TestExclusionReasonsAreClassified ./internal/schema/`. Covers: none
- [ ] 1.2 Add `internal/query/skipped.go` with `SkippedSources` of design D1, and fill the field `Skipped` of `StatusResult` in `Engine.Status`. Add the test `TestSkippedSources` to `internal/query/skipped_test.go`. It writes stores with records of each reason and compares the whole summary: the counts, the test files, the order of the rows and the other paths. One case has no record, and one has a store without `has_coverage`, where the field is nil. Verify with `mise exec -- go test -count=1 -run TestSkippedSources ./internal/query/`. Covers: Status claims nothing about an index with no record of skipped files

## 2. The output of status

- [ ] 2.1 Print the line of design D2 in `RenderStatusText`, in `RenderStatusMarkdown` and in `RenderStatus` of `internal/cli/present/status.go`, and add the key `skipped` of design D3. Add the flag `--skipped` to `internal/cli/status.go`, with its sections and its JSON fields. Add the scenario-shaped test `TestStatusSkippedForms` to `internal/cli`, with one case for each scenario of the requirements about `codegraph status`. Each case compares the whole output in plain, styled and JSON form with a text that the test writes out. The case with no skipped source file compares with the bytes of today, beside a case that prints the line. Verify with `mise exec -- go test -count=1 -run "TestStatus|TestRenderStatus" ./internal/cli/... ./internal/query/`. Covers: Status counts the skipped source files; Status in JSON carries the counts of the skipped source files; Status lists the skipped source files on request; Status claims nothing about an index with no record of skipped files
- [ ] 2.2 Add the scenario-shaped test `TestStatusToolSkippedLine` to `internal/mcp`, with one case for each scenario of the requirement. It calls the tool on a store with 2 skipped source files and on one with none, and compares the line and the absence of the paths. Explain the line in `internal/mcp/resources/status.md`. Verify with `mise exec -- go test -count=1 -run TestStatusToolSkippedLine ./internal/mcp/`. Verify by a read of `internal/mcp/resources/status.md`: a reader learns that a caller in a skipped file is in no answer, and which command lists the files. Covers: The status tool prints the skipped source files in one line

## 3. The note of affected

- [ ] 3.1 Add the note of design D4 to `Engine.Affected`, and name it in the help text of `internal/cli/affected.go`. Add the scenario-shaped test `TestAffectedNotesSkippedTests` to `internal/cli`, with one case for each scenario. Each case compares the whole output. Verify with `mise exec -- go test -count=1 -run TestAffected ./internal/cli/ ./internal/query/`. Covers: Affected says when the index skipped test files

## 4. Documents and integration

- [ ] 4.1 Name the line and the flag in `.claude/skills/codegraph/SKILL.md`. Verify by a read of `.claude/skills/codegraph/SKILL.md`: a reader learns that `codegraph status --skipped` lists the source files that no answer can hold. Covers: none
- [ ] 4.2 Run the golden suite. No golden file changes, because no fixture of it has a skipped source file. Verify with `mise exec -- task test:golden`. Covers: none
- [ ] 4.3 Run the whole suite and the linters. Verify with `mise exec -- task test lint`. Covers: none
- [ ] 4.4 Add the changelog fragment: `task changie -- new --interactive=false -k Features -b "codegraph status says how many source files the index skipped and why, codegraph status --skipped lists them, and affected prints a note when a skipped file is a test."` Verify with `git status --short .changes/unreleased`. Covers: none

## Workflow follow-up

- The pull request says `Refs #603`, because the issue stays open for `go-build-tags`.
- Put the output of `codegraph status` and `codegraph status --skipped` for holomush into the description of the implementation pull request.
- Archive the change after the implementation review approves it.
