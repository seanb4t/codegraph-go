# Design

## Context

See proposal.md for the motivation. The current state:

- `schema.Meta` holds eight booleans, one for each past change of the graph shape. `stampCapabilities` in `internal/indexer/resolve.go` sets them, and each writer of Meta in the indexer calls it, because each one builds a fresh Meta.
- `needsFileIndexBackfill` in `internal/indexer/sync.go` reads Meta one time at the start of a sync, before the writer lock. When a boolean is absent, `Sync` runs the full index and reports every file as reparsed. After the lock, `Sync` reads Meta again from its snapshot.
- `codegraph sync`, the startup sync of `codegraph serve --mcp` (`serveReconcile` in `internal/cli/serve.go`), the daemon (`flush` in `internal/daemon/daemon.go`) and the worktree index (`internal/wtindex/wtindex.go`) all call `indexer.Sync`. The file watcher of the server is the same daemon code.
- `serveReconcile` returns each sync error that is not a locked store, and the server then stops before the handshake.
- `codegraph status` fills `index.builtWithExtractionVersion` and `index.currentExtractionVersion` with the schema version (`internal/query/status.go`). Both renderers print one advisory line for `index.reindexRecommended`, and its text names the schema version.
- `corpora/observations.json` records both fields for each corpus, and `task corpora:drift` compares that file byte for byte.
- Three sets of generated files already get a drift guard in the job `test (go)`: `tools/clidoc/main.go` with the tasks `docs:cli` and `docs:cli:drift`, and two more.

`explore.md` holds the choices of the operator (C1, C2, C3, C5, C8) and of the agent (C4, C6, C7, C9 to C13).

## Goals / Non-Goals

**Goals:**

- One number tells a sync that an older or a newer indexer wrote the store.
- No person decides the moment at which the number goes up.
- A store is never written by an indexer that is older than the one that wrote it last, except through `codegraph index`.
- The number on the default branch never goes down.

**Non-Goals:**

- To detect that a change of the indexer keeps the graph equal.
- To cover code outside `internal/indexer`.
- To change the eight booleans.

## Decisions

### D1: `Meta.extractor_revision` holds the revision of the store

`Meta` gets `uint32 extractor_revision = 18`. `stampCapabilities` sets it to `schema.ExtractorRevision`, so the full index and each Meta write of a sync record it with one line. An absent field reads as 0 in proto3, so a store from before this change is lower than every binary, and no migration step is needed. Export and import copy Meta as it is, so an imported store keeps the revision of its source.

Alternative: the release version as a string. It needs no generator, but every upgrade then rebuilds every store, and a string gives no order for the refusal. The operator chose the number.

### D2: The revision of the binary is a generated constant in `internal/schema`

`internal/schema/extractor_revision_gen.go` (new) holds two constants: `ExtractorRevision` and `ExtractorSourcesHash`. The file is in `internal/schema` for two reasons. The indexer and the status query both import that package already. A file under `internal/indexer` is an input of the hash, and the record cannot be an input of its own hash.

`internal/schema/meta.go` gets the helper `IsCurrentExtractorRevision(*Meta)` beside `IsCurrentSchemaVersion`, and the constant `NewerIndexAdvice` with the sentence that names the two exits. The worktree seed check, the status query, the error of the refusal and the status line use them, so the comparison and the sentence each exist one time.

The first run of the generator, with no record, writes the revision 1. The change ships with a revision of 2 or more, because its own edits of the indexer raise the first record.

### D3: A sync checks the revision before the lock and again under it

The start of `Sync` reads Meta one time and decides in this order:

1. No store or no Meta: full index, as today.
2. The revision of the store is higher than `schema.ExtractorRevision`: return the refusal. Nothing is opened for writing, and the writer lock is not taken.
3. The revision is lower, or one of the eight booleans is absent: full index, as today for the booleans.
4. Otherwise: incremental sync.

Step 2 comes before step 3, so a newer store that lacks a boolean is refused and not rebuilt.

The wait for the writer lock can take seconds, and a newer binary can rebuild the store in that time. So both write paths check again under the lock:

- The incremental path reads Meta from its snapshot after the lock, and applies steps 2 and 3 to it again. It refuses a higher revision. For a store that needs a full index, it releases the lock and runs the full index, because an older binary can lower the revision in that time.
- The full index that a sync starts reads Meta after it has the writer lock, and refuses a higher revision. It also fails for a Meta that it cannot read, because the revision of that store is unknown. `Sync` asks for this through an unexported parameter of `run`. `codegraph index` does not ask for it, so it stays the exit.

The refusal is a typed error that holds both revisions, and `errors.Is` matches it against the sentinel `indexer.ErrStoreNewer`. `NeedsFullIndex` keeps its meaning and is true for a lower revision.

A test seam between the first check and the lock lets a test raise the revision of the store in that gap, as `syncBeforeCommitHook` does for the commit.

Alternatives: a sync as usual that writes the lower number, and a refusal in `codegraph index` too. The operator rejected both (C2, C8).

### D4: One message, shown by each caller in its own way

The error text is built from `schema.NewerIndexAdvice`:

```
a newer codegraph wrote this index (index revision 7, this codegraph has 6): upgrade codegraph, or run "codegraph index" to rebuild the index with this version
```

- `codegraph sync` returns the error, so the command prints it and exits with a non-zero status.
- `serveReconcile` treats `ErrStoreNewer` as it treats a locked store: one stderr line `codegraph serve: startup reconcile skipped — <error>`, and it returns nil.
- The daemon needs no change. `flush` already logs each sync error and stays running. The file watcher of the server is the same code.

### D5: A worktree index takes a seed only at the same revision

`seedUsable` in `internal/wtindex/wtindex.go` already refuses a seed that needs a full index, which now includes a lower revision. It gets one more condition beside the schema version check: `schema.IsCurrentExtractorRevision`. A seed that fails it is not copied, and the worktree is indexed from scratch, with the existing reason for an outdated main index.

### D6: Status reuses its two version fields, and prints one advisory

`index.builtWithExtractionVersion` becomes `meta.GetExtractorRevision()` and `index.currentExtractionVersion` becomes `schema.ExtractorRevision`. When the schema version is old or `schema.IsCurrentExtractorRevision` is false, `index.reindexRecommended` is true. With no Meta the first field is 0, as an absent revision.

One function in `internal/query/render_status.go` picks the advisory text from the result, and both renderers print what it returns. `internal/cli/present/status.go` only adds its colors. The function decides in this order:

1. The store is higher: `a newer codegraph wrote this index, and sync is off: ` and `schema.NewerIndexAdvice`. In this case the line that advises `codegraph sync` for a stale index is left out, because a sync fails. A daemon sync that was refused leaves the index marked stale, so this is the usual state of such a store.
2. The store is lower: `an older codegraph wrote this index. The next "codegraph sync" rebuilds it.`
3. The revisions are equal and `index.reindexRecommended` is true: the existing schema version line.

Alternative: two new JSON fields. The existing two are named for this, and they repeat `version` and `index.builtWithVersion` today. New fields grow the output surface and leave two fields with no use.

### D7: The generator hashes the tokens of the sources and the tree-sitter module versions

`tools/indexrev/main.go` (new) has the flags `-check`, `-root` for the repository root, which the tests set to a temporary tree, and `-base` for the path of a second record.

The hash is SHA-256 over these parts, each with a length before it:

- For each Go file under `internal/indexer` that is not a `_test.go` file and not under a directory named `testdata`, in the order of its slash path: the path, and the tokens that `go/scanner` returns for the file. Each token gives its kind and its literal text. A comment token that starts with `//go:` counts, and no other comment token does. A semicolon gives its kind only, so a written one and one that the scanner inserts at a line end count the same.
- For each `require` of `go.mod` whose module path holds `tree-sitter`, in the order of the path: the path and the version. The file is read with the package modfile.

The token stream has no positions, so comments, blank lines, indentation and spacing do not reach the hash. This replaces the printed form that row C10 of `explore.md` names. A printed form of the syntax tree does not have this property: `go/printer` keeps the line breaks of the source. A dump of the syntax tree without its position fields loses real differences, because `type A = B` and `f(a...)` differ from `type A B` and `f(a)` only in a position field.

The generator reads the revision and the hash of a record as text, with one pattern for each constant. A record that exists and does not hold exactly one of each, such as one with conflict markers, is an error, and the message says to take the side of `main` and to run the task again. Only a missing file counts as no record.

The generator writes nothing for a record that passes the check below. For each other record it writes the current hash and a revision that is one more than the higher of the committed revision and the revision of the `-base` record. So one run always cures a failed check. The generator runs no git command: the task gives it the base record as a file. Two runs on one branch with an edit between them raise the revision two times, and that is correct.

With `-check` it writes nothing. It prints `indexrev: hashed <n> source files and <m> modules`. It fails in each of these cases, and the failure names the task `indexer:revision`:

- `n` or `m` is 0.
- The hash differs from the committed one.
- A `-base` record is given, and the committed revision is lower than its revision.
- A `-base` record is given with another hash, and the committed revision is not higher than its revision.

The last two cases catch a merge that kept the older side of the record, and a revert of an indexer change.

Alternatives:

- `go list -deps` for the inputs. It also takes packages that the indexer imports, such as the store, and raises the revision for changes that cannot change the graph.
- A `//go:generate` line. The repository has none, and each of its generators runs through `Taskfile.yml`.
- A Go test as the guard in place of a task. The other three drift guards are tasks with a step in the job `test (go)`, and one more of the same kind is easier to find.

### D8: Two tasks, one CI step, one Renovate command

- `Taskfile.yml` gets `indexer:revision` (`go run ./tools/indexrev`) and `indexer:revision:drift` (`go run ./tools/indexrev -check`). The base ref is the variable `REVISION_BASE`, which is `origin/main` by default. If that ref is an ancestor of `HEAD` and holds the record, each task writes the record of that ref to a temporary file and passes it as `-base`. A branch that does not hold the base ref gets no base record, because its record is older than the base for no fault of its own. A `REVISION_BASE` that the caller sets must name a commit. If it names none, each task fails, so a wrong ref cannot turn the comparison off.
- `.github/workflows/ci.yml` gets the step `Indexer revision drift guard` in the job `test (go)`, after the CLI reference drift guard. On a pull request the job checks out the merge commit with a depth of 2, and the step sets `REVISION_BASE` to `HEAD^1`, which is the base commit of that merge. A push to `main` uses the same depth and the same ref, which is the commit before the push.
- The Go module rule of `renovate.json` changes: its command runs `task licenses:notices indexer:revision`, and its file filters also name the record. No second rule is added. The generator alone decides which modules count, so an update of another module leaves the record as it is.
- `CONTRIBUTING.md` names the fifth generated file and its task in the list of generated files, and says what to do with a conflict in the record and after a revert.

### D9: The corpus record leaves the two status fields out

`statusVolatileKeys` in `internal/corpora/record.go` gets `builtWithExtractionVersion` and `currentExtractionVersion`, and `task corpora:measure` writes `corpora/observations.json` without them. Without this, each raise of the revision fails `task corpora:drift` with an equal graph.

## Risks / Trade-offs

- [An older binary stops syncing a store that a newer binary wrote, and a stale daemon of the older version serves a graph that gets older] → The operator accepted it. The message and the status line name both exits.
- [Two open pull requests that both change the indexer conflict on the record] → Accepted. The cure is to merge `main`, take its side of the record, and run `task indexer:revision` again. A merge that keeps the older side fails the drift guard, because the record is then not above the record of `main`, and one more run of the task cures it.
- [A refactor of the indexer rebuilds each store one time for nothing] → Accepted. The rebuild is one full index.
- [A line wrap that needs a new trailing comma changes the tokens and raises the revision] → Accepted. See Not covered.
- [The self-hosted Renovate worker refuses a command that is not on its allow list, and then each Go module update fails its tasks] → The Migration Plan adds the new command to the allow list before the merge, beside the old command. The old command leaves the allow list after the merge.
- [A developer learns of a stale record only from CI] → The failure names the task. `CONTRIBUTING.md` names it too.

## Migration Plan

1. Add the new Renovate command to the allow list of the self-hosted worker, and keep the old command there until step 2 is done. This is in another repository, and the maintainer does it.
2. Merge this change. Its record holds a revision of 2 or more.
3. In the first release with this change, the first sync of each store is a full index. That sync brings in the graph of #475, #476 and #477.

Rollback: revert the change, and add the number 18 to a `reserved` clause of `Meta`. A store keeps the field as unknown data, and an older binary drops it at its next Meta write.

## Requirement map

| Requirement | Decision |
|---|---|
| A store records the revision of the indexer that wrote it | D1, D2 |
| A store from an older indexer is rebuilt once | D1, D3 |
| A sync refuses a store from a newer indexer | D3, D4 |
| A worktree index does not start from the store of another indexer revision | D5 |
| Status shows the revision of the store and of the binary | D6, D9 |
| The revision grows with each change of the indexer | D2, D7, D8 |
| Startup sync failures | D4 |

## Reuse

- `tools/indexrev/main.go` (new) follows `tools/clidoc/main.go`: a generator under `tools/` that a task runs with `go run`.
- `tools/indexrev/main_test.go` (new) runs the generator on temporary trees.
- The tasks `indexer:revision` and `indexer:revision:drift` in `Taskfile.yml` follow `docs:cli` and `docs:cli:drift` there.
- The drift step in `.github/workflows/ci.yml` follows the CLI reference drift step in the same job.
- The reading of `go.mod` uses the package modfile of the module golang.org/x/mod, as `internal/indexer/extract/gomodule.go` does.
- `internal/schema/extractor_revision_gen.go` (new) sits beside `internal/schema/meta.go`, which holds `SchemaVersion` and gets the helper and the sentence of D2.
- The field is added to `internal/schema/graph.proto`, and `task proto:gen` writes `internal/schema/graph.pb.go`.
- The stamp is one line in `stampCapabilities` in `internal/indexer/resolve.go`. The first check extends `needsFileIndexBackfill` in `internal/indexer/sync.go`, and the check under the lock of the full index is in `internal/indexer/fullindex.go`.
- `internal/indexer/revision_test.go` (new) follows `internal/indexer/cprototype_rebuild_test.go`, the test of the last rebuild-once flag.
- The skip in `internal/cli/serve.go` follows the case of a locked store in `serveReconcile`.
- The seed check is one condition in `seedUsable` in `internal/wtindex/wtindex.go`.
- The status fields are set in `internal/query/status.go`. The advisory function is in `internal/query/render_status.go`, and `internal/cli/present/status.go` calls it.
- The two volatile keys go into `internal/corpora/record.go`, and `internal/corpora/record_test.go` already tests that list.
- The command and the file filters change in the Go module rule of `renovate.json`.
- `CONTRIBUTING.md` already lists the generated files with a drift check.

## Invariants

- I1: A sync never writes to a store with a higher revision than the binary. This holds also for a revision that goes up while the sync waits for the writer lock. Enforced: `internal/indexer/sync.go`, `internal/indexer/fullindex.go`. Test: `TestSyncRefusesANewerStore`.
- I2: After each full index and each sync that succeeds, the revision of the store equals the revision of the binary. Enforced: `internal/indexer/resolve.go`. Test: `TestEveryMetaWriteRecordsTheRevision`.
- I3: The hash depends only on the tokens of the non-test Go sources of the indexer, their paths, their `//go:` lines and the tree-sitter module versions. It has no source position in it. Enforced: `tools/indexrev/main.go` (new). Test: `TestHashInputs`.
- I4: The generator never lowers the revision: it keeps the record, or it writes one more than the higher of the committed revision and the base revision. Enforced: `tools/indexrev/main.go` (new). Test: `TestGenerateKeepsOrRaisesByOne`.
- I5: The check passes no record whose revision is below the base record, and none with another hash whose revision is not above it. Enforced: `tools/indexrev/main.go` (new). Test: `TestCheck`.

## Not covered

- A change outside `internal/indexer` that changes the graph of unchanged files. The schema version marks such a change.
- A file under `internal/indexer` that is not a Go file. There is none today, and no Go file there embeds one.
- A `replace` of a tree-sitter module in `go.mod`. There is none today.
- A change of layout that changes the tokens: a line wrap that needs a new trailing comma, or added parentheses. It raises the revision.
- A binary from before this change that syncs a newer store. It does not know the field, so it syncs and writes a Meta without it, and the newer binary rebuilds the store at its next sync.
- Two branches that are released side by side, such as a maintenance branch. Each raises its own record, so the same number can mean two indexers. The project releases from `main` only.
- A build from a branch whose record is stale. The drift guard runs in CI, and a local build does not run it.
- A check with no base record: a local run with no `origin/main`, or on a branch that does not hold `origin/main`. It compares the hash only. CI checks the merge commit, which always holds its base.
- The time of the rebuild on a very large repository. It is the time of `codegraph index`.
