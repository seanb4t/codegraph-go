# Proposal: rebuild a store once when the indexer that wrote it is older

Issue: #492

## Why

A sync reparses only the files that changed. A fix of an extractor or of the resolver changes the nodes and edges of files that did not change, so an index from before the fix keeps the old graph for those files, with no sign of it. The fixes of #475, #476 and #477 are the current case: after #475 a method of a generic Go type is named `Gen.Put` in a file that a sync reparsed and `Put` in every other file. Today the only cure is a `codegraph index` by hand, or one more boolean in the store's metadata for each fix, which a developer must remember to add.

## What Changes

- The store records one number, the revision of the indexer that wrote it. Each codegraph binary has its own revision.
- A sync by a binary with a higher revision than the store rebuilds the store from scratch one time. Later syncs are incremental. A store with no revision counts as lower than every binary, so each index from before this change is rebuilt one time. That rebuild gives those indexes the graph of #475, #476 and #477.
- **BREAKING**: a sync by a binary with a lower revision than the store changes nothing and fails. Its message names both revisions and two exits: upgrade codegraph, or run `codegraph index` to rebuild the index with this version. `codegraph index` always works. Queries keep working on the store. `codegraph serve --mcp` and the daemon report the refusal and keep serving reads.
- A worktree index does not start from a copy of a store with a higher revision. It indexes the worktree from scratch.
- **BREAKING**: `codegraph status` shows the two revisions. `index.builtWithExtractionVersion` becomes the revision of the store and `index.currentExtractionVersion` the revision of the binary. Both hold the schema version today, which `version` and `index.builtWithVersion` also show. When the two revisions differ, `index.reindexRecommended` is also true, and the text and the MCP output say what the next sync does.
- Nobody raises the revision by hand. A generator hashes the Go sources of the indexer, without comments, and the versions of the tree-sitter modules. When the hash differs from the committed one, it raises the committed revision. When the committed revision is stale, or is not above the revision of the base branch, a drift guard in the job `test (go)` fails. Renovate runs the generator on an update of a tree-sitter module.
- The eight boolean flags of the store's metadata, and the two spec requirements that name two of them, stay as they are.

Out of scope:

- A change outside `internal/indexer` that changes the graph of unchanged files, such as a change of the node id function in `internal/schema`. The schema version marks such a change today.
- A generator that can tell a change of the graph from a refactor. A refactor of the indexer with the same output raises the revision, and each store is rebuilt one time for it.
- The removal of the eight boolean flags.
- The allow list of the self-hosted Renovate worker, which lives in another repository. The new Renovate command must be added there before Renovate can run it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `graph-index`: new requirements for the revision that a store records, the rebuild of a store from an older indexer, the refusal of a store from a newer indexer, the worktree index, the status output, and the growth of the revision with the indexer.
- `mcp-server`: the requirement `Startup sync failures` gets a third case: a store from a newer indexer skips the startup sync with a warning, and the server keeps serving.

## Impact

- `internal/schema`: `Meta` gets the field `extractor_revision` (field 18), and a generated file holds the revision and the hash of the binary.
- `internal/indexer`: the stamp of the revision, the check at the start of a sync, and a named error for the refusal.
- `internal/cli`, `internal/daemon`, `internal/wtindex`: the message of the refusal, the startup sync of `serve`, and the seed check of a worktree index.
- `internal/query`, `internal/cli/present`: three status fields and the advisory lines. The UI server passes the same fields through.
- `tools/indexrev` (new), `Taskfile.yml`, `.github/workflows/ci.yml`, `renovate.json`: the generator, its two tasks, the drift step and the Renovate rule.
- `CONTRIBUTING.md`: when to run the generator.
- No new dependency. The generator uses the Go standard library.
