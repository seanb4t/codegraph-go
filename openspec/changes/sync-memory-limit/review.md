---
verdict: approve
phase: plan
reviewed_at: 2027-01-01T20:43:09+00:00
head: a39e302487365a0d41a51007e0dda43748faf116
round: 2
next_id: 9
lenses:
  spec-lint: ok
  plan-approach: ok
  plan-fit: ok
  plan-edges: ok
  verify: not-applicable
  second-opinion: not-applicable
---
# Review

## Questions

None.

## Intent

| item | source | requirements |
|---|---|---|
| "feat: a large sync needs up to 2 GB of memory" (the title of #651) | goal | A sync of a large part of a large repository runs a full index; A full index and a sync run with a low collector target |
| If a sync must reparse more than 25 % of the files and more than 1,000 files, it becomes a full index. | goal | A sync of a large part of a large repository runs a full index |
| If the regression mode of `tools/bench/runner` passes on a quiet machine, the collector target of 25 % stays in the change. If it fails, the target goes out. That is the first task of the implementation. | goal | A full index and a sync run with a low collector target; The collector target of the user stays |
| One line on stderr says that a sync became a full index. Stdout and the MCP results do not change. | goal | A sync says that it became a full index |
| If a caller sets `Options.MaxChanged` and the repository has more files than that limit, the caller must get `*ErrTooManyChanges` and no full index. | goal | A caller that limits a sync gets no full index from its size |
| The collector target applies to the whole process, so a query in the daemon or in `serve` during a sync gets it too. Say how overlapping syncs and indexes set it and put it back. | goal | A full index and a sync run with a low collector target |
| A sync that must reparse more than 25 % of the files of the repository, and more than 1,000 files, writes nothing and runs the full index. The count includes the dependents that join the batch, so the sync checks it again each time that the batch grows. | what-changes | A sync of a large part of a large repository runs a full index |
| When the caller set a limit on the changed files (`Options.MaxChanged`) and the repository has more files than that limit, such a sync returns `*ErrTooManyChanges` and runs no full index. A sync does the same today for a changed build constraint. The prototype does not have this rule. | what-changes | A caller that limits a sync gets no full index from its size |
| A worktree index whose foreground sync gets that error is built in the background, and the line on stderr for the start of the build gives the reason. | what-changes | A worktree index with many changes is built in the background; A worktree index with few changes is ready before the first request |
| A sync that became a full index says so in one line: on stderr of `codegraph sync` and of the startup sync of `serve`, and in the log of the daemon and of the watcher. `codegraph sync --quiet` does not print it. The lines on stdout and the results of the MCP tools do not change. | what-changes | A sync says that it became a full index |
| A full index and a sync hold the target of the garbage collector at 25 %, and set it back when they end. A `GOGC` that the user set stays as it is. This part stays in the change only if the regression mode of `tools/bench/runner` passes with it on a quiet Mac, against a baseline of the base commit from the same Mac. The first task group measures that. If the gate fails, the target and its two requirements go out of the change, and the work goes on with the rest. A run on `ubuntu-latest` is reported and decides nothing. | what-changes | A full index and a sync run with a low collector target; The collector target of the user stays |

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

## Judge

judge: 0 questions, 0.000 USD

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.

## Verification runs

None.

## Dropped

None.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D4: A caller with a limit gets `*ErrTooManyChanges`"],"When the rule is true, `opts.MaxChanged` is above 0 and the repository has more files than `opts.MaxChanged`"] | fixed | a39e302487365a0d41a51007e0dda43748faf116 | 1 |  |  | No planned test sets Options.MaxChanged and passes the limits in a wave. The three checks of D2 are three code sites, and the MaxChanged cases reach only the changed files and the dependents of the first batch. A third site that returns the error of D3 and ignores MaxChanged passes each planned test, and a worktree sync with a limit of 50 then runs a full index in the foreground. |
| R-2 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["design.md","D4: A caller with a limit gets `*ErrTooManyChanges`"],"A caller whose limit is at or above the number of source files accepted a sync of each file, so it gets the full index."] | fixed | a39e302487365a0d41a51007e0dda43748faf116 | 1 |  |  | No planned test has a repository with exactly as many source files as Options.MaxChanged. D4 decides that equality gives the full index, but the planned case follows the scenario with a limit of 5,000 and 4,000 files, which is well inside the range. A comparison with `>=` in place of `>` passes each planned test. |
| R-3 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/graph-index/spec.md","Scenario: Another reason for a full index"],"a sync runs a full index because an older indexer wrote the store, or because a build constraint changed"] | fixed | a39e302487365a0d41a51007e0dda43748faf116 | 1 |  |  | The scenario 'Another reason for a full index' is proved only with a stub. `TestSyncReportsAFullIndex` replaces runSync, so its case for another reason returns a Stats that the test itself filled with nil. No task asserts that a real Sync leaves TooLargeForSync nil after it rebuilt an older store or followed a changed build constraint. An implementation that sets the field on each fallback prints the line for an upgrade and passes each planned test. |
| R-4 | 1 | 1 | should-fix | in-change | drift | ["path","internal/indexer/sync.go",531] | fixed | a39e302487365a0d41a51007e0dda43748faf116 | 1 |  | severity? suggestion 0.79 | D4 writes the caller-limit rule (MaxChanged above 0 and below the file count, so refuse the full index) a second time beside the build-constraint case, and names no shared function for it. |
| R-5 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Invariants"],"After a sync, with or without a full index in its place, the store equals a fresh index of the tree."] | fixed | a39e302487365a0d41a51007e0dda43748faf116 | 1 |  | severity? should-fix 0.60 | Invariant I1 says that the store equals a fresh index after every sync, but an incremental sync detects no routes, so route nodes and their edges can differ. |
| R-6 | 1 | 1 | suggestion | in-change |  | ["artifact",["clarify.md","Q2: What happens if the gate fails?"],"records the numbers in the pull request, and goes on with the rule for large syncs"] | fixed | a39e302487365a0d41a51007e0dda43748faf116 | 1 |  | severity? should-fix 0.80 | The operator asked that a failed gate records its numbers in the pull request, but D8 and task 1.2 write them only into design.md, and give no reason. |
| R-7 | 1 | 1 | suggestion | in-change |  | ["path","internal/graphstore/locks.go",106] | fixed | a39e302487365a0d41a51007e0dda43748faf116 | 1 |  |  | A reader that keeps the store open longer than the lock retry of 5 s makes the exchange of the full index fail. Today a large sync in the same process as that reader commits through the shared handle and succeeds. With the change it returns ErrStoreLocked after the work of a full index, and the daemon repeats that up to 5 times before it gives up until the next event. D3 names only the writer lock between the two steps, and `## Not covered` does not name this input. |
| R-8 | 1 | 1 | suggestion | in-change |  | ["path","openspec/specs/mcp-server/spec.md",394] | fixed | a39e302487365a0d41a51007e0dda43748faf116 | 1 |  | severity? should-fix 0.74 | The requirement that a tool call does not wait for the sync of its own server has an exception only for a rebuilt store of an earlier release. With the change, a watcher sync above the limits exchanges a store of the current release, so a call that opens the store at that moment gets the bounded retry too. No delta spec and no item of `## Not covered` says so. |

## Reviewed files

| path | content | patch |
|---|---|---|
| openspec/changes/sync-memory-limit/.openspec.yaml | 5a0870946cba75b9d7a77cc5e79ba1fa182dc6a1 |  |
| openspec/changes/sync-memory-limit/clarify.md | a8499829814aebd52e44412e804818768c5fc793 |  |
| openspec/changes/sync-memory-limit/design.md | b2c423c1ef7325e503a34d87a3d98887892c15cf |  |
| openspec/changes/sync-memory-limit/explore.md | de7301b26275aa5dbf488d65534abf5cf037fc61 |  |
| openspec/changes/sync-memory-limit/proposal.md | a6c9398a4945e603f378c639ceb1f4c55183672a |  |
| openspec/changes/sync-memory-limit/specs/graph-index/spec.md | 2f3c8440d9828e476b1221699239064fd3dec451 |  |
| openspec/changes/sync-memory-limit/specs/index-build/spec.md | 424dc74212271152ff33b2ca4dae715aa212fc60 |  |
| openspec/changes/sync-memory-limit/specs/mcp-server/spec.md | 6d9b61244e43ce8d099c25857e9da79ec167f008 |  |
| openspec/changes/sync-memory-limit/tasks.md | sha256:606d03197e042461a8db7455124e1e631c52a7ef844e1fafb5584d0595247995 |  |
