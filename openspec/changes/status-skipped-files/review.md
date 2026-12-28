---
verdict: changes-requested
phase: plan
reviewed_at: 2026-12-28T20:51:16+00:00
head: 764a6a3228eeb22c3ec68f815962c3d0bc328002
round: 1
next_id: 18
lenses:
  spec-lint: ok
  plan-approach: ok
  plan-fit: ok
  plan-edges: ok
  verify: not-applicable
  second-opinion: not-applicable
---
# Review

## Questions

None.

## Intent

| item | source | requirements |
|---|---|---|
| `codegraph status` shows which files the index skipped and why. | goal | Status counts the skipped source files; Status lists the skipped source files on request; Status claims nothing about an index with no record of skipped files |
| Say what `status`, `status --json` and the MCP tool `codegraph_status` each print, and keep it short. | goal | Status counts the skipped source files; The status tool prints the skipped source files in one line; Status in JSON carries the counts of the skipped source files |
| Files with an extension that no language uses do not hide the Go files. | goal | Status counts the skipped source files; Status lists the skipped source files on request |
| Keep the list of skipped files very terse unless there is a --verbose option or some such. | goal | Status counts the skipped source files; Status lists the skipped source files on request |
| A user must be able to see that a test is missing from `affected`. Say whether Go needs a note. | goal | Affected says when the index skipped test files |
| `codegraph status` prints one line when the index skipped a source file. | what-changes | Status counts the skipped source files |
| The MCP tool `codegraph_status` prints the same facts in one line. It gets no argument. | what-changes | The status tool prints the skipped source files in one line |
| `codegraph status --json` gets one object, `skipped`, with the number of skipped source files and the number for each reason. | what-changes | Status in JSON carries the counts of the skipped source files; Status claims nothing about an index with no record of skipped files |
| The new flag `codegraph status --skipped` lists each skipped source file with its reason. Paths that hold no supported language are counted by reason and not listed. | what-changes | Status lists the skipped source files on request; Status claims nothing about an index with no record of skipped files |
| `codegraph affected` prints a note when the index skipped a test file of any language. The note is also in the field `notes` of `--json`. `--quiet` prints no note. | what-changes | Affected says when the index skipped test files |
| A repository with no skipped source file gets the text of today. No line, field or value of today changes. | what-changes | Status counts the skipped source files; The status tool prints the skipped source files in one line; Status in JSON carries the counts of the skipped source files; Affected says when the index skipped test files |

## Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|
| R-1 | plan-approach | blocker | in-change | D1 makes every form silent for a store with no coverage record, but the scenario needs `status --skipped` to say that the index does not record skipped files. | specs/index-status/spec.md > Scenario: An index of an old version — "the output says that the index does not record skipped files, and it does not say that none was skipped" | Limit the silence in D1 to the output without the flag, and give in D2 the sentence that `--skipped` prints for a nil field. |  | severity? should-fix 0.73 | unmet-requirement |
| R-2 | plan-fit | blocker | in-change | The new skipped.go needs the 'this index records exclusions' guard that coverage.go already holds twice. D1 and the Reuse row name no shared helper, so the plan adds a third copy. | internal/query/coverage.go:116 — "if meta == nil \|\| !meta.GetHasCoverage() {" | Name in D1 and in the Reuse row one Engine helper in coverage.go that reads IndexMeta and reports whether coverage is recorded. CoverageSummary, CoverageRows and the new summary all call it. |  | severity? suggestion 0.72 | drift |
| R-3 | plan-approach | should-fix | in-change | D2 gives `--skipped` a section with one row for each file and no text for zero files, so the design prints an empty section where the scenario needs a statement. | specs/index-status/spec.md > Scenario: No skipped source file — "the output says that the index skipped no source file" | Add to D2 the sentence that stands in the section when the index skipped no source file. |  |  | unmet-requirement |
| R-4 | plan-approach,plan-edges | should-fix | in-change | pap-3: The tasks say that no golden file changes, but the edit of `status.md` in task 2.2 changes the frozen transcript that holds its whole text, and no task updates that transcript.; ped-4: Task 4.2 says that no golden file changes and proves it with test:golden, which runs only testdata/golden. The transcript resources-read-status.golden holds the text of status.md, which task 2.2 edits, so a golden file does change, and the command does not run its suite. | tasks.md > 4. Documents and integration — "No golden file changes, because no fixture of it has a skipped source file." | pap-3: Add the update of `testdata/wireoracle/transcripts/resources-read-status.golden` and a run of `mise exec -- task test:wireoracle` to task 2.2, and limit the sentence in 4.2 to `testdata/golden`.; ped-4: Move the update of testdata/wireoracle/transcripts/resources-read-status.golden into task 2.2 and verify it with `mise exec -- task test:wireoracle`. In task 4.2, claim only that the status transcript call-status.golden and internal/cli/testdata/plain/status.golden stay unchanged, and run the suites that read them. |  |  | false-test |
| R-5 | plan-approach | should-fix | in-change | D4 answers whether Go needs a note with the statement that Go has no limit, but the code and the docs name one: a Ginkgo test in a function literal is not listed, and its user still sees no note. | design.md > D4: The note of `affected` — "The language has no limit that a note must explain, only files that are missing" | Correct the reason in D4: Go has the Ginkgo limit, which the help text names and #613 owns. List the missing note for it under `Not covered`. |  |  | wrong-behaviour |
| R-6 | plan-edges | should-fix | in-change | The list must be in path order, but the store iterates records by path length first, and no planned case tells the two orders apart. In the only scenario the first path is both shorter and lexically first, so a list with no sort passes. | specs/index-status/spec.md > Requirement: Status lists the skipped source files on request — "in the order of the paths" | In D1, say that skipped.go sorts the rows by path, because the store key has a length prefix. In task 1.2, give TestSkippedSources a short path that sorts last, such as `z.go` beside `a/long_name.go`, and expect `a/long_name.go` first. |  |  | unmet-requirement |
| R-7 | plan-edges | should-fix | in-change | No scenario or task tests the order of the reasons at its edges. The only case with two reasons is build tag 343 and size limit 1, where the order by number and the order by name are the same, so a sort by name alone passes. A tie is not tested. | specs/index-status/spec.md > Requirement: Status counts the skipped source files — "The reasons SHALL be in order of their number, the largest first, and then by name." | Add two cases to TestStatusSkippedForms in task 2.1: size limit 2 with build tag 1, which gives `size limit 2, build tag 1`, and one file of each, which gives `build tag 1, size limit 1`. |  |  | false-test |
| R-8 | plan-edges | should-fix | in-change | Task 2.2 compares the line and the absence of the paths, but the scenario also fixes the place of the line, directly after `**Files indexed:**`. A line at the end of the markdown passes the named proof. | specs/index-status/spec.md > Scenario: The tool on an index with skipped files — "directly after the line `**Files indexed:**`" | In task 2.2, let TestStatusToolSkippedLine compare the whole result text, or assert that the two lines are adjacent in that order. |  |  | false-test |
| R-9 | plan-edges | should-fix | in-change | Invariant I3 cannot hold for each input. The styled list drops control runes from a path and the plain list prints them, so the two forms differ on the path of the control character scenario. A test that asserts I3 there fails with correct code. | design.md > Invariants — "I3: The styled form without its colors equals the plain form." | Narrow I3 to paths with no control rune, and say in D2 what the plain list prints for such a path. In task 2.1, write out both forms for that case, with the plain form as the design then states it. |  |  | false-test |
| R-10 | plan-fit | should-fix | in-change | D1 has SkippedSources count the skipped test files, but D4 has Engine.Affected count them itself. That is two passes over the records, against the one-place goal. | design.md > D1: One summary of the skipped source files — "the number for each reason, the number of skipped test files, the rows in path order" | Say in D4, task 3.1 and the Reuse row that Engine.Affected reads the skipped test file number from the SkippedSources reader in skipped.go. Only that reader applies isTestPath and the has_coverage check. |  |  | drift |
| R-11 | plan-approach | suggestion | in-change | The definition of a skipped source file also takes in a Go file below `vendor/` or a dot-prefixed directory, which a name rule and no ignore rule leaves out, but D1 counts only build tag and size limit. | specs/index-status/spec.md > Requirement: Status counts the skipped source files — "a file with the extension of a supported language that the index left out for a reason other than an ignore rule" | Say in the requirement that a file below a pruned directory is not counted, and list it under `Not covered`: the walk records only the directory. |  | severity? should-fix 0.67 |  |
| R-12 | plan-edges | suggestion | in-change | `explore` still says that no covering tests were found for a Go symbol whose test file the index skipped, and neither `Not covered` nor `Out of scope` names `explore`. | design.md > Not covered — "A test that `callers` or `impact` misses. The line of `status` is the only sign there." | Add `explore` and its claim about covering tests to `Not covered` of design.md. |  | severity? should-fix 0.64 |  |
| R-13 | plan-edges | suggestion | in-change | I1 is a sum over an unbounded set of records, and TestSkippedSources checks it on fixed stores only. | design.md > Invariants — "I1: The numbers of `byReason` add up to `sourceFiles`, and `files` has that many rows." | Add a pgregory.net/rapid property to internal/query/skipped_test.go, in the form of internal/query/definitions_test.go: for generated records, byReason adds up to sourceFiles and to the number of rows, the rows are sorted by path, and sourceFiles plus the other paths is the number of records. |  |  |  |
| R-14 | plan-edges | suggestion | in-change | The note also changes the first line of `affected` when no test is found. NoTestsText then prints `no test files found` in place of `no test files affected`, and no scenario, decision or `Not covered` item says so. | design.md > D4: The note of `affected` — "puts the note before the notes about languages" | State in D4 that the first line changes with the note, and add a case to TestAffectedNotesSkippedTests with a skipped Go test and no affected test. |  | severity? should-fix 0.85 |  |
| R-15 | plan-edges | suggestion | in-change | `--skipped --json` on an index with no skipped source file has no defined value for `files` and `otherPaths`. The empty case can become `[]`, `null` or an absent key, and D3 makes these keys a compatibility surface. | design.md > D3: The JSON form — "With `--skipped` it also has `files`" | Say in D3 that the empty values are `[]` and `{}` and that the keys stay present with the flag. Name that value in the JSON form of the empty case of task 2.1. |  | severity? should-fix 0.67 |  |
| R-16 | plan-edges | suggestion | in-change | The order of the rows under `Other Skipped Paths:` is not stated. The scenario has one reason only, so output in the random order of a Go map would pass. | design.md > D2: The line and the list — "`Other Skipped Paths:` with one row for each reason" | Give these rows the order of the line, by number and then by name, and add a second reason with an equal number to the list case. |  |  |  |
| R-17 | plan-fit | suggestion | in-change | A flag like --all-kinds is also listed in the generated docs/CLI-REFERENCE.md. No decision or task regenerates it for --skipped or for the new affected help text. | design.md > Reuse — "The flag follows `--all-kinds` in `internal/cli/status.go`." | Add `task docs:cli` and the regenerated docs/CLI-REFERENCE.md to tasks 2.1 and 3.1. |  | severity? should-fix 0.76 |  |

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | 764a6a3228eeb22c3ec68f815962c3d0bc328002 | 934f4b1e95fa9707d7f577df8a888ec0cef3c6f9a94aba7cd9426d01e510d1be | 208e8f2372c8 | changes-requested | 17 | 0 | 0 | 0 |  |

## Judge

judge: 34 questions, 0.001 USD

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.

## Verification runs

None.

## Dropped

None.

## Lens notes

- plan-approach: No task regenerates `docs/CLI-REFERENCE.md`. `TestEveryRegisteredFlagIsAccountedFor` in `internal/cli/cli_reference_test.go` fails for the new flag `--skipped` until `task docs:cli` runs, and the new help text of `affected` also changes that file.
- plan-approach: `docs/LANGUAGE-CAPABILITY-MATRIX.md` line 126 says that `affected` prints a note in every language but Go. That is no longer the whole truth after this change, and no task names the file.
- plan-edges: I1: The numbers of byReason add up to sourceFiles, and files has that many rows \| enforced at internal/query/skipped.go (task 1.2) \| boundary test TestSkippedSources, no property (ped-6)
- plan-edges: I2: Each reason of the enum is classified, and a new one fails a test \| enforced at internal/schema/exclusion.go (task 1.1) \| boundary test TestExclusionReasonsAreClassified, which goes over the enum descriptor like the existing exclusion test
- plan-edges: I3: The styled form without its colors equals the plain form \| enforced at internal/cli/present/status.go (task 2.1) \| boundary test TestStatusSkippedForms, but the control character path refutes the sentence (ped-5)
- plan-edges: I4: The rows are always in path order \| enforced at none named, the store order is by length first \| boundary test none that separates the orders (ped-1)
- plan-edges: I5: The reasons are in order of number and then of name \| enforced at the shared function of D2 \| boundary test none (ped-2)
- plan-edges: I6: An index with no record never claims that nothing was skipped \| enforced at Engine.Status with a nil Skipped \| boundary test TestSkippedSources and TestStatusSkippedForms
- plan-edges: I7: codegraph_status never names a skipped file \| enforced at Engine.Status, rows only on request \| boundary test TestStatusToolSkippedLine
- plan-edges: I8: With no skipped source file the text output is that of today, byte for byte \| enforced at the renderers \| boundary test TestStatusSkippedForms and the status goldens
- plan-edges: I9: --quiet never prints the note \| enforced at the early return of internal/cli/affected.go \| boundary test TestAffectedNotesSkippedTests
- plan-edges: I10: The skipped note stands before the language notes \| enforced at Engine.Affected; limitNotes sorts by text, so the note must be added after it \| boundary test TestAffectedNotesSkippedTests
- plan-edges: TestStatusResultFieldSetIsUnchanged in internal/query/meta_test.go pins the fields of StatusResult and fails on the new field Skipped. The command of task 1.2 does not run it, and the one of task 2.1 does. Task 1.2 can name the fixture update.
- plan-edges: Past the limit of 10 findings: Go files under vendor/ or a dot directory fit the words of the definition in the first requirement and are not counted; the plain list prints a path with a newline as two rows; a reason from a newer index has no name in this binary; `affected` with no given file prints no note.
- plan-edges: No enforcement script exists for these invariants, so none was run.
- plan-fit: The order of the reasons in the line (count descending, then name) is what sortedCounts in internal/query/render_status.go gives, and pluralize in internal/query/render_markdown.go gives the singular and plural wording. The Reuse row for the line could name both; no new copy is planned in the artifacts.
- plan-fit: The other Reuse rows (coverage.go and its test, IsDirectoryExclusion, writeStatLine, Notes of AffectedResult, isTestPath) name the closest existing patterns. No existing Go helper gives the short name of an exclusion reason.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/index-status/spec.md","Scenario: An index of an old version"],"the output says that the index does not record skipped files, and it does not say that none was skipped"] | fixed | 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  | severity? should-fix 0.73 | D1 makes every form silent for a store with no coverage record, but the scenario needs `status --skipped` to say that the index does not record skipped files. |
| R-2 | 1 | 1 | blocker | in-change | drift | ["path","internal/query/coverage.go",116] | fixed | 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  | severity? suggestion 0.72 | The new skipped.go needs the 'this index records exclusions' guard that coverage.go already holds twice. D1 and the Reuse row name no shared helper, so the plan adds a third copy. |
| R-3 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/index-status/spec.md","Scenario: No skipped source file"],"the output says that the index skipped no source file"] | fixed | 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  |  | D2 gives `--skipped` a section with one row for each file and no text for zero files, so the design prints an empty section where the scenario needs a statement. |
| R-4 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["tasks.md","4. Documents and integration"],"No golden file changes, because no fixture of it has a skipped source file."] | fixed | 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  |  | pap-3: The tasks say that no golden file changes, but the edit of `status.md` in task 2.2 changes the frozen transcript that holds its whole text, and no task updates that transcript.; ped-4: Task 4.2 says that no golden file changes and proves it with test:golden, which runs only testdata/golden. The transcript resources-read-status.golden holds the text of status.md, which task 2.2 edits, so a golden file does change, and the command does not run its suite. |
| R-5 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D4: The note of `affected`"],"The language has no limit that a note must explain, only files that are missing"] | fixed | 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  |  | D4 answers whether Go needs a note with the statement that Go has no limit, but the code and the docs name one: a Ginkgo test in a function literal is not listed, and its user still sees no note. |
| R-6 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/index-status/spec.md","Requirement: Status lists the skipped source files on request"],"in the order of the paths"] | fixed | 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  |  | The list must be in path order, but the store iterates records by path length first, and no planned case tells the two orders apart. In the only scenario the first path is both shorter and lexically first, so a list with no sort passes. |
| R-7 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/index-status/spec.md","Requirement: Status counts the skipped source files"],"The reasons SHALL be in order of their number, the largest first, and then by name."] | fixed | 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  |  | No scenario or task tests the order of the reasons at its edges. The only case with two reasons is build tag 343 and size limit 1, where the order by number and the order by name are the same, so a sort by name alone passes. A tie is not tested. |
| R-8 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/index-status/spec.md","Scenario: The tool on an index with skipped files"],"directly after the line `**Files indexed:**`"] | fixed | 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  |  | Task 2.2 compares the line and the absence of the paths, but the scenario also fixes the place of the line, directly after `**Files indexed:**`. A line at the end of the markdown passes the named proof. |
| R-9 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["design.md","Invariants"],"I3: The styled form without its colors equals the plain form."] | fixed | 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  |  | Invariant I3 cannot hold for each input. The styled list drops control runes from a path and the plain list prints them, so the two forms differ on the path of the control character scenario. A test that asserts I3 there fails with correct code. |
| R-10 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","D1: One summary of the skipped source files"],"the number for each reason, the number of skipped test files, the rows in path order"] | fixed | 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  |  | D1 has SkippedSources count the skipped test files, but D4 has Engine.Affected count them itself. That is two passes over the records, against the one-place goal. |
| R-11 | 1 | 1 | suggestion | in-change |  | ["artifact",["specs/index-status/spec.md","Requirement: Status counts the skipped source files"],"a file with the extension of a supported language that the index left out for a reason other than an ignore rule"] | fixed | 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  | severity? should-fix 0.67 | The definition of a skipped source file also takes in a Go file below `vendor/` or a dot-prefixed directory, which a name rule and no ignore rule leaves out, but D1 counts only build tag and size limit. |
| R-12 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Not covered"],"A test that `callers` or `impact` misses. The line of `status` is the only sign there."] | fixed | 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  | severity? should-fix 0.64 | `explore` still says that no covering tests were found for a Go symbol whose test file the index skipped, and neither `Not covered` nor `Out of scope` names `explore`. |
| R-13 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Invariants"],"I1: The numbers of `byReason` add up to `sourceFiles`, and `files` has that many rows."] | fixed | 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  |  | I1 is a sum over an unbounded set of records, and TestSkippedSources checks it on fixed stores only. |
| R-14 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","D4: The note of `affected`"],"puts the note before the notes about languages"] | fixed | 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  | severity? should-fix 0.85 | The note also changes the first line of `affected` when no test is found. NoTestsText then prints `no test files found` in place of `no test files affected`, and no scenario, decision or `Not covered` item says so. |
| R-15 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","D3: The JSON form"],"With `--skipped` it also has `files`"] | fixed | 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  | severity? should-fix 0.67 | `--skipped --json` on an index with no skipped source file has no defined value for `files` and `otherPaths`. The empty case can become `[]`, `null` or an absent key, and D3 makes these keys a compatibility surface. |
| R-16 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","D2: The line and the list"],"`Other Skipped Paths:` with one row for each reason"] | fixed | 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  |  | The order of the rows under `Other Skipped Paths:` is not stated. The scenario has one reason only, so output in the random order of a Go map would pass. |
| R-17 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Reuse"],"The flag follows `--all-kinds` in `internal/cli/status.go`."] | fixed | 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  | severity? should-fix 0.76 | A flag like --all-kinds is also listed in the generated docs/CLI-REFERENCE.md. No decision or task regenerates it for --skipped or for the new affected help text. |

## Reviewed files

| path | content | patch |
|---|---|---|
| openspec/changes/status-skipped-files/.openspec.yaml | 867266e911a095cb857fa3849cbcd7ee207cff0b |  |
| openspec/changes/status-skipped-files/clarify.md | e070525bc110fcba56f5f8117d0b0aa5c46074d8 |  |
| openspec/changes/status-skipped-files/design.md | e187eee8b27e794c349a1badeddd8f5b27005342 |  |
| openspec/changes/status-skipped-files/explore.md | dc7893ede94ab63100933ab6bbc4b7e755f2a990 |  |
| openspec/changes/status-skipped-files/proposal.md | a030588606b540c19dc8c69f56bd55bda06381f9 |  |
| openspec/changes/status-skipped-files/specs/graph-queries/spec.md | 8f80051d70d631229b46376b3b87ed3e4178f2c5 |  |
| openspec/changes/status-skipped-files/specs/index-status/spec.md | 220ec210c23865502ac905dd8e2804e3ba9bb32f |  |
| openspec/changes/status-skipped-files/tasks.md | sha256:efd4af40622e541524f26036b1655fb1cc5b734ee8523689acb656a37a0cc3bf |  |
