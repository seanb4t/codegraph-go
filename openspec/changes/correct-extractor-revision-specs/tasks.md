# Tasks

## 1. The check of the revision record

- [ ] 1.1 Read the cases of `TestCheck` and `TestGenerateKeepsOrRaisesByOne` in `tools/indexrev/main_test.go` against the scenarios of the requirement about the record of the base branch. Each of those scenarios needs a case that decides it: a record below the base record fails, another hash at the same revision fails, the hash of the base record at its revision passes, and another hash above the base record passes. Add a case only for a scenario that has none. Verify with `mise exec -- go test -count=1 ./tools/indexrev/`. Covers: The revision grows with each change of the indexer

## 2. The startup sync of the server

- [ ] 2.1 Move the helper `putNode` of `internal/indexer/revision_test.go` to `internal/graphstore/storetest/storetest.go` as `PutNode`, and call it from the tests of the indexer. Verify with `mise exec -- go test -count=1 -run 'TestSyncRebuildsAnOlderStore|TestSyncRebuildsAStoreThatChangesBeforeTheLock' ./internal/indexer/`. Covers: none
- [ ] 2.2 Add the test `TestServeReconcileRebuildsAnOlderStore` to `internal/cli/revision_test.go`, as design D3 says. The store records a revision that is one lower than the revision of the binary, and holds a node that no source file declares. The test asserts that this store differs from the store of a fresh index. After `serveReconcile`, the store equals the store of a fresh index of the tree, and it records the revision of the binary. Verify with `mise exec -- go test -count=1 -run TestServeReconcileRebuildsAnOlderStore ./internal/cli/`. Covers: Startup sync before serving (SYNC-03)

## 3. Integration

- [ ] 3.1 Run the whole suite and the linters. Verify with `mise exec -- task test lint`. Covers: none
- [ ] 3.2 Record `<!-- changelog-exempt: spec text and tests only, no user-visible change -->` in the body of the pull request. Verify with `gh pr view chore/522-extractor-revision-spec-text --json body --jq .body | rg -q 'changelog-exempt: '`. Covers: none

## Workflow follow-up

- Archive the change in the same pull request, after the implementation review approves it.
