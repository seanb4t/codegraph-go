# Proposal: a sync ends the stale report, and a refused daemon frees the watcher lock

Issue: #574

Issue: #575

## Why

The file `.codegraph/.sync-pending` marks an index as stale. Only the daemon removes it, after its own successful sync, so `codegraph status` recommends `codegraph sync` forever once a daemon failed (#574). A daemon that refuses a store from a newer indexer fails on each sync and still keeps the watcher lock, so no newer session can update the graph (#575). An upgrade of codegraph beside a running server causes both.

## What Changes

- A successful `codegraph sync`, `codegraph index` or startup sync of the server removes the stale mark that was there when it began. A mark that something set or renewed while it ran stays.
- The daemon follows the same rule for the mark after its own sync.
- A daemon whose sync refuses a store from a newer indexer stops its watcher and releases the watcher lock. A waiting session then takes over. The MCP server of the older session keeps running and answers from the store, and its stderr says that auto-sync stays off until the server restarts.
- `codegraph daemon start` ends with a non-zero status and the text of the refusal in that case.

Out of scope:

- The behavior of released versions. A server that already runs an older release keeps the lock.
- A watcher that starts again in the same session after the older version rebuilt the store.
- The rule that a sync refuses a store from a newer indexer.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `graph-index`: a new requirement says when a sync or a full index removes the stale mark. The requirement for the refusal of a newer store says that the daemon stops and releases the lock.
- `mcp-server`: the graph stays marked stale after a failed watcher-start sync until a later sync succeeds, and not only until the next edit.

## Impact

- `internal/indexdir`: the name of the mark and the code that sets, reads and removes it.
- `internal/daemon`: the flush uses that code, and `Run` stops on the refusal.
- `internal/cli`: `sync`, `index` and `serve`.
- `internal/query`: reads the name from `internal/indexdir`.
- No file under `internal/indexer` changes, so the indexer revision stays and no store is rebuilt.
- No new dependency. No change of a command, a flag or an output shape on stdout.
