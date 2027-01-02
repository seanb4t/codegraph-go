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

- A lower target for the garbage collector. The operator took it out of the change (Q4 of `clarify.md`).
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

A sync that stops at place 3 already holds the results of the earlier files. They are garbage when `syncIncremental` returns, but the process does not give the memory back at once, so the peak is higher than that of a plain full index. In the prototype, which also lowered the collector target, one Cassandra commit needed 697 MB in place of 443 MB. The operator accepted this (R3). The alternative is to compute all dependents before the first parse, but the waves depend on the results of the parse.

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

## Measurements

Measured on 2027-01-02 on one Mac (16 cores, macOS, mains power), with Cassandra 5.0.8 at `17222709` (4,761 files, 98,658 nodes, 334,000 edges). The base binary is the merge base `616a6ed5`. The final binary has the rule and no collector target. The Mac was in normal use, with a load between 11 and 13 before each run. The peak memory is stable under load, and the times are rough.

Each value is the median of 3 runs, with the range in parentheses. The time is the wall time, and the memory is the maximum resident set size from `/usr/bin/time -l`.

| Run | Base: memory | Final: memory | Base: time | Final: time |
|---|---|---|---|---|
| A sync of 4,369 files | 2,007 MB (1,979 to 2,024) | 646 MB (619 to 671) | 8.1 s | 4.0 s |
| A sync of 445 files | 918 MB (899 to 941) | 899 MB (889 to 936) | 3.2 s | 3.2 s |
| A full index | 631 MB (615 to 665) | 640 MB (620 to 657) | 3.5 s | 4.1 s |

- The sync of 4,369 files comes from a comment line at the end of 70 % of the Java files. The final binary stops it before the first parse, and prints `sync: 3311 of 4761 files to reparse, so a full index ran`. The report of the prototype has 698 MB for the rule alone.
- The sync of 445 files comes from a comment line at the end of `ColumnFamilyStore.java`. It stays a sync, and its memory does not change.
- The change does not touch the code of the full index, so the difference in its row is noise.
- Both syncs reparse the same number of files as in the report of the prototype. So #649 and #656 did not change the size of these two syncs.
- After the large sync of the final binary, the store has the same nodes, edges, files and excluded files as a fresh index of the same tree. The meta record differs only in the time of the sync and in the counter of commits, which `storetest.ExportNormalized` leaves out too.
- A second process ran `codegraph callers` again and again during one large sync. With the base binary, 1 of 8 calls failed with the store-locked error, and the slowest took 4.1 s. With the final binary, none of 21 failed, and the slowest took 0.9 s.

## Risks / Trade-offs

- [A full index needs more time than the sync that it replaces in a repository where a full index is slow] → The floor of 1,000 files keeps small repositories out. In codegraph-go, a sync of more than 1,000 of its 1,155 files gets slower. The operator accepted it (A4).
- [The limits come from three repositories] → They are two variables in one file, so a later change corrects them.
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
| A briefly locked store does not fail or hang a call | D3 |
| A worktree index with few changes is ready before the first request | D4, D5 |
| A worktree index with many changes is built in the background | D5 |

## Reuse

- The rule and its error, in `internal/indexer/synclimit.go` (new), follow `errStoreNeedsRebuild` and the case of the build constraint in `internal/indexer/sync.go`.
- The variables for the limits follow `batchCap` in `internal/indexer/claim.go`, and the tests replace them with `setHook` of `internal/indexer/pipeline_test.go`.
- `Stats.FullIndexLine` follows `Stats.WarningLines` in `internal/indexer/warnings.go`.
- The new reason of the worktree index follows `ReasonConstraint` in `internal/wtindex/wtindex.go`.
- The tests of the rule use `syncCase` of `internal/indexer/sync_cinclude_test.go`, which compares the store with a fresh index, and `TestSyncEqualsFreshIndex` of `internal/indexer/sync_property_test.go`.

## Invariants

- I1: After a sync, with or without a full index in its place, the store equals a fresh index of the tree. Route nodes and their edges are an exception for a sync that stays a sync, as in the requirement "An incremental sync gives the same graph as a fresh index". Enforced: `internal/indexer/sync.go`. Test: `TestSyncEqualsFreshIndex`, with limits that it draws.
- I2: A sync that stops because of the limits wrote nothing to the store. Enforced: `internal/indexer/sync.go`. Test: `TestSyncLimitWithMaxChanged`.

## Not covered

- The memory of a sync below the limits. In a repository where 1,000 files are less than 25 %, a sync of more than 1,000 files stays a sync. The largest one in the replay of Cassandra needed 840 MB with the collector target of the prototype, and needs more without it. Nobody measured that replay without the target. The stored indexes of #607 and #197 are the answer to it.
- The memory of a sync that passes the limits late. It is higher than that of a plain full index (D2).
- A reader that keeps the store open through each retry of the exchange. The large sync then fails with the store-locked error after the work of a full index, and the old graph stays. The daemon tries again up to 5 times and then waits for the next change. A sync in the process of that reader shares its handle and succeeds today. Each full index has this limit already.
- A file system that cannot exchange two directories in one step. Each full index of an existing store fails there today, also the one after an upgrade. A large sync now needs that exchange too, so it fails there, where the sync of today commits in place. The old graph stays, and the error names the exchange. Nobody tested which file systems this concerns.
- The disk space of a large sync. The full index needs space for a second store until the exchange.
- A bound in megabytes, on macOS or on Linux. Linux was not measured, and the change claims only its behavior there.
- A line about the full index for the worktree index. Its build in the background has its own two lines (D6).
- A line about a full index that ran for another reason, such as a new revision.
- A tree that changes between the stop of the sync and the start of the full index. The full index reads the tree again, so the store is right, but the two counts of the line can differ from the summary.
