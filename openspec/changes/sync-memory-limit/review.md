---
verdict: approve-with-notes
phase: plan
reviewed_at: 2027-01-01T20:42:02+00:00
head: 8ec9d290b3d9344e4338f10f876e8d2064494044
round: 1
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
| R-1 | plan-edges | should-fix | in-change | No planned test sets Options.MaxChanged and passes the limits in a wave. The three checks of D2 are three code sites, and the MaxChanged cases reach only the changed files and the dependents of the first batch. A third site that returns the error of D3 and ignores MaxChanged passes each planned test, and a worktree sync with a limit of 50 then runs a full index in the foreground. | design.md > D4: A caller with a limit gets `*ErrTooManyChanges` — "When the rule is true, `opts.MaxChanged` is above 0 and the repository has more files than `opts.MaxChanged`" | In task 2.3, add to `TestSyncLimitWithMaxChanged` (`internal/indexer/synclimit_test.go`) a case where the first batch is below the lowered limits and a wave passes them, with MaxChanged set below the file count. Expect `*ErrTooManyChanges` with Reparse true and both counts, no full index, and the same nodes, edges, file records and metadata record as before. Reuse the tree of the wave case of task 2.1. |  |  | wrong-behaviour |
| R-2 | plan-edges | should-fix | in-change | No planned test has a repository with exactly as many source files as Options.MaxChanged. D4 decides that equality gives the full index, but the planned case follows the scenario with a limit of 5,000 and 4,000 files, which is well inside the range. A comparison with `>=` in place of `>` passes each planned test. | design.md > D4: A caller with a limit gets `*ErrTooManyChanges` — "A caller whose limit is at or above the number of source files accepted a sync of each file, so it gets the full index." | In task 2.3, run the third case of `TestSyncLimitWithMaxChanged` with MaxChanged equal to the number of source files (full index), and once more with MaxChanged one lower and no more changed files than that (`*ErrTooManyChanges` with Reparse true). The constraint case in `internal/indexer/sync_gobuild_test.go` tests both sides the same way. |  |  | false-test |
| R-3 | plan-edges | should-fix | in-change | The scenario 'Another reason for a full index' is proved only with a stub. `TestSyncReportsAFullIndex` replaces runSync, so its case for another reason returns a Stats that the test itself filled with nil. No task asserts that a real Sync leaves TooLargeForSync nil after it rebuilt an older store or followed a changed build constraint. An implementation that sets the field on each fallback prints the line for an upgrade and passes each planned test. | specs/graph-index/spec.md > Scenario: Another reason for a full index — "a sync runs a full index because an older indexer wrote the store, or because a build constraint changed" | In task 2.1, add two real syncs that expect TooLargeForSync to be nil: one of a store with a lower revision, as `TestSyncRebuildsAnOlderStore` in `internal/indexer/revision_test.go` makes it, and one after a changed build constraint, as in `internal/indexer/sync_gobuild_test.go`. Put them in `internal/indexer/synclimit_test.go` under the name `TestSyncAboveTheLimits...`, so that the command of the task runs them. |  |  | false-test |
| R-4 | plan-fit | should-fix | in-change | D4 writes the caller-limit rule (MaxChanged above 0 and below the file count, so refuse the full index) a second time beside the build-constraint case, and names no shared function for it. | internal/indexer/sync.go:531 — "case opts.MaxChanged > 0 && len(files) > opts.MaxChanged:" | Name in D4 and in task 2.3 one helper in synclimit.go that takes the options and the file count and returns either the given *ErrTooManyChanges or the rebuild error. Call it from the build-constraint case and from the three checks of D2. |  | severity? suggestion 0.79 | drift |
| R-5 | plan-approach | suggestion | in-change | Invariant I1 says that the store equals a fresh index after every sync, but an incremental sync detects no routes, so route nodes and their edges can differ. | design.md > Invariants — "After a sync, with or without a full index in its place, the store equals a fresh index of the tree." | Add to I1 the exception of the existing requirement: route nodes and their edges, for a sync that stays a sync. |  | severity? should-fix 0.60 |  |
| R-6 | plan-approach | suggestion | in-change | The operator asked that a failed gate records its numbers in the pull request, but D8 and task 1.2 write them only into design.md, and give no reason. | clarify.md > Q2: What happens if the gate fails? — "records the numbers in the pull request, and goes on with the rule for large syncs" | Say in task 1.2 that the numbers of a failed gate also go into the pull request, as task 5.4 says for the ubuntu-latest run. |  | severity? should-fix 0.80 |  |
| R-7 | plan-edges | suggestion | in-change | A reader that keeps the store open longer than the lock retry of 5 s makes the exchange of the full index fail. Today a large sync in the same process as that reader commits through the shared handle and succeeds. With the change it returns ErrStoreLocked after the work of a full index, and the daemon repeats that up to 5 times before it gives up until the next event. D3 names only the writer lock between the two steps, and `## Not covered` does not name this input. | internal/graphstore/locks.go:106 — "// that stays past the bounded retry gives ErrStoreLocked. ReplaceStore" | Add an item to `## Not covered` of `design.md`: a reader that holds the store through the exchange makes the large sync fail with the store-locked error, the old graph stays, and the daemon tries again a bounded number of times. |  |  |  |
| R-8 | plan-edges | suggestion | in-change | The requirement that a tool call does not wait for the sync of its own server has an exception only for a rebuilt store of an earlier release. With the change, a watcher sync above the limits exchanges a store of the current release, so a call that opens the store at that moment gets the bounded retry too. No delta spec and no item of `## Not covered` says so. | openspec/specs/mcp-server/spec.md:394 — "The same bounded retry applies while a sync puts a rebuilt store of an earlier release in place" | Add the requirement 'A briefly locked store does not fail or hang a call' to the MODIFIED requirements of `specs/mcp-server/spec.md`, with the exception for each sync that puts a rebuilt store in place. If the operator does not want that, list the moment of the exchange under `## Not covered`. |  | severity? should-fix 0.74 |  |

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | 8ec9d290b3d9344e4338f10f876e8d2064494044 | 35b8fbf48cbdc7fda4f65112cef4a36fd165516ed806e1bb95461684d9e63f49 | 5d1cfad5578e | approve-with-notes | 8 | 0 | 0 | 0 |  |

## Judge

judge: 16 questions, 0.001 USD

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.

## Verification runs

None.

## Dropped

None.

## Lens notes

- plan-approach: The goal also names #651 as the issue and puts the stored indexes of #607 and #197 out of scope. That part asks for no behaviour, so the intent map has no entry for it. The Out of scope section of proposal.md carries it.
- plan-approach: If the gate of D8 fails, the large sync needs about 698 MB, which is above the 648 MB limit of task 5.2. Task 5.2 then always brings the numbers to the operator, although Q2 of clarify.md already settled that case.
- plan-approach: The regression job of bench.yml fails before it measures when the committed baseline is older than 90 days. BASELINE.md dates the last rebless 2026-11-11, so task 5.4 gives numbers only until about 2027-02-09 unless the baseline is recorded again.
- plan-approach: The Impact section of proposal.md names one new file for the rule and the collector target. The design and the tasks use two, internal/indexer/synclimit.go and internal/indexer/gctarget.go.
- plan-approach: The numbers of proposal.md and design.md were compared with SYNC-MEMORY-RESULTS-607.md in the local worktree spike-607-reverse-index, and they agree. The commit of that copy was not checked. The time of the GOMEMLIMIT run is not in that report.
- plan-edges: I1: After a sync, with or without a full index in its place, the store equals a fresh index \| enforced at internal/indexer/sync.go (the full index of run) \| boundary test TestSyncEqualsFreshIndex with drawn limits, and the syncCase cases of TestSyncAboveTheLimits
- plan-edges: I2: A sync that stops because of the limits wrote nothing \| enforced at internal/indexer/sync.go (w.Close before each return, one commit at the end) \| boundary test TestSyncLimitWithMaxChanged for the first batch and TestSyncAboveTheLimitsFails; none for a wave with MaxChanged (ped-1)
- plan-edges: I3: With no active run the collector target is the value from before the first run \| enforced at internal/indexer/gctarget.go (planned) \| boundary test TestGCTargetOfOverlappingRuns, with a restore that runs two times
- plan-edges: I4: A GOGC of the user is never replaced \| enforced at internal/indexer/gctarget.go (planned) \| boundary test TestGCTargetKeepsGOGC with 200, off and the empty value. The Go runtime reads GOGC at the start of the process only, so the test must also set the target itself
- plan-edges: I5: The rule is true only above both limits \| enforced at tooLargeForSync (planned) \| boundary test TestTooLargeForSync: 1,001 of 4,000, 1,000 of 1,200, 1,001 of 4,004 and 0 of 0 hold both sides of both limits
- plan-edges: I6: A caller with MaxChanged below the file count never gets a full index from the size \| enforced at syncIncremental (planned, three places) \| boundary test TestSyncLimitWithMaxChanged, without the equality (ped-2) and without a wave (ped-1)
- plan-edges: I7: TooLargeForSync is nil for each run that did not switch because of the limits or that failed \| enforced at Sync (planned) \| boundary test TestSyncAboveTheLimitsFails for the failure, none for another reason (ped-3)
- plan-edges: I8: The count of a build with ReasonTooManyToReparse is above SeededFraction (25 % against 15 %), so Finish starts no second sync \| enforced at none, because two constants in two packages hold it \| boundary test TestPrepareTooManyToReparse. A break costs time only: the second sync has no MaxChanged and becomes a full index itself
- plan-edges: Task 3.2 cannot replace syncIndex from internal/cli, but Reason, Changed and Total of wtindex.Build are exported, so the case can set them on the pending build of pendingWorktreeBuild.
- plan-edges: No planned test is out of scope, and no enforcement point of the change exists as a script, so nothing was run.
- plan-fit: The other rows of ## Reuse hold: batchCap and setHook, Stats.WarningLines, ReasonConstraint, syncCase and the flags of tools/bench/runner are the closest patterns, and no GC-target helper exists in the repository for gctarget.go.
- plan-fit: openspec/config.yaml has no library-preference rows of its own, so only the generic rows of the fit rulebook were applied.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D4: A caller with a limit gets `*ErrTooManyChanges`"],"When the rule is true, `opts.MaxChanged` is above 0 and the repository has more files than `opts.MaxChanged`"] |  |  |  |  |  | No planned test sets Options.MaxChanged and passes the limits in a wave. The three checks of D2 are three code sites, and the MaxChanged cases reach only the changed files and the dependents of the first batch. A third site that returns the error of D3 and ignores MaxChanged passes each planned test, and a worktree sync with a limit of 50 then runs a full index in the foreground. |
| R-2 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["design.md","D4: A caller with a limit gets `*ErrTooManyChanges`"],"A caller whose limit is at or above the number of source files accepted a sync of each file, so it gets the full index."] |  |  |  |  |  | No planned test has a repository with exactly as many source files as Options.MaxChanged. D4 decides that equality gives the full index, but the planned case follows the scenario with a limit of 5,000 and 4,000 files, which is well inside the range. A comparison with `>=` in place of `>` passes each planned test. |
| R-3 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/graph-index/spec.md","Scenario: Another reason for a full index"],"a sync runs a full index because an older indexer wrote the store, or because a build constraint changed"] |  |  |  |  |  | The scenario 'Another reason for a full index' is proved only with a stub. `TestSyncReportsAFullIndex` replaces runSync, so its case for another reason returns a Stats that the test itself filled with nil. No task asserts that a real Sync leaves TooLargeForSync nil after it rebuilt an older store or followed a changed build constraint. An implementation that sets the field on each fallback prints the line for an upgrade and passes each planned test. |
| R-4 | 1 | 1 | should-fix | in-change | drift | ["path","internal/indexer/sync.go",531] |  |  |  |  | severity? suggestion 0.79 | D4 writes the caller-limit rule (MaxChanged above 0 and below the file count, so refuse the full index) a second time beside the build-constraint case, and names no shared function for it. |
| R-5 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Invariants"],"After a sync, with or without a full index in its place, the store equals a fresh index of the tree."] |  |  |  |  | severity? should-fix 0.60 | Invariant I1 says that the store equals a fresh index after every sync, but an incremental sync detects no routes, so route nodes and their edges can differ. |
| R-6 | 1 | 1 | suggestion | in-change |  | ["artifact",["clarify.md","Q2: What happens if the gate fails?"],"records the numbers in the pull request, and goes on with the rule for large syncs"] |  |  |  |  | severity? should-fix 0.80 | The operator asked that a failed gate records its numbers in the pull request, but D8 and task 1.2 write them only into design.md, and give no reason. |
| R-7 | 1 | 1 | suggestion | in-change |  | ["path","internal/graphstore/locks.go",106] |  |  |  |  |  | A reader that keeps the store open longer than the lock retry of 5 s makes the exchange of the full index fail. Today a large sync in the same process as that reader commits through the shared handle and succeeds. With the change it returns ErrStoreLocked after the work of a full index, and the daemon repeats that up to 5 times before it gives up until the next event. D3 names only the writer lock between the two steps, and `## Not covered` does not name this input. |
| R-8 | 1 | 1 | suggestion | in-change |  | ["path","openspec/specs/mcp-server/spec.md",394] |  |  |  |  | severity? should-fix 0.74 | The requirement that a tool call does not wait for the sync of its own server has an exception only for a rebuilt store of an earlier release. With the change, a watcher sync above the limits exchanges a store of the current release, so a call that opens the store at that moment gets the bounded retry too. No delta spec and no item of `## Not covered` says so. |

## Reviewed files

| path | content | patch |
|---|---|---|
| openspec/changes/sync-memory-limit/.openspec.yaml | 5a0870946cba75b9d7a77cc5e79ba1fa182dc6a1 |  |
| openspec/changes/sync-memory-limit/clarify.md | a8499829814aebd52e44412e804818768c5fc793 |  |
| openspec/changes/sync-memory-limit/design.md | fa846b372a82de470754824ba431199264a49d0e |  |
| openspec/changes/sync-memory-limit/explore.md | de7301b26275aa5dbf488d65534abf5cf037fc61 |  |
| openspec/changes/sync-memory-limit/proposal.md | 11e25f82e77eeccc26c3a3b59c24358196b5c248 |  |
| openspec/changes/sync-memory-limit/specs/graph-index/spec.md | 8f459761192f8715afcf47111521c02546df0217 |  |
| openspec/changes/sync-memory-limit/specs/index-build/spec.md | 424dc74212271152ff33b2ca4dae715aa212fc60 |  |
| openspec/changes/sync-memory-limit/specs/mcp-server/spec.md | 784a1f6783edb5e3f9790e42c441f8a22f094e12 |  |
| openspec/changes/sync-memory-limit/tasks.md | sha256:e4d4035a676cd6d0a7237ad6cf737eee32e28977c08b9a15323a654cfbee9bc5 |  |
