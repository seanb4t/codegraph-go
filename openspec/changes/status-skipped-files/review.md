---
verdict: approve
phase: plan
reviewed_at: 2026-12-28T21:04:01+00:00
head: e3b7c8dbc2903628de1c8e5208aab4e56b8cffcc
round: 2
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

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | 764a6a3228eeb22c3ec68f815962c3d0bc328002 | 934f4b1e95fa9707d7f577df8a888ec0cef3c6f9a94aba7cd9426d01e510d1be | 208e8f2372c8 | changes-requested | 17 | 0 | 0 | 0 |  |
| 2 | plan | check | e3b7c8dbc2903628de1c8e5208aab4e56b8cffcc | 499c8ead1ac11c2b4a329ddd7aa7da81c81cba1a15ff7e214bb8e54a64db58c4 | c58f76bbfbdb | approve | 0 | 0 | 0 | 0 |  |

## Judge

judge: 0 questions, 0.000 USD

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.

## Verification runs

None.

## Dropped

None.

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
| openspec/changes/status-skipped-files/design.md | 4714823ae34b1954f8c12aaa5845544371dfc7ec |  |
| openspec/changes/status-skipped-files/explore.md | dc7893ede94ab63100933ab6bbc4b7e755f2a990 |  |
| openspec/changes/status-skipped-files/proposal.md | a030588606b540c19dc8c69f56bd55bda06381f9 |  |
| openspec/changes/status-skipped-files/specs/graph-queries/spec.md | 0068cf5b2a30cb1eca5252a770ae2b29ef285821 |  |
| openspec/changes/status-skipped-files/specs/index-status/spec.md | 79487efd1f9daa1a11aa9e1eaa27d2b8237b8c7f |  |
| openspec/changes/status-skipped-files/tasks.md | sha256:dd1f6f7e0d04dc5dfca89aa6ff6c5efdb479ab79287f645e42f4f43037b3d98f |  |
