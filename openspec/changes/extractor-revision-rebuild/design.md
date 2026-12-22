# Design

## Context

See proposal.md for the motivation. The current state:

- `schema.Meta` holds eight booleans, one for each past change of the graph shape. `stampCapabilities` in `internal/indexer/resolve.go` sets them, and each of the three writers of Meta in the indexer calls it, because each one builds a fresh Meta.
- `needsFileIndexBackfill` in `internal/indexer/sync.go` reads Meta one time at the start of a sync. When a boolean is absent, `Sync` runs the full index and reports every file as reparsed.
- `codegraph sync`, the startup sync of `codegraph serve --mcp` (`serveReconcile` in `internal/cli/serve.go`), the daemon (`flush` in `internal/daemon/daemon.go`) and the worktree index (`internal/wtindex/wtindex.go`) all call `indexer.Sync`. The file watcher of the server is the same daemon code.
- `serveReconcile` returns each sync error that is not a locked store, and the server then stops before the handshake.
- `codegraph status` fills `index.builtWithExtractionVersion` and `index.currentExtractionVersion` with the schema version (`internal/query/status.go`).
- Three sets of generated files already get a drift guard in the job `test (go)`: `tools/clidoc/main.go` with the tasks `docs:cli` and `docs:cli:drift`, and two more.

`explore.md` holds the choices of the operator (C1, C2, C3, C5, C8) and of the agent (C4, C6, C7, C9 to C13).

## Goals / Non-Goals

**Goals:**

- One number tells a sync that an older or a newer indexer wrote the store.
- No person decides the moment at which the number goes up.
- A store is never written by an indexer that is older than the one that wrote it last, except through `codegraph index`.

**Non-Goals:**

- To detect that a change of the indexer keeps the graph equal.
- To cover code outside `internal/indexer`.
- To change the eight booleans.

## Decisions

### D1: `Meta.extractor_revision` holds the revision of the store

`Meta` gets `uint32 extractor_revision = 18`. `stampCapabilities` sets it to `schema.ExtractorRevision`, so the full index and both Meta writes of a sync record it with one line. An absent field reads as 0 in proto3, so a store from before this change is lower than every binary, and no migration step is needed. Export and import copy Meta as it is, so an imported store keeps the revision of its source.

Alternative: the release version as a string. It needs no generator, but every upgrade then rebuilds every store, and a string gives no order for the refusal. The operator chose the number.

### D2: The revision of the binary is a generated constant in `internal/schema`

`internal/schema/extractor_revision_gen.go` (new) holds two constants: `ExtractorRevision` and `ExtractorSourcesHash`. The file is in `internal/schema` for two reasons. The indexer and the status query both import that package already. A file under `internal/indexer` is an input of the hash, and the record cannot be an input of its own hash.

The first run of the generator, with no record, writes the revision 1.

### D3: A sync decides from one read of Meta, and the newer store is checked first

The start of `Sync` reads Meta one time and decides in this order:

1. No store or no Meta: full index, as today.
2. The revision of the store is higher than `schema.ExtractorRevision`: return the refusal. Nothing is opened for writing, and the writer lock is not taken.
3. The revision is lower, or one of the eight booleans is absent: full index, as today for the booleans.
4. Otherwise: incremental sync.

Step 2 comes before step 3, so a newer store that lacks a boolean is refused and not rebuilt. The refusal is a typed error that holds both revisions, and `errors.Is` matches it against the sentinel `indexer.ErrStoreNewer`.

`NeedsFullIndex` keeps its meaning and is true for a lower revision. The full index (`run`) does not read the revision, so `codegraph index` is the exit.

Alternatives: a sync as usual that writes the lower number, and a refusal in `codegraph index` too. The operator rejected both (C2, C8).

### D4: One message, shown by each caller in its own way

The error text is:

```
a newer codegraph wrote this index (index revision 7, this codegraph has 6): upgrade codegraph, or run "codegraph index" to rebuild the index with this version
```

- `codegraph sync` returns the error, so the command prints it and exits with a non-zero status.
- `serveReconcile` treats `ErrStoreNewer` as it treats a locked store: one stderr line `codegraph serve: startup reconcile skipped — <error>`, and it returns nil.
- The daemon needs no change. `flush` already logs each sync error and stays running. The file watcher of the server is the same code.

### D5: A worktree index takes a seed only at the same revision

`seedUsable` in `internal/wtindex/wtindex.go` already refuses a seed that needs a full index, which now includes a lower revision. It gets one more condition beside the schema version check: the revision of the seed equals `schema.ExtractorRevision`. A seed that fails it is not copied, and the worktree is indexed from scratch, with the existing reason for an outdated main index.

### D6: Status reuses its two version fields

`index.builtWithExtractionVersion` becomes `meta.GetExtractorRevision()` and `index.currentExtractionVersion` becomes `schema.ExtractorRevision`. When the schema version is old or the two revisions differ, `index.reindexRecommended` is true. With no Meta the first field is 0, as an absent revision.

The advisory lines of both renderers (`internal/query/render_status.go` for the MCP tool, `internal/cli/present/status.go` for the terminal) get two more cases after the existing schema case:

- Store lower: `an older codegraph wrote this index. The next "codegraph sync" rebuilds it.`
- Store higher: `a newer codegraph wrote this index, and sync is off. Upgrade codegraph, or run "codegraph index" to rebuild the index with this version.`

Alternative: two new JSON fields. The existing two are named for this, and they repeat `version` and `index.builtWithVersion` today. New fields grow the output surface and leave two fields with no use.

### D7: The generator hashes printed sources and tree-sitter module versions

`tools/indexrev/main.go` (new) has one flag, `-check`, and a `-root` flag for the repository root, which the tests set to a temporary tree.

The hash is SHA-256 over these parts, each with a separator that no part holds:

- For each Go file under `internal/indexer` that is not a `_test.go` file and not under a directory named `testdata`, in the order of its slash path: the path, each comment line that starts with `//go:`, and the file as `go/printer` prints it after all comments are removed.
- For each `require` of `go.mod` whose module path holds `tree-sitter`, in the order of the path: the path and the version. The file is read with `golang.org/x/mod/modfile`.

The generator reads the committed record with `go/parser`, not through an import, so it also works on the temporary tree of a test. When the hash equals the committed one, it writes nothing. Otherwise it writes the record with the new hash and the committed revision plus one. It never reads git. The revision only needs to grow, so two runs on one branch with an edit between them raise it two times, and that is correct.

With `-check` it writes nothing. It prints `indexrev: hashed <n> source files and <m> modules`. If `n` or `m` is 0, or the hash differs from the committed one, it fails. The failure names the task: `internal/schema/extractor_revision_gen.go is stale: run "task indexer:revision"`.

Alternatives:

- `go list -deps` for the inputs. It also takes packages that the indexer imports, such as the store, and raises the revision for changes that cannot change the graph.
- A `//go:generate` line. The repository has none, and each of its generators runs through `Taskfile.yml`.
- A Go test as the guard in place of a task. The other three drift guards are tasks with a step in the job `test (go)`, and one more of the same kind is easier to find.

### D8: Two tasks, one CI step, one Renovate rule

- `Taskfile.yml` gets `indexer:revision` (`go run ./tools/indexrev`) and `indexer:revision:drift` (`go run ./tools/indexrev -check`).
- `.github/workflows/ci.yml` gets the step `Indexer revision drift guard` in the job `test (go)`, after the CLI reference drift guard.
- `renovate.json` gets a rule after the Go module rule, for Go modules whose name holds `tree-sitter`. Its command runs `task licenses:notices indexer:revision`, and its file filters name `THIRD_PARTY_NOTICES.txt` and the record. A later rule replaces the tasks of an earlier one, so the new rule must keep the notices task. The existing rule and its command stay as they are for every other module.
- `CONTRIBUTING.md` names the fifth generated file and its task in the list of generated files.

## Risks / Trade-offs

- [An older binary stops syncing a store that a newer binary wrote, and a stale daemon of the older version serves a graph that gets older] → The operator accepted it. The message and the status line name both exits.
- [Two open pull requests that both change the indexer conflict on the record] → Accepted. The cure is to merge `main` and run `task indexer:revision` again. A wrong hand merge cannot pass, because the hash in the record then differs from the sources and the drift guard fails.
- [A refactor of the indexer rebuilds each store one time for nothing] → Accepted. The rebuild is one full index.
- [The self-hosted Renovate worker refuses a command that is not on its allow list] → The new command is in a rule of its own, so every other Go update keeps the allowed command. Until the allow list has the new command, a tree-sitter update fails the drift guard, and a person runs the task on the branch.
- [A developer learns of a stale record only from CI] → The failure names the task. `CONTRIBUTING.md` names it too.

## Migration Plan

1. Add the new Renovate command to the allow list of the self-hosted worker. This is in another repository, and the maintainer does it.
2. Merge this change. The record starts at revision 1.
3. In the first release with this change, the first sync of each store is a full index. That sync brings in the graph of #475, #476 and #477.

Rollback: revert the change, and add the number 18 to a `reserved` clause of `Meta`. A store keeps the field as unknown data, and an older binary drops it at its next Meta write.

## Requirement map

| Requirement | Decision |
|---|---|
| A store records the revision of the indexer that wrote it | D1, D2 |
| A store from an older indexer is rebuilt once | D1, D3 |
| A sync refuses a store from a newer indexer | D3, D4 |
| A worktree index does not start from the store of another indexer revision | D5 |
| Status shows the revision of the store and of the binary | D6 |
| The revision grows with each change of the indexer | D2, D7, D8 |
| Startup sync failures | D4 |

## Reuse

- `tools/indexrev/main.go` (new) follows `tools/clidoc/main.go`: a generator under `tools/` that a task runs with `go run`.
- `tools/indexrev/main_test.go` (new) runs the generator on temporary trees.
- The tasks `indexer:revision` and `indexer:revision:drift` in `Taskfile.yml` follow `docs:cli` and `docs:cli:drift` there.
- The drift step in `.github/workflows/ci.yml` follows the CLI reference drift step in the same job.
- The reading of `go.mod` uses the package modfile of the module golang.org/x/mod, as `internal/indexer/extract/gomodule.go` does.
- `internal/schema/extractor_revision_gen.go` (new) sits beside `internal/schema/meta.go`, which holds `SchemaVersion`.
- The field is added to `internal/schema/graph.proto`, and `task proto:gen` writes `internal/schema/graph.pb.go`.
- The stamp is one line in `stampCapabilities` in `internal/indexer/resolve.go`. The check extends `needsFileIndexBackfill` in `internal/indexer/sync.go`.
- `internal/indexer/revision_test.go` (new) follows `internal/indexer/cprototype_rebuild_test.go`, the test of the last rebuild-once flag.
- The skip in `internal/cli/serve.go` follows the case of a locked store in `serveReconcile`.
- The seed check is one condition in `seedUsable` in `internal/wtindex/wtindex.go`.
- The status fields are set in `internal/query/status.go`. The advisory lines are in `internal/query/render_status.go` and `internal/cli/present/status.go`.
- The Renovate rule in `renovate.json` follows the Go module rule there.
- `CONTRIBUTING.md` already lists the generated files with a drift check.

## Invariants

- I1: A sync never writes to a store whose revision is higher than the revision of the binary. Enforced: `internal/indexer/sync.go`. Test: `TestSyncRefusesANewerStore`.
- I2: After each full index and each sync that succeeds, the revision of the store equals the revision of the binary. Enforced: `internal/indexer/resolve.go`. Test: `TestEveryMetaWriteRecordsTheRevision`.
- I3: The hash depends only on the printed non-test Go sources of the indexer, their paths, their `//go:` lines and the tree-sitter module versions. Enforced: `tools/indexrev/main.go` (new). Test: `TestHashInputs`.
- I4: The generator never lowers the revision: it keeps the record, or it writes the committed revision plus one. Enforced: `tools/indexrev/main.go` (new). Test: `TestGenerateKeepsOrRaisesByOne`.

## Not covered

- A change outside `internal/indexer` that changes the graph of unchanged files. The schema version marks such a change.
- A file under `internal/indexer` that is not a Go file. There is none today, and no Go file there embeds one.
- A `replace` of a tree-sitter module in `go.mod`. There is none today.
- A binary from before this change that syncs a newer store. It does not know the field, so it syncs and writes a Meta without it, and the newer binary rebuilds the store at its next sync.
- Two branches that are released side by side, such as a maintenance branch. Each raises its own record, so the same number can mean two indexers. The project releases from `main` only.
- A build from a branch whose record is stale. The drift guard runs in CI, and a local build does not run it.
- The time of the rebuild on a very large repository. It is the time of `codegraph index`.
