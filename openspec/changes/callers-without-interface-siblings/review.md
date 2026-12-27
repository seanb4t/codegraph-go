---
verdict: approve
phase: plan
reviewed_at: 2026-12-27T17:36:27+00:00
head: 4bc03f425368e4cc9d29d309788206fbd5473c2b
round: 2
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

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | 68722695fb4a6e30b0fc5429ea50e9753d8d8dce | 52dba79952d6cbd227a54a5de9e9017572ecb10ba6134598b002c3fdc6c00ef3 | 85839d49877a | changes-requested | 6 | 0 | 0 | 0 |  |
| 2 | plan | check | 4bc03f425368e4cc9d29d309788206fbd5473c2b | 54090b778adbf7940f6d1e7a7241dd780886929edaf1d23c9fa4ea16cd93d577 | 04a409628aa7 | approve | 0 | 0 | 0 | 0 |  |

## Judge

judge: 0 questions, 0.000 USD

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.

## Verification runs

None.

## Dropped

None.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-queries/spec.md","Requirement: A call through an interface value is no caller of an implementation"],"Where the index holds the method of the interface as a symbol, the call SHALL be listed as a caller of that method."] | fixed | 4bc03f425368e4cc9d29d309788206fbd5473c2b | 1 |  | severity? should-fix 0.78 | pap-1: The requirement promises that each call through an interface value is a caller of the indexed interface method. The index leaves such a call unresolved when it does not know the type of the receiver, for example a Java pattern variable. No decision changes that, and Not covered does not list it.; ped-1: The requirement promises a stored call for every interface call where the index holds the interface method, but a Java call such as `runners.get(0).run()` has a receiver of unknown type and gets no edge. |
| R-2 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"the README and the agent skill say that a call through an interface value is no caller of an implementation"] | fixed | 4bc03f425368e4cc9d29d309788206fbd5473c2b | 1 |  | severity? should-fix 0.73 | The proposal says that the README states the limit on interface calls. D4 changes only the comment of one example and a tier name there, and no read check of tasks.md covers the README, so nothing produces the statement. |
| R-3 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/graph-queries/spec.md","Scenario: A method that the interface declares"],"`codegraph node Close --file file.go` names the same caller"] | fixed | 4bc03f425368e4cc9d29d309788206fbd5473c2b | 1 |  |  | The scenario `A method that the interface declares` also requires that `node` names the same caller, and no task or decision plans an assertion on `node`; the planned test compares the rows of `callers` only. |
| R-4 | 1 | 1 | suggestion | in-change |  | ["artifact",["specs/graph-queries/spec.md","Requirement: Affected follows only stored calls"],"`affected` SHALL list only tests that reach a symbol of a changed file through a chain of stored calls."] | fixed | 4bc03f425368e4cc9d29d309788206fbd5473c2b | 1 |  | severity? should-fix 0.77 | The requirement for affected does not name a test that calls an overload set with a member in the changed file. The code that D1 keeps lists such a test, and a unit test with a hand-built graph pins it. The requirement for callers names the overload set, and this one does not. |
| R-5 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","D3: The tests index real source"],"It fails when no run drew two types that share an interface and a called method name."] | fixed | 4bc03f425368e4cc9d29d309788206fbd5473c2b | 1 |  |  | The property test of I1 can pass with nothing checked for `affected`: its only non-empty guard asks for two types that share an interface and a called method name, not for a test file that calls one of them. |
| R-6 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Reuse"],"write their source with `internal/testtree/testtree.go` and open it with `indexedEngine` of `internal/query/engine_test.go`."] | fixed | 4bc03f425368e4cc9d29d309788206fbd5473c2b | 1 |  |  | The Reuse row for the new interface call tests composes testtree.Write and indexedEngine by hand, and does not name treeEngine, the helper of the same package that already does exactly that. |

## Reviewed files

| path | content | patch |
|---|---|---|
| openspec/changes/callers-without-interface-siblings/.openspec.yaml | a04951f940a2cbee485e7f9b18f02274f2688467 |  |
| openspec/changes/callers-without-interface-siblings/clarify.md | 2757189267974d3d89d4bc4ca7a79e1e8bb3de59 |  |
| openspec/changes/callers-without-interface-siblings/design.md | 45bf379ac1cfbda20a7c3b09c6c778414ba6a856 |  |
| openspec/changes/callers-without-interface-siblings/explore.md | c9b82dcab05729d4d8fed27887101796db1f8400 |  |
| openspec/changes/callers-without-interface-siblings/proposal.md | b2fe541ea7420125138c828d092b02e4b23209c8 |  |
| openspec/changes/callers-without-interface-siblings/specs/graph-queries/spec.md | 72fce5fe8e34577a0c8aab19de8bd003777c771f |  |
| openspec/changes/callers-without-interface-siblings/tasks.md | sha256:9598c5b104d6abe0639bc51d44e9c1f799e61e0d2dbb3eb051b18ab902afd120 |  |
