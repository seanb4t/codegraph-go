# Tasks

Each task that changes behavior starts with its tests. Run them, see them fail for the missing behavior, and then write the code.

## 1. The queries

- [ ] 1.1 Add `internal/query/interface_calls_test.go` with one test for each scenario of the new requirements, over an indexed Go module and an indexed Java package, as design D3 says. `TestCallersListOnlyStoredCalls`, `TestImpactFollowsOnlyStoredCalls`, `TestAffectedFollowsOnlyStoredCalls` and `TestInterfaceCallIsNoCallerOfAnImplementation` compare the whole list of rows. Then remove `dispatchSiblingIDs` and its three uses from `internal/query/traverse.go`, as design D1 says, and correct the comments there that describe the rule. Verify with `mise exec -- go test -count=1 -run 'TestCallersListOnlyStoredCalls|TestImpactFollowsOnlyStoredCalls|TestAffectedFollowsOnlyStoredCalls|TestInterfaceCallIsNoCallerOfAnImplementation|TestSkeletonization' ./internal/query/`. Covers: Callers and impact follow only stored calls; Affected follows only stored calls; A call through an interface value is no caller of an implementation
- [ ] 1.2 Add the property test `TestAnswersDoNotDependOnImplementsEdges`, as design D3 says. Show that it fails with the rule in place. Verify with `mise exec -- go test -count=1 -run 'TestAnswersDoNotDependOnImplementsEdges' ./internal/query/`. Covers: Callers and impact follow only stored calls; Affected follows only stored calls
- [ ] 1.3 Delete the tests of the rule and their fixture from `internal/query/traverse_test.go`: `TestCallers_DispatchTraversal`, `TestImpact_DispatchTraversal`, `TestAffected_DispatchTraversal`, the two tests with the suffix `_NoImplementsEdgesUnaffected` and `dispatchFixtureNodesEdges`. Make `buildContainsIndex` return only the owners, as design D2 says, and adapt `TestBuildContainsIndexFoldsOverloadSets`. Verify with `mise exec -- go test -count=1 ./internal/query/`. Covers: none
- [ ] 1.4 Check that a name with one definition keeps its output, and that `impact` of such a name follows only stored calls: `TestImpactFollowsOnlyStoredCalls` holds the scenario with `flush`. Verify with `mise exec -- go test -count=1 -run 'TestImpactFollowsOnlyStoredCalls|TestJSONOfANameWithOneDefinitionHasNoNewKeys|TestQueryResultDoesNotDependOnNodeIDs' ./internal/query/ && mise exec -- go test -count=1 ./internal/cli/... ./internal/mcp/... ./internal/uiserver/... ./testdata/golden/...`. Covers: A name with one definition keeps its output

## 2. The texts

- [ ] 2.1 Add the help text to `internal/cli/affected.go`, as design D4 says, and regenerate `docs/CLI-REFERENCE.md` with `mise exec -- task docs:cli`. Verify with `mise exec -- task docs:cli:drift`. Verify by a read of `docs/CLI-REFERENCE.md`: a test that reaches a changed file only through an interface value is not in the list of `codegraph affected`. Covers: none
- [ ] 2.2 Change `internal/mcp/resources/callers.md` and `internal/mcp/resources/impact.md`, as design D4 says, and capture the two wire transcripts `resources-read-callers` and `resources-read-impact` again. Verify with `mise exec -- task test:wireoracle && mise exec -- go test -count=1 ./internal/mcp/`. Verify by a read of `internal/mcp/resources/callers.md`: a call through an interface value is no caller of an implementation, and in some languages it is a caller of the method of the interface. Covers: none
- [ ] 2.3 Correct the two claims of `.claude/skills/codegraph/SKILL.md`, as design D4 says. Verify with `mise exec -- go test -count=1 -run 'TestSkill' ./internal/mcp/ && mise exec -- go test -count=1 ./internal/agents/`. Verify by a read of `.claude/skills/codegraph/SKILL.md`: `codegraph_impact` does not list a caller that reaches the method only through an interface value, and `codegraph_explore` can show the interface and its implementations but no call path between them. Covers: none
- [ ] 2.4 Change `docs/LANGUAGE-CAPABILITY-MATRIX.md`, `docs/AGENT-CAPABILITIES.md`, `README.md` and the comments of `internal/indexer/capability/matrix.go` and its test, as design D4 and D5 say. Verify with `mise exec -- go test -count=1 ./internal/indexer/capability/`. Verify by a read of `docs/LANGUAGE-CAPABILITY-MATRIX.md`: a call through an interface value is a caller of the method of the interface in Java, C#, PHP and Kotlin, gives no caller in Go, TypeScript, TSX, Rust and Swift, and is never a caller of an implementation. Covers: none

## 3. Integration

- [ ] 3.1 Check that the indexer revision did not change. Verify with `git diff --exit-code origin/main -- internal/schema/extractor_revision_gen.go && mise exec -- go run ./tools/indexrev -check`. Covers: none
- [ ] 3.2 Run the whole suite and the linters. Verify with `mise exec -- task test lint`. Covers: none
- [ ] 3.3 Add a changelog fragment that says what the three commands no longer list, and that `affected` lists fewer tests: `mise exec -- task changie -- new --interactive=false -k Fixes -b "<one sentence>"`. Verify with `git diff --name-only --diff-filter=A origin/main -- .changes/unreleased | rg -q Fixes`. Covers: none

## Workflow follow-up

- Archive the change in the same pull request, after the implementation review approves it.
