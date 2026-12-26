---
verdict: approve
phase: implementation
plan: skipped
reviewed_at: 2026-12-26T23:28:05+00:00
head: 86db5b5168e3ee964e75db10e68635a0271e29ca
round: 3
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

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | check | 1a1a411fc4060d94a85de1f77eb2cecee3db5d66 | d90afe214fb55a98704fd7c70f5132a51f947a4903a5146ff9a88e05b34fbfaa | 4bef19abc4ff | approve | 0 | 0 | 0 | 0 |  |
| 2 | implementation | pass | f92fcb3bc439978cdd88c44c7cb4c770442f276a | d430eba218f17826a4733cf2f37d19bd74dd7b10b1d713cec8fb01b96ad3a2cf | 4bef19abc4ff | changes-requested | 15 | 0 | 0 | 0 |  |
| 3 | implementation | retry | 86db5b5168e3ee964e75db10e68635a0271e29ca | 3a6c8ca1a26687d30b6d2f2c1ca3efb37484af37d0069ac3f2707b84110fc6ec | 4bef19abc4ff | approve | 0 | 0 | 0 | 15 |  |

## Judge

judge: 0 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| A successful sync removes the stale mark | MET | internal/indexdir/pending.go:54 — "if err == nil && os.SameFile(m.info, now) && m.info.ModTime().Equal(now.ModTime()) {"; internal/cli/sync.go:28 — "mark := indexdir.ReadPending(paths.Dir)"; internal/cli/sync.go:33 — "if clearErr := mark.Clear(); clearErr != nil {"; internal/cli/index.go:69 — "stats, err := runAndClearPending(runFullIndex, root, paths, indexer.Options{"; internal/cli/serve.go:82 — "stats, err := runAndClearPending(runSync, indexRoot, paths, indexer.Options{Quiet: true}, stderr)"; internal/daemon/daemon.go:555 — "} else if clearErr := mark.Clear(); clearErr != nil {"; internal/cli/pending_test.go:97 — "if !strings.Contains(out, "Index is up to date.") {"; internal/cli/pending_test.go:128 — "if !hasPendingMark(t, dir) {"; internal/cli/pending_test.go:148 — "if !hasPendingMark(t, dir) {"; internal/cli/pending_test.go:172 — "if got, err := os.ReadFile(outside); err != nil \|\| string(got) != "keep me\\n" {"; internal/daemon/pending_test.go:35 — "if _, err := os.Lstat(mark); err != nil {"; internal/daemon/catchup_test.go:121 — "if _, err := os.Stat(filepath.Join(codegraphDir, staleSidecarName)); !errors.Is(err, os.ErrNotExist) {" |  | 2 |
| A sync refuses a store from a newer indexer | MET | internal/indexer/sync.go:62 — "if store := meta.GetExtractorRevision(); store > schema.ExtractorRevision {"; internal/indexer/sync.go:172 — "if err := refuseNewerStore(meta); err != nil {"; internal/daemon/daemon.go:378 — "case errors.Is(err, indexer.ErrStoreNewer):"; internal/cli/serve.go:294 — "case errors.Is(runErr, indexer.ErrStoreNewer):"; internal/cli/daemon.go:249 — "return err"; internal/cli/revision_test.go:81 — "if after := storetest.ExportNormalized(t, storeDir, false); !bytes.Equal(before, after) {"; internal/cli/revision_test.go:101 — "if len(result.Callers) != 1 \|\| result.Callers[0].Name != "Alpha" {"; internal/cli/revision_test.go:214 — "if !strings.Contains(answer, "Alpha") \|\| strings.Contains(answer, "Fresh") {"; internal/cli/revision_test.go:243 — "if !errors.Is(err, indexer.ErrStoreNewer) {"; internal/daemon/revision_test.go:57 — "if info, held, err := readLock(codegraphDir); err != nil \|\| held {"; internal/daemon/revision_test.go:168 — "if names := nodeNames(t, storeDir); !names["During"] \|\| !names["After"] {"; internal/indexer/revision_test.go:236 — "if !errors.Is(err, ErrStoreNewer) {"; internal/indexer/revision_test.go:277 — "if err != nil \|\| stats.FilesReparsed != 1 {" |  | 2 |
| A watcher-start sync that cannot get the store leaves the graph marked stale | MET | internal/daemon/daemon.go:537 — "if err := indexdir.TouchPending(d.start.Dir); err != nil {"; internal/daemon/daemon.go:555 — "} else if clearErr := mark.Clear(); clearErr != nil {"; internal/cli/sync.go:33 — "if clearErr := mark.Clear(); clearErr != nil {"; internal/query/status.go:160 — "if _, err := os.Stat(sidecar); err == nil {"; internal/mcp/tools.go:625 — "result, err := eng.Status(ctx)"; internal/daemon/catchup_test.go:196 — "if !status.Stale {"; internal/daemon/catchup_test.go:206 — "if _, err := os.Stat(filepath.Join(codegraphDir, staleSidecarName)); !errors.Is(err, os.ErrNotExist) {"; internal/cli/pending_test.go:100 — "if text := callTool(t, dir, "codegraph_status", nil); !strings.Contains(text, "Index is up to date.") {"; internal/cli/pending_test.go:148 — "if !hasPendingMark(t, dir) {" |  | 2 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| A mark from a daemon that failed | internal/cli/pending_test.go: TestRunClearsAnOldPendingMark/sync | covered | pass | 2 |
| A full index | internal/cli/pending_test.go: TestRunClearsAnOldPendingMark/index | covered | pass | 2 |
| The startup sync of the server | internal/cli/pending_test.go: TestRunClearsAnOldPendingMark/startup sync | covered | pass | 2 |
| A daemon renews the mark during the sync | internal/cli/pending_test.go: TestRunKeepsAPendingMarkTouchedWhileItRan/sync/renewed | covered | pass | 2 |
| A daemon sets the mark during the sync | internal/cli/pending_test.go: TestRunKeepsAPendingMarkTouchedWhileItRan/sync/created | covered | pass | 2 |
| The next flush of the same daemon | internal/daemon/pending_test.go: TestFlushKeepsAPendingMarkTouchedWhileItRan | covered | pass | 2 |
| A failed sync | internal/cli/pending_test.go: TestFailedRunKeepsThePendingMark/sync | covered | pass | 2 |
| The mark is a symbolic link | internal/cli/pending_test.go: TestSyncRemovesAPendingMarkThatIsALink | covered | pass | 2 |
| The refusal | internal/cli/revision_test.go: TestSyncCommandRefusesANewerStore | covered | pass | 2 |
| A newer store that also lacks a record of an older rebuild | internal/indexer/revision_test.go: TestSyncRefusesANewerStore/a newer store without a capability mark | covered | pass | 2 |
| A newer indexer rebuilds the store while a sync waits | internal/indexer/revision_test.go: TestSyncRefusesANewerStore/the revision goes up before the lock of an incremental sync | covered | pass | 2 |
| A full index is an exit | internal/indexer/revision_test.go: TestSyncRefusesANewerStore/a newer store | covered | pass | 2 |
| Queries keep working | internal/cli/revision_test.go: TestCallersReadsANewerStore | covered | pass | 2 |
| A daemon meets a newer store | internal/daemon/revision_test.go: TestDaemonStopsOnANewerStore | covered | pass | 2 |
| A newer session takes over | internal/daemon/revision_test.go: TestSessionTakesOverAfterANewerStoreRefusal | covered | pass | 2 |
| The server of the older session | internal/cli/revision_test.go: TestServeAnswersFromANewerStoreAfterItsWatcherStops | covered | pass | 2 |
| A daemon in the foreground | internal/cli/revision_test.go: TestDaemonStartFailsOnANewerStore | covered | pass | 2 |
| Another process holds the store while the watcher starts | internal/daemon/catchup_test.go: TestRunCatchUpSyncOnHeldStore/held through every requeue | covered | pass | 2 |
| A manual sync after the store is free | internal/cli/pending_test.go: TestRunClearsAnOldPendingMark/sync | covered | pass | 2 |

### Not run

None.

## Verification runs

- exit 0: `mise exec -- go test -count=1 -run 'PendingMark' ./internal/cli/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestFlushKeepsAPendingMarkTouchedWhileItRan|TestRunCatchUpSync' ./internal/daemon/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestServeAnswersFromANewerStoreAfterItsWatcherStops|TestDaemonStartFailsOnANewerStore' ./internal/cli/` (round 2)
- exit 0: `git diff --exit-code origin/main -- internal/indexer internal/schema` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'Pending' ./internal/indexdir/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestRunClearsAnOldPendingMark|TestRunKeepsAPendingMarkTouchedWhileItRan|TestFailedRunKeepsThePendingMark|TestSyncRemovesAPendingMarkThatIsALink|TestSyncWarnsOfAPendingMarkItCannotRemove' ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestFlushKeepsAPendingMarkTouchedWhileItRan|TestRunCatchUpSync|TestRunCatchUpSyncOnHeldStore' ./internal/daemon/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestDaemonStopsOnANewerStore|TestSessionTakesOverAfterANewerStoreRefusal' ./internal/daemon/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestServeAnswersFromANewerStoreAfterItsWatcherStops|TestDaemonStartFailsOnANewerStore|TestSyncCommandRefusesANewerStore|TestCallersReadsANewerStore' ./internal/cli/` (round 3)
- exit 0: `git diff --exit-code origin/main -- internal/indexer internal/schema && mise exec -- go test -count=1 -run 'TestSyncRefusesANewerStore' ./internal/indexer/` (round 3)
- exit 0: `mise exec -- task test lint` (round 3)
- exit 0: `git diff --name-only --diff-filter=A origin/main -- .changes/unreleased | rg -q Fixes` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRunClearsAnOldPendingMark/sync' ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRunClearsAnOldPendingMark/index' ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRunClearsAnOldPendingMark/startup sync' ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRunKeepsAPendingMarkTouchedWhileItRan/sync/renewed' ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRunKeepsAPendingMarkTouchedWhileItRan/sync/created' ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestFailedRunKeepsThePendingMark/sync' ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestSyncRefusesANewerStore/a newer store' ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestSyncRefusesANewerStore/a newer store without a capability mark' ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestSyncRefusesANewerStore/the revision goes up before the lock of an incremental sync' ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRunCatchUpSyncOnHeldStore/held through every requeue' ./internal/daemon/` (round 3)

## Dropped

None.

## Lens notes

- verify: The prompt names no retry requirement, so this envelope grades none and holds no matrix row.
- verify: R-1 is gone: moveFixtureFileIn in internal/daemon/revision_test.go writes the file in a staging directory and renames it into the repository, so no sync can read an empty or partial after.go. The loop after it also skips each sync that reparsed no file.
- verify: R-2 to R-8 and R-15 are gone: the second run of verification-runs.txt runs the tests of internal/cli/pending_test.go that cover these rows, with exit code 0.
- verify: R-9 and R-13 are gone: the fifth run names TestSyncCommandRefusesANewerStore and TestCallersReadsANewerStore. R-10, R-11 and R-12 are gone: the sixth run runs the subtests of TestSyncRefusesANewerStore. R-14 is gone: the third run runs TestRunCatchUpSyncOnHeldStore. Each has exit code 0.
- verify: The loop at internal/daemon/revision_test.go:178 ends on any sync with FilesReparsed above 0, and does not check that the file is after.go. It could end on during.go only if the older session refused the store before during.go was in place, and the catch-up sync of the newer session then missed it. No event in the code that was read causes a flush of the older session at that point, so this is no finding.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 2 | 3 | blocker | in-change | false-test | ["path","internal/daemon/revision_test.go",163] | resolved | resolved in round 3 from fixed e11655646529d694295c0f6925efe527fe847d3d | 2 |  | severity? should-fix 0.64 | ver-1.1: TestSessionTakesOverAfterANewerStoreRefusal stops the newer session after the first sync that follows the write of after.go. The next step needs the content of after.go in the store, which indexer.Sync of the newer daemon puts there. onSync reports any finished sync, not that one. Order that fails with correct code: os.WriteFile creates after.go empty, and the create event arms the 20 ms debounce. The test goroutine stalls before the write of the content. The flush syncs the empty file and sends its result. The test then writes the content, receives that result and cancels Run, which drops the pending flush. The graph lacks After, and the test fails.; ver-2.1: TestSessionTakesOverAfterANewerStoreRefusal needs After in the graph of the newer session, but waits only for the next onSync. Failing order: os.WriteFile creates an empty after.go, the create event arms the 20 ms debounce, and the writer is descheduled for longer than that. The sync then indexes the empty file and onSync sends. The writer writes the content, receive takes the buffered result, and stopRun cancels before the debounce of the write event ends. The graph lacks After with correct code. |
| R-2 | 2 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"A mark from a daemon that failed"] | resolved | resolved in round 3 from fixed e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'A mark from a daemon that failed' has no verification run |
| R-3 | 2 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"A full index"] | resolved | resolved in round 3 from fixed e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'A full index' has no verification run |
| R-4 | 2 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"The startup sync of the server"] | resolved | resolved in round 3 from fixed e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'The startup sync of the server' has no verification run |
| R-5 | 2 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"A daemon renews the mark during the sync"] | resolved | resolved in round 3 from fixed e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'A daemon renews the mark during the sync' has no verification run |
| R-6 | 2 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"A daemon sets the mark during the sync"] | resolved | resolved in round 3 from fixed e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'A daemon sets the mark during the sync' has no verification run |
| R-7 | 2 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"A failed sync"] | resolved | resolved in round 3 from fixed e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'A failed sync' has no verification run |
| R-8 | 2 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"The mark is a symbolic link"] | resolved | resolved in round 3 from fixed e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'The mark is a symbolic link' has no verification run |
| R-9 | 2 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"The refusal"] | resolved | resolved in round 3 from fixed e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'The refusal' has no verification run |
| R-10 | 2 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"A newer store that also lacks a record of an older rebuild"] | resolved | resolved in round 3 from fixed e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'A newer store that also lacks a record of an older rebuild' has no verification run |
| R-11 | 2 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"A newer indexer rebuilds the store while a sync waits"] | resolved | resolved in round 3 from fixed e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'A newer indexer rebuilds the store while a sync waits' has no verification run |
| R-12 | 2 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"A full index is an exit"] | resolved | resolved in round 3 from fixed e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'A full index is an exit' has no verification run |
| R-13 | 2 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"Queries keep working"] | resolved | resolved in round 3 from fixed e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'Queries keep working' has no verification run |
| R-14 | 2 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"Another process holds the store while the watcher starts"] | resolved | resolved in round 3 from fixed e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'Another process holds the store while the watcher starts' has no verification run |
| R-15 | 2 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"A manual sync after the store is free"] | resolved | resolved in round 3 from fixed e11655646529d694295c0f6925efe527fe847d3d | 2 |  |  | covered row 'A manual sync after the store is free' has no verification run |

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
| internal/daemon/revision_test.go | d19962c2e2f4fe7424aba8a931af37f1f0becdae | sha256:3502c4b702525bacdae3990f92a3fbeceb17aa6beee6218702845ed0148304cd |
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
| openspec/changes/stale-marker-and-watcher-lock/tasks.md | sha256:c41a3e9f5d8c3c4736a88d5da6ed2a49f5181fb876d1ea0d57afe6239eecdebc |  |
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
