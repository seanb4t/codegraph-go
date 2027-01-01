# Design: limit the memory of a large sync

## Context

See proposal.md for the reason and the numbers, `explore.md` for the facts, and `clarify.md` for the answers of the operator.

`Sync` in `internal/indexer/sync.go` first asks whether the store needs a full index. If not, it calls `syncIncremental`, which takes the writer lock, collects the files to reparse, and writes one batch with one commit. When `syncIncremental` finds that the change needs a full index, it returns `errStoreNeedsRebuild`. `Sync` then calls `run`, the full index, after the lock is free. This path exists for an old store and for a changed build constraint, and this change adds a third cause.

The files to reparse become known in three steps:

1. The added and the changed files, from the comparison of the tree with the store. No file is parsed yet.
2. The first batch. It adds the files that depend on a changed file, from the edges in the store.
3. The waves. After each parse, the sync can find more files that must join, and it parses them as the next wave.

`Options.MaxChanged` is the limit of a caller on the added, changed and deleted files. Only `internal/wtindex` sets it, to 50. For a changed build constraint, `syncIncremental` returns `*ErrTooManyChanges` in place of the full index when the repository has more files than that limit.

## Goals / Non-Goals

**Goals:**

- A sync stops before it parses files that bring it above the limits.
- The full index that replaces the sync is the one that exists, with its atomic exchange of the stores.
- Each caller of `Sync` gets the rule with no check of its own.

**Non-Goals:**

- A lower memory use for a sync that stays below the limits.
- A promise about a number of megabytes. The numbers are measurements on one Mac.

## Decisions

### D1: The rule counts files, in one function

`tooLargeForSync(reparse, files int) bool` is true when `reparse` is more than 1,000 and more than 25 % of `files`. `files` is the number of source files that the sync discovered. The two limits are package variables that only a test replaces, as `batchCap` in `internal/indexer/claim.go` is. They are no setting.

The unit is files and not bytes, because the operator decided the limits in files (C1 in `explore.md`) and the measurements used files. The size in bytes is known before the parse, but no measurement ties it to the memory.

A deleted file does not count, because the sync does not parse it. The files that refer to a deleted file count, because the sync parses them.

### D2: The check runs before each parse

`syncIncremental` calls the rule at three places, one for each step of the context:

1. After the check of `MaxChanged`, with the number of added and changed files. Nothing is parsed or pruned, so nothing is lost.
2. Before the `Extract` of the first batch, with the size of the batch.
3. Before the `Extract` of each wave, with the size of the batch and of the wave together.

At places 2 and 3 the sync closes its write batch, which drops it. Nothing reached the store before, because the only commit is at the end.

A sync that stops at place 3 already holds the results of the earlier files. They are garbage when `syncIncremental` returns, but the process does not give the memory back at once, so the peak is higher than that of a plain full index. One Cassandra commit needed 697 MB in place of 443 MB. The operator accepted this (R3). The alternative is to compute all dependents before the first parse, but the waves depend on the results of the parse.

### D3: The full index starts through the existing path

The rule returns an error that wraps `errStoreNeedsRebuild` and holds the two counts. `Sync` sees `errStoreNeedsRebuild` and runs the full index as today, with `refuseNewerStore`. Another process can take the writer lock between the two steps. Then `Sync` returns `ErrStoreLocked`, as it does today after a changed build constraint, and the callers handle it.

At its end the full index exchanges the stores (`ReplaceStore` in `internal/graphstore/locks.go`). The exchange waits a bounded time for the readers that have the store open, and a tool call that opens the store at that moment retries for a bounded time. Both exist today for each full index. They now also occur after a large sync of a current store, so the delta of `mcp-server` changes the text of "A briefly locked store does not fail or hang a call".

When the full index succeeded, `Sync` puts the two counts into the new field `Stats.TooLargeForSync`, a pointer to a struct with `Reparse` and `Total`. It is nil for each other run. A run that failed leaves it nil.

### D4: A caller with a limit gets `*ErrTooManyChanges`

When the rule is true, `opts.MaxChanged` is above 0 and the repository has more files than `opts.MaxChanged`, `syncIncremental` returns `*ErrTooManyChanges` and not the error of D3. This is the condition that the changed build constraint uses, so one function in `internal/indexer/synclimit.go` holds it: `opts.needFullIndex(files int, refusal *ErrTooManyChanges, rebuild error) error` returns `refusal` for such a caller, and `rebuild` for each other one. The case of the build constraint and the three checks of D2 call it. The check of the changed files against `MaxChanged` stays first, so a caller gets the error of today when too many files changed.

The error gets a new field `Reparse bool`. When it is true, `Changed` is the number of files to reparse, and `Total` the number of source files. Its text says "to reparse" in place of "changed". Without the field, a message would say that files differ which do not.

A caller whose limit is at or above the number of source files accepted a sync of each file, so it gets the full index. This too is the rule of the build constraint.

### D5: The worktree index has one more reason

`Prepare` in `internal/wtindex/wtindex.go` turns `Reparse` into the new reason `ReasonTooManyToReparse`, with the text "a sync would reparse too many files of the worktree". `Cause` adds the two counts, as it does for `ReasonTooManyChanges`. The line on stderr then reads `... in the background (a sync would reparse too many files of the worktree: 1200 of 4761 files)`.

`build` starts a sync of the copied store when `Changed` is at most 15 % of `Total`, and a full index above that. The count of D4 is always above 25 %, so the build runs the full index at once and does not start a second sync that stops again.

### D6: The line comes from one function, and each caller prints it

`Stats.FullIndexLine() string` in `internal/indexer/warnings.go` returns the text, or the empty string when `TooLargeForSync` is nil.

| Caller | Where the line goes |
|---|---|
| `codegraph sync` | stderr, but not with `--quiet` |
| `serveReconcile`, the startup sync | stderr |
| `flush` of the daemon, which the watcher of `serve` uses too | `log.Printf`, with the prefix `daemon: ` |
| The worktree index | nowhere, because its own two lines on stderr report the build |

The line is not one of `WarningLines`. Those lines get the prefix `warning: ` and print with `--quiet`, but this line reports a normal event. `--quiet` is documented as "suppress progress and summary output", and the operator put the line there (Q3). The startup sync passes `Quiet: true` in its options today, so the decision is at the caller and not in `Stats`.

The number in the line is what the sync knew when it stopped. Most large syncs stop at place 1 of D2, before the dependents are known, so the full count can be higher. `reparsed=` on stdout gives the number of indexed files, as after each rebuild today.

### D7: The collector target has one owner

`internal/indexer/gctarget.go` holds `lowerGCTarget() (restore func())`. `Run` and `Sync` call it first and defer the restore. `run` does not call it, so a full index inside a sync is one holder and not two.

`debug.SetGCPercent` is a setting of the process. Two runs can overlap in one process, for example in `serve` when a canceled worktree build still runs. So the function counts its holders under a mutex:

- The first holder sets the target to 25 and keeps the old value.
- A later holder adds one to the count.
- The last one that ends sets the old value back. A restore function that runs two times counts one time.

Because the restore is deferred, it also runs after an error and after a panic.

If `GOGC` is set and not empty, the function does nothing. The Go runtime reads an empty `GOGC` as not set, so the function does too. Each other value stays with the runtime, also `off` and a value that is no number.

Effects that the operator accepted (R2): a query that runs in the daemon or in `serve` during a sync gets the target too, and its collector runs more often. A worktree build that outlives its canceled context holds the target until it ends. Each of them ends when the run ends.

No other product code sets the target. `TestReferencesCount` in `internal/indexer/limits_test.go` sets it for itself, and it calls neither `Run` nor `Sync`.

### D8: The gate for the collector target

The gate decides whether D7 stays. It compares two binaries on one quiet Mac with the regression mode of `tools/bench/runner`:

1. Build the base binary from the merge base with `main`, in a worktree of its own, and the branch binary from the commit that holds only D7.
2. Record the baseline: `go run ./tools/bench/runner -mode regression -go-binary <base> -baseline <scratch>/mac.json -rebless`.
3. Compare: the same command with the branch binary and without `-rebless`.

The numbers go into `## Measurements` of this file and into the pull request, whether the gate passes or fails.

The committed `tools/bench/baseline.json` is not read or written. The runner builds its corpus from the same seed in both steps, and it records the same system, runner and file system, so it accepts the comparison. The limit is 10 % less throughput. The gate also allows 15 % more memory.

Quiet means: the Mac runs on mains power, no other agent or backup works, and the load average of one minute is below 2 before each step. If a step cannot start that way, the gate waits.

The message of the gate asks for one more run before a failure counts. If the first comparison fails, steps 2 and 3 run one more time, and the second result decides.

If the gate fails, D7, its two requirements and its tasks go out of the change, and the rest goes on (Q2). The peak of the large Cassandra sync is then about 698 MB in place of 442 MB.

The gate measures a full index of 120,000 small files. It does not measure the time of a sync. The time that the target costs in a sync was between 0 and 40 % on a busy machine, and task 5.2 reports it without a limit.

## Risks / Trade-offs

- [A full index needs more time than the sync that it replaces in a repository where a full index is slow] → The floor of 1,000 files keeps small repositories out. In codegraph-go, a sync of more than 1,000 of its 1,155 files gets slower. The operator accepted it (A4).
- [The limits come from three repositories] → They are two variables in one file, so a later change corrects them.
- [The gate passes or fails because of noise] → Both binaries run on the same machine in one session, and one failure is repeated.
- [A reader keeps the store open for longer than the retry, so the exchange at the end of the full index fails] → The old graph stays, and the daemon starts the sync again up to 5 times. See `## Not covered`.
- [The revision of the indexer goes up, so each store is rebuilt one time] → This is the rule for each change of the indexer. The change cannot avoid it.

## Migration Plan

None. The store format does not change. An older binary refuses the store because of the higher revision, as after each release that changes the indexer.

## Requirement map

| Requirement | Decision |
|---|---|
| A sync of a large part of a large repository runs a full index | D1, D2, D3 |
| A caller that limits a sync gets no full index from its size | D4 |
| A sync says that it became a full index | D3, D6 |
| A full index and a sync run with a low collector target | D7, D8 |
| The collector target of the user stays | D7 |
| A briefly locked store does not fail or hang a call | D3 |
| A worktree index with few changes is ready before the first request | D4, D5 |
| A worktree index with many changes is built in the background | D5 |

## Reuse

- The rule and its error, in `internal/indexer/synclimit.go` (new), follow `errStoreNeedsRebuild` and the case of the build constraint in `internal/indexer/sync.go`.
- The variables for the limits follow `batchCap` in `internal/indexer/claim.go`, and the tests replace them with `setHook` of `internal/indexer/pipeline_test.go`.
- `Stats.FullIndexLine` follows `Stats.WarningLines` in `internal/indexer/warnings.go`.
- The collector target, in `internal/indexer/gctarget.go` (new), follows no pattern of the repository. It uses `runtime/debug` and `sync` of the standard library.
- The new reason of the worktree index follows `ReasonConstraint` in `internal/wtindex/wtindex.go`.
- The tests of the rule use `syncCase` of `internal/indexer/sync_cinclude_test.go`, which compares the store with a fresh index, and `TestSyncEqualsFreshIndex` of `internal/indexer/sync_property_test.go`.
- The gate uses `tools/bench/runner/main.go` with flags that exist.

## Invariants

- I1: After a sync, with or without a full index in its place, the store equals a fresh index of the tree. Route nodes and their edges are an exception for a sync that stays a sync, as in the requirement "An incremental sync gives the same graph as a fresh index". Enforced: `internal/indexer/sync.go`. Test: `TestSyncEqualsFreshIndex`, with limits that it draws.
- I2: A sync that stops because of the limits wrote nothing to the store. Enforced: `internal/indexer/sync.go`. Test: `TestSyncLimitWithMaxChanged`.
- I3: When no run is active, the collector target is the value from before the first run. Enforced: `internal/indexer/gctarget.go`. Test: `TestGCTargetOfOverlappingRuns`.
- I4: A `GOGC` of the user is never replaced. Enforced: `internal/indexer/gctarget.go`. Test: `TestGCTargetKeepsGOGC`.

## Not covered

- The memory of a sync below the limits. In a repository where 1,000 files are less than 25 %, a sync of more than 1,000 files stays a sync. The largest one in the replay of Cassandra needed 840 MB. The stored indexes of #607 and #197 are the answer to it.
- The memory of a sync that passes the limits late. It is higher than that of a plain full index (D2).
- A reader that keeps the store open through each retry of the exchange. The large sync then fails with the store-locked error after the work of a full index, and the old graph stays. The daemon tries again up to 5 times and then waits for the next change. A sync in the process of that reader shares its handle and succeeds today. Each full index has this limit already.
- A bound in megabytes, on macOS or on Linux. Linux was not measured, and the change claims only its behavior there.
- A program in the same process that changes the collector target during a run. The restore then sets the value from before the run. No product code does this.
- A line about the full index for the worktree index. Its build in the background has its own two lines (D6).
- A line about a full index that ran for another reason, such as a new revision.
- A tree that changes between the stop of the sync and the start of the full index. The full index reads the tree again, so the store is right, but the two counts of the line can differ from the summary.
