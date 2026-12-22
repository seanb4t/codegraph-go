# Tasks

## 1. The generator and the record

- [ ] 1.1 Add `tools/indexrev/main.go` with the hash of design D7, and the table test `TestHashInputs` with one case for each input scenario of the spec: a changed statement, a change of comments or layout, a changed `//go:build` line, a `_test.go` file, a file under `testdata`, a renamed file, a tree-sitter module version, and the version of another module. Each case builds a temporary tree and compares two hashes. Verify with `mise exec -- go test -count=1 -run TestHashInputs ./tools/indexrev/`. Covers: The revision grows with each change of the indexer
- [ ] 1.2 Add the write of the record and the test `TestGenerateKeepsOrRaisesByOne`: no record gives the revision 1, an equal hash leaves the file as it is, a new hash gives the committed revision plus one, and a second run changes nothing. Verify with `mise exec -- go test -count=1 -run TestGenerateKeepsOrRaisesByOne ./tools/indexrev/`. Covers: The revision grows with each change of the indexer
- [ ] 1.3 Add the flag `-check` and the test `TestCheck`: a stale record fails and the message names `task indexer:revision`, a current record passes and reports the number of source files and of modules, a tree with no source file fails, and a `go.mod` with no tree-sitter module fails. Verify with `mise exec -- go test -count=1 -run TestCheck ./tools/indexrev/`. Covers: The revision grows with each change of the indexer
- [ ] 1.4 Add the tasks `indexer:revision` and `indexer:revision:drift` to `Taskfile.yml`, and run `task indexer:revision` to write `internal/schema/extractor_revision_gen.go` with the revision 1. Verify with `mise exec -- task indexer:revision:drift`. Covers: The revision grows with each change of the indexer
- [ ] 1.5 Add the step `Indexer revision drift guard` to the job `test (go)` in `.github/workflows/ci.yml`, after the CLI reference drift guard. The positive assertion of the gate is the line `indexrev: hashed <n> source files and <m> modules`. If `n` or `m` is 0, the gate fails. Verify with `mise exec -- actionlint .github/workflows/ci.yml`. Covers: The revision grows with each change of the indexer
- [ ] 1.6 Add the Renovate rule of design D8 to `renovate.json`, after the Go module rule. Verify with `jq -e '[.packageRules[] | select(.postUpgradeTasks.fileFilters // [] | index("internal/schema/extractor_revision_gen.go"))] | length == 1' renovate.json`. Covers: none
- [ ] 1.7 Add the record and its task to the list of generated files in `CONTRIBUTING.md`. Verify by a read of `CONTRIBUTING.md`: a contributor learns that a change of the indexer sources or of a tree-sitter module needs `task indexer:revision`, and that CI fails without it. Covers: none

## 2. The store records the revision

- [ ] 2.1 Add `uint32 extractor_revision = 18` to `Meta` in `internal/schema/graph.proto` and run `task proto:gen`. Verify with `mise exec -- task proto:drift`. Covers: A store records the revision of the indexer that wrote it
- [ ] 2.2 Set the field in `stampCapabilities`, and add the test `TestEveryMetaWriteRecordsTheRevision` to `internal/indexer/revision_test.go`: after a full index, after a sync with one changed file, after a sync with one deleted file, and after an export and an import, the revision of the store is the expected one. Verify with `mise exec -- go test -count=1 -run TestEveryMetaWriteRecordsTheRevision ./internal/indexer/`. Covers: A store records the revision of the indexer that wrote it

## 3. The rebuild and the refusal

- [ ] 3.1 Change the start of `Sync` as design D3 says, so a store with a lower revision or with none gets a full index. Add the test `TestSyncRebuildsAnOlderStore`: a store with no revision that holds one node that a fresh index does not have, and a store with a revision that is one lower. Each sync reports every file as reparsed and leaves the same nodes and edges as a fresh index, and the second and the third sync with one changed file reparse 1 file. Verify with `mise exec -- go test -count=1 -run TestSyncRebuildsAnOlderStore ./internal/indexer/`. Covers: A store from an older indexer is rebuilt once
- [ ] 3.2 Add the error `ErrStoreNewer` with both revisions and the text of design D4, returned before the writer lock. Add the test `TestSyncRefusesANewerStore`: the nodes, the edges and the Meta of the store are equal before and after, the error names both revisions, an upgrade and `codegraph index`, a newer store without the C prototype mark is refused too, and after a full index the next sync with one changed file reparses 1 file. Verify with `mise exec -- go test -count=1 -run TestSyncRefusesANewerStore ./internal/indexer/`. Covers: A sync refuses a store from a newer indexer
- [ ] 3.3 Add the tests `TestSyncCommandRefusesANewerStore` and `TestCallersReadsANewerStore` to `internal/cli`: `codegraph sync` exits with a non-zero status and prints the error, and `codegraph callers` lists the callers that the store holds. Verify with `mise exec -- go test -count=1 -run 'TestSyncCommandRefusesANewerStore|TestCallersReadsANewerStore' ./internal/cli/`. Covers: A sync refuses a store from a newer indexer
- [ ] 3.4 Add the test `TestDaemonStaysRunningOnANewerStore` to `internal/daemon`: a daemon on a store with a higher revision gets a file change, its sync returns `ErrStoreNewer` through the real `indexer.Sync`, and the daemon then handles a second file change. The test waits on the daemon's own sync callback. Verify with `mise exec -- go test -count=1 -run TestDaemonStaysRunningOnANewerStore ./internal/daemon/`. Covers: A sync refuses a store from a newer indexer; Startup sync failures

## 4. The server and the worktree index

- [ ] 4.1 Make `serveReconcile` skip the startup sync for `ErrStoreNewer` with one stderr line, and add the test `TestServeReconcileSkipsANewerStore`: it returns nil, stderr names both revisions, an upgrade and `codegraph index`, and a tool call of a server on that store answers from the store. Verify with `mise exec -- go test -count=1 -run TestServeReconcileSkipsANewerStore ./internal/cli/`. Covers: Startup sync failures
- [ ] 4.2 Add the revision condition to `seedUsable`, and the test `TestSeedFromAnotherRevisionIsNotUsed` to `internal/wtindex`: with a main store of a higher revision, and with one of a lower revision, the worktree's store holds the same nodes and edges as a fresh index of the worktree and records the revision of the binary. Verify with `mise exec -- go test -count=1 -run TestSeedFromAnotherRevisionIsNotUsed ./internal/wtindex/`. Covers: A worktree index does not start from the store of another indexer revision

## 5. Status

- [ ] 5.1 Fill `index.builtWithExtractionVersion`, `index.currentExtractionVersion` and `index.reindexRecommended` as design D6 says, and add the test `TestStatusReportsTheRevisions` to `internal/query`: equal revisions, a lower store, a store with no revision, and a higher store. Verify with `mise exec -- go test -count=1 -run TestStatusReportsTheRevisions ./internal/query/`. Covers: Status shows the revision of the store and of the binary
- [ ] 5.2 Add the two advisory lines to `internal/query/render_status.go` and `internal/cli/present/status.go`, with the tests `TestStatusAdvisoryForRevisions` in `internal/query`, for the text and for the markdown that the `codegraph_status` tool returns, and `TestRenderStatus_RevisionAdvisory` in `internal/cli/present`. Verify with `mise exec -- go test -count=1 -run 'TestStatusAdvisoryForRevisions|TestRenderStatus_RevisionAdvisory' ./internal/query/ ./internal/cli/present/`. Covers: Status shows the revision of the store and of the binary
- [ ] 5.3 If the golden files or the CLI reference change, regenerate them and read each difference. Verify with `mise exec -- task test:golden docs:cli:drift`. Covers: none

## 6. Integration

- [ ] 6.1 Run the whole suite and the linters. Verify with `mise exec -- task test lint`. Covers: none
- [ ] 6.2 Add two changelog fragments: `task changie -- new --interactive=false -k Features -b "After an upgrade that changed the indexer, the first sync rebuilds the index one time, so the whole graph comes from the new version."` and `task changie -- new --interactive=false -k Breaking -b "An older codegraph refuses to sync an index that a newer codegraph wrote, and status reports the indexer revisions in index.builtWithExtractionVersion and index.currentExtractionVersion."` Verify with `git status --short .changes/unreleased`. Covers: none

## Workflow follow-up

- The maintainer adds the new Renovate command to the allow list of the self-hosted worker, in its own repository.
- Archive the change after the implementation review approves it.
