---
name: extractor-revision-rebuild
mode: short
status: adopted
recall: done
---
# Exploration: extractor-revision-rebuild

## Problem

Question: How does a store learn that an older extractor or resolver wrote it, so that the next sync rebuilds it once?

Why: A fix of an extractor or of the resolver changes the nodes and edges of files that did not change. A sync reparses only changed files, so an existing index keeps the old graph for the rest. Issue #475 renames the methods of generic Go types (`Put` becomes `Gen.Put`) and adds call edges. Issues #476 and #477 add call edges in the same way. A user of an existing index then sees a graph that mixes the old and the new shape.

If nothing is done: Each fix needs one more boolean in `schema.Meta` and one more spec requirement, or users must run `codegraph index` by hand after an upgrade. The fixes of #475, #476 and #477 added no boolean, so their new edges reach an existing index only by hand.

Issue: #492. The operator split this work out of #475.

- K1: A writer of Meta builds a fresh Meta, so each writer must stamp the mark (`stampCapabilities`, `internal/indexer/resolve.go`).
- K2: A field number of `schema.Meta` is spent after a release (`internal/schema/graph.proto`, additive-only rule D-02a).
- K3: The eight existing boolean flags and their two spec requirements keep their behavior.

## Assumptions

| id | assumption | if false | status | evidence | memory |
|---|---|---|---|---|---|
| A1 | Each writer of Meta in the indexer calls `stampCapabilities`, so one new line there stamps every store | A writer drops the number, and the next sync rebuilds again | tested | `rg 'stampCapabilities\(' internal`: `fullindex.go:611`, `sync.go:233`, `sync.go:781`, one before each `PutMeta` of the indexer (`fullindex.go:621`, `sync.go:251`, `sync.go:797`). `graphstore/export.go:215` writes the Meta of an export as it is | none: a fact of the code |
| A2 | A store with no number reads as 0, so every store from before this change rebuilds one time | Old stores keep the old graph | tested | proto3 gives 0 for an absent `uint32`. `needsFileIndexBackfill` (`sync.go:1071`) already rebuilds on an absent boolean in the same way | none: a fact of the code |
| A3 | A pull request whose committed number is stale cannot merge | Existing indexes keep the old graph, with no error | tested | `.github/workflows/ci.yml`: the job `test (go)` runs the drift guards `proto:drift`, `docs:cli:drift` and `licenses:drift`, and the job `test` needs `go`. `gh api repos/{owner}/{repo}/rulesets/20157557` lists `test` as a required check of `protect-main`. The new drift step goes into the same job | none: a fact of the code |
| A4 | A full rebuild at the first sync after an upgrade is acceptable to users | Users with large repositories wait at that sync | accepted | The operator chose the rebuild trigger over a release note in the plan review. The eight flags already rebuild in this way, most recently `has_c_prototypes` | none: the OpenSpec change records it |

## Choices

| id | question | answer | decided | hard | notice | shown |
|---|---|---|---|---|---|---|
| C1 | How does a store show that it is stale? | One number in Meta, `extractor_revision`. The binary holds the current number. A sync rebuilds the store one time when the number of the store is lower. | operator | no | yes | yes |
| C2 | What does a sync do when the number of the store is higher than the number of the binary? | It refuses: `codegraph sync` fails with a message. The check for a higher number comes before the check of the eight booleans. | operator | no | yes | yes |
| C3 | What makes sure that a developer raises the number? | Nobody raises it by hand. A generator hashes the indexer sources without comments and the versions of the tree-sitter modules, and raises the number by one when the hash differs from the committed one. A drift step in the job `test (go)` fails when the committed number is stale. Renovate runs the generator on a grammar update. | operator | no | yes | yes |
| C4 | What happens to the eight boolean flags? | They stay as they are. No store changes its behavior because of them. | agent | no | no | no |
| C5 | Does `codegraph status` show the number? | Yes. | operator | no | yes | yes |
| C6 | What is the first number? | 1. An absent number reads as 0, so each existing store rebuilds one time. | agent | no | no | no |
| C7 | What does the number cover? | Each change of what the indexer writes for unchanged source: the extractors and pass 2. The name stays `extractor_revision`. | agent | no | no | no |
| C8 | What is the way out when a sync refuses? | The message names two exits: upgrade codegraph, or run `codegraph index` to rebuild the store with this version. `codegraph index` always works. Queries keep working. The daemon and the MCP server log the refusal and keep serving reads. | operator | no | yes | yes |
| C9 | What form does the generator have? | A Go program `tools/indexrev` with the tasks `indexer:revision` (write) and `indexer:revision:drift` (check), as `tools/clidoc` has `docs:cli` and `docs:cli:drift`. No `//go:generate` line: the repository has none, and its generators run through the Taskfile. The generator reads only the committed file and never git. The number only needs to grow, so more than one step on a branch is correct. | agent | no | yes | yes |
| C10 | What goes into the hash? | Each Go file under `internal/indexer` that is not a test file and not under a `testdata` directory, printed without comments except `//go:` lines, with its path. Also each `require` line of `go.mod` whose module path holds `tree-sitter`. | agent | no | no | no |
| C11 | Which fields of `codegraph status` show the number? | `index.builtWithExtractionVersion` is the number of the store, `index.currentExtractionVersion` is the number of the binary, and `index.reindexRecommended` is true when the schema version is old or the two numbers differ. Today the first two hold the schema version, which `version` and `index.builtWithVersion` also show. The text output gets one line when the next sync will rebuild or refuse. | agent | no | yes | yes |
| C12 | What does a worktree index do with a seed store that has a higher number? | It does not use the seed, and indexes the worktree from scratch, as it does today for a seed that needs a full index. | agent | no | no | no |
| C13 | Which stores does an older binary refuse? | Only a binary with this change refuses. A binary from before it does not know the number: it syncs, and writes a Meta without the number, so the newer binary rebuilds one time at its next sync. | agent | no | no | no |

## Triggers

| trigger | answer | reason |
|---|---|---|
| stores | yes | |
| adds | no | The repository already marks a stale store in Meta with eight booleans, and it already has generated files with a drift guard in CI: `tools/clidoc` with `docs:cli:drift`, `proto:drift` and `licenses:drift`. The generator uses the standard library only |
| hard | no | To undo it costs one reserved field number. No store loses data, and a store without the number rebuilds one time. A released binary keeps its refusal, and `codegraph index` is always an exit from it |
| visible | yes | |
| breaks | yes | |

## Stored names

| id | name | renamed | moved | copied | merged | made again |
|---|---|---|---|---|---|---|
| N1 | `Meta.extractor_revision`, field 18 of `schema.Meta` | The store holds the field number, not the name, so a new name changes nothing | The number is in the store, so it moves with the store directory | `codegraph export` and import copy the Meta as it is (`graphstore/export.go:215`), so an import of an old export has the old number and the next sync rebuilds it | not supported: no command merges two stores | `codegraph index` writes a fresh Meta with the number of the binary |

## Walkthrough

1. A user has an index from the version before this change. `codegraph callers Put` shows 0 callers for a method of a generic Go type.
2. The user upgrades and runs `codegraph sync`, or the daemon runs it.
3. The sync reads Meta. The store has no number, which reads as 0. The binary has 1. The sync builds the graph from scratch. It takes as long as `codegraph index`, and its output shows every file as reparsed (`FilesReparsed` equals `Files`), as a rebuild for a boolean flag does today.
4. The sync writes Meta with the number 1.
5. `codegraph callers Put` lists the callers.
6. The user edits one file and runs `codegraph sync`. The store has 1 and the binary has 1, so the sync reparses that file only.
7. A colleague's older codegraph, which has this change and the number 1, runs `codegraph sync` on a store that a newer binary wrote with the number 2. The sync changes nothing and fails:

   ```
   codegraph sync: a newer codegraph wrote this index (index revision 2, this codegraph has 1).
   Upgrade codegraph, or run `codegraph index` to rebuild the index with this version.
   ```

8. `codegraph callers Put` in that older codegraph still answers from the store. `codegraph status` there shows `builtWithExtractionVersion: 2`, `currentExtractionVersion: 1`, `reindexRecommended: true`, and its text output has the line `Index: written by a newer codegraph; sync is off until you upgrade or run codegraph index`.
9. A developer changes `internal/indexer/goextract/goextract.go` and pushes. The job `test (go)` fails at the step `Indexer revision drift guard`: `internal/indexer/revision_gen.go is stale: run task indexer:revision`. The developer runs the task, which raises the number from 2 to 3, and commits the file.

## Risks

| id | risk | outcome | evidence |
|---|---|---|---|
| R1 | An older binary stops syncing a store that a newer binary wrote. A stale daemon or MCP server of the older version then serves a graph that gets older | accepted | The operator chose the refusal over a sync that writes the lower number, and chose the message with two exits (C2, C8). Reads keep working |
| R2 | Two open pull requests that both change the indexer conflict on the generated file | accepted | The operator accepted this cost with the design (C3). The cure is to run the task again after the merge of main |
| R3 | A change that keeps the graph equal, such as a refactor, raises the number, and each store rebuilds one time for nothing | accepted | The operator accepted this cost with the design (C3). A full index of pebble's 1,500 Go files takes about 2 seconds |
| R4 | `codegraph serve` stops at startup when its reconcile sync refuses, because `serveReconcile` returns every error that is not a lock (`internal/cli/serve.go:75`) | designed-out | The refusal is a named error. `serveReconcile` writes one stderr line for it and returns nil, as it does for a locked store. The daemon logs it in the same way |
| R5 | A change outside `internal/indexer` changes the graph of unchanged files and raises nothing, for example the id function in `internal/schema` | accepted | Such a change is a schema change, and `schema_version` marks it today (`schema.IsCurrentSchemaVersion`). The proposal names the limit |

## Attack

| check | looked at | found |
|---|---|---|
| premise | C1 to C13, N1, `sync.go:48-65`, `resolve.go:51` | O1 |
| old-data | A2, C13, N1, `needsFileIndexBackfill` (`sync.go:1071`), `graphstore/export.go:215` | none |
| evidence | A1 to A4 against the commands they name; C1, C2, C3, C5, C8 against the operator's answers in the conversation | none |
| cells | The `hard` and `notice` cells of C1 to C13 | none |
| undecided | Walkthrough steps 1 to 9, R1 to R5 | O2 |
| unasked | The issue text of #492 against C1 to C13 | none |
| prior-art | No `## Prior art` section: `adds` is no | none |
| contradiction | C2 against C12 and C13; C4 against K3; C11 against the CLI compatibility constraint of `openspec/config.yaml` | none |

## Objections

| id | against | claim | answer | evidence | shown |
|---|---|---|---|---|---|
| O1 | C3 | The generator adds one to the committed number. A developer who runs it after each of three edits on one branch raises the number three times, and a builder could read that as a defect and make the generator read the number of `main` from git | fixed | C9 now says that the generator reads only the committed file and never git, and that more than one step on a branch is correct. The sync compares with `<` only (C1) | no |
| O2 | C2 | Walkthrough step 3 rebuilds when the store has no Meta. No row says what a sync does with a store that has a higher number and also lacks one of the eight booleans | fixed | C2 now says that the check for a higher number comes before the check of the eight booleans. `needsFileIndexBackfill` reads Meta one time (`sync.go:1071`) | no |

## Not yet specified

- The exact words of the refusal message and of the status line.
- The file name and the form of the generated file.
