---
name: go-build-tags
mode: full
status: adopted
recall: done
---
# Exploration: go-build-tags

## Problem

Question: How does the index take in the Go files that only a custom build tag keeps out, and how does `codegraph status` show which files the index skipped and why?

Why: A repository keeps its integration tests behind a tag such as `integration`. The index drops these files and says nothing. An agent that asks `callers` or `affected` gets a short answer that looks complete.

If nothing is done: In holomush, 340 of 2,092 Go files stay out of the index, and `affected` misses their tests.

- K1: A wrong edge is worse than a missing edge.
- K2: An incremental sync gives the same graph as a new index.
- K3: The output of `status`, `status --json` and `codegraph_status` is a compatibility surface, and agents pay for each token of it.
- K4: The plan goes on top of the change rust-inline-modules, which edits the same resolver, sync and schema files.
- K5: The issues 588, 604, 612 and 613 stay separate.

## Parts

- Discovery: which Go files come in
- Resolution: which copy of a name a reference reaches
- Stored data and sync
- Status output: text, styled text, JSON, MCP
- `affected`: how a user sees that a test is missing

## Facts

| id | fact | source |
|---|---|---|
| F1 | `DiscoverAll` asks `go/build` with the default context of the machine, and records each refused Go file with the reason BUILD_TAG and the detail GOOS/GOARCH | internal/indexer/discover/discoverexclusion.go |
| F2 | holomush skips 343 Go files; 340 have only a custom tag, 337 of them `integration`; 3 are for another platform | census program over holomush 4695952df |
| F3 | pebble skips 33 Go files, 19 for a custom tag or cgo; about 40 names are declared in two files with opposite tags | census program over pebble dbdc1ac |
| F4 | For two Go copies of a function in two files, the resolver makes no overload set, and `symbols.Pick` takes the lowest hash id | internal/indexer/resolve/resolver.go, internal/indexer/symbols |
| F5 | Prototype with the rule "a reference sees only the declarations in the build of its own file": no node and no edge of the old index changes or goes away in holomush, pebble or beads | cgdiff over the stores of main 5d13b332 and the prototype |
| F6 | Prototype without that rule: 55 calls edges go away in pebble, 153 in beads and 4 in holomush, and most come back to the other copy | cgdiff over the same stores |
| F7 | holomush against a scip-go key with the tag `integration`: right pairs 28,830 before and 32,852 after, of 35,974; wrong pairs 74 before and 95 after; of 4,278 pairs from integration files 4,022 are right | score.py |
| F8 | The 21 new wrong pairs are conversions such as `eventbus.Type(x)` that reach a method named Type; main has the same defect (#623) in 66 of its 74 wrong pairs | newwrong.py, conv.py |
| F9 | pebble against its key with no custom tag: 15,251 right and 16 wrong of 18,028, before and after. Against the keys for its custom tags, for Linux and for Windows together, 47 new pairs are right and 0 are wrong; 34 are in tool files that no key has | score.py, union.py |
| F10 | With each platform: holomush has 41,198 to 44,133 nodes, 133,886 to 148,437 edges, 21.9 to 24.1 MB. pebble has 17,354 to 17,597 nodes, 65,325 to 65,961 edges, 9.93 to 10.05 MB. The median of 7 full indexes is 1.54 s and 1.63 s for holomush, 0.98 s and 0.96 s for pebble | codegraph index --force, alternating |
| F11 | `affected` for 60 sampled holomush files lists 2,430 tests before and 3,242 after; 33 files gain a test, none loses one | aff.py, with the custom tags only |
| F12 | A change of a tag line alone keeps each node id. Sync then misses a call that a fresh index has, when the caller had no visible copy before | cases w1 and w2 of the prototype |
| F13 | `status` prints nothing about skipped files. The store has a record of each one, and `Engine.CoverageSummary` counts them by reason for the local UI | internal/query/coverage.go |
| F14 | The Go source tree, src of Go 1.27.5, is the worst case: 5,636 to 7,291 files, 147,102 to 256,432 nodes, 366,763 to 492,319 edges, 61 to 89 MB, and three full indexes of 5.0, 8.0 and 11.3 s before against 7.3, 9.2 and 14.2 s after | codegraph index --force |
| F15 | In the Go source tree, 35 references go away. All start at `v3` in a test file, whose type is in a file that was skipped, and each led to a field of an unrelated type | cgdiff, main.go of testgodefs |
| F16 | In the Go source tree, 40 `implements` edges connect a type and an interface that no build has together. holomush, pebble and beads have no edge of any kind between two such files | cgnever |
| F17 | `go/build` also refuses each Go file whose name starts with `_` or `.` | go/build, build.go |
| F18 | One malformed `//go:build` line stops the whole index of main | a module of two files, codegraph init |
| F19 | A rule that wakes files only for functions misses a variable: one of 160 random edits then differs from a fresh index. With a rule for each kind of declaration, none of 240 random edits differs, and with no rule 34 of the same 240 do | steps.py |
| F20 | The tags `goexperiment.*` have a default in each Go release: Go 1.27 turns `jsonv2` on. With these tags off, 3,702 references in the Go source tree go away and 1,985 new ones lead to the other copy of `encoding/json`. No node or edge of holomush, pebble or beads changes | cgdiff over two forms of the prototype |
| F21 | With the check of C12, no `implements` edge of the Go source tree connects two files that no build has together, and none of 240 more random edits differs from a fresh index | cgnever, steps.py |
| F22 | The rules of F19 also miss a call on a returned value whose type has two copies: after a swap of the two constraints, the sync keeps the old edge. With a rebuild instead, none of 240 random edits with a wider model differs from a fresh index, and 133 of them do not rebuild. holomush, pebble and beads get the same graph as before | the plan review of 2026-12-28, steps2.py |
| F23 | Go copies reach four more places than the resolver: a route handler, an embedded struct, an `overrides` edge and an overload set. The prototype with a check in each gives the right copy in all of them. In the Go source tree, 18 overload sets of functions named `_` go away | the plan review of 2026-12-28, cgdiff |

## Assumptions

| id | assumption | if false | status | evidence | memory |
|---|---|---|---|---|---|
| A1 | Two copies of a declaration in one package have constraints that no build accepts together, because Go refuses a package that declares a name twice. | A file sees two copies, and the choice among them is arbitrary, as today. | accepted | The Go specification, "Declarations and scope". A folder can also hold the packages `x`, `x_test` and `main`, which share a module key today. | none: the design holds it |
| A2 | A build of a file is well described by the host platform and the fewest tag changes that the file needs. | A reference in a tagged file reaches the copy of another build. | tested | F5, F7, F9 | none: the design holds it |
| A3 | The first sync after the upgrade rebuilds each store. | Files with no recorded constraint mix with new ones. | tested | needsRebuild in internal/indexer/sync.go compares the indexer revision | none: the spec holds it |
| A4 | The keys of scip-go are right for the build that they compile. | The accuracy numbers move. | accepted | The keys use the go command and the type checker | none: the measurement is of one time |

## Choices

| id | question | answer | decided | hard | notice | shown |
|---|---|---|---|---|---|---|
| C1 | One change or two? | Two, in one pull request: `status-skipped-files` first, then this one. | operator | no | yes | yes |
| C2 | What does a call give when two files declare a name under opposite constraints? | Both copies are in the index. A file sees only the copies that its own build has. With no such copy there is no edge. | operator | yes | yes | yes |
| C3 | Do `//go:build ignore` and tool files come in? | Yes. | operator | no | yes | yes |
| C4 | Do the files of another system come in? | Yes, each Go file on each machine. The operator chose this against the recommendation. | operator | no | yes | yes |
| C5 | Which copy does an untagged file call when each system has one? | The copy of the machine that builds the index, with cgo on. The store records its platform, and a sync on another platform rebuilds it. | operator | no | yes | yes |
| C6 | How does a reader know that a file is for one system or tag? | The file record holds its build constraint. The list of definitions, `node` and the rows of `affected` show it, and JSON gets a field `build`. | operator | yes | yes | yes |
| C7 | Is there a setting for the tags? | No. | operator | no | yes | yes |
| C8 | Which Go files stay out? | Those whose name starts with `_` or `.`. A malformed constraint counts as none. | operator | no | yes | yes |
| C9 | How does a mixed constraint such as `integration && !windows` count? | As one condition: the file comes in, and its build is the host with the tag `integration`. On Windows it would take another platform. | agent | no | no | yes |
| C10 | Does Go get a note in `affected`? | Not in this change. The note of `status-skipped-files` goes away when no test file is skipped. | operator | no | yes | yes |
| C11 | What does a sync do after a change of a constraint? | It builds the index again. The first answer was to wake each file that waits on a name of the changed file or has an edge to a copy of it, and F22 refutes it. | agent | no | no | no |
| C12 | Does an `implements` edge need a build with both files? | Yes. | agent | no | no | no |
| C13 | Does the change separate the packages `x` and `x_test` of one folder? | No, as today. | agent | no | no | no |
| C14 | Which tags does the default build turn on? | `cgo`, `gc` and each release tag `go1.<n>`. All others are off, also the experiments that a Go release turns on. A default from the toolchain would change edges with no change of the indexer. | agent | no | no | no |

## Options

| choice | option | depends on | source |
|---|---|---|---|
| C2 | A reference sees the copies in the build of its file | A1, A2 | gopls answers a query in the default build of the file (P1) |
| C2 | An ambiguous set of all copies | A1 | C# `#if` copies in this index |
| C2 | Only the copies of the default build are indexed | none | go/build, and the index of today |
| C2 | Tagged files are recorded by name only and never join the call graph | none | gograph (P2) |
| C6 | The normalized constraint text in the file record | none | the `//go:build` line |
| C6 | A field for each of system, architecture and tags | A2 | the platform fields of a package manager |

## Stored names

| id | name | renamed | moved | copied | merged | made again |
|---|---|---|---|---|---|---|
| N1 | The build constraint of a file, as text | A new name can add or drop a platform suffix. The sync sees a deleted and a new file. | The same constraint goes with the content, and the file is a new file. | Each file has its own. | not supported: a file has one constraint | The constraint is read again from the file. |
| N2 | The platform of the store, such as `darwin/arm64` | not supported: the name comes from Go | A store that moves to another platform is rebuilt by the next sync. | As moved. | not supported: a store has one platform | A new index writes the platform again. |

## Prior art

| id | problem | verdict | queries | sources | reason |
|---|---|---|---|---|---|
| P1 | How a Go tool answers a query in a file that the default build leaves out | borrow | language server files excluded by build constraints custom tags | https://go.dev/gopls/workspace | gopls picks a default build for each file and answers in it. It cannot guess custom tags. This design does, because it needs no type check of the whole build. |
| P2 | How a call graph index treats files behind build tags | build | code indexer Go build constraints duplicate declarations inactive files | https://github.com/ozgurcd/gograph/blob/HEAD/RELEASE_NOTES.md | It lists the declarations of such files and keeps them out of callers and tests, so the missing tests of the issue would stay missing. It says so in an empty answer, which `status-skipped-files` borrows. |
| P3 | Whether all builds can be analyzed together | borrow | static analysis Go build tags merge several configurations | https://staticcheck.io/docs/running-staticcheck/cli/build-tags | One run for each build and a merge of the results. The number of builds grows too fast, so one build for each file is enough here. |
| P4 | Parsing and evaluating a constraint | adopt | Go standard library build constraint parser | https://pkg.go.dev/go/build/constraint | The package is in the standard library and parses both forms. |

## Walkthrough

1. A user upgrades and runs `codegraph sync` in holomush. The store is rebuilt one time.
2. `codegraph status` no longer has the line `Skipped`.
3. `codegraph affected internal/eventbus/envelope.go` lists tests of `integration` files: `TestLogin (function) test/integration/a_test.go:5 [integration]`. The user runs `go test -tags=integration`.
4. `codegraph callers Open` in a module with two copies prints `2 definitions named "Open": lib/open_cgo.go:3 [cgo], lib/open_nocgo.go:3 [!cgo]`.
5. The user adds `//go:build slow` to a test file and syncs. The rows show `[slow]`, and the graph equals a new index.

## Risks

| id | risk | outcome | evidence |
|---|---|---|---|
| R1 | A call reaches the copy of another build. | tested | F5, F7, F9 |
| R2 | A sync differs from a new index after a tag edit. | tested | F12, F19 and the random edits of the prototype |
| R3 | The index of a repository with many platforms grows. | accepted | F14. The operator chose each platform (C4). |
| R4 | `callers` of a copy of another build lists no caller from an untagged file. | accepted | C2 names the limit, and the operator saw it. |
| R5 | A folder that two systems share is rebuilt at each switch. | accepted | C5 |
| R6 | A constraint with many tags makes the search for a build slow. | designed-out | The search takes at most 10 free tags. |
| R7 | The conversions of issue 623 give more wrong edges. | accepted | F8 |

## Attack

| check | looked at | found |
|---|---|---|
| premise | A1 to A4, C2, C6, N1, N2, F16 | O1 |
| old-data | A3, internal/indexer/sync.go | none |
| evidence | F5 to F19 against the output of the scripts, C1 to C10 against the answers | O2 |
| cells | C1 to C14 | none |
| undecided | the walkthrough, the parts, R1 to R7 | none |
| unasked | C4, C8 against the issue | none |
| prior-art | P1 to P4 and their pages | none |
| contradiction | C2 against F16, C5 against K2 | O3 |

## Objections

| id | against | claim | answer | evidence | shown |
|---|---|---|---|---|---|
| O1 | C2 | The view hides a copy only for a reference. The `implements` edges come from a pass over all types, so they connect files that no build has together. | fixed | C12 | yes |
| O2 | R2 | The first rule for the sync covered functions only, and the random edits found a variable that it misses. | fixed | F19, F22, C11 | yes |
| O3 | C5 | A store that a sync on another platform updates would hold calls for two platforms. | fixed | N2: the platform is in the store, and another one rebuilds it. | yes |

## Not yet specified

None.
