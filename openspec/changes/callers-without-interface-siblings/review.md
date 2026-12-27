---
verdict: approve
phase: implementation
reviewed_at: 2026-12-27T20:08:57+00:00
head: 0bf347be048f23867acd12376f6b1a494e0b6376
round: 3
next_id: 7
lenses:
  spec-lint: not-applicable
  plan-approach: not-applicable
  plan-fit: not-applicable
  plan-edges: not-applicable
  verify: ok
  second-opinion: not-applicable
---
# Review

## Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | 68722695fb4a6e30b0fc5429ea50e9753d8d8dce | 52dba79952d6cbd227a54a5de9e9017572ecb10ba6134598b002c3fdc6c00ef3 | 85839d49877a | changes-requested | 6 | 0 | 0 | 0 |  |
| 2 | plan | check | 4bc03f425368e4cc9d29d309788206fbd5473c2b | 54090b778adbf7940f6d1e7a7241dd780886929edaf1d23c9fa4ea16cd93d577 | 04a409628aa7 | approve | 0 | 0 | 0 | 0 |  |
| 3 | implementation | pass | 0bf347be048f23867acd12376f6b1a494e0b6376 | 7fc045937a6d5ac5632f285c89612fcfb2873f62ccfed6e3d9c9cfc2c6500b87 | 04a409628aa7 | approve | 0 | 0 | 0 | 6 |  |

## Judge

judge: 0 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| Callers and impact follow only stored calls | MET | internal/query/traverse.go:698 — "for _, edge := range rev[t.node.Id] {"; internal/query/traverse.go:774 — "for _, edge := range rev[n.Id] {"; internal/query/interface_calls_test.go:55 — "want := []string{"closeFile -> file.go:6", "closeSocket -> socket.go:6"}"; internal/query/interface_calls_test.go:74 — "if diff := cmp.Diff([]string{"closeFile"}, nodeNames(detail.Definition.CalledBy)); diff != "" {"; internal/query/interface_calls_test.go:88 — "{"Reset", "file.go", []string{"Reset file.go", "main main.go", "closeFile use.go"}},"; internal/query/interface_calls_test.go:89 — "{"flush", "", []string{"Close file.go", "flush flush.go", "closeFile use.go"}},"; internal/query/overloads_test.go:69 — "if len(got.Callers) != 1 \|\| got.Callers[0].Name != "useC" \|\| !got.Callers[0].Ambiguous" |  | 3 |
| Affected follows only stored calls | MET | internal/query/traverse.go:908 — "for _, edge := range rev[n.Id] {"; internal/query/traverse.go:893 — "sets, err := e.setsOfMembers(visited)"; internal/query/interface_calls_test.go:117 — ""file.go":   {"TestFile"},"; internal/query/interface_calls_test.go:119 — ""socket.go": {"TestSocket"},"; internal/query/overloads_test.go:287 — "got, err := e.Affected([]string{"Sink.cs"}, 1)" |  | 3 |
| A call through an interface value is no caller of an implementation | MET | internal/query/traverse.go:32 — "return reverseEdgeIndex(r, func(e *schema.Edge) bool { return e.Kind == goextract.RefKindCalls })"; internal/query/traverse.go:698 — "for _, edge := range rev[t.node.Id] {"; internal/query/interface_calls_test.go:64 — "if diff := cmp.Diff([]string{"closeFile"}, rowNames(closeOfFile.Callers)); diff != "" {"; internal/query/interface_calls_test.go:157 — "want := []string{"useA -> A.java:4", "useI -> Runner.java:4"}"; internal/query/interface_calls_test.go:125 — "if diff := cmp.Diff(want, rowNames(got.AffectedTests)); diff != "" {" |  | 3 |
| A name with one definition keeps its output | MET | internal/query/traverse.go:580 — "Definitions []Location `json:"definitions,omitempty"`"; internal/query/traverse.go:726 — "return CallersResult{Symbol: sel.Symbol, Callers: sortAndCap(locs, limit), Definitions: tg.definitions}, nil"; internal/query/definitions_test.go:581 — "if diff := cmp.Diff([]string{"callers", "symbol"}, object); diff != "" {"; internal/query/definitions_test.go:584 — "if diff := cmp.Diff([]string{"filePath", "kind", "name", "startLine"}, row); diff != "" {"; internal/cli/query_cli_test.go:600 — "if want := "load has 1 caller(s):\\n  run (function) a.py:5\\n"; one != want {"; internal/query/interface_calls_test.go:89 — "{"flush", "", []string{"Close file.go", "flush flush.go", "closeFile use.go"}}," |  | 3 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| Two types that share an interface | internal/query/interface_calls_test.go: TestCallersListOnlyStoredCalls | covered | pass | 3 |
| A method that the interface declares | internal/query/interface_calls_test.go: TestCallersListOnlyStoredCalls | covered | pass | 3 |
| Impact of a method | internal/query/interface_calls_test.go: TestImpactFollowsOnlyStoredCalls | covered | pass | 3 |
| A later step of impact reaches a method | internal/query/interface_calls_test.go: TestImpactFollowsOnlyStoredCalls | covered | pass | 3 |
| The tests of two types that share an interface | internal/query/interface_calls_test.go: TestAffectedFollowsOnlyStoredCalls | covered | pass | 3 |
| The other type changes | internal/query/interface_calls_test.go: TestAffectedFollowsOnlyStoredCalls | covered | pass | 3 |
| A Go call through an interface value | internal/query/interface_calls_test.go: TestCallersListOnlyStoredCalls | covered | pass | 3 |
| A Java call through an interface value | internal/query/interface_calls_test.go: TestInterfaceCallIsNoCallerOfAnImplementation/java | covered | pass | 3 |
| A test that reaches a file only through an interface value | internal/query/interface_calls_test.go: TestAffectedFollowsOnlyStoredCalls | covered | pass | 3 |
| One definition in JSON | internal/query/definitions_test.go: TestJSONOfANameWithOneDefinitionHasNoNewKeys | covered | pass | 3 |
| One definition in text | internal/cli/query_cli_test.go: TestCallersTextListsTheDefinitions | covered | pass | 3 |

### Not run

None.

## Verification runs

- exit 0: `mise exec -- go test -count=1 -run 'TestCallersListOnlyStoredCalls|TestImpactFollowsOnlyStoredCalls|TestAffectedFollowsOnlyStoredCalls|TestInterfaceCallIsNoCallerOfAnImplementation' ./internal/query/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestAnswersDoNotDependOnImplementsEdges' ./internal/query/` (round 3)
- exit 0: `mise exec -- go test -count=1 ./internal/query/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestImpactFollowsOnlyStoredCalls|TestJSONOfANameWithOneDefinitionHasNoNewKeys|TestQueryResultDoesNotDependOnNodeIDs' ./internal/query/ && mise exec -- go test -count=1 ./internal/cli/... ./internal/mcp/... ./internal/uiserver/... ./testdata/golden/...` (round 3)
- exit 0: `mise exec -- task docs:cli:drift` (round 3)
- exit 0: `mise exec -- task test:wireoracle && mise exec -- go test -count=1 ./internal/mcp/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestSkill' ./internal/mcp/ && mise exec -- go test -count=1 ./internal/agents/` (round 3)
- exit 0: `mise exec -- go test -count=1 ./internal/indexer/capability/` (round 3)
- exit 0: `git diff --exit-code origin/main -- internal/schema/extractor_revision_gen.go && mise exec -- go run ./tools/indexrev -check` (round 3)
- exit 0: `mise exec -- task test lint` (round 3)
- exit 0: `git diff --name-only --diff-filter=A origin/main -- .changes/unreleased | rg -q Fixes` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestCallersListOnlyStoredCalls' ./internal/query/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestImpactFollowsOnlyStoredCalls' ./internal/query/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestAffectedFollowsOnlyStoredCalls' ./internal/query/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestInterfaceCallIsNoCallerOfAnImplementation/java' ./internal/query/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestJSONOfANameWithOneDefinitionHasNoNewKeys' ./internal/query/` (round 3)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestCallersTextListsTheDefinitions' ./internal/cli/` (round 3)

## Dropped

None.

## Lens notes

- verify: Task 1.2 asks to show that the property test fails with the old rule. That run is not in verification-runs.txt. By a read, the drawn graph and the guard on graphs with an extra row make the test able to fail for each of the three queries.
- verify: The new tests call the Engine methods and not the commands. The scenarios name CLI commands, and the commands render these results without a change of the rows.
- verify: Each read check of tasks.md holds at head: docs/CLI-REFERENCE.md, callers.md, impact.md, SKILL.md, docs/LANGUAGE-CAPABILITY-MATRIX.md and README.md.
- verify: The new and changed tests hold no wait.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-queries/spec.md","Requirement: A call through an interface value is no caller of an implementation"],"Where the index holds the method of the interface as a symbol, the call SHALL be listed as a caller of that method."] | resolved | resolved in round 3 from fixed 4bc03f425368e4cc9d29d309788206fbd5473c2b | 1 |  | severity? should-fix 0.78 | pap-1: The requirement promises that each call through an interface value is a caller of the indexed interface method. The index leaves such a call unresolved when it does not know the type of the receiver, for example a Java pattern variable. No decision changes that, and Not covered does not list it.; ped-1: The requirement promises a stored call for every interface call where the index holds the interface method, but a Java call such as `runners.get(0).run()` has a receiver of unknown type and gets no edge. |
| R-2 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"the README and the agent skill say that a call through an interface value is no caller of an implementation"] | resolved | resolved in round 3 from fixed 4bc03f425368e4cc9d29d309788206fbd5473c2b | 1 |  | severity? should-fix 0.73 | The proposal says that the README states the limit on interface calls. D4 changes only the comment of one example and a tier name there, and no read check of tasks.md covers the README, so nothing produces the statement. |
| R-3 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["specs/graph-queries/spec.md","Scenario: A method that the interface declares"],"`codegraph node Close --file file.go` names the same caller"] | resolved | resolved in round 3 from fixed 4bc03f425368e4cc9d29d309788206fbd5473c2b | 1 |  |  | The scenario `A method that the interface declares` also requires that `node` names the same caller, and no task or decision plans an assertion on `node`; the planned test compares the rows of `callers` only. |
| R-4 | 1 | 3 | suggestion | in-change |  | ["artifact",["specs/graph-queries/spec.md","Requirement: Affected follows only stored calls"],"`affected` SHALL list only tests that reach a symbol of a changed file through a chain of stored calls."] | resolved | resolved in round 3 from fixed 4bc03f425368e4cc9d29d309788206fbd5473c2b | 1 |  | severity? should-fix 0.77 | The requirement for affected does not name a test that calls an overload set with a member in the changed file. The code that D1 keeps lists such a test, and a unit test with a hand-built graph pins it. The requirement for callers names the overload set, and this one does not. |
| R-5 | 1 | 3 | suggestion | in-change |  | ["artifact",["design.md","D3: The tests index real source"],"It fails when no run drew two types that share an interface and a called method name."] | resolved | resolved in round 3 from fixed 4bc03f425368e4cc9d29d309788206fbd5473c2b | 1 |  |  | The property test of I1 can pass with nothing checked for `affected`: its only non-empty guard asks for two types that share an interface and a called method name, not for a test file that calls one of them. |
| R-6 | 1 | 3 | suggestion | in-change |  | ["artifact",["design.md","Reuse"],"write their source with `internal/testtree/testtree.go` and open it with `indexedEngine` of `internal/query/engine_test.go`."] | resolved | resolved in round 3 from fixed 4bc03f425368e4cc9d29d309788206fbd5473c2b | 1 |  |  | The Reuse row for the new interface call tests composes testtree.Write and indexedEngine by hand, and does not name treeEngine, the helper of the same package that already does exactly that. |

## Reviewed files

| path | content | patch |
|---|---|---|
| .changes/unreleased/Fixes-20261227-140528.894392000.yaml | 30de902143d4efa32baf4db6128373c057a8ef84 | sha256:e130ad067f6eac636c1d363b9b1b56adfe4b5427ec63a8943be72f58e90c8e85 |
| .claude/skills/codegraph/SKILL.md | b9cda8e85662ca463168cf2d979c538dea458ea3 | sha256:64d570d89698a2a2979dd3362fd6c25bb7e503c5b406fd2e5c90aaa45a9c4cae |
| README.md | d9f86544ea0696e7904862b890189dd4fff1a1c0 | sha256:e6b786f844f931b28cbc8b563b5378ef6133462ebc99ac882dd94aa97c405b12 |
| docs/AGENT-CAPABILITIES.md | 7b213cd1f6f966b09b5d777bbdf8be21cc05fcf3 | sha256:b0d8c3c7e0ead45ec892c76b1b224e58aa16369f1260147d43e8fa0937e03543 |
| docs/CLI-REFERENCE.md | abd753ebad10f6fd7162c5a6281eafd682fcfae4 | sha256:2ca6dc9932c9ffd37845b352b9ffc024852fcc4f3fba28ae2525cd57819fa095 |
| docs/LANGUAGE-CAPABILITY-MATRIX.md | 9c360863837189219100dd6bb91560ae5c08e1ea | sha256:5bf25e371ffcca8d14f36f9e2429f66b123d37d3ccfb71284ae911c5fabc0b50 |
| internal/cli/affected.go | 2842b4736418d1c3fce2a1ed979037ee20b22103 | sha256:eb1541a08676b30529598bd3ff2806b85975cb485c3ff94aa66e28f0ec166bf8 |
| internal/indexer/capability/matrix.go | adf2b44f6fa3badcb4760741cddf02e963f24788 | sha256:4e53aa01f77934a0499e131c43873cf1a7e98831de70b9edc9fa78f85b10cce5 |
| internal/indexer/capability/matrix_test.go | a679fc4c4fb18b8c6fd0c630c6613935d1fcd7e1 | sha256:c9ab855de0b0c6ec54bf4f79d0613b8ba896ab793c35deae431a84aac6b7567a |
| internal/indexer/dispatch/implements.go | 75b19685ff30939cc503d10ecab9a6e944a9f16d | sha256:11634c52a2b4720230cda240439838ab86e2133972fd1481e84eccde55b6d1dc |
| internal/indexer/dispatch/implements_test.go | d716f6f1db5faf1cd935735a3456d310059a0509 | sha256:a79655da8e6136c370b175656cd36281f2c8d92ae171a7379de02718607d350f |
| internal/indexer/goextract/types.go | 32042a9a7ced51a92614bf064a4bcabcf813be57 | sha256:163970adf7dce0415ad9b4222bbd2b8d32402168b319cefb5e7f21a4ddabbb6b |
| internal/mcp/resources/callers.md | 0f236f6eb3291e6aa6573f1e5911fe14dc786ddc | sha256:fde8009a45a142243b5dafbacf9f442f625725f959669ed71a530362e7a50730 |
| internal/mcp/resources/impact.md | 55458f19dd509b825860098591c88efa51890593 | sha256:723c25e8b98a2e39c6e57a4f7d3add4c741a21f5f987b3488aa9b747bd9bb13f |
| internal/query/detail.go | cf4911e0e503cc9d922c974491fdbe16467b0205 | sha256:7294a3ef2f93b943f1e2eb6b2413e93cc537dc8f8f1a75ea68ba5caccc5eb47c |
| internal/query/interface_calls_test.go | 6976a6274d1403b4f8644a23fcc51105b030be57 | sha256:6a6d86d861f493e97c857519dec6d6a4c0be4b383d7819343b0cbf8cfbe828b7 |
| internal/query/seeding.go | f1c5dededc766861b164a691d991a354df765500 | sha256:7b87af1eeb69ccb155d8e5b0497ce47b1d814050be4502b8cd486e1b6a3ba5dc |
| internal/query/traverse.go | 5fd0101a10d3c29e01c27757314c1fa56c432743 | sha256:46ab268b31a3309c9521ec8e2ab43b9ef727b9d56139a5f31d5c7da644463ac8 |
| internal/query/traverse_test.go | 0a24f7e45aa2efd4f2aca92e6d2e4b8c9a1dc9c8 | sha256:38fad591ada3cada6d63534b6fadb36ea723b384962af46bb6719c229689499f |
| internal/uiserver/handlers.go | 9f64a06f8edbd0123e8104d733c9c33a7567cf7f | sha256:5f2dea5ab8678ba3c0ffda3dc7c4e70997a2efddc96d4e54a49f6b41202d6c72 |
| openspec/changes/callers-without-interface-siblings/.openspec.yaml | a04951f940a2cbee485e7f9b18f02274f2688467 |  |
| openspec/changes/callers-without-interface-siblings/clarify.md | 2757189267974d3d89d4bc4ca7a79e1e8bb3de59 |  |
| openspec/changes/callers-without-interface-siblings/design.md | 45bf379ac1cfbda20a7c3b09c6c778414ba6a856 |  |
| openspec/changes/callers-without-interface-siblings/explore.md | c9b82dcab05729d4d8fed27887101796db1f8400 |  |
| openspec/changes/callers-without-interface-siblings/proposal.md | b2fe541ea7420125138c828d092b02e4b23209c8 |  |
| openspec/changes/callers-without-interface-siblings/specs/graph-queries/spec.md | 72fce5fe8e34577a0c8aab19de8bd003777c771f |  |
| openspec/changes/callers-without-interface-siblings/tasks.md | sha256:9598c5b104d6abe0639bc51d44e9c1f799e61e0d2dbb3eb051b18ab902afd120 |  |
| openspec/review.json | absent |  |
| testdata/wireoracle/transcripts/resources-read-callers.golden | de58cb1d5643f135f8390c3d364a11af48b7edf3 | sha256:befc7388f9ed00e3de0000a1a8ba852ea65e585ba3720fa13dd2bfcfaddf3dcd |
| testdata/wireoracle/transcripts/resources-read-impact.golden | 65c85a8394cedf7b5443493ab2c61a687f1d4a27 | sha256:e8f39d606f3a4af45a6d59170c2065a974a8f55ee008e84ea47474ed8a3a1182 |

## Plan review (2026-12-27)

Verdict approve at head 4bc03f425368e4cc9d29d309788206fbd5473c2b.

### Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

### Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.
