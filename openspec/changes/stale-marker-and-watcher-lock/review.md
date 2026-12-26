---
verdict: changes-requested
phase: implementation
plan: skipped
reviewed_at: 2026-12-26T23:21:32+00:00
head: f92fcb3bc439978cdd88c44c7cb4c770442f276a
round: 2
next_id: 16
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
| R-1 | verify | blocker | in-change | ver-1.1: TestSessionTakesOverAfterANewerStoreRefusal stops the newer session after the first sync that follows the write of after.go. The next step needs the content of after.go in the store, which indexer.Sync of the newer daemon puts there. onSync reports any finished sync, not that one. Order that fails with correct code: os.WriteFile creates after.go empty, and the create event arms the 20 ms debounce. The test goroutine stalls before the write of the content. The flush syncs the empty file and sends its result. The test then writes the content, receives that result and cancels Run, which drops the pending flush. The graph lacks After, and the test fails.; ver-2.1: TestSessionTakesOverAfterANewerStoreRefusal needs After in the graph of the newer session, but waits only for the next onSync. Failing order: os.WriteFile creates an empty after.go, the create event arms the 20 ms debounce, and the writer is descheduled for longer than that. The sync then indexes the empty file and onSync sends. The writer writes the content, receive takes the buffered result, and stopRun cancels before the debounce of the write event ends. The graph lacks After with correct code. | internal/daemon/revision_test.go:163 — "if err := receive(t, newerSynced, "the newer session to sync the edit"); err != nil {" | ver-1.1: Write after.go in a temporary directory outside root and rename it into root, so that no sync can read a part of it. Send the stats of each sync from newer.onSync, and after the rename receive until a sync reports FilesReparsed above 0. Write during.go with the same rename, so that a late event for it cannot add a reparse after the catch-up sync.; ver-2.1: Write after.go complete in a directory outside the watched tree and os.Rename it into root, so that the first event already comes with the whole content and the next sync result proves that After is in the graph. |  | severity? should-fix 0.64 | false-test |
| R-2 | verify | should-fix | in-change | covered row 'A mark from a daemon that failed' has no verification run | review > not-run — "A mark from a daemon that failed" | run the covering test and record it in verification-runs.txt |  |  | unmet-requirement |
| R-3 | verify | should-fix | in-change | covered row 'A full index' has no verification run | review > not-run — "A full index" | run the covering test and record it in verification-runs.txt |  |  | unmet-requirement |
| R-4 | verify | should-fix | in-change | covered row 'The startup sync of the server' has no verification run | review > not-run — "The startup sync of the server" | run the covering test and record it in verification-runs.txt |  |  | unmet-requirement |
| R-5 | verify | should-fix | in-change | covered row 'A daemon renews the mark during the sync' has no verification run | review > not-run — "A daemon renews the mark during the sync" | run the covering test and record it in verification-runs.txt |  |  | unmet-requirement |
| R-6 | verify | should-fix | in-change | covered row 'A daemon sets the mark during the sync' has no verification run | review > not-run — "A daemon sets the mark during the sync" | run the covering test and record it in verification-runs.txt |  |  | unmet-requirement |
| R-7 | verify | should-fix | in-change | covered row 'A failed sync' has no verification run | review > not-run — "A failed sync" | run the covering test and record it in verification-runs.txt |  |  | unmet-requirement |
| R-8 | verify | should-fix | in-change | covered row 'The mark is a symbolic link' has no verification run | review > not-run — "The mark is a symbolic link" | run the covering test and record it in verification-runs.txt |  |  | unmet-requirement |
| R-9 | verify | should-fix | in-change | covered row 'The refusal' has no verification run | review > not-run — "The refusal" | run the covering test and record it in verification-runs.txt |  |  | unmet-requirement |
| R-10 | verify | should-fix | in-change | covered row 'A newer store that also lacks a record of an older rebuild' has no verification run | review > not-run — "A newer store that also lacks a record of an older rebuild" | run the covering test and record it in verification-runs.txt |  |  | unmet-requirement |
| R-11 | verify | should-fix | in-change | covered row 'A newer indexer rebuilds the store while a sync waits' has no verification run | review > not-run — "A newer indexer rebuilds the store while a sync waits" | run the covering test and record it in verification-runs.txt |  |  | unmet-requirement |
| R-12 | verify | should-fix | in-change | covered row 'A full index is an exit' has no verification run | review > not-run — "A full index is an exit" | run the covering test and record it in verification-runs.txt |  |  | unmet-requirement |
| R-13 | verify | should-fix | in-change | covered row 'Queries keep working' has no verification run | review > not-run — "Queries keep working" | run the covering test and record it in verification-runs.txt |  |  | unmet-requirement |
| R-14 | verify | should-fix | in-change | covered row 'Another process holds the store while the watcher starts' has no verification run | review > not-run — "Another process holds the store while the watcher starts" | run the covering test and record it in verification-runs.txt |  |  | unmet-requirement |
| R-15 | verify | should-fix | in-change | covered row 'A manual sync after the store is free' has no verification run | review > not-run — "A manual sync after the store is free" | run the covering test and record it in verification-runs.txt |  |  | unmet-requirement |

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | check | 1a1a411fc4060d94a85de1f77eb2cecee3db5d66 | d90afe214fb55a98704fd7c70f5132a51f947a4903a5146ff9a88e05b34fbfaa | 4bef19abc4ff | approve | 0 | 0 | 0 | 0 |  |
| 2 | implementation | pass | f92fcb3bc439978cdd88c44c7cb4c770442f276a | d430eba218f17826a4733cf2f37d19bd74dd7b10b1d713cec8fb01b96ad3a2cf | 4bef19abc4ff | changes-requested | 15 | 0 | 0 | 0 |  |

## Judge

judge: 2 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| A successful sync removes the stale mark | MET | internal/indexdir/pending.go:54 — "if err == nil && os.SameFile(m.info, now) && m.info.ModTime().Equal(now.ModTime()) {"; internal/cli/sync.go:28 — "mark := indexdir.ReadPending(paths.Dir)"; internal/cli/sync.go:33 — "if clearErr := mark.Clear(); clearErr != nil {"; internal/cli/index.go:69 — "stats, err := runAndClearPending(runFullIndex, root, paths, indexer.Options{"; internal/cli/serve.go:82 — "stats, err := runAndClearPending(runSync, indexRoot, paths, indexer.Options{Quiet: true}, stderr)"; internal/daemon/daemon.go:555 — "} else if clearErr := mark.Clear(); clearErr != nil {"; internal/cli/pending_test.go:97 — "if !strings.Contains(out, "Index is up to date.") {"; internal/cli/pending_test.go:128 — "if !hasPendingMark(t, dir) {"; internal/cli/pending_test.go:148 — "if !hasPendingMark(t, dir) {"; internal/cli/pending_test.go:172 — "if got, err := os.ReadFile(outside); err != nil \|\| string(got) != "keep me\\n" {"; internal/daemon/pending_test.go:35 — "if _, err := os.Lstat(mark); err != nil {"; internal/daemon/catchup_test.go:121 — "if _, err := os.Stat(filepath.Join(codegraphDir, staleSidecarName)); !errors.Is(err, os.ErrNotExist) {" |  | 2 |
| A sync refuses a store from a newer indexer | MET | internal/indexer/sync.go:62 — "if store := meta.GetExtractorRevision(); store > schema.ExtractorRevision {"; internal/indexer/sync.go:172 — "if err := refuseNewerStore(meta); err != nil {"; internal/daemon/daemon.go:378 — "case errors.Is(err, indexer.ErrStoreNewer):"; internal/cli/serve.go:294 — "case errors.Is(runErr, indexer.ErrStoreNewer):"; internal/cli/daemon.go:249 — "return err"; internal/cli/revision_test.go:81 — "if after := storetest.ExportNormalized(t, storeDir, false); !bytes.Equal(before, after) {"; internal/cli/revision_test.go:101 — "if len(result.Callers) != 1 \|\| result.Callers[0].Name != "Alpha" {"; internal/cli/revision_test.go:214 — "if !strings.Contains(answer, "Alpha") \|\| strings.Contains(answer, "Fresh") {"; internal/cli/revision_test.go:243 — "if !errors.Is(err, indexer.ErrStoreNewer) {"; internal/daemon/revision_test.go:57 — "if info, held, err := readLock(codegraphDir); err != nil \|\| held {"; internal/daemon/revision_test.go:168 — "if names := nodeNames(t, storeDir); !names["During"] \|\| !names["After"] {"; internal/indexer/revision_test.go:236 — "if !errors.Is(err, ErrStoreNewer) {"; internal/indexer/revision_test.go:277 — "if err != nil \|\| stats.FilesReparsed != 1 {" |  | 2 |
| A watcher-start sync that cannot get the store leaves the graph marked stale | MET | internal/daemon/daemon.go:537 — "if err := indexdir.TouchPending(d.start.Dir); err != nil {"; internal/daemon/daemon.go:555 — "} else if clearErr := mark.Clear(); clearErr != nil {"; internal/cli/sync.go:33 — "if clearErr := mark.Clear(); clearErr != nil {"; internal/query/status.go:160 — "if _, err := os.Stat(sidecar); err == nil {"; internal/mcp/tools.go:625 — "result, err := eng.Status(ctx)"; internal/daemon/catchup_test.go:196 — "if !status.Stale {"; internal/daemon/catchup_test.go:206 — "if _, err := os.Stat(filepath.Join(codegraphDir, staleSidecarName)); !errors.Is(err, os.ErrNotExist) {"; internal/cli/pending_test.go:100 — "if text := callTool(t, dir, "codegraph_status", nil); !strings.Contains(text, "Index is up to date.") {"; internal/cli/pending_test.go:148 — "if !hasPendingMark(t, dir) {" |  | 2 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| A mark from a daemon that failed | internal/cli/pending_test.go: TestRunClearsAnOldPendingMark/sync | covered | not-run | 2 |
| A full index | internal/cli/pending_test.go: TestRunClearsAnOldPendingMark/index | covered | not-run | 2 |
| The startup sync of the server | internal/cli/pending_test.go: TestRunClearsAnOldPendingMark/startup sync | covered | not-run | 2 |
| A daemon renews the mark during the sync | internal/cli/pending_test.go: TestRunKeepsAPendingMarkTouchedWhileItRan/sync/renewed | covered | not-run | 2 |
| A daemon sets the mark during the sync | internal/cli/pending_test.go: TestRunKeepsAPendingMarkTouchedWhileItRan/sync/created | covered | not-run | 2 |
| The next flush of the same daemon | internal/daemon/pending_test.go: TestFlushKeepsAPendingMarkTouchedWhileItRan | covered | pass | 2 |
| A failed sync | internal/cli/pending_test.go: TestFailedRunKeepsThePendingMark/sync | covered | not-run | 2 |
| The mark is a symbolic link | internal/cli/pending_test.go: TestSyncRemovesAPendingMarkThatIsALink | covered | not-run | 2 |
| The refusal | internal/cli/revision_test.go: TestSyncCommandRefusesANewerStore | covered | not-run | 2 |
| A newer store that also lacks a record of an older rebuild | internal/indexer/revision_test.go: TestSyncRefusesANewerStore/a newer store without a capability mark | covered | not-run | 2 |
| A newer indexer rebuilds the store while a sync waits | internal/indexer/revision_test.go: TestSyncRefusesANewerStore/the revision goes up before the lock of an incremental sync | covered | not-run | 2 |
| A full index is an exit | internal/indexer/revision_test.go: TestSyncRefusesANewerStore/a newer store | covered | not-run | 2 |
| Queries keep working | internal/cli/revision_test.go: TestCallersReadsANewerStore | covered | not-run | 2 |
| A daemon meets a newer store | internal/daemon/revision_test.go: TestDaemonStopsOnANewerStore | covered | pass | 2 |
| A newer session takes over | internal/daemon/revision_test.go: TestSessionTakesOverAfterANewerStoreRefusal | covered | pass | 2 |
| The server of the older session | internal/cli/revision_test.go: TestServeAnswersFromANewerStoreAfterItsWatcherStops | covered | pass | 2 |
| A daemon in the foreground | internal/cli/revision_test.go: TestDaemonStartFailsOnANewerStore | covered | pass | 2 |
| Another process holds the store while the watcher starts | internal/daemon/catchup_test.go: TestRunCatchUpSyncOnHeldStore/held through every requeue | covered | not-run | 2 |
| A manual sync after the store is free | internal/cli/pending_test.go: TestRunClearsAnOldPendingMark/sync | covered | not-run | 2 |

### Not run

- A mark from a daemon that failed: no verification run names this row
- A full index: no verification run names this row
- The startup sync of the server: no verification run names this row
- A daemon renews the mark during the sync: no verification run names this row
- A daemon sets the mark during the sync: no verification run names this row
- A failed sync: no verification run names this row
- The mark is a symbolic link: no verification run names this row
- The refusal: no verification run names this row
- A newer store that also lacks a record of an older rebuild: no verification run names this row
- A newer indexer rebuilds the store while a sync waits: no verification run names this row
- A full index is an exit: no verification run names this row
- Queries keep working: no verification run names this row
- Another process holds the store while the watcher starts: The test asserts the mark and Status.Stale after the last retry with no edit. codegraph_status renders that same Status result, and TestStatusAdvisoryForRevisions asserts the stale line of its markdown.
- A manual sync after the store is free: The test leaves the mark that a failed daemon leaves, runs codegraph sync with no edit, and asserts the answer of the codegraph_status tool.

## Verification runs

- exit 0: `mise exec -- go test -count=1 -run 'Pending' ./internal/indexdir/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'PendingMark' ./internal/cli/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestFlushKeepsAPendingMarkTouchedWhileItRan|TestRunCatchUpSync' ./internal/daemon/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestDaemonStopsOnANewerStore|TestSessionTakesOverAfterANewerStoreRefusal' ./internal/daemon/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestServeAnswersFromANewerStoreAfterItsWatcherStops|TestDaemonStartFailsOnANewerStore' ./internal/cli/` (round 2)
- exit 0: `git diff --exit-code origin/main -- internal/indexer internal/schema` (round 2)
- exit 0: `mise exec -- task test lint` (round 2)
- exit 0: `git diff --name-only --diff-filter=A origin/main -- .changes/unreleased | rg -q Fixes` (round 2)

## Dropped

None.

## Lens notes

- verify: The wait of ver-1 follows a pattern of older tests, such as TestDaemonSharedWriter and TestRunSyncsWhenIndexUnchanged. The change does not touch those tests, so they get no finding.
- verify: The failing order of ver-1 comes from a read of the code. No recorded run shows the failure, and it needs a stall of about 20 ms between two system calls of the test.
- verify: unlisted-edge: the mark is a symbolic link, and a daemon tries to renew it while codegraph sync runs. TouchPending refuses the link, so the link is unchanged and the sync removes it. The daemon's own sync still follows.
- verify: unlisted-edge: .codegraph/.sync-pending is a symbolic link whose target does not exist. TouchPending refuses the link and computeStale follows it with os.Stat, so a watcher-start sync that gives up leaves status without the stale report. The change did not introduce this: the refusal is the protection of #375.
- verify: The first scenario is tested with an injected graphstore.ErrStoreLocked and not with a second process that holds the store. The comment of the syncFn seam in internal/daemon/daemon.go gives the reason.
- verify: ver-1 is about a test of the requirement 'A sync refuses a store from a newer indexer', which batch 1 grades. It lowers no grade of this batch. TestDaemonSharedWriter and TestConvergenceTwoSessions, which this change does not touch, have the same pattern.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 2 | 2 | blocker | in-change | false-test | ["path","internal/daemon/revision_test.go",163] | fixed | e11655646529d694295c0f6925efe527fe847d3d | 2 |  | severity? should-fix 0.64 | ver-1.1: TestSessionTakesOverAfterANewerStoreRefusal stops the newer session after the first sync that follows the write of after.go. The next step needs the content of after.go in the store, which indexer.Sync of the newer daemon puts there. onSync reports any finished sync, not that one. Order that fails with correct code: os.WriteFile creates after.go empty, and the create event arms the 20 ms debounce. The test goroutine stalls before the write of the content. The flush syncs the empty file and sends its result. The test then writes the content, receives that result and cancels Run, which drops the pending flush. The graph lacks After, and the test fails.; ver-2.1: TestSessionTakesOverAfterANewerStoreRefusal needs After in the graph of the newer session, but waits only for the next onSync. Failing order: os.WriteFile creates an empty after.go, the create event arms the 20 ms debounce, and the writer is descheduled for longer than that. The sync then indexes the empty file and onSync sends. The writer writes the content, receive takes the buffered result, and stopRun cancels before the debounce of the write event ends. The graph lacks After with correct code. |
| R-2 | 2 | 2 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"A mark from a daemon that failed"] | fixed | e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'A mark from a daemon that failed' has no verification run |
| R-3 | 2 | 2 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"A full index"] | fixed | e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'A full index' has no verification run |
| R-4 | 2 | 2 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"The startup sync of the server"] | fixed | e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'The startup sync of the server' has no verification run |
| R-5 | 2 | 2 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"A daemon renews the mark during the sync"] | fixed | e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'A daemon renews the mark during the sync' has no verification run |
| R-6 | 2 | 2 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"A daemon sets the mark during the sync"] | fixed | e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'A daemon sets the mark during the sync' has no verification run |
| R-7 | 2 | 2 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"A failed sync"] | fixed | e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'A failed sync' has no verification run |
| R-8 | 2 | 2 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"The mark is a symbolic link"] | fixed | e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'The mark is a symbolic link' has no verification run |
| R-9 | 2 | 2 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"The refusal"] | fixed | e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'The refusal' has no verification run |
| R-10 | 2 | 2 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"A newer store that also lacks a record of an older rebuild"] | fixed | e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'A newer store that also lacks a record of an older rebuild' has no verification run |
| R-11 | 2 | 2 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"A newer indexer rebuilds the store while a sync waits"] | fixed | e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'A newer indexer rebuilds the store while a sync waits' has no verification run |
| R-12 | 2 | 2 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"A full index is an exit"] | fixed | e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'A full index is an exit' has no verification run |
| R-13 | 2 | 2 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"Queries keep working"] | fixed | e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'Queries keep working' has no verification run |
| R-14 | 2 | 2 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"Another process holds the store while the watcher starts"] | fixed | e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'Another process holds the store while the watcher starts' has no verification run |
| R-15 | 2 | 2 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"A manual sync after the store is free"] | fixed | e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'A manual sync after the store is free' has no verification run |

## Reviewed files

| path | content | patch |
|---|---|---|
| .changes/unreleased/Fixes-20261226-174458.866725000.yaml | 1bd3a9adc97dfbb7e4775556f0e7b65d1c96ba8c | sha256:d19d4b2e13bceae24ea9a00fbc89c01270955ed2f52e8af7401ef7f76bb4569a |
| .changes/unreleased/Fixes-20261226-174459.132087000.yaml | fed1fec36dff8ae4811249a913ac8d51fcda7df5 | sha256:a322670322072a0ee69c9acd678c6453e3eabc9eb20aafa8ac26cd027ba90847 |
| internal/cli/index.go | c3cb21984ad8e760d65a5fa5b146153e1bfa21a2 | sha256:584d9fd2e1c5c1d28364d735855adbb7e59a98f4615a51164fddea21766f5986 |
| internal/cli/pending_test.go | a6caa9ce30b9ff36ce9fcf2357ce7116b6f1ddc7 | sha256:ed6de32136330bdbed66e157008a5d16eb093225f6ffb04d6cd4d95761e383f6 |
| internal/cli/revision_test.go | fe0fed96a09c015d2ad7c57d708efd955dbea1a8 | sha256:523e7661553e6399097b033c5c52dadce5a7e138efddd21120bf9ad07d26b859 |
| internal/cli/serve.go | 59e70ef1935ed125a2e9826e8959e3ed601db00f | sha256:a4e3e3aaee3b5bee6b51fd329ad8f87730a947907a8034909dce8ba10dc376e3 |
| internal/cli/sync.go | 7535d69376c1f336b67dadde906ebd6994d95184 | sha256:a955c6de9057ee83061bee681fd0a7becface698dff31147bb2142cbfbe57c7c |
| internal/daemon/daemon.go | ca82e1e4b881aed5f4218401fe1acc4a968b2ad7 | sha256:f84120bc961bdcadec5331336b0335ca51de0b1f89c6d844261f1e796a7259f9 |
| internal/daemon/nofollow_test.go | absent | sha256:d4f8cb7ff6902bf87b500deb56fca7dc99857ea993b246aef2ff1f964d97d259 |
| internal/daemon/pending_test.go | f6c1d0e0ed8faaeff3a61f905cee235bae1f5041 | sha256:2479d30e139df7c67edd8677dfff1f08258406b8c666b96a9985c0dcedbf9985 |
| internal/daemon/revision_test.go | 554fa96a75938b77f3f4ecf56e546ade853699e9 | sha256:fe7867820f200ec7bf7c7edaca0209b3cff1ed94b6c00fc8d1ab80927bd0b8da |
| internal/indexdir/pending.go | add3d8380fb1b5e532e80bd7a15862a5f64b3e84 | sha256:0c534bda0f985b098d588f1a46c8970358c7a8d8d345b79a5fa4a1ab6163fd9e |
| internal/indexdir/pending_test.go | 0c30288e6cea774e5acb09f0e33d95f3f0969f7e | sha256:f5492cb931fa5c994eaf6e6a01989e01ecfabcaaea6d9ef4afbed7d657ef404b |
| internal/query/status.go | c11b02c33ec4cfd21cf6e43397cd22fa2a3298d1 | sha256:c32b6cc73c58ec808dce3432bea7567b101a0d33ffef37667f2f7bcdb26d3260 |
| openspec/changes/stale-marker-and-watcher-lock/.openspec.yaml | 3dc9d02299360062f581fa1f8da837310b869204 |  |
| openspec/changes/stale-marker-and-watcher-lock/clarify.md | c3828e2cc57e7e029acc58512bbbd7dafec03399 |  |
| openspec/changes/stale-marker-and-watcher-lock/design.md | 967bbba934392fcb9323624859eb599605326b7e |  |
| openspec/changes/stale-marker-and-watcher-lock/explore.md | b62c1f0a6308369972eb6456a9b5b7b497363420 |  |
| openspec/changes/stale-marker-and-watcher-lock/proposal.md | 71aaa63e89b5c3afb0061f60a21e45c1061b3761 |  |
| openspec/changes/stale-marker-and-watcher-lock/specs/graph-index/spec.md | 4c9244375d3ce74dcce8a8f8bb940631ce25bca2 |  |
| openspec/changes/stale-marker-and-watcher-lock/specs/mcp-server/spec.md | adfb8c1624e457983f6fa3c8a09f79e84fcb3b08 |  |
| openspec/changes/stale-marker-and-watcher-lock/tasks.md | sha256:262a885fb57915fe507f24e3cfb4681de3457376f33630dd960c73a63799c5f1 |  |
| openspec/review.json | absent |  |
| openspec/specs/graph-index/spec.md | b94af66f8a9f9d8fc8e4f576e2f6683d43d60a6f | sha256:c0466c44504d6f47a4198ce872649aa4d7dc32ad1835cb962be9bad76487067a |

## Plan review (2026-12-26)

Verdict approve at head 1a1a411fc4060d94a85de1f77eb2cecee3db5d66.

### Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

### Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.
