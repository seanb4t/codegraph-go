---
verdict: approve
phase: implementation
reviewed_at: 2027-01-02T14:54:44+00:00
head: 2bcac864ef3acbe291083ffb9dbe2405b6737069
round: 3
next_id: 9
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
| 1 | plan | pass | 8ec9d290b3d9344e4338f10f876e8d2064494044 | 35b8fbf48cbdc7fda4f65112cef4a36fd165516ed806e1bb95461684d9e63f49 | 5d1cfad5578e | approve-with-notes | 8 | 0 | 0 | 0 |  |
| 2 | plan | check | a39e302487365a0d41a51007e0dda43748faf116 | ee33f84ba08df15f6e0a0527e673dec65652d9307cf5c85b2e258378c2e1d2fc | b7b8a2091707 | approve | 0 | 0 | 0 | 0 |  |
| 3 | implementation | pass | 2bcac864ef3acbe291083ffb9dbe2405b6737069 | d28ea01ff226aba97ae683c6dbcd1753b1da02542b71e5505905776b5c7f9212 | 8990918a4a1f | approve | 0 | 0 | 0 | 8 |  |

## Judge

judge: 0 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| A sync of a large part of a large repository runs a full index | MET | internal/indexer/synclimit.go:20 — "return reparse > fullIndexFiles && reparse*100 > fullIndexPercent*files"; internal/indexer/sync.go:279 — "if err := opts.checkReparse(len(added)+len(modified), len(files)); err != nil {"; internal/indexer/sync.go:525 — "if err := opts.checkReparse(len(batchFiles), len(files)); err != nil {"; internal/indexer/sync.go:691 — "if err := opts.checkReparse(len(batchFiles)+len(waitingFiles), len(files)); err != nil {"; internal/indexer/sync.go:137 — "stats.FilesReparsed = stats.Files"; internal/indexer/synclimit_test.go:168 — "if stats.FilesReparsed != tc.reparsed \|\| parsed.Load() != tc.parsed {"; internal/indexer/synclimit_test.go:191 — "if !errors.Is(err, errInjectedCommitFailure) {" |  | 3 |
| A caller that limits a sync gets no full index from its size | MET | internal/indexer/synclimit.go:50 — "if o.MaxChanged > 0 && files > o.MaxChanged {"; internal/indexer/synclimit.go:41 — "&ErrTooManyChanges{Changed: reparse, Total: total, Reparse: true},"; internal/indexer/synclimit_test.go:297 — "if diff := gocmp.Diff(tc.refusal, refusal); diff != "" \|\| err.Error() != tc.text {"; internal/indexer/synclimit_test.go:300 — "if after := storetest.ExportNormalized(t, storeDir, false); !bytes.Equal(before, after) {" |  | 3 |
| A sync says that it became a full index | MET | internal/indexer/warnings.go:46 — "return fmt.Sprintf("sync: %d of %d files to reparse, so a full index ran""; internal/indexer/sync.go:138 — "if err == nil && tooLarge != nil {"; internal/cli/sync.go:85 — "printFullIndexLine(cmd.ErrOrStderr(), stats)"; internal/cli/serve.go:89 — "printFullIndexLine(stderr, stats)"; internal/daemon/daemon.go:557 — "log.Printf("daemon: %s", line)"; internal/cli/sync_test.go:110 — "if stdout != tc.stdout \|\| stderr != tc.stderr {"; internal/daemon/flush_warning_test.go:115 — "if logged.String() != tc.want {"; internal/indexer/synclimit_test.go:226 — "if stats.TooLargeForSync != nil {" |  | 3 |
| A briefly locked store does not fail or hang a call | MET | internal/graphstore/shared.go:106 — "return retryLocked(func() (*dbHandle, error) { return acquireShared(key, resolved) }, alreadyClassified)"; internal/graphstore/locks.go:129 — "swap, err := lockBeside(live, swapLockSuffix, flock.Exclusive)"; internal/query/engine.go:193 — "reader, err := store.Snapshot()"; internal/mcp/held_store_test.go:49 — "if text := resultText(t, held); !strings.Contains(text, "store lock held") {"; internal/mcp/held_store_test.go:27 — "if result.IsError {"; internal/graphstore/locks_test.go:76 — "if _, err := Open(dir); !errors.Is(err, ErrStoreLocked) {"; internal/graphstore/open_lock_test.go:112 — "if observedOrdinal != openLockRetryAttempts-1 {"; internal/indexer/sync_shared_test.go:126 — "if held[0] != held[1] {" |  | 3 |
| A worktree index with few changes is ready before the first request | MET | internal/wtindex/wtindex.go:132 — "stats, err := syncIndex(worktreeRoot, dir.storePath(), indexer.Options{Quiet: true, MaxChanged: lim.Foreground})"; internal/cli/serve.go:365 — "indexRoot, confineRoot, hasIndex, pending, err := servePrepareIndex("; internal/indexer/synclimit.go:50 — "if o.MaxChanged > 0 && files > o.MaxChanged {"; internal/cli/serve_worktree_test.go:136 — "if err != nil \|\| !hasIndex \|\| pending != nil {"; test/integration/testdata/worktree_notice.txtar:27 — "exists .codegraph/store" |  | 3 |
| A worktree index with many changes is built in the background | MET | internal/wtindex/wtindex.go:143 — "b.Reason = ReasonTooManyToReparse"; internal/wtindex/wtindex.go:258 — "if b.seeded && float64(b.Changed) <= b.lim.SeededFraction*float64(b.Total) {"; internal/cli/serve.go:242 — "if err := pending.Finish(watchCtx); err != nil {"; internal/wtindex/prepare_test.go:257 — "if !b.Ready \|\| !b.rebuilt \|\| syncs != 1 {"; internal/wtindex/prepare_test.go:262 — "!slices.Equal(nodes, freshNodes) \|\| !slices.Equal(edges, freshEdges)"; internal/cli/serve_worktree_test.go:440 — "if strings.Count(out, want) != 1 {"; internal/cli/serve_worktree_test.go:459 — "if pathExists(t, filepath.Join(wt, codegraphDirName)) {"; internal/mcp/worktree_index_test.go:70 — "if !strings.HasPrefix(before, worktreeNoticeText) {"; internal/wtindex/prepare_test.go:287 — "if !b.Ready \|\| !b.rebuilt \|\| !hasNode(t, filepath.Join(wt, indexDirName, storeDirName), onlyHereID) {" |  | 3 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| Many changed files | [{"file":"internal/indexer/synclimit_test.go","test":"TestTooLargeForSync"},{"file":"internal/indexer/synclimit_test.go","test":"TestSyncAboveTheLimits"},{"file":"internal/indexer/sync_property_test.go","test":"TestSyncEqualsFreshIndex"}] | covered | pass | 3 |
| Exactly 1,000 files | [{"file":"internal/indexer/synclimit_test.go","test":"TestTooLargeForSync"},{"file":"internal/indexer/synclimit_test.go","test":"TestSyncAboveTheLimits"}] | covered | pass | 3 |
| Exactly 25 % of the files | [{"file":"internal/indexer/synclimit_test.go","test":"TestTooLargeForSync"},{"file":"internal/indexer/synclimit_test.go","test":"TestSyncAboveTheLimits"}] | covered | pass | 3 |
| The files that depend on one change | [{"file":"internal/indexer/synclimit_test.go","test":"TestSyncAboveTheLimits"}] | covered | pass | 3 |
| A count that passes the limits late | [{"file":"internal/indexer/synclimit_test.go","test":"TestSyncAboveTheLimits"}] | covered | pass | 3 |
| Many deleted files | [{"file":"internal/indexer/synclimit_test.go","test":"TestSyncAboveTheLimits"}] | covered | pass | 3 |
| The counts of the summary | [{"file":"internal/indexer/synclimit_test.go","test":"TestSyncAboveTheLimits"}] | covered | pass | 3 |
| The full index fails | [{"file":"internal/indexer/synclimit_test.go","test":"TestSyncAboveTheLimitsFails"}] | covered | pass | 3 |
| The dependents pass the limits | [{"file":"internal/indexer/synclimit_test.go","test":"TestSyncLimitWithMaxChanged"}] | covered | pass | 3 |
| The dependents pass the limits late | [{"file":"internal/indexer/synclimit_test.go","test":"TestSyncLimitWithMaxChanged"}] | covered | pass | 3 |
| The changed files pass the limit of the caller | [{"file":"internal/indexer/synclimit_test.go","test":"TestSyncLimitWithMaxChanged"},{"file":"internal/indexer/sync_test.go","test":"TestSyncMaxChanged"}] | covered | pass | 3 |
| A repository that is not larger than the limit of the caller | [{"file":"internal/indexer/synclimit_test.go","test":"TestSyncLimitWithMaxChanged"}] | covered | pass | 3 |
| A repository with one file more than the limit of the caller | [{"file":"internal/indexer/synclimit_test.go","test":"TestSyncLimitWithMaxChanged"}] | covered | pass | 3 |
| The sync command | [{"file":"internal/cli/sync_test.go","test":"TestSyncReportsAFullIndex"},{"file":"internal/indexer/warnings_test.go","test":"TestFullIndexLine"}] | covered | pass | 3 |
| The quiet flag | [{"file":"internal/cli/sync_test.go","test":"TestSyncReportsAFullIndex"}] | covered | pass | 3 |
| The startup sync of the server | [{"file":"internal/cli/sync_test.go","test":"TestSyncReportsAFullIndex"}] | covered | pass | 3 |
| The daemon and the watcher | [{"file":"internal/daemon/flush_warning_test.go","test":"TestFlushLogsAFullIndex"}] | covered | pass | 3 |
| Another reason for a full index | [{"file":"internal/indexer/synclimit_test.go","test":"TestSyncAboveTheLimitsOnly"},{"file":"internal/indexer/warnings_test.go","test":"TestFullIndexLine"},{"file":"internal/cli/sync_test.go","test":"TestSyncReportsAFullIndex"}] | covered | pass | 3 |
| A full index that fails | [{"file":"internal/indexer/synclimit_test.go","test":"TestSyncAboveTheLimitsFails"},{"file":"internal/cli/sync_test.go","test":"TestSyncReportsAFullIndex"},{"file":"internal/daemon/flush_warning_test.go","test":"TestFlushLogsAFullIndex"}] | covered | pass | 3 |
| A short lock | [{"file":"internal/graphstore/open_lock_test.go","test":"TestOpenSucceedsOnTheFinalAttempt"},{"file":"internal/graphstore/open_lock_test.go","test":"TestOpenConvergesWhenHolderCloses"},{"file":"internal/mcp/held_store_test.go","test":"TestToolCallOnHeldStore"}] | covered | pass | 3 |
| A long lock | [{"file":"internal/mcp/held_store_test.go","test":"TestToolCallOnHeldStore"}] | covered | pass | 3 |
| A sync of the same server longer than the retry window | [{"file":"internal/mcp/held_store_test.go","test":"TestToolCallWhileProcessHasStoreOpen"},{"file":"internal/query/open_shared_test.go","test":"TestOpenAtDuringSync"}] | covered | pass | 3 |
| A call during one sync | [{"file":"internal/indexer/sync_shared_test.go","test":"TestSyncReaderSeesWholeSync"}] | covered | pass | 3 |
| Tool calls back to back during a live edit | [{"file":"test/integration/main_test.go","test":"TestScripts"}] | covered | pass | 3 |
| A worktree on the main checkout's commit | [{"file":"test/integration/main_test.go","test":"TestScripts"},{"file":"internal/cli/serve_worktree_test.go","test":"TestServePrepareIndexSiblingWorktree"}] | covered | pass | 3 |
| Many changed files | [{"file":"internal/cli/serve_worktree_test.go","test":"TestServeWatchStartBuildsThenWatches"},{"file":"internal/wtindex/prepare_test.go","test":"TestPrepareTooManyChanges"},{"file":"internal/mcp/worktree_index_test.go","test":"TestWorktreeIndexAppearsMidSession"}] | covered | pass | 3 |
| A few changes that reach many files | [{"file":"internal/wtindex/prepare_test.go","test":"TestPrepareTooManyToReparse"},{"file":"internal/cli/serve_worktree_test.go","test":"TestServeReportsTooManyToReparse"},{"file":"internal/cli/serve_worktree_test.go","test":"TestServeWatchStartBuildsThenWatches"},{"file":"internal/indexer/synclimit_test.go","test":"TestSyncLimitWithMaxChanged"}] | covered | pass | 3 |
| The main checkout's store is held by another process | [{"file":"internal/wtindex/prepare_test.go","test":"TestPrepareMainStoreLocked"}] | covered | pass | 3 |
| Stderr reports the background build | [{"file":"internal/cli/serve_worktree_test.go","test":"TestServeReportsTooManyToReparse"},{"file":"internal/cli/serve_worktree_test.go","test":"TestServeWatchStartBuildsThenWatches"}] | covered | pass | 3 |

### Not run

None.

## Verification runs

- exit 0: `mise exec -- go test -count=1 -run 'TestTooLargeForSync|TestSyncAboveTheLimits' ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run TestSyncEqualsFreshIndex ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestSyncLimitWithMaxChanged|TestSyncMaxChanged|TestGoBuild' ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 ./internal/wtindex/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run TestServeReportsTooManyToReparse ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestToolCallOnHeldStore|TestOpenWaitsForSwapLock|TestReplaceStoreWaitsForOpenHandle' ./internal/mcp/ ./internal/graphstore/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestFullIndexLine|TestSyncReportsAFullIndex' ./internal/indexer/ ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run TestFlushLogs ./internal/daemon/` (round 3)
- exit 0: `mise exec -- task indexer:revision:drift` (round 3)
- exit 0: `mise exec -- task test` (round 3)
- exit 0: `mise exec -- task lint` (round 3)
- exit 0: `git status --short .changes/unreleased` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestServePrepareIndexSiblingWorktree$' ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestServeReportsTooManyToReparse$' ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestServeWatchStartBuildsThenWatches$' ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestSyncReportsAFullIndex$' ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestFlushLogsAFullIndex$' ./internal/daemon/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestOpenConvergesWhenHolderCloses$' ./internal/graphstore/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestOpenSucceedsOnTheFinalAttempt$' ./internal/graphstore/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestFullIndexLine$' ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestSyncAboveTheLimits$' ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestSyncAboveTheLimitsFails$' ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestSyncAboveTheLimitsOnly$' ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestSyncEqualsFreshIndex$' ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestSyncLimitWithMaxChanged$' ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestSyncMaxChanged$' ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestSyncReaderSeesWholeSync$' ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestTooLargeForSync$' ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestToolCallOnHeldStore$' ./internal/mcp/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestToolCallWhileProcessHasStoreOpen$' ./internal/mcp/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestWorktreeIndexAppearsMidSession$' ./internal/mcp/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestOpenAtDuringSync$' ./internal/query/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestPrepareMainStoreLocked$' ./internal/wtindex/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestPrepareTooManyChanges$' ./internal/wtindex/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestPrepareTooManyToReparse$' ./internal/wtindex/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestScripts$' ./test/integration/` (round 3)

## Dropped

None.

## Lens notes

- verify: The read check of task 4.2 holds: the Measurements section of design.md gives the peak memory and the time of both syncs for the base and the final binary, and says that the store equals a fresh index.
- verify: The help text of codegraph serve still says that the worktree index is ready before the first request when few files differ. A few changes that reach many files are now an exception, as a changed build constraint was before this change. No requirement covers the help text.
- verify: The help text of codegraph serve and docs/CLI-REFERENCE.md line 896 say that the index is ready before the first request when few files differ. They do not name the new case where few changes reach many files. No requirement or task asks for that text.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D4: A caller with a limit gets `*ErrTooManyChanges`"],"When the rule is true, `opts.MaxChanged` is above 0 and the repository has more files than `opts.MaxChanged`"] | resolved | resolved in round 3 from fixed a39e302487365a0d41a51007e0dda43748faf116 | 1 |  |  | No planned test sets Options.MaxChanged and passes the limits in a wave. The three checks of D2 are three code sites, and the MaxChanged cases reach only the changed files and the dependents of the first batch. A third site that returns the error of D3 and ignores MaxChanged passes each planned test, and a worktree sync with a limit of 50 then runs a full index in the foreground. |
| R-2 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["design.md","D4: A caller with a limit gets `*ErrTooManyChanges`"],"A caller whose limit is at or above the number of source files accepted a sync of each file, so it gets the full index."] | resolved | resolved in round 3 from fixed a39e302487365a0d41a51007e0dda43748faf116 | 1 |  |  | No planned test has a repository with exactly as many source files as Options.MaxChanged. D4 decides that equality gives the full index, but the planned case follows the scenario with a limit of 5,000 and 4,000 files, which is well inside the range. A comparison with `>=` in place of `>` passes each planned test. |
| R-3 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["specs/graph-index/spec.md","Scenario: Another reason for a full index"],"a sync runs a full index because an older indexer wrote the store, or because a build constraint changed"] | resolved | resolved in round 3 from fixed a39e302487365a0d41a51007e0dda43748faf116 | 1 |  |  | The scenario 'Another reason for a full index' is proved only with a stub. `TestSyncReportsAFullIndex` replaces runSync, so its case for another reason returns a Stats that the test itself filled with nil. No task asserts that a real Sync leaves TooLargeForSync nil after it rebuilt an older store or followed a changed build constraint. An implementation that sets the field on each fallback prints the line for an upgrade and passes each planned test. |
| R-4 | 1 | 3 | should-fix | in-change | drift | ["path","internal/indexer/sync.go",531] | resolved | resolved in round 3 from fixed a39e302487365a0d41a51007e0dda43748faf116 | 1 |  | severity? suggestion 0.79 | D4 writes the caller-limit rule (MaxChanged above 0 and below the file count, so refuse the full index) a second time beside the build-constraint case, and names no shared function for it. |
| R-5 | 1 | 3 | suggestion | in-change |  | ["artifact",["design.md","Invariants"],"After a sync, with or without a full index in its place, the store equals a fresh index of the tree."] | resolved | resolved in round 3 from fixed a39e302487365a0d41a51007e0dda43748faf116 | 1 |  | severity? should-fix 0.60 | Invariant I1 says that the store equals a fresh index after every sync, but an incremental sync detects no routes, so route nodes and their edges can differ. |
| R-6 | 1 | 3 | suggestion | in-change |  | ["artifact",["clarify.md","Q2: What happens if the gate fails?"],"records the numbers in the pull request, and goes on with the rule for large syncs"] | resolved | resolved in round 3 from fixed a39e302487365a0d41a51007e0dda43748faf116 | 1 |  | severity? should-fix 0.80 | The operator asked that a failed gate records its numbers in the pull request, but D8 and task 1.2 write them only into design.md, and give no reason. |
| R-7 | 1 | 3 | suggestion | in-change |  | ["path","internal/graphstore/locks.go",106] | resolved | resolved in round 3 from fixed a39e302487365a0d41a51007e0dda43748faf116 | 1 |  |  | A reader that keeps the store open longer than the lock retry of 5 s makes the exchange of the full index fail. Today a large sync in the same process as that reader commits through the shared handle and succeeds. With the change it returns ErrStoreLocked after the work of a full index, and the daemon repeats that up to 5 times before it gives up until the next event. D3 names only the writer lock between the two steps, and `## Not covered` does not name this input. |
| R-8 | 1 | 3 | suggestion | in-change |  | ["path","openspec/specs/mcp-server/spec.md",394] | resolved | resolved in round 3 from fixed a39e302487365a0d41a51007e0dda43748faf116 | 1 |  | severity? should-fix 0.74 | The requirement that a tool call does not wait for the sync of its own server has an exception only for a rebuilt store of an earlier release. With the change, a watcher sync above the limits exchanges a store of the current release, so a call that opens the store at that moment gets the bounded retry too. No delta spec and no item of `## Not covered` says so. |

## Reviewed files

| path | content | patch |
|---|---|---|
| .changes/unreleased/Performance-20270102-083437.425334000.yaml | d05b613f5beec9584167d6b1a24aaaaad64bdde5 | sha256:3bc31fe7c73de80d1e8e5b9244dd166a26d8c100560d03156f5e82339f85f3d2 |
| internal/cli/serve.go | 14e1fca74687b0c4b7763a230dfb2d5803f25e90 | sha256:4d5709f8059411c9d398ba1c7375030cfe42018550431045c49463949b1429d9 |
| internal/cli/serve_worktree_test.go | 8f0df36e01ab67008e71698c466b4bb3fb7c3c00 | sha256:9ba1b78bf0ecba890520b796d8ca50058d9f266267bc07056734d6e3c58728f3 |
| internal/cli/sync.go | 7f65b2c83cde3213abc2ea1d9c496db679e3caa3 | sha256:a964b6a6e4d0f7898be2ef1fa0e8a535a4b08ec85c3169250da31e54471842f9 |
| internal/cli/sync_test.go | 4cc659fd711a42a3f6df91c449b83bfe6dd6a2db | sha256:433883501a9d1a6875ea9a607faef2a59f2418a9ec9f9da94b2511f8e54227cd |
| internal/daemon/daemon.go | 18198dab8d013c68b18d77680af02ff31bde36ce | sha256:e0f36346691aef0a0d4d98d45e52a30569f870375a7e0c08a9861d8f6b2c123b |
| internal/daemon/flush_warning_test.go | 0cf98f7b2f95c4a3e6e18cc18b8d4057dac41ba3 | sha256:95efb432f42bff7a9fc65acd46bb2f8ccfb17ec07f530f491a25f12449765944 |
| internal/indexer/pipeline.go | 85fae5bc3772e8aff74ec09ff3aac5fc4604f4a9 | sha256:d53838990d5db906aa50b962a7dcd2bebadcd980fc8f58aff1652e4acaaeaf35 |
| internal/indexer/sync.go | 8a0f79266a99e55d2da5c712eea2c116d76c336d | sha256:a03726617aa9b5db5c848f90e8b96770a441b08d0f44c5c7a1829106ad1dfe88 |
| internal/indexer/sync_property_test.go | 2f16d76956117627800529197091ebfdc4033c84 | sha256:5fbf5110e4972fc424d678a525830b74ea7dba4fd40e973cfeba1a41d1dd9542 |
| internal/indexer/synclimit.go | 573b81b371fd8a37cfd7bd1fff2eac20bef3b61f | sha256:11ba5b01f4e78abcc53a9807b5089f25c2bb7462cdb7231a07e200ef89a77523 |
| internal/indexer/synclimit_test.go | a8ccb1274a87fc17ff2897d2e676ea04438b16b7 | sha256:76b15a1f95cc96129e0a9db6204659bd7711213196fbbc191501c19adf329213 |
| internal/indexer/warnings.go | 7d75befc95f8d62bc3eccf2d6094510e89ad45f3 | sha256:1414a92c5394ea47793c1f19b70b786b88b58bb06e90c4cbbefa8d691267447d |
| internal/indexer/warnings_test.go | d6bb25e5e166367962ee2b8c751cb7e34cc5036b | sha256:555f2005a6d83e85bcf68680b9708647bc2c638cb067ad9d864cf59dd9681f73 |
| internal/schema/extractor_revision_gen.go | b9c3e0f7bb206b5c7a3db0f13322e06efc6eb7fc | sha256:9c65df2ab64ba9dc612e5d937055663e3cf112b0dc9202c328f2aa37cac877ff |
| internal/wtindex/prepare_test.go | 1ce1c46a47db4fcf16db310bfebdaf14ceed7c6e | sha256:2dbdeb76a076f1c4510cc6da93b088b49cc2057f39f50032e3e5d9d2a76b9fa6 |
| internal/wtindex/wtindex.go | 6da498ef316a60f2507c7a9caa212f3865827a31 | sha256:8592f15af66c50e741bea5f546680bddb11b2b65ef7c3627d1f606aab2f5f35b |
| openspec/changes/sync-memory-limit/.openspec.yaml | 5a0870946cba75b9d7a77cc5e79ba1fa182dc6a1 |  |
| openspec/changes/sync-memory-limit/clarify.md | 663d68e8f27b22a21973914e570833d7db592cf0 |  |
| openspec/changes/sync-memory-limit/design.md | 38dc9b77100bbf5a1291b64d00458bbe64672ea4 |  |
| openspec/changes/sync-memory-limit/explore.md | de7301b26275aa5dbf488d65534abf5cf037fc61 |  |
| openspec/changes/sync-memory-limit/proposal.md | 22a129489c272c1a5f53caaf07ecf01352b7ca17 |  |
| openspec/changes/sync-memory-limit/specs/graph-index/spec.md | 2f3c8440d9828e476b1221699239064fd3dec451 |  |
| openspec/changes/sync-memory-limit/specs/index-build/spec.md | absent |  |
| openspec/changes/sync-memory-limit/specs/mcp-server/spec.md | 6d9b61244e43ce8d099c25857e9da79ec167f008 |  |
| openspec/changes/sync-memory-limit/tasks.md | sha256:f03212778a526f6715b6952664e2649c59e062ebd0a8437133e59be94b0a984f |  |
| openspec/review.json | absent |  |

## Plan review (2027-01-01)

Verdict approve at head a39e302487365a0d41a51007e0dda43748faf116.

### Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

### Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.
