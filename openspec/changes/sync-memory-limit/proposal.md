# Proposal: limit the memory of a large sync

Issue: #651

## Why

A sync holds the extraction results of each file that it reparses, the resolved graph and one write batch in memory until its one commit. Its memory therefore grows with the number of files that it reparses. A full index does not have this cost, because it writes in bounded batches.

A throwaway prototype measured both on macOS. `explore.md` holds the choices, the limits that the operator accepted and the points that are still open.

| | Today | With this change |
|---|---|---|
| Cassandra (4,761 files), a sync of 4,369 files | 2,009 MB | 442 MB |
| Cassandra, the largest sync in a replay of 30 commits | 2,084 MB | 840 MB |
| Cassandra, syncs over 1 GB in that replay | 8 | 0 |
| Cassandra, `codegraph callers` from a second process during the large sync | 3,757 ms, 1 or 2 calls fail | 323 ms, none fails |

A full index of Cassandra needs 648 MB today. After each of the 90 replayed commits (30 in each of Cassandra, pebble and codegraph-go), the store was equal to a fresh index, with and without the change.

## What Changes

- A sync that must reparse more than 25 % of the files of the repository, and more than 1,000 files, writes nothing and runs the full index. The count includes the dependents that join the batch, so the sync checks it again each time that the batch grows.
- When the caller set a limit on the changed files (`Options.MaxChanged`) and the repository has more files than that limit, such a sync returns `*ErrTooManyChanges` and runs no full index. A sync does the same today for a changed build constraint. The prototype does not have this rule.
- A worktree index whose foreground sync gets that error is built in the background, and the line on stderr for the start of the build gives the reason.
- A sync that became a full index says so in one line: on stderr of `codegraph sync` and of the startup sync of `serve`, and in the log of the daemon and of the watcher. `codegraph sync --quiet` does not print it. The lines on stdout and the results of the MCP tools do not change.
- A full index and a sync hold the target of the garbage collector at 25 %, and set it back when they end. A `GOGC` that the user set stays as it is. This part stays in the change only if the regression mode of `tools/bench/runner` passes with it on a quiet Mac, against a baseline of the base commit from the same Mac. The first task group measures that. If the gate fails, the target and its two requirements go out of the change, and the work goes on with the rest. A run on `ubuntu-latest` is reported and decides nothing.

Out of scope:

- The stored reverse edge index and the name index (#607, #197).
- A sync that writes in parts.
- A soft memory limit (`GOMEMLIMIT`). In the prototype, a limit of 600 MiB made the large sync take 21.8 s in place of 7.4 s.
- A setting for the two limits.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `graph-index`: new requirements for the sync that runs a full index above the two limits, for the caller that limits the changed files, and for the line that names the full index.
- `index-build`: new requirements for the collector target during a full index and a sync, and for a `GOGC` of the user, if that part stays in the change.
- `mcp-server`: a worktree index with few changes is built in the background when its sync needs a full index. A tool call can retry for a bounded time while any sync that ran a full index puts the new store in place. Today the text allows this only for a store of an earlier release.

## Impact

- `internal/indexer`: `Sync` and `syncIncremental` in `sync.go`, `Run` in `pipeline.go`, and two new files, one for the rule and one for the collector target. The prototype changed these files in 2 commits, and it is a guide and no base: it lacks the rule for `Options.MaxChanged` and the line on stderr, and its floor is 200 files.
- `internal/cli` and `internal/daemon`: the line about the full index.
- `internal/wtindex`: one more reason for a build in the background.
- The daemon, the file watcher, `serve` and the worktree index call the same `Sync`, so they get the rule. The collector target is a setting of the whole process, so a query that runs in the daemon or in `serve` during a sync gets it too.
- A sync above the limits takes the time of a full index. In codegraph-go (1,155 files) a full index needs 4.4 s, and a sync of 879 files 1.7 s, so a sync of more than 1,000 of its files gets slower.
- The sources of the indexer change, so the revision of the indexer goes up (`graph-index`, "The revision grows with each change of the indexer"). Each store is then rebuilt one time after an upgrade, although the graph does not change.
- Linux was not measured. The behavior is the same on macOS and Linux, and the numbers of this proposal are for one Mac.
- No new dependency, and no change of the store format.
- The prototype and its two reports, `SYNC-MEMORY-PLAN-607.md` and `SYNC-MEMORY-RESULTS-607.md`, are on the local branch `spike/607-sync-memory` at commit `8b55e7bd`. #651 repeats the numbers that matter.
