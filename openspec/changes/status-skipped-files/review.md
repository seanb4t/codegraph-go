---
verdict: approve
phase: implementation
reviewed_at: 2026-12-28T23:12:08+00:00
head: 220544b28a6189eb810d4ab3c218db5b52d6def1
round: 3
next_id: 18
lenses:
  spec-lint: not-applicable
  plan-approach: not-applicable
  plan-fit: not-applicable
  plan-edges: not-applicable
  verify: ok
  second-opinion: not-applicable
---
# Review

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
| 3 | implementation | pass | 220544b28a6189eb810d4ab3c218db5b52d6def1 | f5dccd8ac8e7a64e2d4cf0805f51d5e88fbefc261f5a5b7b7120b340d4127d66 | c58f76bbfbdb | approve | 0 | 0 | 0 | 17 |  |

## Judge

judge: 0 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| Affected says when the index skipped test files | MET | internal/query/skipped.go:62 — "if !schema.IsSourceExclusion(x.GetReason()) {"; internal/query/skipped.go:68 — "if isTestPath(x.GetPath()) {"; internal/query/skipped.go:111 — "the index skipped %s test %s, so a test can be missing; see codegraph status --skipped"; internal/query/traverse.go:969 — "notes = slices.Insert(notes, 0, note)"; internal/cli/affected.go:181 — "fmt.Fprintf(out, "note: %s\\n", note)"; internal/cli/affected_skipped_test.go:96 — "if got := run(tc.args...); got != tc.want {"; internal/cli/affected_skipped_test.go:102 — "if got := stripInstallSGR(run("--color=always")); got != tc.want {" |  | 3 |
| Status counts the skipped source files | MET | internal/query/skipped.go:62 — "if !schema.IsSourceExclusion(x.GetReason()) {"; internal/query/skipped.go:98 — "for _, kc := range sortedCounts(s.ByReason) {"; internal/query/render_status.go:308 — "if skipped := r.Skipped.Summary(); skipped != "" {"; internal/cli/present/status.go:182 — "writeStatLine(&b, pal, "Skipped", skipped)"; internal/cli/status_skipped_test.go:137 — "Skipped:   344 source files (build tag 343, size limit 1); list: codegraph status --skipped"; internal/cli/status_skipped_test.go:277 — "if form.got != form.want {" |  | 3 |
| The status tool prints the skipped source files in one line | MET | internal/query/render_status.go:366 — "fmt.Fprintf(&b, "**Files skipped:** %s\\n", skipped)"; internal/mcp/tools.go:371 — "Path string `json:"path,omitempty" jsonschema:"Repo path (default: server cwd)"`"; internal/mcp/status_skipped_test.go:35 — "**Files skipped:** 2 source files (build tag 2); list: codegraph status --skipped"; internal/mcp/status_skipped_test.go:56 — "if got != tc.want {" |  | 3 |
| Status in JSON carries the counts of the skipped source files | MET | internal/query/status.go:67 — "Skipped          *SkippedSources   `json:"skipped,omitempty"`"; internal/query/status.go:367 — "skipped.Files, skipped.OtherPaths = nil, nil"; internal/schema/exclusion.go:47 — "name := strings.TrimPrefix(r.String(), "EXCLUSION_REASON_")"; internal/cli/status_skipped_test.go:169 — ""skipped":{"sourceFiles":343,"byReason":{"build-tag":343}}"; internal/cli/status_skipped_test.go:163 — ""skipped":{"sourceFiles":0,"byReason":{}}" |  | 3 |
| Status lists the skipped source files on request | MET | internal/query/skipped.go:77 — "slices.SortFunc(s.Files, func(a, b SkippedFile) int { return cmp.Compare(a.Path, b.Path) })"; internal/query/skipped.go:149 — "for _, kc := range sortedCounts(s.OtherPaths) {"; internal/cli/status.go:82 — "if result.Skipped, err = eng.SkippedSources(); err != nil {"; internal/cli/present/status.go:211 — "pal.Path.Render(sanitizeControl(f.Path)), sanitizeControl(f.Text())"; internal/cli/status_skipped_test.go:176 — "gen/big.go  size limit, 5,242,880 bytes"; internal/cli/status_skipped_test.go:193 — "a/long_name.go  build tag, not in a linux/amd64 build"; internal/cli/status_skipped_test.go:206 — "The index skipped no source file."; internal/cli/status_skipped_test.go:223 — "a[31m.go  build tag, not in a linux[31m/amd64 build" |  | 3 |
| Status claims nothing about an index with no record of skipped files | MET | internal/query/coverage.go:109 — "if err != nil \|\| !meta.GetHasCoverage() {"; internal/query/skipped.go:136 — "return "\\n" + NoSkippedRecordText + "\\n""; internal/cli/present/status.go:205 — "b.WriteString("\\n" + query.NoSkippedRecordText + "\\n")"; internal/cli/status_skipped_test.go:237 — "The index does not record skipped files; run codegraph index to record them."; internal/cli/status_skipped_test.go:231 — "json:          statusJSONOfOneFile("")," |  | 3 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| Skipped test files | internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/skipped test files | covered | pass | 3 |
| One skipped test file of another language | internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/one skipped test file of another language | covered | pass | 3 |
| No affected test | internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/no affected test | covered | pass | 3 |
| A skipped file that is no test | internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/a skipped file that is no test | covered | pass | 3 |
| The note in JSON | internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/the note in JSON | covered | pass | 3 |
| Two notes | internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/two notes | covered | pass | 3 |
| Quiet | internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/quiet | covered | pass | 3 |
| Files with a build constraint and a large file | internal/cli/status_skipped_test.go: TestStatusSkippedForms/files with a build constraint and a large file | covered | pass | 3 |
| The order of the reasons | internal/cli/status_skipped_test.go: TestStatusSkippedForms/the order of the reasons | covered | pass | 3 |
| Two reasons with one number | internal/cli/status_skipped_test.go: TestStatusSkippedForms/two reasons with one number | covered | pass | 3 |
| One skipped file | internal/cli/status_skipped_test.go: TestStatusSkippedForms/one skipped file | covered | pass | 3 |
| Paths of no supported language | internal/cli/status_skipped_test.go: TestStatusSkippedForms/paths of no supported language | covered | pass | 3 |
| A directory that the walk does not enter | internal/cli/status_skipped_test.go: TestStatusSkippedForms/a directory that the walk does not enter | covered | pass | 3 |
| The styled form | internal/cli/status_skipped_test.go: TestStatusSkippedForms/files with a build constraint and a large file | covered | pass | 3 |
| The tool on an index with skipped files | internal/mcp/status_skipped_test.go: TestStatusToolSkippedLine/an index with skipped files | covered | pass | 3 |
| The tool on an index with no skipped source file | internal/mcp/status_skipped_test.go: TestStatusToolSkippedLine/an index with no skipped source file | covered | pass | 3 |
| The counts | internal/cli/status_skipped_test.go: TestStatusSkippedForms/the counts in JSON | covered | pass | 3 |
| Nothing skipped | internal/cli/status_skipped_test.go: TestStatusSkippedForms/paths of no supported language | covered | pass | 3 |
| The list | internal/cli/status_skipped_test.go: TestStatusSkippedForms/the list | covered | pass | 3 |
| The list in JSON | internal/cli/status_skipped_test.go: TestStatusSkippedForms/the list | covered | pass | 3 |
| The order of the list | internal/cli/status_skipped_test.go: TestStatusSkippedForms/the order of the list | covered | pass | 3 |
| No skipped source file | internal/cli/status_skipped_test.go: TestStatusSkippedForms/no skipped path | covered | pass | 3 |
| A path with a control character | internal/cli/status_skipped_test.go: TestStatusSkippedForms/a path with a control character | covered | pass | 3 |
| An index of an old version | internal/cli/status_skipped_test.go: TestStatusSkippedForms/the list of an index of an old version | covered | pass | 3 |

### Not run

None.

## Verification runs

- exit 0: `mise exec -- go test -count=1 -run TestExclusionReasonsAreClassified ./internal/schema/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestSkippedSources|TestStatusResultFieldSetIsUnchanged|TestCoverage" ./internal/query/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestStatus|TestRenderStatus|TestEveryRegisteredFlagIsAccountedFor" ./internal/cli/... ./internal/query/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run TestStatusToolSkippedLine ./internal/mcp/` (round 3)
- exit 0: `mise exec -- task test:wireoracle` (round 3)
- exit 0: `mise exec -- go test -count=1 -run TestAffected ./internal/cli/ ./internal/query/` (round 3)
- exit 0: `mise exec -- go test -count=1 ./internal/cli/` (round 3)
- exit 0: `mise exec -- task test:golden test:wireoracle` (round 3)
- exit 0: `mise exec -- task test lint` (round 3)
- exit 0: `git status --short .changes/unreleased` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestAffectedNotesSkippedTests$/^skipped_test_files$' ./internal/cli/ # internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/skipped test files` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestAffectedNotesSkippedTests$/^one_skipped_test_file_of_another_language$' ./internal/cli/ # internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/one skipped test file of another language` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestAffectedNotesSkippedTests$/^no_affected_test$' ./internal/cli/ # internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/no affected test` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestAffectedNotesSkippedTests$/^a_skipped_file_that_is_no_test$' ./internal/cli/ # internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/a skipped file that is no test` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestAffectedNotesSkippedTests$/^the_note_in_JSON$' ./internal/cli/ # internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/the note in JSON` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestAffectedNotesSkippedTests$/^two_notes$' ./internal/cli/ # internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/two notes` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestAffectedNotesSkippedTests$/^quiet$' ./internal/cli/ # internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/quiet` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestStatusSkippedForms$/^files_with_a_build_constraint_and_a_large_file$' ./internal/cli/ # internal/cli/status_skipped_test.go: TestStatusSkippedForms/files with a build constraint and a large file` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestStatusSkippedForms$/^the_order_of_the_reasons$' ./internal/cli/ # internal/cli/status_skipped_test.go: TestStatusSkippedForms/the order of the reasons` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestStatusSkippedForms$/^two_reasons_with_one_number$' ./internal/cli/ # internal/cli/status_skipped_test.go: TestStatusSkippedForms/two reasons with one number` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestStatusSkippedForms$/^one_skipped_file$' ./internal/cli/ # internal/cli/status_skipped_test.go: TestStatusSkippedForms/one skipped file` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestStatusSkippedForms$/^paths_of_no_supported_language$' ./internal/cli/ # internal/cli/status_skipped_test.go: TestStatusSkippedForms/paths of no supported language` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestStatusSkippedForms$/^a_directory_that_the_walk_does_not_enter$' ./internal/cli/ # internal/cli/status_skipped_test.go: TestStatusSkippedForms/a directory that the walk does not enter` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestStatusToolSkippedLine$/^an_index_with_skipped_files$' ./internal/mcp/ # internal/mcp/status_skipped_test.go: TestStatusToolSkippedLine/an index with skipped files` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestStatusToolSkippedLine$/^an_index_with_no_skipped_source_file$' ./internal/mcp/ # internal/mcp/status_skipped_test.go: TestStatusToolSkippedLine/an index with no skipped source file` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestStatusSkippedForms$/^the_counts_in_JSON$' ./internal/cli/ # internal/cli/status_skipped_test.go: TestStatusSkippedForms/the counts in JSON` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestStatusSkippedForms$/^the_list$' ./internal/cli/ # internal/cli/status_skipped_test.go: TestStatusSkippedForms/the list` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestStatusSkippedForms$/^the_order_of_the_list$' ./internal/cli/ # internal/cli/status_skipped_test.go: TestStatusSkippedForms/the order of the list` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestStatusSkippedForms$/^no_skipped_path$' ./internal/cli/ # internal/cli/status_skipped_test.go: TestStatusSkippedForms/no skipped path` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestStatusSkippedForms$/^a_path_with_a_control_character$' ./internal/cli/ # internal/cli/status_skipped_test.go: TestStatusSkippedForms/a path with a control character` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestStatusSkippedForms$/^the_list_of_an_index_of_an_old_version$' ./internal/cli/ # internal/cli/status_skipped_test.go: TestStatusSkippedForms/the list of an index of an old version` (round 3)

## Dropped

None.

## Lens notes

- verify: The three read checks of tasks.md hold: internal/mcp/resources/status.md line 15, .claude/skills/codegraph/SKILL.md line 20 and docs/LANGUAGE-CAPABILITY-MATRIX.md line 126 each make the stated point.
- verify: unlisted-edge: affected on a store without has_coverage prints no note, and does not say that the index cannot tell whether it skipped a test file.
- verify: unlisted-edge: go/build MatchFile also refuses a Go file whose name starts with an underscore or a dot, so the walk records it with the reason build tag. status counts it, and --skipped prints the build tag text for it. No scenario covers such a file.
- verify: status --skipped --json on a store with no coverage record prints no key skipped and no sentence. The requirement asks for exactly that in the JSON form, so the sentence is in the text forms alone.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["specs/index-status/spec.md","Scenario: An index of an old version"],"the output says that the index does not record skipped files, and it does not say that none was skipped"] | resolved | resolved in round 3 from fixed 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  | severity? should-fix 0.73 | D1 makes every form silent for a store with no coverage record, but the scenario needs `status --skipped` to say that the index does not record skipped files. |
| R-2 | 1 | 3 | blocker | in-change | drift | ["path","internal/query/coverage.go",116] | resolved | resolved in round 3 from fixed 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  | severity? suggestion 0.72 | The new skipped.go needs the 'this index records exclusions' guard that coverage.go already holds twice. D1 and the Reuse row name no shared helper, so the plan adds a third copy. |
| R-3 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/index-status/spec.md","Scenario: No skipped source file"],"the output says that the index skipped no source file"] | resolved | resolved in round 3 from fixed 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  |  | D2 gives `--skipped` a section with one row for each file and no text for zero files, so the design prints an empty section where the scenario needs a statement. |
| R-4 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["tasks.md","4. Documents and integration"],"No golden file changes, because no fixture of it has a skipped source file."] | resolved | resolved in round 3 from fixed 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  |  | pap-3: The tasks say that no golden file changes, but the edit of `status.md` in task 2.2 changes the frozen transcript that holds its whole text, and no task updates that transcript.; ped-4: Task 4.2 says that no golden file changes and proves it with test:golden, which runs only testdata/golden. The transcript resources-read-status.golden holds the text of status.md, which task 2.2 edits, so a golden file does change, and the command does not run its suite. |
| R-5 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D4: The note of `affected`"],"The language has no limit that a note must explain, only files that are missing"] | resolved | resolved in round 3 from fixed 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  |  | D4 answers whether Go needs a note with the statement that Go has no limit, but the code and the docs name one: a Ginkgo test in a function literal is not listed, and its user still sees no note. |
| R-6 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/index-status/spec.md","Requirement: Status lists the skipped source files on request"],"in the order of the paths"] | resolved | resolved in round 3 from fixed 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  |  | The list must be in path order, but the store iterates records by path length first, and no planned case tells the two orders apart. In the only scenario the first path is both shorter and lexically first, so a list with no sort passes. |
| R-7 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["specs/index-status/spec.md","Requirement: Status counts the skipped source files"],"The reasons SHALL be in order of their number, the largest first, and then by name."] | resolved | resolved in round 3 from fixed 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  |  | No scenario or task tests the order of the reasons at its edges. The only case with two reasons is build tag 343 and size limit 1, where the order by number and the order by name are the same, so a sort by name alone passes. A tie is not tested. |
| R-8 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["specs/index-status/spec.md","Scenario: The tool on an index with skipped files"],"directly after the line `**Files indexed:**`"] | resolved | resolved in round 3 from fixed 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  |  | Task 2.2 compares the line and the absence of the paths, but the scenario also fixes the place of the line, directly after `**Files indexed:**`. A line at the end of the markdown passes the named proof. |
| R-9 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["design.md","Invariants"],"I3: The styled form without its colors equals the plain form."] | resolved | resolved in round 3 from fixed 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  |  | Invariant I3 cannot hold for each input. The styled list drops control runes from a path and the plain list prints them, so the two forms differ on the path of the control character scenario. A test that asserts I3 there fails with correct code. |
| R-10 | 1 | 3 | should-fix | in-change | drift | ["artifact",["design.md","D1: One summary of the skipped source files"],"the number for each reason, the number of skipped test files, the rows in path order"] | resolved | resolved in round 3 from fixed 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  |  | D1 has SkippedSources count the skipped test files, but D4 has Engine.Affected count them itself. That is two passes over the records, against the one-place goal. |
| R-11 | 1 | 3 | suggestion | in-change |  | ["artifact",["specs/index-status/spec.md","Requirement: Status counts the skipped source files"],"a file with the extension of a supported language that the index left out for a reason other than an ignore rule"] | resolved | resolved in round 3 from fixed 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  | severity? should-fix 0.67 | The definition of a skipped source file also takes in a Go file below `vendor/` or a dot-prefixed directory, which a name rule and no ignore rule leaves out, but D1 counts only build tag and size limit. |
| R-12 | 1 | 3 | suggestion | in-change |  | ["artifact",["design.md","Not covered"],"A test that `callers` or `impact` misses. The line of `status` is the only sign there."] | resolved | resolved in round 3 from fixed 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  | severity? should-fix 0.64 | `explore` still says that no covering tests were found for a Go symbol whose test file the index skipped, and neither `Not covered` nor `Out of scope` names `explore`. |
| R-13 | 1 | 3 | suggestion | in-change |  | ["artifact",["design.md","Invariants"],"I1: The numbers of `byReason` add up to `sourceFiles`, and `files` has that many rows."] | resolved | resolved in round 3 from fixed 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  |  | I1 is a sum over an unbounded set of records, and TestSkippedSources checks it on fixed stores only. |
| R-14 | 1 | 3 | suggestion | in-change |  | ["artifact",["design.md","D4: The note of `affected`"],"puts the note before the notes about languages"] | resolved | resolved in round 3 from fixed 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  | severity? should-fix 0.85 | The note also changes the first line of `affected` when no test is found. NoTestsText then prints `no test files found` in place of `no test files affected`, and no scenario, decision or `Not covered` item says so. |
| R-15 | 1 | 3 | suggestion | in-change |  | ["artifact",["design.md","D3: The JSON form"],"With `--skipped` it also has `files`"] | resolved | resolved in round 3 from fixed 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  | severity? should-fix 0.67 | `--skipped --json` on an index with no skipped source file has no defined value for `files` and `otherPaths`. The empty case can become `[]`, `null` or an absent key, and D3 makes these keys a compatibility surface. |
| R-16 | 1 | 3 | suggestion | in-change |  | ["artifact",["design.md","D2: The line and the list"],"`Other Skipped Paths:` with one row for each reason"] | resolved | resolved in round 3 from fixed 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  |  | The order of the rows under `Other Skipped Paths:` is not stated. The scenario has one reason only, so output in the random order of a Go map would pass. |
| R-17 | 1 | 3 | suggestion | in-change |  | ["artifact",["design.md","Reuse"],"The flag follows `--all-kinds` in `internal/cli/status.go`."] | resolved | resolved in round 3 from fixed 3b86bdf2c6f063cacb45458196a9e22b8370d896 | 1 |  | severity? should-fix 0.76 | A flag like --all-kinds is also listed in the generated docs/CLI-REFERENCE.md. No decision or task regenerates it for --skipped or for the new affected help text. |

## Reviewed files

| path | content | patch |
|---|---|---|
| .changes/unreleased/Features-20261228-170844.348045000.yaml | b8ee4beeb0f5db2f518dd5e4ef75ab5ccddcfdf1 | sha256:563a5c2255e264827fc257619525ef9743532fa4b45668f1fd5b2f8e454589b6 |
| .claude/skills/codegraph/SKILL.md | a27a1eb3cf25939d149cc5134e5da1f3920e5c2b | sha256:32c06b154a3130d04a55b04cfbf61b07c91c2c04e62ad0ac8f815a0c00222415 |
| corpora/observations.json | 413bb409202d468871bce7b2dd9e29830f2c25ac | sha256:cb855b59668b232a000989b3de304100e779449899de36ecb51a14b7f1f826e3 |
| docs/CLI-REFERENCE.md | cae99cd50414badf69c33daa1c6fee5a7b9e1ff5 | sha256:757c10d920316e870e31389b7f7141b1d9f130dac63a497ba5b0afdf7607644c |
| docs/LANGUAGE-CAPABILITY-MATRIX.md | cce7c110314dc21ba704c956491f46307c8f70cb | sha256:20044f45a75f5f15798537c06b7427b5950242411ff78043114bf2808d78c2d2 |
| internal/cli/affected.go | ebd45475dc807876505678559c24fec53a48cd86 | sha256:8d9848577e43b78fcbb945e011f05c354a67d8376b4dfe0dc1e157a71f24b414 |
| internal/cli/affected_skipped_test.go | 0ba57daf08f9082cc08babd56090533e1dedb32f | sha256:5a19df8d3739657e31adc3e6a3fe4f50d7692f5c489dfaf19f5c07007e0aff41 |
| internal/cli/present/status.go | aed68c23f31662bc7a4a42d1990b5301b5207258 | sha256:32a362b2f473e847438a1315a18ae57ebf9ea9a2d3e30c6d9d2c62e077d4f45a |
| internal/cli/status.go | b95022d0d41f75bc1f085b1522cd1ff1bbb5a02d | sha256:62c9e41f33ac970fcfc16d3c6e965a5e3bca4b90c2451271b8d8aab9913453c9 |
| internal/cli/status_skipped_test.go | 0034518f258674e5f6141e653c4d7c38ca42b7ea | sha256:c03092d83e287718f83f77df82836ee278e7ce5652562ac618a62404f5d8373b |
| internal/corpora/record.go | 5d650ce3fab9d0e306f5994b681b0de28f5fe811 | sha256:f0110dfd577ae35c10bf0e1fad655e49f931abeb03a89c425fa8ea5e9de9da18 |
| internal/graphstore/storetest/storetest.go | 5de8201d35e8f3a612a77900ec9f7eca60448d05 | sha256:ef96bf0fe41a7aa7673104766326f6d810df5fad6d61d2acfb1b1ed1827db79c |
| internal/mcp/resources/status.md | 08cbcc26b1f64cd1843f0e51c93ee4e53b191362 | sha256:7cc840018dc2ed378add1e4a87fad8793c8af992f72d3fb7b69ad36ea26b2aac |
| internal/mcp/status_skipped_test.go | 509e4f8a9f9d469ff5b6c1e17ec18f71cc1fa4d0 | sha256:6a30f7d5ec33b8cfd8fcd1e3d968daf2ece75c7888388ffc37652e8a9f677905 |
| internal/query/coverage.go | 9f65e21295be05df577a06575b6a27a60bb609df | sha256:8082471f07456c60683079151f3dcb1d1e59406ae897128a2a1e3daedff002da |
| internal/query/detail_test.go | b6e347330a6f4fab1edf2afbd1cd033bd8fda69d | sha256:8e18a7ef01e698662c34d4ec488e07eb17eefa4901c690fe8c474806085e1c5e |
| internal/query/meta_test.go | 4fffa3377148f86686d3c19ff1b2bbd931b2a0da | sha256:cd5b119eb2a24e8436e6e7aff448e391509b9dae5471352ff2ba25be03855fc4 |
| internal/query/render_status.go | 5892b32168ff3b00acba3c339de76af5b73bc53b | sha256:6697656370a99151e8c32d01b3e648ca61178e9fba9dbe00934ef210c85148ef |
| internal/query/skipped.go | 3fddabf6268fa252cfbe821cb857a6cdd4d5c73b | sha256:284f32fee1c23d95efb77ee104b6e98aa2b146a22027d553ab4d131af2215c74 |
| internal/query/skipped_test.go | 949da6a11aa03086520c5a3e6f0de3528deda1c8 | sha256:5edcc35b68ccafbdbfda1349274b52793d1f6a874ee9ae39bc13951790235cf5 |
| internal/query/status.go | 351cd0fa263106124a55193bf72c1e5692112d7f | sha256:51deeaec32cf03356a07d43aaf978dc212e2147e77c80f7e803ec83e274482c0 |
| internal/query/traverse.go | ba88c6777388114820c329b4d717ff8e93ad1f7f | sha256:0b4a886a8f3890f8e4bd24f2070c0beefabe2753dc42c717a009d0cf145782a7 |
| internal/query/traverse_test.go | 7fb382ae615c62f37aaa103a920ef407b2fcdc6e | sha256:7b1107582f18f25cc946adc16a23fd8deda1aaac96b2a97390535e86557ada5d |
| internal/schema/exclusion.go | 816b0682ee2702f23a73f288a732f862a109cb0c | sha256:34de3c121b268eab6ca8dda0ab41986240fedd61bf7dc5c67b1fb1f6e8547d62 |
| internal/schema/exclusion_test.go | 2d987f86b2f08b75d6a676f3880c26d8d1d31ba4 | sha256:9d8b369436bf0291f56af87651f4c1131865c88389e6f592e4cfe1eeebdf6a79 |
| internal/uiserver/handlers.go | aa85138b860e09145bf0924b618010078ee5df84 | sha256:edd86cbdf6fd0baadf33d7e8be3c0c2c1a30d0558c3210e927bb4be13e1d7ebd |
| openspec/changes/status-skipped-files/.openspec.yaml | 867266e911a095cb857fa3849cbcd7ee207cff0b |  |
| openspec/changes/status-skipped-files/clarify.md | e070525bc110fcba56f5f8117d0b0aa5c46074d8 |  |
| openspec/changes/status-skipped-files/design.md | 4714823ae34b1954f8c12aaa5845544371dfc7ec |  |
| openspec/changes/status-skipped-files/explore.md | dc7893ede94ab63100933ab6bbc4b7e755f2a990 |  |
| openspec/changes/status-skipped-files/proposal.md | a030588606b540c19dc8c69f56bd55bda06381f9 |  |
| openspec/changes/status-skipped-files/specs/graph-queries/spec.md | 0068cf5b2a30cb1eca5252a770ae2b29ef285821 |  |
| openspec/changes/status-skipped-files/specs/index-status/spec.md | 79487efd1f9daa1a11aa9e1eaa27d2b8237b8c7f |  |
| openspec/changes/status-skipped-files/tasks.md | sha256:dd1f6f7e0d04dc5dfca89aa6ff6c5efdb479ab79287f645e42f4f43037b3d98f |  |
| openspec/review.json | absent |  |
| testdata/wireoracle/transcripts/resources-read-status.golden | 8372771cb22eb1694e111bbe503a03b4acdb51ea | sha256:1b28ed81657dd1e4cc0a7f223c23a53f9ee8dae184fcf882dc3b710b93e2b3b7 |

## Plan review (2026-12-28)

Verdict approve at head e3b7c8dbc2903628de1c8e5208aab4e56b8cffcc.

### Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

### Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.
