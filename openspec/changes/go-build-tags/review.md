---
verdict: approve
phase: plan
reviewed_at: 2026-12-28T21:04:02+00:00
head: e3b7c8dbc2903628de1c8e5208aab4e56b8cffcc
round: 2
next_id: 17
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
| The index takes in Go files that only a custom build tag keeps out | goal | A walk takes in each Go file whatever its build constraint |
| Two files with opposite constraints can declare the same function: say what the index holds then, and what a call to that name gives. A wrong edge is worse than a missing edge. | goal | A Go reference reaches only a declaration in the build of its file; Repeats that are not overloads follow their language; A Go type implements only an interface of a common build |
| The build tag changes nothing in the name of a package, so look for helpers that an integration test file and the unit tests both declare | goal | A Go reference reaches only a declaration in the build of its file |
| Say whether the index still differs between macOS and Linux, and take in the files of each system | goal | A walk takes in each Go file whatever its build constraint; The default build of an index is the system of its machine; A store of another system is rebuilt |
| Annotate the file as host/os/language specific | goal | A file record holds the build constraint of a Go file; The list of definitions shows the build constraint of a file; Node shows the build constraint of a file; Affected shows the build constraint of a test |
| An incremental sync must give the same store as a new index, also after a change of the //go:build line alone | goal | A sync follows a change of a build constraint; A store of another system is rebuilt |
| The stale check and the watchers use the same rules as the walk. Keep them in step. | goal | A walk takes in each Go file whatever its build constraint |
| Each Go file comes into the index, on each machine, whatever its build constraint says. | what-changes | A walk takes in each Go file whatever its build constraint |
| Two files with opposite constraints can declare one name, such as `open_cgo.go` and `open_nocgo.go`. The index holds both. A reference reaches only a declaration in the build of its own file. If that build has none, the reference gets no edge. | what-changes | A Go reference reaches only a declaration in the build of its file; Repeats that are not overloads follow their language; A Go type implements only an interface of a common build |
| The build of a file is the default build of the indexing machine with the fewest changes that the file needs. A file with no constraint is in the default build itself. | what-changes | A Go reference reaches only a declaration in the build of its file; The default build of an index is the system of its machine |
| The index records its system. A sync on another system builds the index again. | what-changes | The default build of an index is the system of its machine; A store of another system is rebuilt |
| Each file record holds its build constraint. The list of the definitions of a name, `node` and the rows of `affected` show it, such as `[integration]`. | what-changes | A file record holds the build constraint of a Go file; The list of definitions shows the build constraint of a file; Node shows the build constraint of a file; Affected shows the build constraint of a test |
| A sync after an edit of a `//go:build` line alone gives the graph of a new index. | what-changes | A sync follows a change of a build constraint |
| A malformed `//go:build` line no longer stops the whole index. The file comes in as one with no constraint. | what-changes | A malformed build constraint does not stop the index |
| A Go file whose name starts with `_` or `.` stays out, because the go command ignores it. Its record gets a reason of its own. | what-changes | A Go file that the go command ignores by name stays out |
| The first sync with the new version rebuilds each store one time. | what-changes | none |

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
| 1 | plan | pass | 764a6a3228eeb22c3ec68f815962c3d0bc328002 | d9db046f3e210af60db79c2c9e90c6f9da70f84986f91ebe0e64a41641fb58c9 | 4fd1020c4612 | changes-requested | 16 | 0 | 0 | 0 |  |
| 2 | plan | check | e3b7c8dbc2903628de1c8e5208aab4e56b8cffcc | 0007e47db6adb17771ddc8fa6c2b5d0b32f26b8bd6caf09877b9599ba68f8344 | d789498eefe4 | approve | 0 | 0 | 0 | 0 |  |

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
| R-1 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: A sync follows a change of a build constraint"],"WHEN only the build constraint of a file changes, a sync SHALL give the nodes, the edges and the file records of a new index of the tree."] | fixed | 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  | severity? should-fix 0.72 | The rules of D6 miss a caller that depends on a type with no edge to it. Files a (cgo) and b (!cgo) each declare T, embedding BaseA and BaseB, which both have Foo. mk.go has func mk() T, and main.go calls mk().Foo(). After a swap of the two constraints, main.go has edges to mk and BaseA.Foo only, not to T, so no rule parses it again and it keeps its edge to BaseA.Foo. A new index gives BaseB.Foo. The owner and class passes see equal facts, because the constraint is no fact there. |
| R-2 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: A Go reference reaches only a declaration in the build of its file"],"A call, a type reference, a read, a write or a method owner in a Go file SHALL reach only a declaration whose constraint holds in the build of that file."] | fixed | 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  |  | D3 narrows the lookups of the view, but goSelector takes an embedded struct from the hierarchy with no such check. db.go with no constraint has type DB struct { Base }, and base_linux.go and base_windows.go each declare Base. On Linux, DB embeds the Linux copy, so d.Base.Inc() in use_windows.go records a read of the Linux Base. That read crosses builds, and I3 does not hold. |
| R-3 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"The first sync with the new version rebuilds each store one time."] | fixed | 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  | severity? suggestion 0.65 | No requirement of the delta specs and no read check carries the item about the one rebuild. This is a gap in the artifacts and not in the built behaviour: the standing requirement 'A store from an older indexer is rebuilt once' of the main graph-index spec already gives it, and task 5.4 raises the revision. |
| R-4 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D3: A reference sees the build of its file"],"Two more places read declarations without the resolver and get the same check"] | fixed | 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  |  | pap-3: D3 says that two more places read declarations without the resolver. synthesizeOverrides is another one: it pairs methods over the whole graph, and D4 covers implements edges only. When Conn has Close in close_linux.go and in close_windows.go, and a struct that embeds Conn declares Close, the overrides edge goes to the copy with the lowest id. That can be the copy of another system, and an edge of today then moves to it.; pap-4: D3 says that two more places read declarations without the resolver. The hierarchy is another one, and it makes overload sets of Go copies. Two methods of one type in files with opposite constraints have one owner. When their parameter types differ, overloadGroup takes them as overloads, stores an overload_set node, and replaces the contains edges from the type to its methods. The one scenario tests functions of two files, which have different owners, so it does not see this. |
| R-5 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D3: A reference sees the build of its file"],"the values that `bindings.go` follows from a function variable to a function"] | fixed | 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  |  | pap-5: D3 describes bindings.go as following values, and checks those only. At head it also judges each write. A write in a file of another build with an unknown value, such as open = makeOpen() in init of a Windows file, or with a second visible function, still counts. A call open() in a file with no constraint then loses its derived call edge of today, although its build has the target.; ped-4: The check in bindings.go has no case that fails without it. Each planned scenario with a function variable puts the variable and its value into one tagged file. A variable with no constraint that two tagged files write then has two values, and its call of today goes away. |
| R-6 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",[".openspec.yaml","goal"],"The stale check and the watchers use the same rules as the walk."] | fixed | 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  |  | The goal asks to keep the stale check and the watchers in step with the walk. D5 gives the walk a rule for names with _ or . and leaves the other two without it. An edit of _draft.go then makes status report a stale index and starts a sync, for a file that no sync takes in. D5 gives a reason for constraints only, not for the name rule. |
| R-7 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/graph-index/spec.md","Requirement: A Go reference reaches only a declaration in the build of its file"],"a method owner in a Go file SHALL reach only a declaration whose constraint holds in the build of that file"] | fixed | 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  | severity? blocker 0.62 | ped-1: The calls edge of a Go route goes to the handler with the lowest id over all files. No task gives this lookup the build check, so a gin route in main.go can reach the copy of its handler for another system.; ped-3: goSelector finds an embedded struct through the hierarchy and View.Name, which D3 does not narrow, and the call then gets a read edge to it. A linux file that calls c.base.close() can read the struct base of base_darwin.go. |
| R-8 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/source-discovery/spec.md","Scenario: The constraint changes after a sync"],"`codegraph status` reports that a sync is recommended, and the sync keeps the file in the index"] | fixed | 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  |  | The THEN of `The constraint changes after a sync` is about the output of status, and its covering task compares only edges of the graph in internal/indexer. No task names a step that reads the sync advice for a file that got a constraint. |
| R-9 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Goals / Non-Goals"],"An edge of today goes away only when the build of its file does not have the target."] | fixed | 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  |  | synthesizeOverrides takes the first method of a supertype with the same signature key, in id order. When close_linux.go and close_windows.go each declare Close of Base, the overrides edge of a type that embeds Base can move to the copy of another system. D4 checks only implements. |
| R-10 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["design.md","D3: A reference sees the build of its file"],"`CandidatesIn`, `TypeIn`, `Members` and `GoFieldsNamed` hold only declarations whose constraint is true in the build of the file"] | fixed | 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  |  | D3 narrows four lookups, but no scenario calls a method with a copy in another build, writes a field through a receiver of unknown type, or refers to a type with two copies. TestGoBuildVisibility stays green when Members and GoFieldsNamed are not narrowed. |
| R-11 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["tasks.md","2. The full index"],"The case of the environment sets the three variables with `t.Setenv`."] | fixed | 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  |  | The environment case sets the three variables with t.Setenv. go/build reads GOOS and CGO_ENABLED once, when the process starts, and GOOS cannot change runtime.GOOS. The case passes also when the code uses build.Default, which is the fault that D2 excludes. |
| R-12 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D6: The sync"],"A store with another value is rebuilt, by the path that rebuilds a store of a lower revision."] | fixed | 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  |  | Three commits write Meta from an empty record. No test syncs again after an incremental commit or after one that refreshes only modification times. If one of them loses platform, each later sync rebuilds the store, and the equality tests still pass. |
| R-13 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/graph-index/spec.md","Requirement: A sync follows a change of a build constraint"],"a sync SHALL give the nodes, the edges and the file records of a new index of the tree"] | fixed | 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  |  | No sync test swaps the constraints of two copies of a type whose method is in a third file. The scenarios have none, and the property model writes each method into the file of its type. The contains edge of the method can then stay on the old copy with all tests green. |
| R-14 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/graph-index/spec.md","Requirement: A file record holds the build constraint of a Go file"],"together with the system and the architecture in the file name"] | fixed | 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  |  | The requirement joins the system and the architecture of the file name, but no scenario and no case of task 1.1 has an architecture in a name. A reader of names that drops the architecture passes TestConstraintOfFile. |
| R-15 | 1 | 1 | should-fix | deviates-design | drift | ["artifact",["design.md","D1: The constraint is an extracted fact of the file"],"It joins the `//go:build` line, or else the `// +build` lines, with `cgo` for `import \\"C\\"`"] | fixed | 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  | scope? in-change 0.70 | D1 has the new gobuild package find `import "C"` in the source bytes, but pass 1 already lists the imports of each Go file, so the change adds a second Go import reader. |
| R-16 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D1: The constraint is an extracted fact of the file"],"The lines count only above the package clause, by the rules of the go command."] | fixed | 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  | severity? suggestion 0.61 | The design names a library only to parse and evaluate constraint lines. Finding the comments above the package clause (BOM, block comments, blank lines) is left to hand-written code, and no alternative such as go/parser is named. |

## Reviewed files

| path | content | patch |
|---|---|---|
| openspec/changes/go-build-tags/.openspec.yaml | 7c2ca6fd41a82deb5ea08b039e3b54adaabaeb37 |  |
| openspec/changes/go-build-tags/clarify.md | e070525bc110fcba56f5f8117d0b0aa5c46074d8 |  |
| openspec/changes/go-build-tags/design.md | 8a07923389347d3a19915c8d4b631e22f9b1caa7 |  |
| openspec/changes/go-build-tags/explore.md | 4a6bb7f927db483e4028765cdac14f80af341f61 |  |
| openspec/changes/go-build-tags/proposal.md | b3ed85c98ac566f104db0b034b9d2dc67f95ec22 |  |
| openspec/changes/go-build-tags/specs/graph-index/spec.md | b01990d3be5b1a06f4115284bf85076f64abb3d2 |  |
| openspec/changes/go-build-tags/specs/graph-queries/spec.md | f9e96e3f6c017c9fbca852dc438e41c437f08a13 |  |
| openspec/changes/go-build-tags/specs/source-discovery/spec.md | 0e0f83cd17186f408f8dc3c1e5775bbffebc3086 |  |
| openspec/changes/go-build-tags/tasks.md | sha256:7a08c484422a0b591b8fb75da50d9bdd76a52e910ae2b612f9bfc2be2d848705 |  |
