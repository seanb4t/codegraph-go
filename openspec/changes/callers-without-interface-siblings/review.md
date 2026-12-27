---
verdict: changes-requested
phase: plan
reviewed_at: 2026-12-27T17:35:47+00:00
head: 68722695fb4a6e30b0fc5429ea50e9753d8d8dce
round: 1
next_id: 7
lenses:
  spec-lint: ok
  plan-approach: ok
  plan-fit: ok
  plan-edges: ok
  verify: not-applicable
  second-opinion: not-applicable
---
# Review

## Questions

None.

## Intent

| item | source | requirements |
|---|---|---|
| Remove the added callers: `callers` stops listing the callers of other types' methods of the same name. | goal | Callers and impact follow only stored calls |
| Should the proposal remove these added callers from `affected` as well as from `callers` and `impact`? "yes". | goal | Callers and impact follow only stored calls; Affected follows only stored calls |
| A user must be able to read that a call through an interface value gives no caller today. | goal | task 2.1; task 2.2; task 2.3; task 2.4 |
| `callers` lists only the callers with a stored call of the method. In the example of the issue, `callers Reset` lists two rows and not four. | what-changes | Callers and impact follow only stored calls; A call through an interface value is no caller of an implementation |
| `impact` walks only stored calls, at each step. Its node count and its edge count go down with it. | what-changes | Callers and impact follow only stored calls |
| `affected` walks only stored calls. It lists fewer wrong tests, and it also misses some tests that reach the changed file only through an interface value. The design holds the numbers. | what-changes | Affected follows only stored calls; A call through an interface value is no caller of an implementation |
| The MCP tools `codegraph_callers` and `codegraph_impact` and the pages of the graph UI give the same shorter answers, because they use the same queries. No output shape changes. | what-changes | Callers and impact follow only stored calls; Affected follows only stored calls |
| The spec text that keeps the output of a name with one definition byte for byte gets a second exception, for `impact`. | what-changes | A name with one definition keeps its output |
| The capability document, the help of `affected`, the MCP reference texts of `callers` and `impact`, the README and the agent skill say that a call through an interface value is no caller of an implementation. | what-changes | task 2.1; task 2.2; task 2.3; task 2.4 |

## Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|
| R-1 | plan-approach,plan-edges | blocker | in-change | pap-1: The requirement promises that each call through an interface value is a caller of the indexed interface method. The index leaves such a call unresolved when it does not know the type of the receiver, for example a Java pattern variable. No decision changes that, and Not covered does not list it.; ped-1: The requirement promises a stored call for every interface call where the index holds the interface method, but a Java call such as `runners.get(0).run()` has a receiver of unknown type and gets no edge. | specs/graph-queries/spec.md > Requirement: A call through an interface value is no caller of an implementation — "Where the index holds the method of the interface as a symbol, the call SHALL be listed as a caller of that method." | pap-1: Limit the sentence to a call for which the index stores an edge to the method of the interface, for example: "Where the index stores the call as a call of the method of the interface, it SHALL be listed as a caller of that method."; ped-1: Limit the sentence of the requirement to a call on a value whose type the index knows, and add to `## Not covered` the call through an interface value of unknown type, such as `runners.get(0).run()`, which has no caller row. Use the same limit in the new section of docs/LANGUAGE-CAPABILITY-MATRIX.md (task 2.4). |  | severity? should-fix 0.78 | unmet-requirement |
| R-2 | plan-approach | blocker | in-change | The proposal says that the README states the limit on interface calls. D4 changes only the comment of one example and a tier name there, and no read check of tasks.md covers the README, so nothing produces the statement. | proposal.md > What Changes — "the README and the agent skill say that a call through an interface value is no caller of an implementation" | State in D4 what the README tells the reader about interface calls, and add "Verify by a read of `README.md`: ..." with that statement to task 2.4. Or take the README out of that item of the proposal. |  | severity? should-fix 0.73 | unmet-requirement |
| R-3 | plan-edges | should-fix | in-change | The scenario `A method that the interface declares` also requires that `node` names the same caller, and no task or decision plans an assertion on `node`; the planned test compares the rows of `callers` only. | specs/graph-queries/spec.md > Scenario: A method that the interface declares — "`codegraph node Close --file file.go` names the same caller" | In task 1.1, let `TestCallersListOnlyStoredCalls` in internal/query/interface_calls_test.go also query the node detail of `Close` with the file `file.go`, and require that its callers are exactly `closeFile`, the same set as `CallersSelected` gives. |  |  | false-test |
| R-4 | plan-approach | suggestion | in-change | The requirement for affected does not name a test that calls an overload set with a member in the changed file. The code that D1 keeps lists such a test, and a unit test with a hand-built graph pins it. The requirement for callers names the overload set, and this one does not. | specs/graph-queries/spec.md > Requirement: Affected follows only stored calls — "`affected` SHALL list only tests that reach a symbol of a changed file through a chain of stored calls." | Add the overload set to the sentence: "a symbol of a changed file, or the overload set of such a symbol". |  | severity? should-fix 0.77 |  |
| R-5 | plan-edges | suggestion | in-change | The property test of I1 can pass with nothing checked for `affected`: its only non-empty guard asks for two types that share an interface and a called method name, not for a test file that calls one of them. | design.md > D3: The tests index real source — "It fails when no run drew two types that share an interface and a called method name." | In D3 and task 1.2, use `pgregory.net/rapid` as internal/query/definitions_test.go does, draw callers in `_test.go` files and a chain of two or more calls before the method, and fail when no run gave a non-empty `affected` answer over types that share an interface. Show the failure for each of the three queries before task 1.1 deletes the rule. |  |  |  |
| R-6 | plan-fit | suggestion | in-change | The Reuse row for the new interface call tests composes testtree.Write and indexedEngine by hand, and does not name treeEngine, the helper of the same package that already does exactly that. | design.md > Reuse — "write their source with `internal/testtree/testtree.go` and open it with `indexedEngine` of `internal/query/engine_test." | Name `treeEngine` of `internal/query/definitions_test.go` in the first Reuse row, and have the tests of task 1.1 call it. |  |  |  |

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | 68722695fb4a6e30b0fc5429ea50e9753d8d8dce | 52dba79952d6cbd227a54a5de9e9017572ecb10ba6134598b002c3fdc6c00ef3 | 85839d49877a | changes-requested | 6 | 0 | 0 | 0 |  |

## Judge

judge: 12 questions, 0.000 USD

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.

## Verification runs

None.

## Dropped

None.

## Lens notes

- plan-approach: Task 2.2 has a read check of internal/mcp/resources/callers.md and none of internal/mcp/resources/impact.md, which the proposal also names. D4 and the task do change that file, so this is no finding. A second read check with the same statement would let the implementation review confirm it.
- plan-approach: Task 2.4 changes docs/AGENT-CAPABILITIES.md as D4 and D5 say, but neither decision names that file. Line 116 lists the axis dispatch, which D4 renames in the capability document.
- plan-approach: The goal also says that the storage of interface methods and of the calls through them is not part of the change. That sentence excludes work, so it has no intent entry. The Out of scope section of proposal.md states it.
- plan-approach: The comment of the Affected handler at internal/uiserver/handlers.go:589 says that Affected builds the implements index. It becomes wrong with D1, and task 1.1 corrects only the comments of traverse.go.
- plan-approach: The measured numbers of design.md and explore.md (pebble, hugo) and the results of the small projects in nine languages have no source in the repository, so they were not reproduced. The sums that the design derives from them agree.
- plan-edges: I1: The answers of callers, impact and affected are the same with and without the implements edges \| enforced at internal/query/traverse.go, by the deletion of dispatchSiblingIDs (task 1.1) \| boundary test TestAnswersDoNotDependOnImplementsEdges plus the scenario tests; see ped-3 for the affected arm
- plan-edges: I2: explore still shortens the source of types that share an interface \| enforced at internal/query/detail.go through BuildImplementsIndex \| boundary test: TestSkeletonization gives computeSkeletonFiles an index made by hand, so it does not reach detail.go or BuildImplementsIndex. The hugo explore goldens hold signature-only blocks, and TestGoldensMatchLiveEngineOutput in task 1.4 compares them, so the wiring has a proof. The Test entry of I2 can name that test.
- plan-edges: I3: No index is rebuilt \| enforced at tools/indexrev -check against internal/schema/extractor_revision_gen.go \| boundary test none, by design. I ran the check on a copy: unchanged sources pass, a new comment in matrix.go passes, and a renamed field Dispatch fails as stale. D5 and task 3.1 hold.
- plan-edges: I4: impact follows only stored calls at each step of its walk \| enforced at internal/query/traverse.go (task 1.1) \| boundary test TestImpactFollowsOnlyStoredCalls, with the flush scenario at the second step
- plan-edges: I5: A call through an interface value is never a caller of an implementation \| enforced at internal/indexer/resolve/resolver.go, which has no pick by name alone for a receiver of unknown type, and by task 1.1 \| boundary test TestInterfaceCallIsNoCallerOfAnImplementation, in Go and Java
- plan-edges: I6: A call through an interface value is a caller of the interface method where the index holds it \| enforced at internal/indexer/resolve/resolver.go for a receiver of known type only \| boundary test TestInterfaceCallIsNoCallerOfAnImplementation, for a parameter of declared type; see ped-1
- plan-edges: I7: A name with one definition keeps its output byte for byte, less the two exceptions \| enforced at internal/query/overloads.go and internal/cli \| boundary test TestJSONOfANameWithOneDefinitionHasNoNewKeys, the text test in internal/cli/query_cli_test.go and the goldens of task 1.4
- plan-edges: The extractors of Go, TypeScript, Rust and Swift emit no node for a method of an interface, trait or protocol, so the condition of I6 is false in these languages.
- plan-fit: The other Reuse rows fit: the property test follows the rapid test and defGraph builder of definitions_test.go, and the help text follows an existing cobra Long string.
- plan-fit: The column rename to `Implements edges` while the field stays `Dispatch` is named and reasoned in D5, and matrix_test.go matches the table rows by position, so no finding.
- plan-fit: The repository has no library-preference rows in the prompt; only the generic rows were applied.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-queries/spec.md","Requirement: A call through an interface value is no caller of an implementation"],"Where the index holds the method of the interface as a symbol, the call SHALL be listed as a caller of that method."] |  |  |  |  | severity? should-fix 0.78 | pap-1: The requirement promises that each call through an interface value is a caller of the indexed interface method. The index leaves such a call unresolved when it does not know the type of the receiver, for example a Java pattern variable. No decision changes that, and Not covered does not list it.; ped-1: The requirement promises a stored call for every interface call where the index holds the interface method, but a Java call such as `runners.get(0).run()` has a receiver of unknown type and gets no edge. |
| R-2 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"the README and the agent skill say that a call through an interface value is no caller of an implementation"] |  |  |  |  | severity? should-fix 0.73 | The proposal says that the README states the limit on interface calls. D4 changes only the comment of one example and a tier name there, and no read check of tasks.md covers the README, so nothing produces the statement. |
| R-3 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/graph-queries/spec.md","Scenario: A method that the interface declares"],"`codegraph node Close --file file.go` names the same caller"] |  |  |  |  |  | The scenario `A method that the interface declares` also requires that `node` names the same caller, and no task or decision plans an assertion on `node`; the planned test compares the rows of `callers` only. |
| R-4 | 1 | 1 | suggestion | in-change |  | ["artifact",["specs/graph-queries/spec.md","Requirement: Affected follows only stored calls"],"`affected` SHALL list only tests that reach a symbol of a changed file through a chain of stored calls."] |  |  |  |  | severity? should-fix 0.77 | The requirement for affected does not name a test that calls an overload set with a member in the changed file. The code that D1 keeps lists such a test, and a unit test with a hand-built graph pins it. The requirement for callers names the overload set, and this one does not. |
| R-5 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","D3: The tests index real source"],"It fails when no run drew two types that share an interface and a called method name."] |  |  |  |  |  | The property test of I1 can pass with nothing checked for `affected`: its only non-empty guard asks for two types that share an interface and a called method name, not for a test file that calls one of them. |
| R-6 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Reuse"],"write their source with `internal/testtree/testtree.go` and open it with `indexedEngine` of `internal/query/engine_test.go`."] |  |  |  |  |  | The Reuse row for the new interface call tests composes testtree.Write and indexedEngine by hand, and does not name treeEngine, the helper of the same package that already does exactly that. |

## Reviewed files

| path | content | patch |
|---|---|---|
| openspec/changes/callers-without-interface-siblings/.openspec.yaml | a04951f940a2cbee485e7f9b18f02274f2688467 |  |
| openspec/changes/callers-without-interface-siblings/clarify.md | 2757189267974d3d89d4bc4ca7a79e1e8bb3de59 |  |
| openspec/changes/callers-without-interface-siblings/design.md | f6d05d7a107160c84bd9a372b690097ae6289d01 |  |
| openspec/changes/callers-without-interface-siblings/explore.md | c9b82dcab05729d4d8fed27887101796db1f8400 |  |
| openspec/changes/callers-without-interface-siblings/proposal.md | b2fe541ea7420125138c828d092b02e4b23209c8 |  |
| openspec/changes/callers-without-interface-siblings/specs/graph-queries/spec.md | 1bbefe9063b326bdd6affb7d370e932acbaa2164 |  |
| openspec/changes/callers-without-interface-siblings/tasks.md | sha256:63274478696339e7086bbc43b620b33833069fa3b97b6af1d4db86fbb369eae9 |  |
