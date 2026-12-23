# Proposal: make two requirements agree with the extractor revision code

Issue: #522

## Why

Two requirements of the main specs contradict the extractor revision code, and the code is right in both cases.

The `graph-index` spec says that the check of the revision record fails each record that is not above the record of the base branch. Read as written, that sentence fails each pull request that leaves the indexer alone. The check passes such a pull request.

The `mcp-server` spec says that the startup sync of the server is incremental. For a tree with no changed file, it says that this sync reparses no files. The `graph-index` spec says that a sync rebuilds a store from an older indexer. The startup sync is such a sync, so the two specs disagree.

A reader who relies on either text gets a wrong picture of the product.

## What Changes

- The `graph-index` requirement "The revision grows with each change of the indexer" names the two cases in which the check fails against the record of the base branch. The first case is a lower revision. The second case is another hash with a revision that is not higher. Two new scenarios cover the records that the check passes: a record that equals the base record, and a record with another hash and a higher revision.
- The `mcp-server` requirement "Startup sync before serving (SYNC-03)" says "a sync" in place of "an incremental sync". Its scenario "Nothing changed" applies to a store that records the revision of the server's binary. A new scenario covers a store from an older indexer, which the startup sync rebuilds.
- A new test runs the startup sync of the server on a store from an older indexer.

Out of scope:

- A change to the behavior of the check, of the sync or of the server.
- The archive of `extractor-revision-rebuild`. It stays as it is.
- What the server prints during a rebuild at startup, and how long the first request waits for that rebuild.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `graph-index`: the requirement "The revision grows with each change of the indexer" states the two cases in which the check fails against the record of the base branch.
- `mcp-server`: the requirement "Startup sync before serving (SYNC-03)" covers a store that the startup sync rebuilds.

## Impact

- The archive of this change writes the new text to `openspec/specs/graph-index/spec.md` and `openspec/specs/mcp-server/spec.md`.
- `internal/cli/revision_test.go` gets one test.
- `internal/graphstore/storetest/storetest.go` gets one helper that writes a node to a store. The test of the indexer in `internal/indexer/revision_test.go` uses the helper in place of its own copy.
- No product code changes, so the change needs no changelog fragment.
