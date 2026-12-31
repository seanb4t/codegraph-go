---
verdict: changes-requested
phase: implementation
reviewed_at: 2026-12-30T23:31:43+00:00
head: b54cb7683894481955899b22b2c2c7700a77ef39
round: 3
next_id: 24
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
| R-18 | verify | blocker | in-change | The paths of the glob imports of a Rust file do not add to the size of the file. takeText keeps a second sum, pathText, with its own 64 MiB limit, and the 32 bytes of each path reach no other sum. The requirement gives one size, so a Rust file whose references and glob paths are together above 64 MiB, but each below it, is indexed and not skipped. Example: 1,000 globs `use m<i>::*;`, one call of each of 1,000 names, and 380,000 calls `a0();` (1.9 MB of source). The references count about 40 MB, the paths about 42 MB, together about 78 MiB. The code compares about 40 MB, 43 MB and, in Finalize, 52 MB with the limit, and refuses nothing. | internal/indexer/mainstream/rustextract/scope.go:264 — "file.pathText += size" | Make the requirement and the code agree. Either reword the requirement to what D2 decides: the paths of a Rust file have a size of their own, with the same limit of 64 MiB, and a file above either limit is skipped. Or add the size of each glob path to the count of the nodeid.Allocator of the file, with its 32 bytes in the fixed part, change D2, and add a test with references and glob paths that pass the limit only together. |  | severity? should-fix 0.71 | unmet-requirement |
| R-19 | verify | blocker | in-change | The row of an unreadable file can name a path outside the repository. The file record stores the absolute path of the index run, and the list only replaces the root of today. After the repository directory moves, for example with a dangling link broken.py in it, status --skipped prints /old/repo/broken.py in the text and in the JSON detail. A sync keeps that record, because the time and the size of the file did not change. | internal/indexer/extract.go:155 — "Err:         fmt.Errorf("indexer: reading %s: %w", f.AbsPath, err)," | Keep the absolute path out of the file record: in extractOne, build the error from f.RelPath and the cause inside the *fs.PathError, not from f.AbsPath and the whole error. Add a test that indexes a dangling link, renames the repository directory, and expects no old path in status --skipped, in text and in JSON. The alternative is to narrow the sentence of the spec to the root that the index is read from. |  | severity? should-fix 0.85 | unmet-requirement |
| R-21 | verify | blocker | in-change | the requirement 'The size of what one file gives is bounded' is PARTIAL: The code stops and skips each source of the scenarios, and the tests prove the stop, the skip and the other files. The scenario `A long type name and many calls` also names the text of the error, and its only test compares the record with the production variable (ver-2), so no test fails when the text or its 64 MiB is wrong. A literal text in that test closes the gap. | review > requirement — "The size of what one file gives is bounded" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-22 | verify | blocker | in-change | the requirement 'Each declaration and each reference counts for the size of a file' is PARTIAL: The three scenarios hold and have tests. The code breaks this sentence: `In a Rust file, each path that a glob import can give for a name SHALL count 32 bytes and its length.` The paths count in a sum of their own and not in the size of the file (ver-1). A Rust file with 1,000 glob imports, calls of 1,000 names and 380,000 calls `a0();` has a size of about 78 MiB by the requirement, and the code indexes it. Either the requirement must say that these paths have a limit of their own, as D2 does, or the code must add them to the one count. | review > requirement — "Each declaration and each reference counts for the size of a file" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-23 | verify | blocker | in-change | the requirement 'Status lists the skipped source files on request' is PARTIAL: Each scenario holds and has a test. The code breaks this part of the sentence: "SHALL give the text of the error, with no path outside the repository". Input: a repository with a dangling link broken.py is indexed at /old/repo and then moved to /new/repo. The record holds "indexer: reading /old/repo/broken.py: open /old/repo/broken.py: ...", and coverageExtractionDetail replaces only /new/repo, so the row and the JSON detail name /old/repo/broken.py, also after a sync. See ver-1. | review > requirement — "Status lists the skipped source files on request" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-20 | verify | should-fix | in-change | The scenario names the text of the error of big.go. The test compares the file record with nodeid.ErrTooLarge.Error(), the variable that the production code writes, so it passes with any text. No test at head holds the text `its symbols and references add up to more than 64 MiB`. A wrong message, or a MaxSize of 80 MiB with its message, fails no test of this scenario. The depth error and the indentation error each have a test with the literal text. | internal/indexer/limits_test.go:387 — "tooMuch := []string{nodeid.ErrTooLarge.Error()}" | In TestSizeLimitInAnIndex, set tooMuch to the literal text "its symbols and references add up to more than 64 MiB". |  |  | false-test |

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | ff029dedc130a04f51f94f8a9ff93ee3c447a5f3 | 562c3a416bafa834da1c10c52031f501e619d5ff6b3266724da64043d36cd302 | b34eb8641358 | changes-requested | 17 | 0 | 0 | 0 |  |
| 2 | plan | check | 9879beefcfbf760c81be775193b16d2ef5b83fd9 | 477e58d2f60456edc9a29a4fdba74988310f819e21da8fec55fe6cb64f053145 | c7aeeb9f327c | approve | 0 | 0 | 0 | 0 |  |
| 3 | implementation | pass | b54cb7683894481955899b22b2c2c7700a77ef39 | bb32db03fe6b19b5c3b824dbb18412f1ab0905658b75246dac7def1c04462f27 | 42fe7f48ae52 | changes-requested | 6 | 0 | 0 | 17 |  |

## Judge

judge: 6 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| Affected says when the index skipped a given file | MET | internal/query/skipped.go:141 — "if given[f.Path] && f.Reason != schema.ExclusionName(schema.ExclusionReason_EXCLUSION_REASON_IGNORED_NAME) {"; internal/query/skipped.go:75 — "if f := files.File(); extractionFailed(f) {"; internal/query/traverse.go:990 — "notes = slices.Concat(skipped.affectedNotes(fileSet), notes)"; internal/cli/affected_skipped_test.go:76 — "want: "no test files found\\nnote: the index skipped 1 given file, so a test that reaches it can be missing; see codegrap"; internal/cli/affected_skipped_test.go:83 — "the index skipped 2 given files, so a test that reaches them can be missing; see codegraph status --skipped"; internal/cli/affected_skipped_test.go:96 — "want:    "no test files affected\\n"," |  | 3 |
| Affected says when the index skipped test files | MET | internal/query/skipped.go:153 — "if s.TestFiles > 0 {"; internal/query/skipped.go:77 — "isTestPath(f.GetPath()))"; internal/query/skipped.go:97 — "x.GetReason() != schema.ExclusionReason_EXCLUSION_REASON_IGNORED_NAME && isTestPath(x.GetPath()))"; internal/cli/affected_skipped_test.go:70 — "the index skipped 1 test file, so a test can be missing; see codegraph status --skipped"; internal/cli/affected_skipped_test.go:138 — "if got := run(tc.args...); got != tc.want {"; internal/cli/build_constraint_test.go:99 — "TestLogin (function) test/a_test.go:5 [integration]" |  | 3 |
| A file that is nested too deeply does not stop a run | MET | internal/parser/cgo/parser_cgo.go:188 — "if deeperThan(result.RootNode(), parser.MaxTreeDepth) {"; internal/indexer/mainstream/rustextract/rustextract.go:90 — "result.Err = ex.err"; internal/indexer/limits_test.go:116 — "if diff := gocmp.Diff(map[string][]string{"deep.js": tooDeep}, fileErrors(t, storeDir)); diff != "" {"; internal/indexer/limits_test.go:142 — "if diff := gocmp.Diff(wantErrors, fileErrors(t, storeDir)); diff != "" {"; internal/indexer/limits_test.go:164 — "if diff := gocmp.Diff(map[string][]string{"deep.rs": tooDeep}, fileErrors(t, storeDir)); diff != "" {"; internal/indexer/limits_test.go:184 — "if diff := gocmp.Diff([]string{"After", "T"}, got); diff != "" {"; internal/cli/status_skipped_test.go:303 — "gen/deep.go  extraction failed, nested more than 10,000 levels deep" |  | 3 |
| The size of what one file gives is bounded | PARTIAL | internal/indexer/nodeid/size.go:50 — "if size > MaxSize {"; internal/indexer/extract/languages.go:153 — "if errors.Is(err, nodeid.ErrTooLarge) {"; internal/indexer/limits_test.go:298 — "if !errors.Is(got.Err, nodeid.ErrTooLarge) {"; internal/indexer/limits_test.go:303 — "if allocated > maxAllocated {"; internal/indexer/limits_test.go:387 — "tooMuch := []string{nodeid.ErrTooLarge.Error()}" | The code stops and skips each source of the scenarios, and the tests prove the stop, the skip and the other files. The scenario `A long type name and many calls` also names the text of the error, and its only test compares the record with the production variable (ver-2), so no test fails when the text or its 64 MiB is wrong. A literal text in that test closes the gap. | 3 |
| Each declaration and each reference counts for the size of a file | PARTIAL | internal/indexer/nodeid/size.go:67 — "a.AddSize(RecordSize + size)"; internal/indexer/nodeid/size.go:73 — "a.AddSize(ArgumentSize + size)"; internal/indexer/mainstream/rustextract/scope.go:265 — "nodeid.CheckSize(file.pathText)"; internal/indexer/limits_test.go:363 — "if err != nil \|\| !errors.Is(got.Err, nodeid.ErrTooLarge) {"; internal/indexer/nodeid/size_test.go:124 — "if !errors.Is(err, nodeid.ErrTooLarge) \|\| added != most {" | The three scenarios hold and have tests. The code breaks this sentence: `In a Rust file, each path that a glob import can give for a name SHALL count 32 bytes and its length.` The paths count in a sum of their own and not in the size of the file (ver-1). A Rust file with 1,000 glob imports, calls of 1,000 names and 380,000 calls `a0();` has a size of about 78 MiB by the requirement, and the code indexes it. Either the requirement must say that these paths have a limit of their own, as D2 does, or the code must add them to the one count. | 3 |
| The state of a grammar scanner does not end a run | MET | go.mod:37 — "github.com/tree-sitter/tree-sitter-ruby v0.23.2-0.20260310062741-ad907a69da0c"; internal/parser/cgo/indents.go:47 — "if len(widths)+joined > maxIndentWidths {"; internal/parser/cgo/parser_cgo.go:172 — "if err := p.check(source); err != nil {"; internal/indexer/limits_test.go:456 — "wantErrors: map[string][]string{"a.py": {"more than 380 indentation widths"}},"; internal/indexer/limits_test.go:474 — "if diff := gocmp.Diff(tc.want, declaredIn(t, storeDir)); diff != "" {" |  | 3 |
| A sync treats a file over a limit as a full index does | MET | internal/indexer/extract/languages.go:154 — "r = goextract.NewFileResult(spec.ID, moduleKey, relPath, src)"; internal/indexer/sync.go:231 — "if hash == stored.GetContentHash() {"; internal/indexer/sync_cinclude_test.go:50 — "requireSyncEqualsRun(t, root, storeDir)"; internal/indexer/sync_limits_test.go:52 — "check: graphHolds([]string{}, "b.js"),"; internal/indexer/sync_limits_test.go:58 — "check: graphHolds(call, "a.js", "b.js"),"; internal/indexer/sync_limits_test.go:78 — "if stats.FilesReparsed != 0 {"; internal/cli/status_skipped_test.go:322 — "requireStatusForms(t, dir, nil," |  | 3 |
| Status counts the skipped source files | MET | internal/query/skipped.go:75 — "if f := files.File(); extractionFailed(f) {"; internal/query/skipped.go:126 — "return fmt.Sprintf("%s source %s (%s); list: codegraph status --skipped","; internal/query/render_status.go:312 — "if skipped := r.Skipped.Summary(); skipped != "" {"; internal/cli/status_skipped_test.go:295 — "2 source files (extraction failed 1, size limit 1); list: codegraph status --skipped"; internal/cli/status_skipped_test.go:138 — "344 source files (build tag 343, size limit 1); list: codegraph status --skipped" |  | 3 |
| Status in JSON carries the counts of the skipped source files | MET | internal/query/status.go:68 — "Skipped          *SkippedSources   `json:"skipped,omitempty"`"; internal/query/skipped.go:14 — "const reasonExtractionFailed = "extraction-failed""; internal/cli/status_skipped_test.go:324 — ""skipped":{"sourceFiles":1,"byReason":{"extraction-failed":1}}"; internal/cli/status_skipped_test.go:170 — ""skipped":{"sourceFiles":343,"byReason":{"build-tag":343}}" |  | 3 |
| Status lists the skipped source files on request | PARTIAL | internal/query/skipped.go:168 — "return ReasonText(f.Reason) + ", " + f.Detail"; internal/query/coverage.go:354 — "detail = strings.ReplaceAll(detail, repoRoot, ".")"; internal/indexer/extract.go:155 — "Err:         fmt.Errorf("indexer: reading %s: %w", f.AbsPath, err),"; internal/cli/status_skipped_test.go:303 — "gen/deep.go  extraction failed, nested more than 10,000 levels deep"; internal/query/skipped_test.go:207 — "Detail: "open ./b.js: no; again", SizeBytes: 8}" | Each scenario holds and has a test. The code breaks this part of the sentence: "SHALL give the text of the error, with no path outside the repository". Input: a repository with a dangling link broken.py is indexed at /old/repo and then moved to /new/repo. The record holds "indexer: reading /old/repo/broken.py: open /old/repo/broken.py: ...", and coverageExtractionDetail replaces only /new/repo, so the row and the JSON detail name /old/repo/broken.py, also after a sync. See ver-1. | 3 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| A given file whose extraction failed | [{"file":"internal/cli/affected_skipped_test.go","test":"TestAffectedNotesSkippedTests"}] | covered | pass | 3 |
| Several given files that the index skipped | [{"file":"internal/cli/affected_skipped_test.go","test":"TestAffectedNotesSkippedTests"}] | covered | pass | 3 |
| A given test file that the index skipped | [{"file":"internal/cli/affected_skipped_test.go","test":"TestAffectedNotesSkippedTests"}] | covered | pass | 3 |
| A given file with an ignored name | [{"file":"internal/cli/affected_skipped_test.go","test":"TestAffectedNotesSkippedTests"}] | covered | pass | 3 |
| Skipped test files | [{"file":"internal/cli/affected_skipped_test.go","test":"TestAffectedNotesSkippedTests"}] | covered | pass | 3 |
| One skipped test file of another language | [{"file":"internal/cli/affected_skipped_test.go","test":"TestAffectedNotesSkippedTests"}] | covered | pass | 3 |
| No affected test | [{"file":"internal/cli/affected_skipped_test.go","test":"TestAffectedNotesSkippedTests"}] | covered | pass | 3 |
| A skipped file that is no test | [{"file":"internal/cli/affected_skipped_test.go","test":"TestAffectedNotesSkippedTests"}] | covered | pass | 3 |
| The note in JSON | [{"file":"internal/cli/affected_skipped_test.go","test":"TestAffectedNotesSkippedTests"}] | covered | pass | 3 |
| Two notes | [{"file":"internal/cli/affected_skipped_test.go","test":"TestAffectedNotesSkippedTests"}] | covered | pass | 3 |
| Quiet | [{"file":"internal/cli/affected_skipped_test.go","test":"TestAffectedNotesSkippedTests"}] | covered | pass | 3 |
| A test file with an ignored name | [{"file":"internal/cli/affected_skipped_test.go","test":"TestAffectedNotesSkippedTests"}] | covered | pass | 3 |
| A test file with a build constraint | [{"file":"internal/cli/build_constraint_test.go","test":"TestBuildConstraintRows"}] | covered | pass | 3 |
| A test file whose extraction failed | [{"file":"internal/cli/affected_skipped_test.go","test":"TestAffectedNotesSkippedTests"}] | covered | pass | 3 |
| A long chain of names | [{"file":"internal/indexer/limits_test.go","test":"TestDeepFileIsSkipped"},{"file":"internal/cli/status_skipped_test.go","test":"TestStatusOfAFailedFile"}] | covered | pass | 3 |
| Each language | [{"file":"internal/indexer/limits_test.go","test":"TestDeepFileIsSkipped"},{"file":"internal/parser/cgo/depth_test.go","test":"TestParseRefusesADeepTree"}] | covered | pass | 3 |
| Deep arguments of a Rust macro | [{"file":"internal/indexer/limits_test.go","test":"TestDeepFileIsSkipped"}] | covered | pass | 3 |
| A deep file below the limit | [{"file":"internal/indexer/limits_test.go","test":"TestDeepFileIsSkipped"}] | covered | pass | 3 |
| A long type name and many calls | [{"file":"internal/indexer/limits_test.go","test":"TestSizeLimitInAnIndex"},{"file":"internal/indexer/limits_test.go","test":"TestSizeLimit"}] | partial | pass | 3 |
| A long class name and many members | [{"file":"internal/indexer/limits_test.go","test":"TestSizeLimitInAnIndex"},{"file":"internal/indexer/limits_test.go","test":"TestSizeLimit"}] | covered | pass | 3 |
| One long text that many names share | [{"file":"internal/indexer/limits_test.go","test":"TestSizeLimitInAnIndex"}] | covered | pass | 3 |
| Many short declarations | [{"file":"internal/indexer/limits_test.go","test":"TestSizeLimitInAnIndex"}] | covered | pass | 3 |
| A large generated file | [{"file":"internal/indexer/limits_test.go","test":"TestSizeLimitInAnIndex"}] | covered | pass | 3 |
| Calls in nested functions | [{"file":"internal/indexer/limits_test.go","test":"TestReferencesCount"}] | covered | pass | 3 |
| Many names and many values | [{"file":"internal/indexer/limits_test.go","test":"TestReferencesCount"}] | covered | pass | 3 |
| Many glob imports and many names | [{"file":"internal/indexer/limits_test.go","test":"TestReferencesCount"}] | covered | pass | 3 |
| A long heredoc word | [{"file":"internal/indexer/limits_test.go","test":"TestScannerStateDoesNotEndARun"}] | covered | pass | 3 |
| Several heredocs on one line | [{"file":"internal/indexer/limits_test.go","test":"TestScannerStateDoesNotEndARun"}] | covered | pass | 3 |
| Many nested Python blocks | [{"file":"internal/indexer/limits_test.go","test":"TestScannerStateDoesNotEndARun"},{"file":"internal/parser/cgo/indents_test.go","test":"TestIndentWidths"}] | covered | pass | 3 |
| Python blocks below the limit | [{"file":"internal/indexer/limits_test.go","test":"TestScannerStateDoesNotEndARun"}] | covered | pass | 3 |
| A file goes over the limit | [{"file":"internal/indexer/sync_limits_test.go","test":"TestLimitSyncEquivalence"}] | covered | pass | 3 |
| A file comes back below the limit | [{"file":"internal/indexer/sync_limits_test.go","test":"TestLimitSyncEquivalence"}] | covered | pass | 3 |
| Nothing changed | [{"file":"internal/indexer/sync_limits_test.go","test":"TestLimitSyncEquivalence"},{"file":"internal/cli/status_skipped_test.go","test":"TestStatusAfterSyncOfAFailedFile"}] | covered | pass | 3 |
| Files with a build constraint and a large file | [{"file":"internal/cli/status_skipped_test.go","test":"TestStatusSkippedForms"}] | covered | pass | 3 |
| The order of the reasons | [{"file":"internal/cli/status_skipped_test.go","test":"TestStatusSkippedForms"}] | covered | pass | 3 |
| Two reasons with one number | [{"file":"internal/cli/status_skipped_test.go","test":"TestStatusSkippedForms"}] | covered | pass | 3 |
| One skipped file | [{"file":"internal/cli/status_skipped_test.go","test":"TestStatusSkippedForms"}] | covered | pass | 3 |
| Paths of no supported language | [{"file":"internal/cli/status_skipped_test.go","test":"TestStatusSkippedForms"}] | covered | pass | 3 |
| A directory that the walk does not enter | [{"file":"internal/cli/status_skipped_test.go","test":"TestStatusSkippedForms"}] | covered | pass | 3 |
| The styled form | [{"file":"internal/cli/status_skipped_test.go","test":"TestStatusSkippedForms"}] | covered | pass | 3 |
| A file whose extraction failed | [{"file":"internal/cli/status_skipped_test.go","test":"TestStatusOfAFailedFile"},{"file":"internal/mcp/status_skipped_test.go","test":"TestStatusToolSkippedLine"}] | covered | pass | 3 |
| The counts | [{"file":"internal/cli/status_skipped_test.go","test":"TestStatusSkippedForms"}] | covered | pass | 3 |
| Nothing skipped | [{"file":"internal/cli/status_skipped_test.go","test":"TestStatusSkippedForms"}] | covered | pass | 3 |
| A failed extraction in the counts | [{"file":"internal/cli/status_skipped_test.go","test":"TestStatusAfterSyncOfAFailedFile"}] | covered | pass | 3 |
| The list | [{"file":"internal/cli/status_skipped_test.go","test":"TestStatusSkippedForms"}] | covered | pass | 3 |
| The list in JSON | [{"file":"internal/cli/status_skipped_test.go","test":"TestStatusSkippedForms"}] | covered | pass | 3 |
| The order of the list | [{"file":"internal/cli/status_skipped_test.go","test":"TestStatusSkippedForms"},{"file":"internal/query/skipped_test.go","test":"TestSkippedSources"}] | covered | pass | 3 |
| No skipped source file | [{"file":"internal/cli/status_skipped_test.go","test":"TestStatusSkippedForms"}] | covered | pass | 3 |
| A path with a control character | [{"file":"internal/cli/status_skipped_test.go","test":"TestStatusSkippedForms"}] | covered | pass | 3 |
| A failed extraction in the list | [{"file":"internal/cli/status_skipped_test.go","test":"TestStatusOfAFailedFile"}] | covered | pass | 3 |

### Not run

None.

## Verification runs

- exit 0: `mise exec -- go test -count=1 -run TestParseRefusesADeepTree ./internal/parser/cgo/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run TestDeepFileIsSkipped ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 ./internal/indexer/goextract/ ./internal/indexer/tsextract/ ./internal/indexer/pyextract/ ./internal/indexer/javaextract/ ./internal/indexer/csharpextract/ ./internal/indexer/mainstream/...` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestCountStopsAtTheLimit|TestFinalizeCountsSharedText' ./internal/indexer/nodeid/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run TestBoundedKeepsOtherPanics ./internal/indexer/nodeid/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run TestSizeLimit ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestReferencesCount|TestShortRecordsCount|TestRustPathText' ./internal/indexer/ ./internal/indexer/nodeid/ ./internal/indexer/mainstream/rustextract/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run TestScannerStateDoesNotEndARun ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run TestIndentWidths ./internal/parser/cgo/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestLimitSyncEquivalence|TestStatusAfterSyncOfAFailedFile' ./internal/indexer/ ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'Skipped' ./internal/query/ ./internal/cli/... ./internal/mcp/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run TestAffectedNotesSkippedTests ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 ./internal/mcp/` (round 3)
- exit 0: `mise exec -- task docs:cli` (round 3)
- exit 0: `mise exec -- task indexer:revision:drift` (round 3)
- exit 0: `git status --short .changes/unreleased` (round 3)
- exit 0: `mise exec -- task corpora:drift` (round 3)
- exit 0: `mise exec -- task test` (round 3)
- exit 0: `mise exec -- task lint` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run ^TestAffectedNotesSkippedTests$ ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run ^TestBuildConstraintRows$ ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run ^TestStatusAfterSyncOfAFailedFile$ ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run ^TestStatusOfAFailedFile$ ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run ^TestStatusSkippedForms$ ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run ^TestDeepFileIsSkipped$ ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run ^TestReferencesCount$ ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run ^TestScannerStateDoesNotEndARun$ ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run ^TestSizeLimit$ ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run ^TestSizeLimitInAnIndex$ ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run ^TestLimitSyncEquivalence$ ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run ^TestStatusToolSkippedLine$ ./internal/mcp/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run ^TestParseRefusesADeepTree$ ./internal/parser/cgo/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run ^TestIndentWidths$ ./internal/parser/cgo/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run ^TestSkippedSources$ ./internal/query/` (round 3)

## Dropped

None.

## Lens notes

- verify: The read checks of tasks 5.3, 6.1 and 6.2 hold: status.md says that no tool knows a symbol in a skipped file, and design.md has the costs, the equal counts, the peaks below the limits and the shapes before and after.
- verify: unlisted-edge: affected compares a given path with the path in the index as text, so `codegraph affected ./big.go` gives no note about a skipped big.go. An indexed file given as ./a.go gives no test either, and this change did not alter that.
- verify: unlisted-edge: a store from before the build constraint change can hold the reason build tag, and a given file with that reason gives the note too. No walk writes that reason any more.
- verify: D4 says that SkippedSources reads the failed file records after the records of the skipped paths. The code reads them before. The list is sorted by path afterwards, so no output differs.
- verify: The comment of Engine.Affected in internal/query/traverse.go still says that Notes starts with the note about the test files and that it does not depend on files. The note about the given files now comes first and does depend on them.
- verify: This batch checked D4 in full, and of D1, D2 and D3 only the parser check, nodeid.Bounded and extract.File. The requirements of those decisions belong to batch 2.
- verify: unlisted-edge: the arguments of a macro that the Rust extractor does not read (quote!, matches!, a macro in braces, or one inside more than 8 others) get no syntax tree, so 11,000 levels in them give no error. No call of them is read either.
- verify: unlisted-edge: long variable types count only in the running sum, and Imports and GlobNames only in the sum of Finalize. A file with 40 MiB of each passes both checks. The requirement does not say that imports outside a reference count, so this is no finding.
- verify: The scanner of tree-sitter-python 0.25.0 was read for the indentation check. It keeps widths in 16 bits and pushes only a larger one, so the number of open levels never passes the number of widths that checkIndents counts.
- verify: The changed tests of internal/query, internal/mcp and affected belong to the requirements of batch 1 and were not judged here.
- verify: ver-1 comes from a read of the code. No run reproduced it.
- verify: The verification command of task 5.1 (-run 'Skipped') does not select TestStatusOfAFailedFile, which holds the scenarios of a failed extraction in the CLI. Run 18 (task test) runs it, so the grades rest on that run.
- verify: D4 says that SkippedSources reads the file records after the records of the skipped paths. The code reads them before. The rows are sorted afterwards, so no output depends on the order.
- verify: The web UI page takes its text from the same coverageExtractionDetail, so it has the fault of ver-1 too. That part is older than this change.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["specs/index-build/spec.md","Requirement: The text that one file gives is bounded"],"The extraction SHALL stop before it holds much more text than that. This SHALL hold for each supported language."] | resolved | resolved in round 3 from fixed e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  |  | pap-1: D2 stops an extraction early only in Declare, but PHP and C/C++ build new long strings that never pass Declare: a PHP group use repeats its prefix for each clause, and a C declaration repeats its type name for each pointer declarator. A prefix or type name of 1 MB with 100,000 short entries builds about 100 GB before Finalize runs.; ped-1: A PHP group import builds prefix times clauses of text before any count runs: emitUseClause makes a new string for each clause and never calls Declare. A prefix of 2 MB and 500,000 short clauses fit in 4 MiB and give about 1 TB before Finalize.; ped-2: The type environments copy a type text for each variable, and no count sees it. In C, `Long *a, *b, ...;` makes one copy of Long per declarator, and TypeEnv keeps it. A type name of 2 MB with some 300,000 declarators gives hundreds of GB before Finalize, with no Declare call between. |
| R-2 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["specs/index-build/spec.md","Requirement: The text that one file gives is bounded"],"each counted as often as it is held, THEN a full index and a sync SHALL skip the declarations and the references of that file"] | resolved | resolved in round 3 from fixed e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  |  | FinalizeIDs does not clear Imports or GlobNames, so a file that Finalize refuses still goes to the spill with that text. A JavaScript or Python import of many names from one long module path shares one string in memory, passes no Declare, and is written once for each name: 1 MB times 100,000 names is about 100 GB, after the limit has fired. |
| R-3 | 1 | 3 | blocker | in-change | drift | ["artifact",["design.md","D2: The allocator of the ids counts the text"],"`extract.File` builds the same cleared result after a panic, with the path, the language, the module key and the content hash."] | resolved | resolved in round 3 from fixed e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  | severity? suggestion 0.61 | D2 has extract.File build a failed result with its own content hash and skeleton. All 11 extractors already build that hash and skeleton before the parse, and sync.go computes the hash too. ## Reuse names no helper. |
| R-4 | 1 | 3 | blocker | in-change | drift | ["artifact",["design.md","D4: The reason comes from the file record"],"`Engine.SkippedSources` reads the file records with `errors` after the records of the skipped paths."] | resolved | resolved in round 3 from fixed e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  | severity? should-fix 0.61 | D4 adds a third read of failed file records in SkippedSources. CoverageSummary and CoverageRows each already apply the same 'has errors' rule, and the design reuses only the detail text. |
| R-5 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D4: The reason comes from the file record"],"read this one summary, so none of them changes on its own."] | resolved | resolved in round 3 from fixed e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  |  | D4 says that no output changes on its own once the summary holds the failed files, but SkippedFile.Text prints the detail only for a build tag and the size for a size limit. For extraction-failed it prints the reason alone, so the row of the list lacks the error text. |
| R-6 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["proposal.md","Out of scope"],"Memory that grows with pairs of declarations and not with one name: many Go types that each implement many interfaces, and a long chain of embedded Go interfaces."] | resolved | resolved in round 3 from fixed e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  |  | The goal says that one bad file never uses up the memory, but the proposal puts memory that grows with pairs of declarations out of scope and gives no reason. Its own example takes 0.6 GB from 137 KB, and a file can have 4 MiB. No choice of explore.md, no answer of clarify.md and no item of Not covered records the exception. |
| R-7 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Migration Plan"],"A rollback rebuilds it again."] | resolved | resolved in round 3 from fixed e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  | scope? deviates-design 0.71 | The migration plan says that a rollback rebuilds the store again, but the sync of an older binary refuses a store with a higher revision. After a rollback the index stays as it is and each sync fails until the user runs a full index. |
| R-8 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["specs/index-status/spec.md","Requirement: Status lists the skipped source files on request"],"with no path outside the repository and at most 256 bytes long"] | resolved | resolved in round 3 from fixed e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  |  | The spec limits the text of an error in the list to 256 bytes and to paths inside the repository, and no scenario and no task tests it for status --skipped. A build that joins the stored errors as they are passes each planned test, because the text of the scenario is short and has no path. |
| R-9 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D2: The allocator of the ids counts the text"],"`Finalize` adds the length of each string that it reads, and stops with `ErrTooMuchText` above the limit."] | resolved | resolved in round 3 from fixed e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  | scope? deviates-design 0.64 | Finalize counts each string it reads, so also ids, kinds, file paths and edge ends, and not only names and types. A Go struct of 4 MiB with 800,000 fields `Aab0,` has about 10 MB of names, but over 100 MiB of counted strings. The file is skipped with a false reason. |
| R-10 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D1: The parser refuses a deep tree"],"Each caller of the parser gets the check with this, also `ParseRange`."] | resolved | resolved in round 3 from fixed e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  |  | The depth check in ParseRange drops references with no reason. The Rust macro reader turns each parse error into no calls. `m!(a.a.a...)` is flat in the tree of the file and deep in the tree of the range, so the file stays indexed, its macro calls are lost, and status shows nothing. |
| R-11 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D2: The allocator of the ids counts the text"],"`FinalizeIDs` clears the result for an error today and marks it as an internal error, which ends the run."] | resolved | resolved in round 3 from fixed e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  |  | The result of a file over the text limit is not cleared in FinalizeIDs: Imports and GlobNames stay. A file that is refused because its import paths pass 100 MiB still puts them into the spill file, and the later passes read them back. |
| R-12 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/index-build/spec.md","Requirement: The state of a grammar scanner does not end a run"],"Such a Ruby file SHALL be indexed."] | resolved | resolved in round 3 from fixed e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  |  | The Ruby pin does not meet the requirement for all files that pass the state of the scanner. Each heredoc word now takes 7 bytes and not 4, so four words of 250 characters fit 1,024 bytes before the move and do not after it. The scanner then forgets its heredocs, and their bodies parse as code. |
| R-13 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["specs/index-build/spec.md","Scenario: A long class name and many members"],"the extraction makes no more than 200 MiB of names"] | resolved | resolved in round 3 from fixed e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  |  | No task checks how much text the extraction makes. The scenario for Big.java ends in `no more than 200 MiB of names`, and task 2.3 names no such assertion. A build that drops the stop in Declare still ends with the right error in Finalize, so a small case with a lowered limit passes. |
| R-14 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["specs/index-build/spec.md","Requirement: The text that one file gives is bounded"],"add up to more than 100 MiB"] | resolved | resolved in round 3 from fixed e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  |  | No task tests the two sides of the text limit. The requirement skips a file above 100 MiB, so a file at exactly the limit is indexed. Task 2.1 tests only that the total stays below the limit plus one name, and a repeated string far past it. |
| R-15 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/index-build/spec.md","Scenario: Nothing changed"],"the sync extracts no file, and the output recommends no sync"] | resolved | resolved in round 3 from fixed e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  |  | The scenario `Nothing changed` ends in a status that recommends no sync, and its covering task checks only that the sync parses no file. The test in internal/indexer does not run status. |
| R-16 | 1 | 3 | should-fix | in-change | drift | ["artifact",["tasks.md","1. The depth of a tree"],"For each grammar it parses an expression in 11,000 pairs of parentheses, or the deepest form that the grammar has"] | resolved | resolved in round 3 from fixed e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  | severity? suggestion 0.77 | Tasks 1.1 and 1.2 each need a per-language table of deeply nested source, in two packages. The plan names no shared generator. |
| R-17 | 1 | 3 | suggestion | in-change |  | ["artifact",["tasks.md","3. The scanners"],"Each case indexes in a child process, because the fault of today ends the process."] | resolved | resolved in round 3 from fixed e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  |  | Tasks 1.2 and 3.1 index in a child process, but neither ## Reuse nor the tasks name the existing helper TestHelperIndex for it. |
| R-18 | 3 | 3 | blocker | in-change | unmet-requirement | ["path","internal/indexer/mainstream/rustextract/scope.go",264] | fixed | 62ee05b2f4d85ea6edc26404d80736a3cca8af0c | 3 |  | severity? should-fix 0.71 | The paths of the glob imports of a Rust file do not add to the size of the file. takeText keeps a second sum, pathText, with its own 64 MiB limit, and the 32 bytes of each path reach no other sum. The requirement gives one size, so a Rust file whose references and glob paths are together above 64 MiB, but each below it, is indexed and not skipped. Example: 1,000 globs `use m<i>::*;`, one call of each of 1,000 names, and 380,000 calls `a0();` (1.9 MB of source). The references count about 40 MB, the paths about 42 MB, together about 78 MiB. The code compares about 40 MB, 43 MB and, in Finalize, 52 MB with the limit, and refuses nothing. |
| R-19 | 3 | 3 | blocker | in-change | unmet-requirement | ["path","internal/indexer/extract.go",155] | fixed | 62ee05b2f4d85ea6edc26404d80736a3cca8af0c | 3 |  | severity? should-fix 0.85 | The row of an unreadable file can name a path outside the repository. The file record stores the absolute path of the index run, and the list only replaces the root of today. After the repository directory moves, for example with a dangling link broken.py in it, status --skipped prints /old/repo/broken.py in the text and in the JSON detail. A sync keeps that record, because the time and the size of the file did not change. |
| R-20 | 3 | 3 | should-fix | in-change | false-test | ["path","internal/indexer/limits_test.go",387] | fixed | 62ee05b2f4d85ea6edc26404d80736a3cca8af0c | 3 |  |  | The scenario names the text of the error of big.go. The test compares the file record with nodeid.ErrTooLarge.Error(), the variable that the production code writes, so it passes with any text. No test at head holds the text `its symbols and references add up to more than 64 MiB`. A wrong message, or a MaxSize of 80 MiB with its message, fails no test of this scenario. The depth error and the indentation error each have a test with the literal text. |
| R-21 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"The size of what one file gives is bounded"] | fixed | 62ee05b2f4d85ea6edc26404d80736a3cca8af0c | 3 |  |  | the requirement 'The size of what one file gives is bounded' is PARTIAL: The code stops and skips each source of the scenarios, and the tests prove the stop, the skip and the other files. The scenario `A long type name and many calls` also names the text of the error, and its only test compares the record with the production variable (ver-2), so no test fails when the text or its 64 MiB is wrong. A literal text in that test closes the gap. |
| R-22 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"Each declaration and each reference counts for the size of a file"] | fixed | 62ee05b2f4d85ea6edc26404d80736a3cca8af0c | 3 |  |  | the requirement 'Each declaration and each reference counts for the size of a file' is PARTIAL: The three scenarios hold and have tests. The code breaks this sentence: `In a Rust file, each path that a glob import can give for a name SHALL count 32 bytes and its length.` The paths count in a sum of their own and not in the size of the file (ver-1). A Rust file with 1,000 glob imports, calls of 1,000 names and 380,000 calls `a0();` has a size of about 78 MiB by the requirement, and the code indexes it. Either the requirement must say that these paths have a limit of their own, as D2 does, or the code must add them to the one count. |
| R-23 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"Status lists the skipped source files on request"] | fixed | 62ee05b2f4d85ea6edc26404d80736a3cca8af0c | 3 |  |  | the requirement 'Status lists the skipped source files on request' is PARTIAL: Each scenario holds and has a test. The code breaks this part of the sentence: "SHALL give the text of the error, with no path outside the repository". Input: a repository with a dangling link broken.py is indexed at /old/repo and then moved to /new/repo. The record holds "indexer: reading /old/repo/broken.py: open /old/repo/broken.py: ...", and coverageExtractionDetail replaces only /new/repo, so the row and the JSON detail name /old/repo/broken.py, also after a sync. See ver-1. |

## Reviewed files

| path | content | patch |
|---|---|---|
| .changes/unreleased/Fixes-20261230-160139.713592000.yaml | 92450babcd0c96b0c8540346933eb0faba236e92 | sha256:73481ced04d408ca36b34dd7d7db6abed7db1463353b838fbdb6c5ea49a26e81 |
| .claude/skills/codegraph/SKILL.md | 2d322c7db0c3f39821020ad2d089364c02a95047 | sha256:fd8f75ca3de005b8af950fae6404e18cf5e61c084cc1f4a22cf2b0c0d3184e5d |
| THIRD_PARTY_NOTICES.txt | bbdba94488fa6ee0b8e4ef8aea57eb6be2e13504 | sha256:5b2eb40383b8cda8c1d0724ba481cc06fb292c113911edcb92f24b5cf54b3006 |
| docs/CLI-REFERENCE.md | 0545da7a2a12ca43e7702db853cc53b07e608471 | sha256:17e618473dd51885f71253585ee73367fdea01dbc456f16e213cc6027781bdfd |
| docs/LANGUAGE-CAPABILITY-MATRIX.md | 24c395443f98801b6f4cf6f4978ee852236964e5 | sha256:2cec7096410c5d37896d9c9756e56e380314180e6aad845163edb05ff4754e9c |
| go.mod | 93e303592f1c344a4b0b78f7afdd7d61641eca77 | sha256:7c8ae9aee8971bd9c5fa7a937ae0a6a1c26a20eca20c8b14557c0fc2934e2625 |
| go.sum | 06cf056aa919a97dec6c95a15ac000fea2f9ca53 | sha256:85a7f9145803b670a75196588d4f2fc47ac79bdf7ead11012dc51619396ff9e4 |
| internal/cli/affected.go | 658fbd8a8457b7a6c77934d6e8cd641f66d7c25f | sha256:8f854b51d5db4b16c398a02cec4f8d7ce6c2f73e591f51eb30128a018946d45b |
| internal/cli/affected_skipped_test.go | fac6c1f113d6a7029f88b553e77985e6562a3d71 | sha256:cf2636f8c20969aae2b2c991df782ad4ff706b7072b07770f4bf0e2291592b0b |
| internal/cli/status_skipped_test.go | 1a1037380288e757a2c1c1470bb666cd9eb66972 | sha256:bdefeff5cd2171dd6395e407b5f0339c0e382b73f7818d7a0042841324adfc05 |
| internal/indexer/csharpextract/csharpextract.go | e7500ca4a0aa4038c47fa868880f128c234559ad | sha256:60c076917964392ffd7583e21df64fecb43591634d530dfa85fecdf470d07afd |
| internal/indexer/csharpextract/typeenv.go | cfa292cf987c1cfa71092ce8d5fb29666a9bf83f | sha256:7966d9dea9d6488cc18003b858ba9746eb5d46b55797910739126ffa2d58b3f5 |
| internal/indexer/extract/languages.go | c822ca3fab6e0170067662bfdcfc706a31f1269b | sha256:3162451b988d433e640e4c011983c75627df66a6783ea81a5d51cd86fbc9904c |
| internal/indexer/gobuild_test.go | 35db4ec1288e69f331df99a63da1089e74bc0fe2 | sha256:604c972da717495888e109c02000593e21860dc08e796060055e2e44baa58eb8 |
| internal/indexer/goextract/declared.go | 223886e3636d9b260e31ddbee9c378bca3d24e2c | sha256:3142e8c3f34bdfc50e703e8280eb7bf905c6b6b92c3c05af086113c7a10da07f |
| internal/indexer/goextract/goextract.go | 8c69563db718714e211da862bbf62f92293a4ede | sha256:a29331269e88f5492e2112b5cdc24be031333756112925c0dfb2862c51cdcaed |
| internal/indexer/goextract/gotypeenv.go | 29b73d18e0a36f8623984f9ff7acb35d047c285d | sha256:d060b02a2edb285c58ad74a332f497d3a8f0ca1d2bcdca5aed8a5a63bf6f7b08 |
| internal/indexer/goextract/params.go | be04f97fc415f69664c2f9adf94b1bf8c8a7cd1e | sha256:0b94949f2724ccd61a1a06703a5380b818095545c40830499da0e210e88c5e76 |
| internal/indexer/goextract/typeenv.go | fca400dc29a41a570f49305efcb416283f81879f | sha256:2dd4a1522cf1b1ba203773b2bbf5e98914f840a48d173ce43181abdc2e6aaac2 |
| internal/indexer/goextract/types.go | 19d2c21658f512cb38066884a3a378bf644a60c5 | sha256:ee23f65f6f5f1af5b13e11634109e5e95777de692fda15aab358f810f9ccf182 |
| internal/indexer/javaextract/data.go | 6212aa329acef853316682cd09e1558e1618b3b0 | sha256:fe195c26bcc1f495eb2864dd75fe9a63653e7cd1e240ebef9830ac306a4fe30a |
| internal/indexer/javaextract/javaextract.go | 5ed9c3d97ea974599766a08c9d25b080556822af | sha256:69c40553d2154103fdf30d477a271518f1204e02ac734ade88cdb26f2a2f4fc9 |
| internal/indexer/javaextract/typeenv.go | ac5f5433b3d0cb2d1a05fd8921581d51e914112f | sha256:e1fe951d5610f77c7e08fbe105481a4a6da0673522e4838c367e3407506fe2fd |
| internal/indexer/limits_test.go | b108f80eb4d75092d8da4713d1071164e603cd5b | sha256:891a71d921d575a5fa231065d08a08b164cd6f9cbf4a29b2a7e0e27b6de366a3 |
| internal/indexer/mainstream/cextract/cextract.go | c617bedeadf01d9e54ac1bbab3e34e6d41cdb5e3 | sha256:f8f6667582d66bd52c546c2508e689e8bb66702b25228a4fb29afb5f1c6efb23 |
| internal/indexer/mainstream/cextract/typeenv.go | c3e1239c191e2ef808e12ee53d23c957fed37e3c | sha256:be7eacc7f9b39870d47eb5f6cab7e74633f1c0038e101537fa45e72d6c649e91 |
| internal/indexer/mainstream/kotlinextract/kotlinextract.go | dabf8da7fbc5b9132e4d8ca67b757486013772d3 | sha256:3a60fb80643c0fd684446b4ae8b0ae01925a60a8c20e828ed892ed83b768cc6c |
| internal/indexer/mainstream/kotlinextract/typeenv.go | 6985f586501d4aefd43f00e5ac1711379ecb81e6 | sha256:7966d9dea9d6488cc18003b858ba9746eb5d46b55797910739126ffa2d58b3f5 |
| internal/indexer/mainstream/phpextract/phpextract.go | 58bd8afc07d5118414a09e115fe53a3b5188701f | sha256:79dbb37d1cba586a430ef5fb8c51473b08e91d5471a0876a19dcf476bf858827 |
| internal/indexer/mainstream/phpextract/typeenv.go | e57db7ba0816de24cee8b506490e2ab8b4e135e0 | sha256:053ab0901a38e0ab049918adcbb5a036920fb8f27d30eb56f5b1aefaeae96a7f |
| internal/indexer/mainstream/rubyextract/rubyextract.go | 1d37361c8471d0e0617a29a6fd404b0a289f0a31 | sha256:a8fa8dc98e3235865c13f53654a4e7eaecb397e4d95ddc8d3128247f0bb61cd5 |
| internal/indexer/mainstream/rubyextract/typeenv.go | b3fcec79902ed24ed10743f59808ec68e6f7fa88 | sha256:eb02ebb1a21526811523d43b813603d02c61fc2ee9265529a7115686f3c72ddf |
| internal/indexer/mainstream/rustextract/macroargs.go | 1a2bc65b549cacff2ec9563871bd78d0f66f58eb | sha256:2a1529946224b49cbcdf6ba036c1507a3db0f5d12bf35a567ed3303b7af004b0 |
| internal/indexer/mainstream/rustextract/names.go | 631743d63a40252419898f77abfd14c6e38b83bc | sha256:6b5ce0a2675a6fb8959adf9dcb7e9cc6b5b377626395ee4be1cb2d506831bb73 |
| internal/indexer/mainstream/rustextract/rustextract.go | 566f458e278734daa4b0060620217e0a07b440b4 | sha256:220f12ef310e022d0445cca55634d6f14564073b3d796db6981310cceb535ad5 |
| internal/indexer/mainstream/rustextract/scope.go | 8ef2020ff03c5f11612e0ebd9fa6bf6801dd254a | sha256:9b185821f03858c0b7f70964c25a43638e1dcaf5e474ec223546df56c63ebca9 |
| internal/indexer/mainstream/rustextract/scope_test.go | 74c68fe3e3f9ae4641548595cea4e379ec1598d3 | sha256:d0653593508d70711cc9c6d1d7ce835efdbe0fae579e6528c0d046d92347ea50 |
| internal/indexer/mainstream/rustextract/typeenv.go | 01cc31b67957fcfe6ca7a61d44e8068813f07e8f | sha256:b32f176eb2e30bee3b3c631d348ded637e53cfff71c066a0df9a14f12865478b |
| internal/indexer/mainstream/swiftextract/swiftextract.go | 9891739c8c2173302daa37da1cd70e2c694c4757 | sha256:715ca193f821b676132941cf46257696469bbc4ce341ea9617f6915260a4522b |
| internal/indexer/mainstream/swiftextract/typeenv.go | 6bfd1c6039b0096784646db524712da55727c414 | sha256:7966d9dea9d6488cc18003b858ba9746eb5d46b55797910739126ffa2d58b3f5 |
| internal/indexer/nodeid/allocator.go | af669bcce238c25ff099b625640fa5529757a69a | sha256:295c88ad34950d68607cf63479ef358bf7f52eec2e0c72fb8f9fc3bc42bcb9b0 |
| internal/indexer/nodeid/size.go | f2b0712ba3fc08f772ccf3dc9dece8fb71fe4399 | sha256:e4e52ed495977022a38bdfd4d38f35665a7c02b51c8e2c9ffd47ef276c0fe462 |
| internal/indexer/nodeid/size_test.go | bed88798cf0b242b75a804825d74ef4f1ba093e7 | sha256:07ffe22a6b5bda21302cf11e76cc7e1a71bd121ee7dcfb1e07a53149c0ea2224 |
| internal/indexer/pyextract/data.go | 5cb72fd868d526e08ca43b093cfe32fa1a3f7cbb | sha256:cb6bd8be05b6f05c7c593795971715479e6bda0c309350b2fc6a5bfb9573004c |
| internal/indexer/pyextract/pyextract.go | d5f17ae4680c1863b57732e0b7fec9fd1c720916 | sha256:9c7dde28dcf885478e095262a6847fa6b8fd098ae0eac9142c3cf69bd91b145a |
| internal/indexer/pyextract/typeenv.go | 926a296881e0f7135afe752860840242bf0316b4 | sha256:ddce02b54278a00cd2542c3015b152936474a21aca1ac53e9a442d37eacd88b3 |
| internal/indexer/sync_limits_test.go | a5242a5fe9be7c585447819d78344f5493f1b1ae | sha256:2f328ae4204432ac5ec9eebe95134635462ef9548c92673c9c378daf64d9ef04 |
| internal/indexer/tsextract/data.go | 31cc721a0bd1922baac62c179e4fdafb35aca54e | sha256:ec58f88eb099355011eae4bebf48d426a12463a90d1d569d3cbf36df65fb2503 |
| internal/indexer/tsextract/declared.go | 94de4294449f5bb32d61b340824e0c65afe35d84 | sha256:f8c53c3beb8071b3c8d5a222e594704750e4305250b0d7f32b123cba44ca4d64 |
| internal/indexer/tsextract/tsextract.go | 380626937eb446fe17e2f715d6f29b5a2bfb2223 | sha256:f814abf91c55ef26407c09142749fc0162637a26a47bb3c7ee06fa2b3fe8de0a |
| internal/indexer/tsextract/typeenv.go | bcbf871730120429b7e4eecdc1ad17a3e4500fca | sha256:13309123a8c4e1b42da3cd881520fe46b892cbc809cf2f8ce24330bd1bd510ae |
| internal/mcp/resources/status.md | c3c2395fe0f833f4ddfcdc95305f30ae4d86545f | sha256:6681dc6f17dd01d4887cbe887c72d06c14d7ed1734ef3a5512a3860cbbf7aaee |
| internal/mcp/status_skipped_test.go | de220ed6e236cd48458be449d2a76ad8bda98663 | sha256:0caff3b2079cca1b0a593bcab7c39a40e950c52c531ec4ad6e679b439ca4dcba |
| internal/parser/cgo/depth.go | 4ea661c456a81770ae5aa8c2a2aff88bbd4dc3f6 | sha256:b843b763f17de8fb13c8757ea4299a19cadc603304bc8ba8350ee256cf85e3d2 |
| internal/parser/cgo/depth_test.go | bafe099eeb7f866d9f88f7bf20d436770bbf5e49 | sha256:5dd64d423d2c0a79d790dd9f85900ba4928bd3c091d830a5bb957992d1763b4d |
| internal/parser/cgo/indents.go | 3858118e701c2062646847e15b0ac286d0d4499d | sha256:3902ac27f2a7b6bd9e9253458eeae2afe92a2934de50b2cece3b85adc8edaddd |
| internal/parser/cgo/indents_test.go | ad4f20c88656faf323465e7abdc8f16ffcbfbaf7 | sha256:e49352ae7b752016c344d46dbb5ea1ba82dc331e1105e7ee81d0a8812627a3dc |
| internal/parser/cgo/parser_cgo.go | 4cfb2fc4678f70765ec35f8cc0b5e21830e90f5e | sha256:a25a824b9dfc997a35a6b4930607a3e8daa9248a1a6af00586e2fe98db0f8890 |
| internal/parser/parser.go | 819de03b250a022fe83c3d5003bc799c906eab3b | sha256:4733e60a3686a7e3013aee5d0d132df2223677b8ff430c4c23687d13cc2ba2a6 |
| internal/query/coverage.go | 6f1cc30805bc8726e153635ae19fd1f09bd007e4 | sha256:44b891db80496060a3294cc5bd3820c0661fb382b3d4efed5d3ec97180b59561 |
| internal/query/skipped.go | 8b377e8c29bd058a8d81df247d3f8cd733a8372a | sha256:9b1894205cc7509ba0e15c6f1ebe6f881a335dafc706fbf3ea662a0da5b2dd7f |
| internal/query/skipped_test.go | 2b7f6d1baa8782ae688ac0437d6fbea42c116b80 | sha256:342326cbb7c23bf67b239e2fa1694015a3afeb00303c313381f9f3c69992eacc |
| internal/query/status.go | d1cc98c7f8dc29cb180f224aa600389a39f8b1eb | sha256:1d3c8dece9dfbcb34b15f5b67e4e8e58a36cf2c8591617fc7f43276ed084755b |
| internal/query/traverse.go | cb77254e72bd3887e99d12915810290f665f479f | sha256:10fea74b0d496d2fd6084f47cde70334a8486a563c796cba15fcfecb9d96ceb8 |
| internal/schema/extractor_revision_gen.go | 04e7376d39ea639b162c8b2868f52accd1729929 | sha256:6aee54d41a9245b05d7fb66dfda60ed7181fc6cd41876e9d44c2ae51ee5c5990 |
| internal/testtree/nested.go | 4bebff25087fefec51b0c53340166c827f4be900 | sha256:13892625458d6dae8a4746e66fcfa5944a1448f22bb5270901fdd8d8ea0dad7c |
| openspec/changes/bounded-extraction/.openspec.yaml | 79f5993be61bb21fa909cc918628c5939110f4cc |  |
| openspec/changes/bounded-extraction/clarify.md | c3828e2cc57e7e029acc58512bbbd7dafec03399 |  |
| openspec/changes/bounded-extraction/design.md | 9150020167d19cddf5180983f605b461734bb1b1 |  |
| openspec/changes/bounded-extraction/explore.md | 557cf4b89c00f7298f659979cf6841f9a7182632 |  |
| openspec/changes/bounded-extraction/proposal.md | 4e0d2088329f4105e67c54d43756e31a1b8e2857 |  |
| openspec/changes/bounded-extraction/specs/graph-queries/spec.md | fc57ae30cec0ea3ceffc54d208a3022c0765cd9e |  |
| openspec/changes/bounded-extraction/specs/index-build/spec.md | 36a233192a58fe19de647b0481e8fd2b57f4710b |  |
| openspec/changes/bounded-extraction/specs/index-status/spec.md | f2be5857927e93b0058f898f819ec50ed4722fe9 |  |
| openspec/changes/bounded-extraction/tasks.md | sha256:bb33e5f6d8eecf6d7b2416967580aa860f330cb6e348eea60b06cc9549079df9 |  |
| openspec/review.json | absent |  |
| testdata/wireoracle/transcripts/resources-read-status.golden | 1019c7869e4695043e3c1f16a1fc7dcd7f88be4c | sha256:18d736094997c1aa11009b73e21d73f66fe4bafaa50adc80a01f63c514abc784 |

## Plan review (2026-12-30)

Verdict approve at head 9879beefcfbf760c81be775193b16d2ef5b83fd9.

### Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

### Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.
