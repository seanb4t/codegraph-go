# Design

## Context

See `proposal.md` for the two contradictions. The code stays as it is. The work is the text of two requirements, and one test for a scenario that no test covers at the level of the server.

The check of the revision record is `stale` in `tools/indexrev/main.go`. With a base record, it fails in two cases only. `TestCheck` in `tools/indexrev/main_test.go` holds one case for each failing case and one for each passing case.

The startup sync of the server is `serveReconcile` in `internal/cli/serve.go`. It calls the same function as `codegraph sync`. `TestSyncRebuildsAnOlderStore` in `internal/indexer/revision_test.go` pins the rebuild for that function. No test runs `serveReconcile` on a store from an older indexer.

## Goals / Non-Goals

**Goals:**

- Each of the two requirements says what the code does.
- The new startup scenario has a test that runs the startup sync of the server.

**Non-Goals:**

- A change to product code.
- A rule about what the server prints during a rebuild.

## Decisions

### D1: The requirement names the two failing cases of the check

The last sentence of the requirement states the two cases that `stale` implements: a lower revision than the base record, and another hash than the base record with a revision that is not higher. Two scenarios state the records that the check passes.

Alternative: delete the sentence and keep the rule in the scenarios only. The requirement text then says nothing about the base record, and a reader of the requirement alone does not learn that the check compares the two records.

### D2: The startup requirement says "a sync", and the rule for the rebuild stays in one place

The requirement of the `mcp-server` spec says that the server brings the index up to date with a sync. It does not repeat the rule for the rebuild. That rule stays in the `graph-index` requirement "A store from an older indexer is rebuilt once". A scenario of the startup requirement shows the rebuild at startup.

Alternative: state the rule for the rebuild in the startup requirement too. Two requirements then hold one rule, and a later change of the rule can leave them in disagreement again.

### D3: The test compares the store with a fresh index

`serveReconcile` returns no count of reparsed files. So the test puts a node that no source file declares into the store, and records a revision that is one lower than the revision of the binary. No source file changes, so an incremental sync leaves that node in the store. After `serveReconcile`, the test compares the store with the store of a fresh index of the same tree. The test first asserts that the two stores differ before the startup sync, so it cannot pass on a store that needed no rebuild.

Alternative: replace `runSync` in the test and read its statistics. The test then does not run the real sync, and it proves nothing about the store.

### D4: One helper writes a node to a store

The new test and `TestSyncRebuildsAnOlderStore` both put a stale node into a store. The helper `putNode` of `internal/indexer/revision_test.go` moves to the package `storetest` as `PutNode`, and both tests call it.

Alternative: copy the helper into `internal/cli`. The repository then holds two copies of one helper.

## Risks / Trade-offs

- [A store of a fresh index differs from a rebuilt store in a field that is no part of the graph] → `storetest.ExportNormalized` clears the two fields of that kind, the time of the last sync and the commit count. `TestSyncRebuildsAnOlderStore` compares stores in the same way.

## Requirement map

| Requirement | Decision |
|---|---|
| The revision grows with each change of the indexer | D1 |
| Startup sync before serving (SYNC-03) | D2, D3, D4 |

## Reuse

- The new test `TestServeReconcileRebuildsAnOlderStore` in `internal/cli/revision_test.go` follows `TestServeReconcileSkipsANewerStore` in the same file.
- The helper `PutNode` in `internal/graphstore/storetest/storetest.go` follows `SetExtractorRevision` in the same file. It replaces `putNode` of `internal/indexer/revision_test.go`.

## Invariants

- I1: The check passes a record that equals the record of the base branch. Enforced: `tools/indexrev/main.go`. Test: `TestCheck`.
- I2: After the startup sync of the server on a store from an older indexer, the store holds the same nodes and edges as a fresh index of the tree. Enforced: `internal/cli/serve.go`. Test: `TestServeReconcileRebuildsAnOlderStore`.

## Not covered

- A store that records the revision of the binary and lacks a capability flag. No binary writes such a store, because a new flag comes with a change of the indexer sources, and each such change raises the revision.
- What the server prints during a rebuild at startup, and how long the first request waits. The change corrects the two requirements only.
- A startup with a store that another process holds, and a startup with a store from a newer indexer. The requirement "Startup sync failures" covers both.
