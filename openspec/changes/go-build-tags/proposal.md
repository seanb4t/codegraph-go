# Proposal: the index takes in each Go file, with its build constraint

Issue: #603

## Why

The index holds only the Go files that a default build of the indexing machine takes. A file with `//go:build integration` is not in it, and neither is a file for another system. So `callers`, `impact` and `affected` miss each caller there. An agent that asks `affected` which tests to run after a change never learns of the integration tests.

In holomush at `4695952df`, 343 of 2,092 Go files are missing on darwin/arm64, and 337 of them need only the tag `integration`.

A prototype of this design ran on 2026-12-28 and was not committed. "Before" is `main` at `5d13b332`:

| | holomush before | holomush after | pebble before | pebble after |
|---|---|---|---|---|
| indexed files | 1,980 | 2,323 | 620 | 653 |
| nodes | 41,198 | 44,133 | 17,354 | 17,597 |
| edges | 133,886 | 148,437 | 65,325 | 65,961 |
| store | 21.9 MB | 24.1 MB | 9.93 MB | 10.05 MB |
| full index, median of 7 | 1.54 s | 1.63 s | 0.98 s | 0.96 s |
| right pairs of caller and callee | 28,830 of 35,974 | 32,852 of 35,974 | 15,251 of 18,028 | 15,251 of 18,028 |
| wrong pairs | 74 | 95 | 16 | 16 |
| pairs that go away | | 0 | | 0 |

The answer keys come from `scip-go`, with the tag `integration` for holomush and with no tag for pebble. The key for pebble therefore holds no caller from a tagged file. Three more keys, for its custom tags, for Linux and for Windows, hold 47 of the new pairs of pebble and refute none. 34 new pairs start in tool files that no key has.

The 21 new wrong pairs in holomush have one cause that exists today: a conversion such as `eventbus.Type(x)` reaches a method named `Type` (#623). The same cause gives 66 of the 74 wrong pairs of `main`.

`affected` for 60 sampled files of holomush lists 3,242 tests instead of 2,430. 33 of the files gain a test, and none loses one.

## What Changes

- Each Go file comes into the index, on each machine, whatever its build constraint says.
- Two files with opposite constraints can declare one name, such as `open_cgo.go` and `open_nocgo.go`. The index holds both. A reference reaches only a declaration in the build of its own file. If that build has none, the reference gets no edge.
- The build of a file is the default build of the indexing machine with the fewest changes that the file needs. A file with no constraint is in the default build itself.
- The index records its system. A sync on another system builds the index again.
- Each file record holds its build constraint. The list of the definitions of a name, `node` and the rows of `affected` show it, such as `[integration]`.
- A sync after a change of the build constraint of a file builds the index again, so it gives the graph of a new index.
- A malformed `//go:build` line no longer stops the whole index. The file comes in as one with no constraint.
- A Go file whose name starts with `_` or `.` stays out, because the go command ignores it. Its record gets a reason of its own.

The answers to the open questions of the issue:

| question | answer |
|---|---|
| Files for another system | They come in, on each machine. |
| Two files with opposite tags | Both come in. A reference sees the copy in the build of its file. |
| `//go:build ignore` and tool files | They come in, with no special rule. |
| Mixed expressions such as `integration && !windows` | The whole expression is one condition. The build of the file satisfies it with the fewest changes. |
| Automatic or a setting | Automatic. There is no setting. |
| The cost on a large corpus | See the table. The worst case is the source tree of Go 1.27.5, where most packages have a file for each system: 5,636 to 7,291 files, 147,102 to 256,432 nodes, 61 to 89 MB, and 5.0 to 11.3 s before against 7.3 to 14.2 s after in three runs each. |
| A sync against a new index | They are equal. See design D6. |

## Out of scope

- The output of `status` about skipped files. The change `status-skipped-files` brings it, and it goes first.
- A setting that selects tags, a system or files.
- `#[cfg]` in Rust (#604) and `#if` in C#, C and C++. They keep their rules.
- The conversions that reach a method (#623).
- Go calls with several results (#588), tests found by annotation (#612) and calls in top-level callbacks (#613). 196 test files of holomush declare their tests in such callbacks, so `affected` still does not list those.
- Two packages in one folder, such as `x` and `x_test`. They share one name space in the index, as today.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `source-discovery`: a walk takes in each Go file, and leaves out the names that the go command ignores.
- `graph-index`: the stored constraint, the copy that a reference reaches, and the rebuild for another system.
- `graph-queries`: the constraint in the list of definitions, in `node` and in `affected`. The note of `affected` about skipped test files no longer names a build constraint, because it skips no file.

## Impact

- Code: `internal/indexer/discover`, a new package for constraints, `internal/indexer/goextract`, `internal/indexer/symbols`, `internal/indexer/resolve`, the sync, the route detection, `internal/query`, `internal/cli`, `internal/wtindex`, and the label of one reason in the web UI.
- Store: a new field in `File`, one in `Meta` and one value of `ExclusionReason` in `internal/schema/graph.proto`. The indexer revision goes up, so the first sync with the new version rebuilds each store one time. The requirement "A store from an older indexer is rebuilt once" of `graph-index` holds this today.
- Output: `[<constraint>]` after a location in three places, a new key `build` in the JSON of two of them. A result with no such file does not change.
- `rust-inline-modules` changes the same schema, resolver and sync. This change goes on top of it.
- No new dependency and no new setting.
