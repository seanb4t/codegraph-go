---
verdict: changes-requested
phase: implementation
reviewed_at: 2026-12-23T00:28:20+00:00
head: ac25917b1e44c10d1d60ffa607c92b042375f1fe
round: 5
next_id: 23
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
| R-20 | verify | blocker | in-change | TestServeStopsOnAStoreItCannotRead still passes in a run of the whole cli package when RunE ignores the error of serveReconcile. TestPlainGolden runs serve --mcp earlier in the same binary and closes os.Stdin, so ServeStdio itself then fails with 'file already closed'. The test accepts that error, because it only refuses nil, ErrStoreLocked and ErrStoreNewer. Its check of standard output cannot catch it either: ServeStdio writes to os.Stdout and not to the buffer of execCmd. | internal/cli/serve_test.go:305 — "if err == nil {" | After the MANIFEST is damaged, read the expected error with graphstore.OpenExisting(storeDir), require it to be non-nil, and assert that the error of serve --mcp has the same text. An error of the closed stdin then fails the test. Remove the check of stdout and its sentence in the comment, because that buffer is always empty here. | regression |  | false-test |
| R-22 | verify | blocker | in-change | the requirement 'Startup sync failures' is PARTIAL: The code does all that the requirement states, and three of the four scenarios have a test that proves them. The gap is the test of 'The store cannot be read'. TestServeStopsOnAStoreItCannotRead accepts any error that is not ErrStoreLocked or ErrStoreNewer. In a run of the whole cli package, TestPlainGolden has already closed os.Stdin, so a server that ignores the error at serve.go:370 and starts the handshake also returns an error, 'file already closed', and the test passes. The one recorded run of this test is such a run. Fix: compare the error of serve --mcp with the error that graphstore.OpenExisting returns for the damaged store. | review > requirement — "Startup sync failures" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | 31dd18a055d04608e43049707598483514cac3ab | 230c434a1b1df07852095ea8a68fda07276650a4d5498c4d52d4265ffdc75f2d | a1ea7776a5ba | changes-requested | 1 | 0 | 0 | 0 |  |
| 2 | plan | pass | e47a4993903f107e84d89991af204a433e379b70 | 58483684e58ab89aec6bdfd00bc3530c64acd267c894458cd36399ec56d793ce | a1ea7776a5ba | changes-requested | 17 | 0 | 0 | 1 | round 1 started no plan agent: its spec check failed before the plan pass |
| 3 | plan | check | b6600d05cf84e064dd02a42df48355f4d798407b | adacbfeff57ba0fe9b8735aa64d463b93ffee645685d8383cfcf14e2fa5a6a50 | 07b30970e24a | approve | 0 | 0 | 0 | 0 |  |
| 4 | implementation | pass | e25c7947a01b364aeeccea153e0a1fab33e97c00 | 0f53df495b572f047b027cdd5a398da08ad77e1d32e46853b790f11d3d544358 | 07b30970e24a | changes-requested | 1 | 0 | 0 | 17 |  |
| 5 | implementation | retry | ac25917b1e44c10d1d60ffa607c92b042375f1fe | 0f53df495b572f047b027cdd5a398da08ad77e1d32e46853b790f11d3d544358 | 07b30970e24a | changes-requested | 1 | 0 | 1 | 0 |  |

## Judge

judge: 2 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| A store records the revision of the indexer that wrote it | MET | internal/indexer/resolve.go:76 — "meta.ExtractorRevision = schema.ExtractorRevision"; internal/indexer/fullindex.go:627 — "stampCapabilities(meta)"; internal/indexer/sync.go:306 — "stampCapabilities(newMeta)"; internal/indexer/sync.go:854 — "stampCapabilities(newMeta)"; internal/indexer/revision_test.go:49 — "if got := readMeta(t, storeDir).GetExtractorRevision(); got != schema.ExtractorRevision {"; internal/indexer/revision_test.go:110 — "if got := readMeta(t, importedDir).GetExtractorRevision(); got != exported {" |  | 4 |
| A store from an older indexer is rebuilt once | MET | internal/indexer/sync.go:76 — "return meta.GetExtractorRevision() < schema.ExtractorRevision \|\|"; internal/indexer/sync.go:122 — "stats.FilesReparsed = stats.Files"; internal/indexer/revision_test.go:138 — "if stats.FilesReparsed != stats.Files \|\| stats.Files != len(revisionTree())-1 {"; internal/indexer/revision_test.go:141 — "requireSyncEqualsRun(t, root, storeDir)"; internal/indexer/revision_test.go:154 — "if stats.FilesReparsed != 1 {" |  | 4 |
| A sync refuses a store from a newer indexer | MET | internal/indexer/sync.go:62 — "if store := meta.GetExtractorRevision(); store > schema.ExtractorRevision {"; internal/indexer/sync.go:1151 — "if err := refuseNewerStore(meta); err != nil {"; internal/indexer/sync.go:172 — "if err := refuseNewerStore(meta); err != nil {"; internal/indexer/fullindex.go:157 — "if err := refuseNewerStore(meta); err != nil {"; internal/indexer/revision_test.go:269 — "if after := storetest.ExportNormalized(t, storeDir, false); !bytes.Equal(before(), after) {"; internal/cli/revision_test.go:73 — "if !errors.Is(err, indexer.ErrStoreNewer) {"; internal/cli/revision_test.go:100 — "if len(result.Callers) != 1 \|\| result.Callers[0].Name != "Alpha" {"; internal/daemon/revision_test.go:74 — "if len(refusals) != int(syncs.Load()) {" |  | 4 |
| A worktree index does not start from the store of another indexer revision | MET | internal/wtindex/wtindex.go:195 — "return schema.IsCurrentSchemaVersion(meta) && schema.IsCurrentExtractorRevision(meta), nil"; internal/wtindex/revision_test.go:57 — "if b.Ready \|\| b.Reason != ReasonMainOutdated \|\| b.seeded {"; internal/wtindex/revision_test.go:73 — "if !slices.Equal(gotNodes, wantNodes) {"; internal/wtindex/revision_test.go:79 — "if got := storeRevision(t, wtStore); got != schema.ExtractorRevision {" |  | 4 |
| Status shows the revision of the store and of the binary | MET | internal/query/status.go:341 — "reindexRecommended = !schema.IsCurrentSchemaVersion(meta) \|\| !schema.IsCurrentExtractorRevision(meta)"; internal/query/status.go:375 — "BuiltWithExtractionVersion: builtRevision,"; internal/query/render_status.go:254 — "case newer:"; internal/mcp/tools.go:629 — "out := query.RenderStatusMarkdown(result)"; internal/query/status_revision_test.go:41 — "if got.Index.BuiltWithExtractionVersion != tc.revision {"; internal/query/status_revision_test.go:112 — "if !slices.Contains(tc.want, text) && strings.Contains(out.text, text) {"; internal/cli/present/status_test.go:295 — "if !slices.Contains(tc.want, text) && strings.Contains(out, text) {" |  | 4 |
| The revision grows with each change of the indexer | MET | tools/indexrev/main.go:105 — "next := record{revision: max(committed.revision, base.revision) + 1, hash: in.hash}"; tools/indexrev/main.go:123 — "case hasBase && base.hash != hash && committed.revision <= base.revision:"; .github/workflows/ci.yml:199 — "run: task indexer:revision:drift"; tools/indexrev/main_test.go:91 — "if (got == want) != c.equal {"; tools/indexrev/main_test.go:208 — "if rec.revision != first.revision+1 \|\| rec.hash == first.hash {"; tools/indexrev/main_test.go:289 — "if code == 0 \|\| !strings.Contains(out, "task indexer:revision") {" |  | 4 |
| Startup sync failures | PARTIAL | internal/cli/serve.go:90 — "case errors.Is(err, graphstore.ErrStoreLocked):"; internal/cli/serve.go:94 — "fmt.Fprintf(stderr, "codegraph serve: startup reconcile skipped — %v\\n", err)"; internal/cli/serve.go:370 — "if err := serveReconcile(indexRoot, cmd.ErrOrStderr()); err != nil {"; internal/cli/scratch_warning_test.go:445 — "if got := strings.Contains(stderr.String(), skipLine); got != locked {"; internal/cli/revision_test.go:119 — "requireNewerStoreText(t, out, newer)"; internal/cli/revision_test.go:215 — "if !strings.Contains(answer, "Alpha") \|\| strings.Contains(answer, "Fresh") {"; internal/cli/serve_test.go:305 — "if err == nil {" | The code does all that the requirement states, and three of the four scenarios have a test that proves them. The gap is the test of 'The store cannot be read'. TestServeStopsOnAStoreItCannotRead accepts any error that is not ErrStoreLocked or ErrStoreNewer. In a run of the whole cli package, TestPlainGolden has already closed os.Stdin, so a server that ignores the error at serve.go:370 and starts the handshake also returns an error, 'file already closed', and the test passes. The one recorded run of this test is such a run. Fix: compare the error of serve --mcp with the error that graphstore.OpenExisting returns for the damaged store. | 5 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| A full index | internal/indexer/revision_test.go: TestEveryMetaWriteRecordsTheRevision | covered | pass | 4 |
| An incremental sync | internal/indexer/revision_test.go: TestEveryMetaWriteRecordsTheRevision | covered | pass | 4 |
| An exported store | internal/indexer/revision_test.go: TestEveryMetaWriteRecordsTheRevision | covered | pass | 4 |
| A store with no revision | internal/indexer/revision_test.go: TestSyncRebuildsAnOlderStore/no revision | covered | pass | 4 |
| A store with a lower revision | internal/indexer/revision_test.go: TestSyncRebuildsAnOlderStore/one lower | covered | pass | 4 |
| The syncs after the rebuild | internal/indexer/revision_test.go: TestSyncRebuildsAnOlderStore | covered | pass | 4 |
| The refusal | internal/cli/revision_test.go: TestSyncCommandRefusesANewerStore | covered | pass | 4 |
| A newer store that also lacks a record of an older rebuild | internal/indexer/revision_test.go: TestSyncRefusesANewerStore/a newer store without a capability mark | covered | pass | 4 |
| A newer indexer rebuilds the store while a sync waits | internal/indexer/revision_test.go: TestSyncRefusesANewerStore/the revision goes up before the lock of an incremental sync, TestSyncRefusesANewerStore/the revision goes up before the lock of a full index | covered | pass | 4 |
| A full index is an exit | internal/indexer/revision_test.go: TestSyncRefusesANewerStore/a newer store | covered | pass | 4 |
| Queries keep working | internal/cli/revision_test.go: TestCallersReadsANewerStore | covered | pass | 4 |
| The daemon keeps running | internal/daemon/revision_test.go: TestDaemonStaysRunningOnANewerStore | covered | pass | 4 |
| A main store from a newer indexer | internal/wtindex/revision_test.go: TestSeedFromAnotherRevisionIsNotUsed/a higher revision | covered | pass | 4 |
| A main store from an older indexer | internal/wtindex/revision_test.go: TestSeedFromAnotherRevisionIsNotUsed/a lower revision | covered | pass | 4 |
| Equal revisions | internal/query/status_revision_test.go: TestStatusReportsTheRevisions/equal revisions | covered | pass | 4 |
| A store from an older indexer | internal/query/status_revision_test.go: TestStatusReportsTheRevisions/a lower store, TestStatusAdvisoryForRevisions/a lower store | covered | pass | 4 |
| A store with no revision | internal/query/status_revision_test.go: TestStatusReportsTheRevisions/a store with no revision | covered | pass | 4 |
| A store from a newer indexer | internal/query/status_revision_test.go: TestStatusReportsTheRevisions/a higher store, TestStatusAdvisoryForRevisions/a higher store | covered | pass | 4 |
| A stale store from a newer indexer | internal/query/status_revision_test.go: TestStatusAdvisoryForRevisions/a higher store that is also stale | covered | pass | 4 |
| The MCP tool | internal/query/status_revision_test.go: TestStatusAdvisoryForRevisions/a lower store/markdown | covered | pass | 4 |
| A changed source file | tools/indexrev/main_test.go: TestGenerateKeepsOrRaisesByOne/a new hash gives the committed revision plus one | covered | pass | 4 |
| A change of comments or of spacing | tools/indexrev/main_test.go: TestHashInputs/comments and spacing, TestGenerateKeepsOrRaisesByOne/an equal hash leaves the file as it is | covered | pass | 4 |
| A comment between two statements | tools/indexrev/main_test.go: TestHashInputs/a comment line and a blank line between two statements | covered | pass | 4 |
| A changed build constraint | tools/indexrev/main_test.go: TestHashInputs/the text of a go:build line | covered | pass | 4 |
| A test file or a fixture | tools/indexrev/main_test.go: TestHashInputs/a test file, TestHashInputs/a file under testdata | covered | pass | 4 |
| A renamed file | tools/indexrev/main_test.go: TestHashInputs/a renamed file | covered | pass | 4 |
| A grammar update | tools/indexrev/main_test.go: TestHashInputs/a tree-sitter module version | covered | pass | 4 |
| An update of another module | tools/indexrev/main_test.go: TestHashInputs/the version of another module | covered | pass | 4 |
| A second run | tools/indexrev/main_test.go: TestGenerateKeepsOrRaisesByOne/an equal hash leaves the file as it is | covered | pass | 4 |
| The check of a stale record | tools/indexrev/main_test.go: TestCheck/a stale record fails, names the task and writes nothing | covered | pass | 4 |
| The check of a current record | tools/indexrev/main_test.go: TestCheck/a current record passes and reports its inputs | covered | pass | 4 |
| A base record with a higher revision | tools/indexrev/main_test.go: TestGenerateKeepsOrRaisesByOne/a base record with a higher revision gives that revision plus one | covered | pass | 4 |
| A merge that kept the older record | tools/indexrev/main_test.go: TestCheck/a record below the base record fails, TestCheck/another hash than the base record at the same revision fails | covered | pass | 4 |
| A revert of an indexer change | tools/indexrev/main_test.go: TestCheck/a record below the base record fails, TestGenerateKeepsOrRaisesByOne/a current hash below the base record gives the base revision plus one | covered | pass | 4 |
| A record with a conflict | tools/indexrev/main_test.go: TestGenerateKeepsOrRaisesByOne/a record with conflict markers is an error that writes nothing | covered | pass | 4 |
| Nothing to hash | tools/indexrev/main_test.go: TestCheck/a tree with no source file fails, TestCheck/a go.mod with no tree-sitter module fails | covered | pass | 4 |
| The store is locked | internal/cli/scratch_warning_test.go: TestServeReconcileWarnsOfWhatAFailedSyncLeft/a locked store | covered | pass | 5 |
| The store is from a newer indexer | internal/cli/revision_test.go: TestServeReconcileSkipsANewerStore | covered | pass | 5 |
| An edit while the store is from a newer indexer | internal/cli/revision_test.go: TestServeAnswersFromANewerStoreAfterAnEdit | covered | pass | 5 |
| The store cannot be read | internal/cli/serve_test.go: TestServeStopsOnAStoreItCannotRead | partial | pass | 5 |

### Not run

None.

## Verification runs

- exit 0: `mise exec -- go test -count=1 -v -run 'TestSyncRefusesANewerStore/the revision goes up before the lock of an incremental sync' ./internal/indexer/` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestSyncRefusesANewerStore/the revision goes up before the lock of a full index' ./internal/indexer/` (round 4)
- exit 0: `mise exec -- go test -count=1 -run TestHashInputs ./tools/indexrev/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run TestGenerateKeepsOrRaisesByOne ./tools/indexrev/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run TestCheck ./tools/indexrev/` (round 5)
- exit 0: `mise exec -- task indexer:revision:drift` (round 5)
- exit 0: `mise exec -- actionlint .github/workflows/ci.yml` (round 5)
- exit 0: `jq -e '[.packageRules[] | select(.postUpgradeTasks.fileFilters // [] | index("internal/schema/extractor_revision_gen.go"))] | length == 1' renovate.json` (round 5)
- exit 0: `mise exec -- task proto:drift` (round 5)
- exit 0: `mise exec -- go test -count=1 -run TestEveryMetaWriteRecordsTheRevision ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run TestSyncRebuildsAnOlderStore ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run TestSyncRefusesANewerStore ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestSyncCommandRefusesANewerStore|TestCallersReadsANewerStore' ./internal/cli/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run TestDaemonStaysRunningOnANewerStore ./internal/daemon/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestServeReconcileSkipsANewerStore|TestServeAnswersFromANewerStoreAfterAnEdit' ./internal/cli/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run TestSeedFromAnotherRevisionIsNotUsed ./internal/wtindex/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestStatusReportsTheRevisions|TestStatus' ./internal/query/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestStatusAdvisoryForRevisions|TestRenderStatus_RevisionAdvisory' ./internal/query/ ./internal/cli/present/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run TestStripVolatile ./internal/corpora/` (round 5)
- exit 0: `mise exec -- task test:golden docs:cli:drift corpora:verify` (round 5)
- exit 0: `mise exec -- task test lint` (round 5)
- exit 0: `git status --short .changes/unreleased` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestEveryMetaWriteRecordsTheRevision' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestSyncRebuildsAnOlderStore/no revision' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestSyncRebuildsAnOlderStore/one lower' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestSyncRebuildsAnOlderStore' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestSyncCommandRefusesANewerStore' ./internal/cli/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestSyncRefusesANewerStore/a newer store without a capability mark' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestSyncRefusesANewerStore/the revision goes up before the lock of an incremental sync' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestSyncRefusesANewerStore/the revision goes up before the lock of a full index' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestSyncRefusesANewerStore/a newer store' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestCallersReadsANewerStore' ./internal/cli/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestDaemonStaysRunningOnANewerStore' ./internal/daemon/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestSeedFromAnotherRevisionIsNotUsed/a higher revision' ./internal/wtindex/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestSeedFromAnotherRevisionIsNotUsed/a lower revision' ./internal/wtindex/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestStatusReportsTheRevisions/equal revisions' ./internal/query/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestStatusReportsTheRevisions/a lower store' ./internal/query/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestStatusAdvisoryForRevisions/a lower store' ./internal/query/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestStatusReportsTheRevisions/a store with no revision' ./internal/query/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestStatusReportsTheRevisions/a higher store' ./internal/query/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestStatusAdvisoryForRevisions/a higher store' ./internal/query/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestStatusAdvisoryForRevisions/a higher store that is also stale' ./internal/query/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestStatusAdvisoryForRevisions/a lower store/markdown' ./internal/query/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestGenerateKeepsOrRaisesByOne/a new hash gives the committed revision plus one' ./tools/indexrev/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestHashInputs/comments and spacing' ./tools/indexrev/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestGenerateKeepsOrRaisesByOne/an equal hash leaves the file as it is' ./tools/indexrev/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestHashInputs/a comment line and a blank line between two statements' ./tools/indexrev/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestHashInputs/the text of a go:build line' ./tools/indexrev/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestHashInputs/a test file' ./tools/indexrev/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestHashInputs/a file under testdata' ./tools/indexrev/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestHashInputs/a renamed file' ./tools/indexrev/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestHashInputs/a tree-sitter module version' ./tools/indexrev/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestHashInputs/the version of another module' ./tools/indexrev/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestCheck/a stale record fails, names the task and writes nothing' ./tools/indexrev/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestCheck/a current record passes and reports its inputs' ./tools/indexrev/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestGenerateKeepsOrRaisesByOne/a base record with a higher revision gives that revision plus one' ./tools/indexrev/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestCheck/a record below the base record fails' ./tools/indexrev/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestCheck/another hash than the base record at the same revision fails' ./tools/indexrev/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestGenerateKeepsOrRaisesByOne/a current hash below the base record gives the base revision plus one' ./tools/indexrev/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestGenerateKeepsOrRaisesByOne/a record with conflict markers is an error that writes nothing' ./tools/indexrev/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestCheck/a tree with no source file fails' ./tools/indexrev/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestCheck/a go.mod with no tree-sitter module fails' ./tools/indexrev/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestServeReconcileWarnsOfWhatAFailedSyncLeft/a locked store' ./internal/cli/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestServeReconcileSkipsANewerStore' ./internal/cli/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestServeAnswersFromANewerStoreAfterAnEdit' ./internal/cli/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestServeReconcileWarnsOfWhatAFailedSyncLeft/a failure' ./internal/cli/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestServeStopsOnAStoreItCannotRead' ./internal/cli/` (round 5)

## Dropped

None.

## Lens notes

- verify: The first half of R-20 is fixed: the locked case now asserts the stderr line of the skipped startup reconcile, and the other case asserts that the line is absent.
- verify: Run alone with -run, TestServeStopsOnAStoreItCannotRead does fail without the behaviour, because stdin is then at its end and ServeStdio returns nil. verification-runs.txt has no such run: only `task test lint` runs this test, and there TestPlainGolden comes first.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 2 | blocker | in-change | unmet-requirement | ["artifact",["review","spec-check"],"citation design.md `golang.org/x/mod/modfile` ## Reuse cites a path that does not exist; mark it (new) or (removed)"] | resolved | resolved in round 2 from fixed 3f9208c891a429e9c8908dacaadb417408f03b4e | 1 |  |  | spec_check.py: citation design.md `golang.org/x/mod/modfile` ## Reuse cites a path that does not exist; mark it (new) or (removed) |
| R-2 | 2 | 4 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Scenario: A change of comments or of layout"],"only comments, blank lines or the layout of a Go file of the indexer change, and the generator runs"] | resolved | resolved in round 4 from fixed fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | pap-1: The hash of D7 changes when only comments or blank lines change. go/printer takes line breaks from the source positions of the nodes, so a removed comment leaves its line gap, and an added blank line is printed.; ped-1: go/printer keeps the line breaks of the source, so a comment line added between two statements, or a blank line added there, still changes the hash of D7 and raises the revision. |
| R-3 | 2 | 4 | blocker | deviates-design | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: A sync refuses a store from a newer indexer"],"IF the revision of a store is higher than the revision of the binary, THEN a sync SHALL change nothing in the store and SHALL fail."] | resolved | resolved in round 4 from fixed fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | D3 decides from a read of Meta before the writer lock, and the lock wait is up to 5 seconds. If a newer binary rebuilds the store in that wait, the older sync then writes to the newer store and lowers its revision. The full index of step 3 has the same gap. |
| R-4 | 2 | 4 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D6: Status reuses its two version fields"],"get two more cases after the existing schema case"] | resolved | resolved in round 4 from fixed fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | pap-3: D6 adds two cases after an existing schema case, but that case tests only ReindexRecommended, which D6 now also sets for different revisions. Built as written, status says that the index predates the schema version, for an older and for a newer store. StatusResult has no field that tells the causes apart by name.; pfi-1: D6 writes the two new revision cases and their sentences twice, in query and in cli/present, although present already imports query and can take the text from it. |
| R-5 | 2 | 4 | should-fix | deviates-design | wrong-behaviour | ["artifact",["design.md","Invariants"],"I1: A sync never writes to a store whose revision is higher than the revision of the binary."] | resolved | resolved in round 4 from fixed fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | I1 is checked only before the writer lock. An older sync that passes the check and then waits for the lock, while a newer binary rebuilds the store, goes on to write the lower revision onto the newer store. |
| R-6 | 2 | 4 | should-fix | in-change | unmet-requirement | ["artifact",["tasks.md","1. The generator and the record"],"run `task indexer:revision` to write `internal/schema/extractor_revision_gen.go` with the revision 1"] | resolved | resolved in round 4 from fixed fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  | severity? blocker 0.80 | Task 1.4 writes the record before tasks 2.2, 3.1 and 3.2 edit Go files under internal/indexer, and no later task runs the generator or the drift check, so the finished change has a stale record and fails its own guard. |
| R-7 | 2 | 4 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Risks / Trade-offs"],"A wrong hand merge cannot pass, because the hash in the record then differs from the sources and the drift guard fails."] | resolved | resolved in round 4 from fixed fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | A merge can lower the revision and pass the guard. With main at 8 and the branch at 6, a developer who keeps the branch's side of the conflict and runs the task gets 7 with a correct hash. |
| R-8 | 2 | 4 | should-fix | in-change | false-test | ["path","corpora/observations.json",32] | resolved | resolved in round 4 from fixed fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | corpora/observations.json records both status fields, and corpora:drift compares it byte for byte on each pull request that touches internal/indexer. Each raise of the revision past 1 then fails that job with the graph intact, and no task handles it. |
| R-9 | 2 | 4 | should-fix | in-change | false-test | ["artifact",["tasks.md","2. The store records the revision"],"after a full index, after a sync with one changed file, after a sync with one deleted file, and after an export and an import"] | resolved | resolved in round 4 from fixed fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | TestEveryMetaWriteRecordsTheRevision does not reach every Meta write. The changed-file and the deleted-file sync use the same write site, and the separate write of a sync that only refreshes mtimes has no case. |
| R-10 | 2 | 4 | should-fix | in-change | false-test | ["artifact",["specs/graph-index/spec.md","Scenario: The daemon keeps running"],"the daemon writes the error of the refusal to its log, and stays running"] | resolved | resolved in round 4 from fixed fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | Task 3.4 asserts the error that the sync callback gets and a second file change, but not that the daemon writes the refusal to its log, which the THEN step demands. |
| R-11 | 2 | 4 | should-fix | in-change | false-test | ["artifact",["specs/mcp-server/spec.md","Scenario: An edit while the store is from a newer indexer"],"the server stays running, and a tool call answers from the store"] | resolved | resolved in round 4 from fixed fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | No task makes a tool call after a refused sync of an edit. Task 3.4 edits a file but has no server, and task 4.1 makes a tool call but edits no file. |
| R-12 | 2 | 4 | should-fix | in-change | false-test | ["path","internal/query/files_status_test.go",456] | resolved | resolved in round 4 from fixed fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | An existing subtest compares both status fields with schema.SchemaVersion, which is 1. It passes at revision 1 only because the two numbers are equal, and fails at the next raise. No task changes it. |
| R-13 | 2 | 4 | should-fix | deviates-design | drift | ["artifact",["design.md","D8: Two tasks, one CI step, one Renovate rule"],"A later rule replaces the tasks of an earlier one, so the new rule must keep the notices task."] | resolved | resolved in round 4 from fixed b5117b9c204e63870b7c7cf0178d29be7f09da52 | 2 |  |  | The new Renovate rule repeats the Go module rule's command and notices filter. The existing command can also run indexer:revision, which writes nothing for other modules. |
| R-14 | 2 | 4 | suggestion | in-change |  | ["artifact",["design.md","D7: The generator hashes printed sources and tree-sitter module versions"],"The revision only needs to grow"] | resolved | resolved in round 4 from fixed fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | A git revert of an indexer change also reverts the record, so the revision goes down and the check passes. If the reverted change was in a release, the next release refuses the stores of that release and advises an upgrade that does not exist. |
| R-15 | 2 | 4 | suggestion | in-change |  | ["artifact",["design.md","D6: Status reuses its two version fields"],"a newer codegraph wrote this index, and sync is off."] | resolved | resolved in round 4 from fixed fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  | scope? deviates-design 0.75; severity? should-fix 0.67 | When a file changed since the last sync and the store is newer, the status text first tells the user to run codegraph sync and then says that sync is off. |
| R-16 | 2 | 4 | suggestion | in-change |  | ["path","internal/query/render_status.go",202] | resolved | resolved in round 4 from fixed fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  | severity? should-fix 0.64 | A newer store that is also stale prints two opposite lines: 'Run codegraph sync to update' and 'sync is off'. A refused daemon sync always leaves the store marked stale, so this is the usual state. |
| R-17 | 2 | 4 | suggestion | in-change |  | ["artifact",["design.md","D4: One message, shown by each caller in its own way"],"upgrade codegraph, or run \\"codegraph index\\" to rebuild the index with this version"] | resolved | resolved in round 4 from fixed fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | The refusal error of D4 and the newer-store status line of D6 spell the same cause and the same two exits separately, in two packages. |
| R-18 | 2 | 4 | suggestion | in-change |  | ["path","internal/schema/meta.go",26] | resolved | resolved in round 4 from fixed fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | D5 and D6 each compare the store revision with the binary's inline, while the same two callers share the helper IsCurrentSchemaVersion for the schema version. |
| R-20 | 4 | 5 | blocker | in-change | false-test | ["artifact",["review","requirement"],"Startup sync failures"] | fixed | fa911ce10626f83c2f67fe5fb2cc805e02d2c6bb | 5 |  |  | the requirement 'Startup sync failures' is PARTIAL: The code does all that the requirement states, and both newer-store scenarios have tests that prove them. The gap is in the tests of the two older scenarios of this MODIFIED requirement. (1) 'The store is locked': no test asserts the stderr warning that the startup sync was skipped. The one test of that branch, scratch_warning_test.go:422, checks the nil return and the clean-up line only, so it passes when the Fprintf at serve.go:91 is removed. Fix: in its locked case, assert that stderr holds 'codegraph serve: startup reconcile skipped' and 'locked by another codegraph process'. (2) 'The store cannot be read': the only test injects an error into serveReconcile, and no test proves that `serve --mcp` then fails before the handshake, so it passes when RunE ignores the error at serve.go:370. Fix: damage the MANIFEST as index_lock_test.go:205 does, run execCmd("serve", "--mcp", "-p", dir), and assert an error. That run returns before ServeStdio, so it does not close the shared stdin. |
| R-22 | 5 | 5 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"Startup sync failures"] | fixed | fa911ce10626f83c2f67fe5fb2cc805e02d2c6bb | 5 |  |  | the requirement 'Startup sync failures' is PARTIAL: The code does all that the requirement states, and three of the four scenarios have a test that proves them. The gap is the test of 'The store cannot be read'. TestServeStopsOnAStoreItCannotRead accepts any error that is not ErrStoreLocked or ErrStoreNewer. In a run of the whole cli package, TestPlainGolden has already closed os.Stdin, so a server that ignores the error at serve.go:370 and starts the handshake also returns an error, 'file already closed', and the test passes. The one recorded run of this test is such a run. Fix: compare the error of serve --mcp with the error that graphstore.OpenExisting returns for the damaged store. |

## Reviewed files

| path | content | patch |
|---|---|---|
| .changes/unreleased/Breaking-20261222-173210.863747000.yaml | f8257040d96f0812dec83eb3a815d304392d0841 | sha256:0126422797280e6884768588091c716343ed364086cc7fa45eb2e753e57c8ef5 |
| .changes/unreleased/Features-20261222-173210.506434000.yaml | bc3ea7a750284b855b5dd4134e54303265b249eb | sha256:495f88c0df06882f0466ff00d8877c3bda5322e6962c0cc34a527f1e335f80b5 |
| .github/workflows/ci.yml | e674f42fc8833b412bf070239ecd39893b59cdff | sha256:39fe9c52150326983b86454398d3f12bbe2ee9dd076e07b417bc6cc1e9fb7c2f |
| CONTRIBUTING.md | 406823dc1f3bce636ed7b90256d2d7987ac20796 | sha256:081753af7a65897aab9e2d462de911ef34fa4c5653a17c0847324d1b96c41c7e |
| Taskfile.yml | 97a54aa3db8ca81d84979c192022edb36723a5e6 | sha256:59f8ff98c307682f6faa463c05b92bdcf70165d7be678e2338c82144ac8010d6 |
| corpora/observations.json | c312dbacd13cc92c2c46188a5c495caf74d656d3 | sha256:19e49999891a2729614669e696c613e4a2236213c87d1621bbab8d6d0c010fe3 |
| internal/cli/present/status.go | 22356ac6466cb373ad9e9833048d0f1b86d356eb | sha256:9723ca275d8f7555227200d81087c7dd9fc0c1c5075657ef3acb331012667d00 |
| internal/cli/present/status_test.go | a4cfbde88887a9fddfd890acca7bfb3f7decd2e6 | sha256:a68eaac0f058a46b635076c2db9146662e2189be4482c3c0af4cd4c99309c2bc |
| internal/cli/revision_test.go | f26c985c9903066fe1e041fe781673a426515405 | sha256:cbeaecf647a631f84ddc29d9ef63dd2179fc74b2ad5e374b6a65d40ab9bd9f9a |
| internal/cli/scratch_warning_test.go | c87c29ab5a74c21b5344d68216365f71bbc98753 | sha256:c605f93394c2cbbabfce6f6ce1d616696891e8b6675226798c100616ddf86ae4 |
| internal/cli/serve.go | 567a62574a0db4374c64f2bfb10377a7269a24f2 | sha256:5c612a1bc8f08c0df65c69cfa91c6794ab020dca6f453eb07c734f8fff2e094b |
| internal/cli/serve_test.go | 87bf3e64b80c327bad6a44189a8bc2115726ac4e | sha256:0d667825381be72a80bbaf557f612955b0b5b92f2a43c43357ad1d23011f6b66 |
| internal/corpora/record.go | 894e280da78665667116bfb6edab930cee1867a4 | sha256:8f66b187e42aed6c5bde37281853d2b5f60a13af85c38ba59c7966060a78fbfc |
| internal/corpora/record_test.go | ff619149ce8c4312b99ea8ef7a0f68263ba95c55 | sha256:7e4380ae799a96670b501dd4ad70ce170855718915db62b6c3d0a869503f884d |
| internal/daemon/revision_test.go | a5f4c0eb306f836ad94803cac224832f9edb256d | sha256:304b8401d9dc0e53560c9562db48c79705218c18e193fc6166c0c49119e740d3 |
| internal/graphstore/storetest/storetest.go | 12fd8c9b8b99159ec916fb0d23f110ef8a9ea3b9 | sha256:17e50c896eb0c97ff85d1b46ad29f2018e651d03c4d80c7509ba84663e8a90bd |
| internal/indexer/fullindex.go | bd2d944b27f680aebf7f350975c0bfb8390d3de0 | sha256:54e9e274eb8537e593ec26e1abdb485f1734e399c293c0e27b06b0d06af60cc2 |
| internal/indexer/pipeline.go | 16ef6f02f43c86a46df4189ad1f4e7139d963be1 | sha256:c45b65d3db7c3ef5cb1786bac14b079258ce327a0ae41a57cf1d7b42b469881b |
| internal/indexer/resolve.go | 9ad3724d62d2ab3e2d4503bde15249c7d3e3f61b | sha256:323dfa8d51ae07a965561b680282b6649bd01112f4a12b67b6017e76dd765cfb |
| internal/indexer/revision_test.go | f7be9472c5925dc306079d9583d60396a5bddace | sha256:b464742a78942f5653e7c01496f78fd81b7976bc0afd49e9903a4334018c4ac2 |
| internal/indexer/sync.go | 1fc1f9eb852086e43caf1d22785d9dd0f4ef8c11 | sha256:c9f36218da60c914a3dd98320fbc07ff39cb00ac5945a72dfd42fd5774591f72 |
| internal/query/files_status_test.go | c9442916320d8249988c70d804394308ad69ec44 | sha256:fc2b8bce813c120e76b3b26975eec8f23be29bb84cece87b5855ffda94b62f14 |
| internal/query/render_status.go | 3706dc326185268e8926aec39737b28e88920360 | sha256:751c2a96326255c2610d0991e363e479d1a8df19239c1c208ef0d01fe81c8030 |
| internal/query/status.go | 86135a330d8225b43595d09309772b5382194374 | sha256:9a3be1d7521c23965c9298de8b47a21a5a929f5b9e4712a970d19aac3dfb5c62 |
| internal/query/status_revision_test.go | bf9227e92e2e12eb56701834c8b0111fa58ccafb | sha256:a8fc7cda140b3e6b8f1735076c980a6f57b73b118e8b95a98e001aa88093c9d0 |
| internal/schema/extractor_revision_gen.go | 30c92346c5db6f7e3d81fcfab78a993481f9d211 | sha256:8c9dfac41a6f4d7082df36282434a08ccbfd506dc379062c0223ff8a4b326b31 |
| internal/schema/graph.pb.go | 06f5e9dfb7ae85cd8d9f893648b90d69701a78e4 | sha256:8e6387fb82201bed3df8ba8a02223a649f1effcdafdc475513bc702a5d985ed8 |
| internal/schema/graph.proto | a37238da1357cca2c498f0eb0fe711ba031ab38f | sha256:4d2da310d660b7bcbe48a8951a58d9c8af17660954804ab43f73522dc5a01b01 |
| internal/schema/meta.go | c3c4fb00df20910fbc76bcdb899ae64cfdb47d60 | sha256:ba556a77e937a1acbbfcd6c030a6e112f92775a1642905ef7cc1c5ddf1e006fd |
| internal/wtindex/revision_test.go | e5dcb5d5358038be23afd1ca65f2f0ca862a68f1 | sha256:69a0ad8388c91b5e752ef4a2d837cfdb0088f9d6d3d6c0cdd941711eee1545e6 |
| internal/wtindex/wtindex.go | fe8fa80d5d8f29053b3eab0ec9f56a5a07364df3 | sha256:7c1e573a76550ae3f265f6c8c61b0229248b36012d23d761dd31211b99c3a623 |
| openspec/changes/extractor-revision-rebuild/.openspec.yaml | 6c1b7e5b8723fc5d9b29cae197390e2363776c5f |  |
| openspec/changes/extractor-revision-rebuild/clarify.md | f8a7a8d637b7fe392a4cbf16405dc20c763f142a |  |
| openspec/changes/extractor-revision-rebuild/design.md | 15aa32625270ba9c9fd485cbae1b92c3af1a277b |  |
| openspec/changes/extractor-revision-rebuild/explore.md | 8a1b82023b26978c71655483e2d6454d22d06729 |  |
| openspec/changes/extractor-revision-rebuild/proposal.md | d8d8817f661576b968198f59586987e1286b0c5c |  |
| openspec/changes/extractor-revision-rebuild/specs/graph-index/spec.md | 368bca14e7742a06699f42c31a2fdf8d557ccee7 |  |
| openspec/changes/extractor-revision-rebuild/specs/mcp-server/spec.md | d4758b38f339eb8e80eb52d86f97591d8a8d9f56 |  |
| openspec/changes/extractor-revision-rebuild/tasks.md | sha256:556d8cb34373c0ffe5c0adecf490b9eff66ce88772bffd55b277fc632abd54b2 |  |
| openspec/review.json | absent |  |
| renovate.json | 9394077247e4395ca32bd23a4f4ff8615f6ae544 | sha256:cbf1892c4071e57d889c2d05f4f15152042072a76b7ae0ed032b0c018610099b |
| tools/indexrev/main.go | f0c4fc7b2ec91acfff09b49f202cbed89649baa6 | sha256:06622df8e6bf7e57e8766fb112b8c17b880483f7187e9d7a9395965c0f5a2f31 |
| tools/indexrev/main_test.go | 8dd2a20327d2a065b92e1b550652cf51280dd530 | sha256:defdf40ac5f77160c509483f66fa1285f470cb3b408083cf1133f2aeeb918753 |

## Plan review (2026-12-22)

Verdict approve at head b6600d05cf84e064dd02a42df48355f4d798407b.

### Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

### Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.
