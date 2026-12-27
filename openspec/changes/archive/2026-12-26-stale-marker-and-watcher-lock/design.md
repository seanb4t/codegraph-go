# Design

## Context

`computeStale` in `internal/query/status.go` reports an index as stale while `.codegraph/.sync-pending` exists. `flush` in `internal/daemon/daemon.go` creates or touches that file before each sync and removes it after its own success, without a look at who touched it last. A flush touches the file before it waits for `syncMu`, so the next flush can touch it while the sync of the flush before still runs.

`Run` already has a path that stops it from the flush callback: `stopWith` cancels the context with a cause, `Run` joins the watcher and the flush, releases the lock and returns the cause. A changed index (#375) uses it.

`tools/indexrev` hashes each non-test Go file under `internal/indexer`. A change there raises the revision, and each store is then rebuilt one time.

## Goals / Non-Goals

**Goals:**

- One rule and one implementation for the removal of the mark.
- The lock is free, and no sync of the older daemon runs, before another session takes over.

**Non-Goals:**

- A new content or format of the mark. Released daemons touch an empty file, and the rule must work with them.

## Decisions

### D1: The mark is compared, not only removed

A run reads the mark with `os.Lstat` before it starts. After its success it reads the mark again, and removes it only when it is the same file with the same modification time. A touch opens the file with `O_TRUNC`, which sets the modification time also for an empty file, so the rule sees a touch of a released daemon too.

A file change that a sync can miss happens after the sync began. The daemon touches the mark after that change, so its touch comes after the first read of the mark, and the mark stays.

Alternatives:

- Remove the mark before the sync and put it back after a failure. A process that is killed during the sync then loses the mark.
- Write a random token into the mark. Released daemons write none, so the compare of the modification time is needed anyway.
- Remove the mark without a compare, as the daemon does today. An edit made during the sync is then lost when the sync of the daemon for that edit fails.

### D2: The code lives in `internal/indexdir`

`internal/indexdir` names the parts of an index, and the daemon, the commands and `internal/query` already import it. It gets the name of the mark, `TouchPending`, `ReadPending` and `PendingMark.Clear`. The daemon and `internal/query` drop their own copies of the name.

Alternative: put the removal into the sync of `internal/indexer`. Each caller then gets it with no code of its own, but the change raises the indexer revision, and each user pays one full rebuild for a fix that changes no graph.

### D3: The commands share one helper

`internal/cli` gets one function that reads the mark, runs a sync or a full index, and clears the mark after a success. `codegraph sync`, `codegraph index` and the startup sync of `serve` call it. A mark that cannot be removed gives a warning on stderr, and the command still succeeds, because the graph is up to date.

`codegraph init` does not use it: it refuses an index that exists, so it has no mark to remove.

### D4: The refusal of a newer store stops `Run`

The flush callback calls `stopWith` for `indexer.ErrStoreNewer`, as it does for a changed index. `Run` joins the flush, releases the lock and returns the refusal. `RunWithRetry` returns each error other than `ErrLockLive` at once, so the session does not take the lock again. The failed sync left the mark in place, so the index stays marked stale for the session that takes over.

Alternative: go on with the retry loop, so that the session takes the lock again after its own version rebuilt the store. Each retry takes the lock for the length of one sync. A newer session that looks at the lock in that time defers for another 30 seconds. The watcher decision is also made once in a session today, for an index that appears later.

### D5: Each command says what follows

`serve` prints one line for the refusal: the watcher stopped, auto-sync stays off until the server restarts, and the text of the refusal, which names both revisions and both exits. `codegraph daemon start` has nothing else to do, so it returns the refusal as its error.

## Risks / Trade-offs

- [A daemon touches the mark between the compare and the remove, and the newer mark is lost] → The gap is two system calls long. The daemon that touched the mark starts its own sync at once, so the mark matters only when that sync fails too.
- [After a rebuild with the older version, the older server has no auto-sync until it restarts] → Its stderr line says so, and `codegraph status` compares file times with the last sync, so it still reports a later edit as stale.

## Requirement map

| Requirement | Decision |
|---|---|
| A successful sync removes the stale mark | D1, D2, D3 |
| A sync refuses a store from a newer indexer | D4, D5 |
| A watcher-start sync that cannot get the store leaves the graph marked stale | D1, D3 |

## Reuse

- The mark code in `internal/indexdir/pending.go` (new) takes over `touchPending` and `clearPending` of `internal/daemon/daemon.go`, and writes through `internal/nofollow/nofollow.go`.
- The stop of `Run` in `internal/daemon/daemon.go` follows the stop for a changed index in the same callback.
- The helper of the commands in `internal/cli/sync.go` runs the function variables `runSync` of `internal/cli/sync.go` and `runFullIndex` of `internal/cli/init.go`.
- The stderr line in `internal/cli/serve.go` follows the case for a disabled watcher in the same switch.

## Invariants

- I1: A mark that was set or renewed after a run began is there after the run. Enforced: `internal/indexdir/pending.go`. Test: `TestPendingMarkClear`.
- I2: A failed run leaves the mark in place. Enforced: `internal/cli/sync.go`. Test: `TestFailedRunKeepsThePendingMark`.
- I3: No write and no remove of the mark follows a symbolic link at its name. Enforced: `internal/indexdir/pending.go`. Test: `TestTouchPendingRefusesSymlink` and `TestPendingMarkClearLeavesTheTargetOfALink`.
- I4: The lock is free when `Run` returns the refusal. Enforced: `internal/daemon/daemon.go`. Test: `TestDaemonStopsOnANewerStore`.

## Not covered

- A touch in the gap between the compare and the remove. See the risks.
- Two touches within one step of the file system clock. Two flushes of a daemon are at least one debounce window apart.
- An edit that a `codegraph sync` misses because it comes after that sync read the file, while the daemon stops for a newer store and no other session waits for the lock. The daemon then touches the mark no more. An edit during a sync with no daemon has the same gap today.
- A server of a release from before this change. It keeps the lock until it exits.
- A watcher that starts again in the session that stopped it.
