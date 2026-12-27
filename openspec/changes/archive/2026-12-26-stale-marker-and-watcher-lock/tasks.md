# Tasks

Each task that changes behavior starts with its tests. Run them, see them fail for the missing behavior, and then write the code.

## 1. The stale mark

- [x] 1.1 Add `internal/indexdir/pending.go` with the name of the mark, `TouchPending`, `ReadPending` and `PendingMark.Clear`, as design D1 and D2 say. The tests in `internal/indexdir/pending_test.go` cover a mark that is unchanged, touched, created, replaced and gone, and a mark that is a symbolic link. Verify with `mise exec -- go test -count=1 -run 'Pending' ./internal/indexdir/`. Covers: A successful sync removes the stale mark
- [x] 1.2 Make `codegraph sync`, `codegraph index` and the startup sync of `serve` clear the mark after a success, as design D3 says. `TestRunClearsAnOldPendingMark`, `TestRunKeepsAPendingMarkTouchedWhileItRan` and `TestFailedRunKeepsThePendingMark` in `internal/cli/pending_test.go` run each of the three. Verify with `mise exec -- go test -count=1 -run 'TestRunClearsAnOldPendingMark|TestRunKeepsAPendingMarkTouchedWhileItRan|TestFailedRunKeepsThePendingMark|TestSyncRemovesAPendingMarkThatIsALink|TestSyncWarnsOfAPendingMarkItCannotRemove' ./internal/cli/`. Covers: A successful sync removes the stale mark; A watcher-start sync that cannot get the store leaves the graph marked stale
- [x] 1.3 Make the daemon use the same code, and drop the copies of the name in `internal/daemon/daemon.go` and `internal/query/status.go`. `TestFlushKeepsAPendingMarkTouchedWhileItRan` covers the next flush of the same daemon. Verify with `mise exec -- go test -count=1 -run 'TestFlushKeepsAPendingMarkTouchedWhileItRan|TestRunCatchUpSync|TestRunCatchUpSyncOnHeldStore' ./internal/daemon/`. Covers: A successful sync removes the stale mark; A watcher-start sync that cannot get the store leaves the graph marked stale

## 2. The watcher lock

- [x] 2.1 Stop `Run` when a sync refuses a store from a newer indexer, as design D4 says. `TestDaemonStopsOnANewerStore` replaces `TestDaemonStaysRunningOnANewerStore`, and `TestSessionTakesOverAfterANewerStoreRefusal` covers a second daemon that waits, takes over and syncs an edit. Verify with `mise exec -- go test -count=1 -run 'TestDaemonStopsOnANewerStore|TestSessionTakesOverAfterANewerStoreRefusal' ./internal/daemon/`. Covers: A sync refuses a store from a newer indexer
- [x] 2.2 Print the line of design D5 in `serve`. `TestServeAnswersFromANewerStoreAfterItsWatcherStops` replaces `TestServeAnswersFromANewerStoreAfterAnEdit`: the watcher stops, the lock is free, and a tool call after an edit answers from the store. `TestDaemonStartFailsOnANewerStore` covers the command in the foreground. Verify with `mise exec -- go test -count=1 -run 'TestServeAnswersFromANewerStoreAfterItsWatcherStops|TestDaemonStartFailsOnANewerStore|TestSyncCommandRefusesANewerStore|TestCallersReadsANewerStore' ./internal/cli/`. Covers: A sync refuses a store from a newer indexer

## 3. Integration

- [x] 3.1 Check that the indexer and its revision did not change, and that its refusal still holds. Verify with `git diff --exit-code origin/main -- internal/indexer internal/schema && mise exec -- go test -count=1 -run 'TestSyncRefusesANewerStore' ./internal/indexer/`. Covers: none
- [x] 3.2 Run the whole suite and the linters. Verify with `mise exec -- task test lint`. Covers: none
- [x] 3.3 Add one changelog fragment for each issue with `task changie -- new --interactive=false -k Fixes -b "<one sentence>"`. Verify with `git diff --name-only --diff-filter=A origin/main -- .changes/unreleased | rg -q Fixes`. Covers: none

## Workflow follow-up

- Archive the change in the same pull request, after the implementation review approves it.
