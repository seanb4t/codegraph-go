---
name: sync-memory-limit
mode: short
status: adopted
recall: done
---
# Exploration: sync-memory-limit

## Problem

Question: How does `codegraph sync` keep its memory low when one sync must reparse a large part of a large repository?

Why: A sync holds the extraction results of every file that it reparses, the resolved graph and one write batch in memory until its one commit. In Apache Cassandra (4,761 files) a sync of 4,369 files needs 2,009 MB, and a full index of the same tree needs 648 MB. In a replay of 30 real commits, 8 syncs need more than 1 GB. The file watcher, the daemon and `serve` run a sync without a user who can stop it. A second process that asks `codegraph callers` during such a sync waits 3.8 s, and 1 or 2 of its calls fail with "store lock held".

If nothing is done: A branch switch, a rebase or a large merge in a large repository makes the indexer use 2 GB or more, and blocks queries for the time of the sync.

- K1: After each sync the store holds the nodes, the edges and the file records of a fresh index (`graph-index`, "An incremental sync gives the same graph as a fresh index").
- K2: The lines that `codegraph sync` prints on stdout, and the results of the MCP tools, are a compatibility surface.
- K3: The change adds no dependency and does not change the store format.
- K4: A user who sets `GOGC` decides the collector target. The change does not replace that value.

## Assumptions

| id | assumption | if false | status | evidence | memory |
|---|---|---|---|---|---|
| A1 | The memory of a sync grows with the number of files that it reparses, and a full index of a large repository needs less memory than a sync of most of its files | The rule moves work to a path that is no cheaper | tested | `SYNC-MEMORY-RESULTS-607.md` at commit `8b55e7bd` of the local branch `spike/607-sync-memory`: Cassandra 4,369 files, 2,009 MB as a sync and 698 MB with the rule; pebble 729 files, 563 MB and 255 MB | none: the report holds it |
| A2 | Below 1,000 files to reparse, a sync is cheaper in time than a full index | Small repositories get slower, as with the floor of 200 files | tested | Same report, replay of 30 commits: with a floor of 200, pebble 22.5 s to 28.9 s and codegraph-go 47.7 s to 58.4 s; with a floor of 1,000, no commit of the two switches (23.5 s and 54.4 s) | none: the report holds it |
| A3 | A full index that runs in place of a sync leaves the live store readable until it exchanges the stores | Queries fail during the full index | tested | Same report, queries beside a sync that became a full index: Cassandra median 323 ms, 0 failed, 3 rounds. `index-build`, "A failed full index leaves the previous store unchanged" | none: the report and the spec hold it |
| A4 | The limits of 25 % and 1,000 files fit repositories other than the three that were measured | A repository of another shape switches too early or too late; the limits are constants, so a later change corrects them | accepted | Three repositories only: Cassandra (Java), pebble (Go), codegraph-go (Go and a web UI). One known case on the wrong side: in codegraph-go (1,155 files) a full index needs 4.4 s and 561 MB, and a sync of 879 files 1.7 s and 451 MB, so a sync of more than 1,000 of its files gets slower with the rule. The operator accepted it on 2027-01-01, in the round of this exploration | none: the change and #651 hold it |
| A5 | A collector target of 25 % costs little time | An index and a sync get slower by an amount that users notice, or the performance gate fails | accepted | Memory: 11 to 32 % less in every run. Time: between 0 and 40 % more, measured at a machine load of 9 to 60, so it is not settled. The operator accepted it on 2027-01-01, in the round of this exploration, with the condition of C2: the first task of the change measures the time, and the work stops with a report if the gate fails | none: the change and #651 hold it |

## Choices

| id | question | answer | decided | hard | notice | shown |
|---|---|---|---|---|---|---|
| C1 | When does a sync become a full index? | When it must reparse more than 25 % of the files of the repository, and more than 1,000 files. The count includes the dependents that join the batch, so the check runs again each time that the batch grows. Such a sync writes nothing before it switches. When the caller set `Options.MaxChanged` and the repository has more files than that limit, the sync returns `*ErrTooManyChanges` and runs no full index, as a change of a build constraint does today | operator | no | yes | yes |
| C2 | Does the change lower the collector target? | Yes, to 25 % for the time of a full index or a sync, and only when `GOGC` is not set. The change keeps this part only if a measurement on a quiet machine, with the regression mode of `tools/bench/runner`, shows an acceptable cost in time | operator | no | yes |yes |
| C3 | How does a user see that a sync became a full index? | One line on stderr. The lines on stdout and the MCP results do not change | operator | no | yes |yes |
| C4 | Which issue does the change resolve? | A new issue for the memory of a large sync, #651. #607 is about the scans of the queries, and #197 about a sync that reads the whole store | operator | no | no |yes |
| C5 | What does the change leave out? | The stored reverse edge index and the name index (#607, #197), a sync that writes in parts, a soft memory limit (`GOMEMLIMIT`), and a setting for the limits | agent | no | no |yes |

## Triggers

| trigger | answer | reason |
|---|---|---|
| stores | no | The change stores nothing new. The store format and the keys stay as they are (K3) |
| adds | yes | |
| hard | no | The limits and the collector target are constants with no stored state, and no output shape changes (C3) |
| visible | yes | |
| breaks | yes | |

## Prior art

| id | problem | verdict | queries | sources | reason |
|---|---|---|---|---|---|
| P1 | Trade processor time for a smaller heap during one phase of a Go program | borrow | go garbage collector GOGC memory trade-off; go soft memory limit thrashing | https://go.dev/doc/gc-guide | The guide says that GOGC picks a point in the trade of collector time and memory, that `debug.SetGCPercent` sets it in a program, and that a memory limit near the live heap makes a program thrash. The measurements agree: a limit of 600 MiB made the large sync take 21.8 s |
| P2 | Stop an incremental update that is too large and build from nothing | build | none: the repository has the pattern | none | `Sync` runs the full index when `syncIncremental` returns `errStoreNeedsRebuild` (`internal/indexer/sync.go`), and `Options.MaxChanged` stops a sync above a count of changed files (`internal/indexer/pipeline.go`). The change adds one more cause to the first |

## Walkthrough

- A user works in a repository of 4,761 files and switches to a branch that differs in 3,000 files.
- The file watcher starts a sync. The sync finds 3,000 changed files. That is more than 25 % of the files and more than 1,000, so it writes nothing and runs the full index.
- The full index builds a second store beside the live one. An agent that calls `codegraph callers` in this time gets the answers of the old store, with no "store lock held".
- The full index exchanges the stores. The user who ran `codegraph sync` by hand sees on stderr:
  `sync: 3000 of 4761 files to reparse, so a full index ran`
  and on stdout the two lines of today, with `reparsed=4761`.
- The next edit of one file is a sync as before.
- In a repository of 800 files the same branch switch stays a sync, because it reparses fewer than 1,000 files.

## Risks

| id | risk | outcome | evidence |
|---|---|---|---|
| R1 | The collector target makes the full index slower, and the regression gate of `tools/bench/runner` fails | accepted | The operator accepted it on 2027-01-01 with the condition of C2: the first task of the change runs the regression mode of `tools/bench/runner`, and the work stops with a report if the gate fails |
| R2 | The collector target is a setting of the whole process. In the daemon and in `serve`, a query that runs during a sync gets it too | accepted | The operator accepted it on 2027-01-01, in the round of this exploration |
| R3 | A sync that passes the limit late has done work that is lost. One Cassandra commit needed 697 MB that way, and a plain full index needs 443 MB | accepted | The operator accepted it on 2027-01-01. The first check runs before a file is parsed, so only a sync that grows through its dependents loses work |
| R4 | A repository so large that 1,000 files are less than 25 % of it keeps a costly sync. The largest sync that stays a sync is 840 MB in Cassandra | accepted | The operator accepted it on 2027-01-01. The stored indexes of #607 and #197 are the answer to it, and C5 leaves them out |
| R5 | A caller that sets `Options.MaxChanged` expects `*ErrTooManyChanges` and gets a full index | designed-out | C1 now returns `*ErrTooManyChanges` there. `syncIncremental` in `internal/indexer/sync.go` does the same for a changed build constraint (`Constraint: true`). The prototype does not have this yet |

## Attack

| check | looked at | found |
|---|---|---|
| premise | C1 to C5, A1 to A5, `internal/indexer/sync.go` (`Sync`, `syncIncremental`), `internal/wtindex/wtindex.go` | O1 |
| old-data | Triggers `stores`, K3. The change reads an existing store as before and writes no new key | none |
| evidence | A1 to A3 against the tables of `SYNC-MEMORY-RESULTS-607.md`. No row says that the operator said something: each choice is `agent` | none |
| cells | C1 to C5. C3 prints on stderr, which K2 does not name. The limits of C1 and the target of C2 are constants | none |
| undecided | Walkthrough, R1 to R5, Not yet specified. The log line of the daemon and of `serve` is listed there | none |
| unasked | Problem against C2. The collector target also applies to `codegraph index`. A sync that switched runs that code, and the 442 MB of A1 need it | none |
| prior-art | P1 and the opened guide; P2 and `internal/indexer/sync.go`, `internal/indexer/pipeline.go` | none |
| contradiction | K1 to K4 against C1 to C5, R3 against C1 | none |

## Objections

| id | against | claim | answer | evidence | shown |
|---|---|---|---|---|---|
| O1 | C1 | A caller that limits a sync with `Options.MaxChanged`, such as the foreground sync of a worktree index (limit 50), gets a full index when dependents push the batch over the limits of C1. The caller asked for a bounded sync | fixed | C1 and R5. `syncIncremental` already returns `*ErrTooManyChanges` in place of a rebuild when a build constraint changes and the repository has more files than `MaxChanged` | yes |

## Not yet specified

- The time that the collector target costs, from a run on a quiet machine (A5, R1).
- Where the two reports of the prototype stay. The branch `spike/607-sync-memory` is local.
- The exact text of the line on stderr, and whether `serve` and the daemon log it.
- Whether the check uses the count of files or their size in bytes. The prototype counts files.
- Linux was not measured.
