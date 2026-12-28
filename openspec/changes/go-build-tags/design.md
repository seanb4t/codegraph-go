# Design: Go files behind build constraints

## Context

See `proposal.md` for the reason. The walk (`DiscoverAll`) opens the head of each Go file through `go/build` and drops a file that the default context of the machine refuses. Pass 1 extracts one file at a time. Pass 2 resolves names in a frozen view of all symbols (`symbols.View`), by module key and bare name. In Go, the module key is the import path, so all files of a package share one name space.

Go refuses a package that declares a name twice. So today the view holds at most one copy of a name for a package, and `symbols.Pick` takes the lowest id when there are more. With the tagged files in the index, opposite constraints put two copies into one name space. A prototype with no further rule moved 55 calls of pebble and 153 of beads to another copy.

An incremental sync parses the changed files, and the files that wait on a name or hold an edge into a set of candidates that changed. It finds these by node ids. The id of a node holds nothing about its file's constraint.

A prototype of this design ran on 2026-12-28. It was not committed. It holds D1 to D6, and not the output of D7. The numbers are in `proposal.md` and `explore.md`.

## Goals / Non-Goals

**Goals:**

- An edge of today goes away only when the build of its file does not have the target.
- A missing edge is better than an edge into another build.
- One rule for each constraint, with no list of known tags such as `integration`.

**Non-Goals:**

- The exact file list of a real build. The index does not know the flags of a user.
- An index for several builds of one file. A file has one build.

## Decisions

### D1: The constraint is an extracted fact of the file

The new package `internal/indexer/gobuild` reads the constraint of a file from its source bytes and its name, with `go/build/constraint` of the standard library. It joins the `//go:build` line, or else the `// +build` lines, with `cgo` for `import "C"` and with the system and the architecture of the name, in this order. The lines count only above the package clause, by the rules of the go command. A line that does not parse counts as absent.

Pass 1 calls it, because it has the bytes. `FileResult` carries the text, and `File` in `internal/schema/graph.proto` stores it in `string build_constraint = 12`. The name of the field is not tied to Go. The text is the same on each machine, because nothing of the machine is in it.

The walk no longer opens a Go file. It checks the name only (D5).

Alternatives:

- The constraint in the walk, as the prototype did. The walk then reads each file a second time.
- Three fields for the system, the architecture and the tags. An expression such as `linux || (darwin && cgo)` does not fit them.
- The constraint on each node. It is a fact of the file, and a node has the path of its file.

### D2: The build of a file

A build is a system, an architecture, a compiler and a set of tags. The default build has the system and the architecture of the running binary, `gc`, `cgo`, and each tag of the form `go1.<n>`. All other tags are off. `unix`, `linux` for Android, `solaris` for illumos and `darwin` for iOS follow the go command.

The build of a file with a constraint is the build with the fewest changes from the default one that satisfies it. A change is another system, another architecture, another compiler or one tag switched. When several builds have the same number of changes, the one with the system and the architecture of the default build wins, and then the first in a fixed order of the systems, the architectures and the tags. A constraint that no build satisfies, and one with more than 10 tags that are no system, architecture or compiler, gives the default build.

The names of the systems and the architectures are a list in the package, because `go/build` does not export its own.

The default tags do not come from `build.Default`. That value holds the release tags and the experiments of the Go toolchain that built the binary, and it reads the environment. Two binaries with one indexer revision could then give two graphs.

Alternatives:

- The first system of the list that a file accepts, as gopls does. gopls does not guess custom tags, and they are 340 of the 343 files of holomush.
- A setting with tags. Two opposite tags cannot both be on, so each value of the setting hides files.
- One index for each build, merged, as staticcheck can do. The number of builds grows with each tag.

### D3: A reference sees the build of its file

`symbols.View` gets a method that gives the view of one file. In that view, `CandidatesIn`, `TypeIn`, `Members` and `GoFieldsNamed` hold only declarations whose constraint is true in the build of the file. `Types` and `Calls` of `internal/indexer/resolve` take this view once for the file that they resolve, so no lookup of the resolver changes. A file with no constraint sees each file with no constraint, and the copies of the default build.

Two more places read declarations without the resolver and get the same check: the owner of a method in the builder, and the values that `bindings.go` follows from a function variable to a function.

When no declaration is left, the reference has no edge, and the file waits on the name as for any unknown name. There is no fallback to a hidden copy. In the prototype a fallback never applied in holomush, pebble or beads.

A view of a file in another language is the whole view, because no such file has a constraint.

Alternatives:

- A set of all copies with an ambiguous edge, as for `#if` in C#. A caller of `Open` then points to both copies, and `impact` of one copy lists the callers of the other.
- The copies as declarations that no reference reaches, as gograph does. The tests that the issue asks for then stay out of `affected`.

### D4: Interfaces

`synthesizeGoImplements` compares all structs with all interfaces and looks up no name. It keeps an edge only when some build satisfies the constraints of both files. It asks for the conjunction of the two constraints with the search of D2. The results are kept by pair of constraints, so the number of searches does not grow with the number of files.

In the Go source tree, 40 edges fail this check. holomush, pebble and beads have none.

### D5: Names that the go command ignores

The go command takes no file whose name starts with `_` or `.`. The walk records such a Go file with the new reason `EXCLUSION_REASON_IGNORED_NAME`, and the web UI gets its label. The value `BUILD_TAG` stays in the enum, because a store of an old version holds it until its rebuild. No walk writes it any more.

`internal/schema/exclusion.go` of `status-skipped-files` counts the new reason as a source file. The note of `affected` does not count it, because `go test` does not run such a file.

The stale check and the watchers do not change. They decide by extension and by ignore rules, and never asked for a constraint. Until now they reacted to files that the walk then dropped.

### D6: The sync

The view over the store takes the constraint of an unchanged file from its `File` record. These rules make a sync equal to a new index:

1. A file whose constraint differs from its stored one counts as if each of its declarations was new. Each file that waits on one of the names is parsed again. This is in `newNames`.
2. Such a file also changes each set of candidates that it has a declaration in. Each file with an edge to any candidate of the set is parsed again. This is in `filesResolvingToChangedSets`.
3. `Meta` stores the system and the architecture in `string platform = 19`. A store with another value is rebuilt, by the path that rebuilds a store of a lower revision. `status` recommends a new index for it, and a new worktree does not copy it. One function in `internal/schema/meta.go` answers this for all three.

The random test of the prototype edits constraints and declarations and compares with a new index after each step. With no rule, 34 of 240 steps differed. With rule 2 for functions only, one of 160 differed. With both rules, none of 480 did.

A rebuild for the first sync comes from the higher indexer revision, as for each change of the indexer.

### D7: The output

One function gives the text in brackets, a space and `[<constraint>]`, or nothing. It stands after the location in the list of the definitions of a name and in the rows of `affected`, in the plain, styled and markdown forms. `node` prints a line `**Build:**` after `**Location:**`. The styled forms clean the text with `sanitizeControl`, because it comes from a source file.

`Location` gets the field `build`, which is left out when empty. Only the definitions and `affected` set it. The rows of `callers`, `callees`, `impact` and `search` stay as they are: the operator chose the three places where a reader picks a definition or runs a test.

## Risks / Trade-offs

- [`callers` of a copy of another build lists no caller from a file with no constraint] → The list of definitions shows both copies and their constraints. The operator accepted this.
- [A folder that macOS and Linux share is rebuilt at each switch] → 1.6 s for holomush. The operator accepted this. Two daemons on such a folder would rebuild it in turns.
- [The index of a repository with many systems grows] → The Go source tree grows from 61 to 89 MB. The operator chose all systems over the smaller form.
- [More rows in answers, such as `search Open` with one row for each system] → `search` ranks as today, and each row has its path.
- [The list of systems misses a new one] → A new system in a constraint line then counts as a custom tag, so the file still comes in. A name suffix of it gives no constraint.

## Migration Plan

The indexer revision goes up, so the first sync rebuilds each store. An older binary refuses the new store and names the two exits, as today. A rollback needs `codegraph index`.

The change needs `status-skipped-files` in the tree before it, for D5. It goes on top of `rust-inline-modules`, which changes the same view, resolver and sync.

## Requirement map

| Requirement | Decision |
|---|---|
| A walk takes in each Go file whatever its build constraint | D1, D5 |
| A malformed build constraint does not stop the index | D1 |
| A Go file that the go command ignores by name stays out | D5 |
| A file record holds the build constraint of a Go file | D1 |
| A Go reference reaches only a declaration in the build of its file | D2, D3 |
| The default build of an index is the system of its machine | D2, D6 |
| A store of another system is rebuilt | D6 |
| A Go type implements only an interface of a common build | D4 |
| A sync follows a change of a build constraint | D6 |
| Repeats that are not overloads follow their language | D3 |
| The list of definitions shows the build constraint of a file | D7 |
| Node shows the build constraint of a file | D7 |
| Affected shows the build constraint of a test | D7 |

## Reuse

- `internal/indexer/gobuild/gobuild.go` (new) uses `go/build/constraint` for parsing and evaluation. It is a leaf package, as `internal/indexer/nodeid/allocator.go` is.
- `internal/indexer/gobuild/gobuild_test.go` (new) holds its tables and its fuzz target.
- The view of a file is in `internal/indexer/symbols/view.go`, next to the lookups that it narrows.
- The constraint travels like `SyntaxErrors`: `internal/indexer/goextract/types.go`, `internal/indexer/symbols/declarations.go`, `internal/indexer/symbols/builder.go`, `internal/indexer/resolve/types.go` and `internal/indexer/storeview.go`.
- The rebuild for another system uses `needsRebuild` in `internal/indexer/sync.go`.
- The random test extends `internal/indexer/sync_property_test.go`, and the sync cases use `runSyncCases` in `internal/indexer/sync_cinclude_test.go`.
- The field `build` follows `Signature` of `Location` in `internal/query/search.go`.

## Invariants

- I1: The constraint of a file depends only on its name and its bytes. Enforced: `internal/indexer/gobuild/gobuild.go`. Test: `TestConstraintOfFile`.
- I2: The build of a file satisfies its constraint, unless no build does or the search limit is passed. Enforced: `internal/indexer/gobuild/gobuild.go`. Test: `FuzzBuildOfConstraint`.
- I3: No edge of a reference leads from a file to a Go declaration whose constraint is false in the build of the file. Enforced: `internal/indexer/symbols/view.go`. Test: `TestGoBuildVisibility`.
- I4: After any edits, a sync gives the store of a new index. Enforced: `internal/indexer/sync.go`. Test: `TestSyncEqualsFreshIndex`.
- I5: A file with no constraint adds nothing to any output. Enforced: `internal/query/search.go`. Test: `TestBuildConstraintRows`.

## Not covered

- A type with one copy for each system and its methods in a file with no constraint. The methods belong to the copy of the default build, so a call on the type in a file of another system finds none and gets no edge.
- A type whose methods are in files of different systems. It implements an interface if its methods together have the names, as the check of D4 reads the file of the type and not of each method.
- The experiments that a Go release turns on, such as `goexperiment.jsonv2` in Go 1.27. They count as off, so in the Go source tree a caller with no constraint reaches the old copy of `encoding/json`. A constraint on such a tag is rare outside that tree.
- A constraint with more than 10 custom tags. Its file sees the default build.
- Two files that one file can see and that declare one name, such as `main` in two `ignore` scripts of a folder, or in the packages `x` and `x_test`. `Pick` takes one, as today. A script sees its own declarations first.
- A store on a folder that two systems write at the same time. The lock of the store orders them, and each sync rebuilds it.
- A constraint in a file of another language, such as an assembly file. No language of the index has one.
