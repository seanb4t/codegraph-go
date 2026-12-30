# Design: limits for one source file

## Context

See `proposal.md` for the reason. Pass 1 of a full index and each sync extract a file with `extractOne`, which calls `extract.File` and through it the extractor of the language. Each extractor parses with `parser.Parser`, and so do route detection and the parse of Rust macro arguments. `CGoParser` is the only implementation.

A file whose parse fails has a path today. The extractor sets `FileResult.Err`, the run counts the file as skipped, and `internal/indexer/resolve/types.go` writes its `File` record with the content hash and the error text. A sync compares that hash as for any other file.

The memory goes into copies. An extractor holds one string for a type name, and each reference points to it. The spill file writes the bytes once for each reference, and passes 2 and 3 read them back as separate strings. The qualified name of a member is a string of its own from the start, because it holds the name of its owner.

About 50 groups of functions in the extractors call themselves one time for each level of the tree. So a limit in each of them would be a rule that each new function must remember.

## Goals / Non-Goals

**Goals:**

- One place for each limit, which a new extractor cannot miss.
- No new state in the store, and no special case in the sync.

**Non-Goals:**

- Faster work below the limits.
- A part of a file in the index.

## Decisions

### D1: The parser refuses a deep tree

`CGoParser.Parse` checks the depth after the parse and returns `parser.ErrTreeTooDeep` for a tree with more than `parser.MaxTreeDepth` = 10,000 levels. It closes the tree first. Each caller of the parser gets the check with this, also `ParseRange`. The Rust extractor drops the calls of a macro whose arguments do not parse. For `ErrTreeTooDeep` it keeps the error, and returns the empty result of `goextract.NewFileResult` with it, so that no call is lost without a reason. The contract of `parser.Parser` names it, next to the limit on the size.

The check walks with a `TreeCursor` in a loop. It enters only a node whose `DescendantCount` is at least the number of levels that are left, because no other node can hold a deep enough path. A tree with less than 10,000 nodes costs one call.

The stack of Go ends at 1 GB, and it grows by doubling, so a walk can use 512 MB. At 10,000 levels that is 50 KB for each level. The walk that fails today for 2 million names uses less than 1 KB for a level, so it needs less than 10 MB at the limit, and 40,000 levels ran without a fault in the measurements.

Alternatives:

- Rewrite each function as a loop. About 50 groups change, and the next one brings the fault back.
- A lower limit, such as 2,000. The deepest real file has 968 levels, so the margin is then 2 times.
- A larger stack with `debug.SetMaxStack`. It moves the fault and does not remove it.

### D2: One count for the text of a file

An extraction holds names and types in three places: its declarations, its references and its tables of variable types (`TypeEnv`). Each of them adds to one count in the `nodeid.Allocator` of the file, with the limit `nodeid.MaxText` = 64 MiB:

- `Allocator.Declare` adds the qualified name and the signature key.
- `FileResult.AddRef` adds the strings of the reference and then appends it. The extractors call it in place of their own `append` to `Unresolved`.
- `CallArgs.AddType` adds the type of one argument, before `AddRef` gets the call. One call can have many arguments, and the type of an expression such as `x[0]` or `x[:]` can be a new string for each of them.
- `NewTypeEnv` and `NewMemberEnv` take the allocator, and `TypeEnv.DeclareIn` adds a type longer than 512 bytes (`MaxRecordedTypeLen`). A shorter one does not count: some extractors make the table of the fields again for each method, so the sum would grow with a class of normal size. The variables of one declaration share one copy of the type.
- `SignatureKey` compares the types of its parameters with the limit before it joins them.
- `Allocator.Finalize` already reads every string of the result to look for a provisional id. It counts them from zero in a second sum, with the same limit. This holds the fields that no other point counts, such as `Imports` and `GlobNames`, and a field that somebody adds later.

`Finalize` leaves out the ids and the path of the file. They are at most about 1 KB for each declaration, they are no names or types, and with them a file of 4 MB with very short names passes the limit. The words for a kind and a language count. They are short, and a file of 3.6 MB with 600,000 fields stays below the limit.

The paths of a Rust file have a budget of their own already (`maxPathText`). A glob import can hold a path two times, so this budget goes from 64 MiB to 16 MiB, and a file that uses all of it stays below `MaxText`.

Above the limit each of these points stops the extraction with a panic of a private type of `nodeid`, and `nodeid.Bounded` turns this panic into `ErrTooMuchText`. Without a stop, a class name of 2 MB with 500,000 members builds a terabyte of names. `extract.File` runs the extractor in `Bounded`, drops the whole result of the extractor, and returns a new empty one with `ErrTooMuchText`. A panic of any other kind goes on. So there is one route to a refused file, no part of the text reaches the spill file, and `FinalizeIDs` does not change.

`goextract.NewFileResult` makes the empty result: path, language, module key and content hash. The 11 extractors build the same four values by hand today and call it too, so the hash that a sync compares has one home.

Alternatives:

- A table of strings in the spill file. It removes the copies of one type name, but not the names of members, and the store holds those too.
- A limit on the length of one name. Many names of a middle length pass it, and the depth multiplies them.
- An error result of each point. Each call in 11 extractors then needs a check, and one that is missing brings the fault back.
- A count in `Declare` and `Finalize` alone. The copies in the imports of PHP then grow to the end of the extraction, and so do the long types of variables.

### D3: Ruby takes the fix of its grammar, and Python gets a check

The Ruby scanner saves the length of a heredoc word in one byte, and it can also write one byte past its buffer. Pull request 287 of `tree-sitter-ruby` fixed both. No release holds it (issue 300 there), so `go.mod` names commit `ad907a69`, as it names a commit for the Swift grammar. Renovate offers the next release.

The Python scanner writes two bytes for a level after it checked the room for one. Pull request 351 of `tree-sitter-python` fixes this and is open. Its state holds 2 bytes, up to 255 open strings and 2 bytes for each open level, and it fails at 1,025 bytes. So it needs 384 open levels or more. Each open level has a width of its own, so the number of different widths in the file is never smaller than the number of open levels.

`NewPythonParser` gives its `CGoParser` a check of the source, which `Parse` runs before the C code. It counts the different widths at the start of the lines as the scanner does: a space is 1, a tab is 8, and a carriage return or a form feed starts again at 0. A line that has only a backslash after its indentation counts as one more width, because the scanner adds the next line to it. A NUL byte counts as the end of a line, because a comment ends there for the scanner and a new width starts. Above 380 it returns `parser.ErrTooManyIndents`. When a release holds the fix, the check goes away.

The scanners of the other grammars were read for the same fault. C#, PHP and C++ check their room correctly, Rust, Swift and Kotlin save at most 4 bytes, and the rest save nothing.

Alternatives:

- A Go copy of the language with a checked function to save the state. A prototype works for both grammars, but it needs a copy of a private header of tree-sitter.
- `-DNDEBUG` for the C code. It removes the check and leaves the write past the buffer.
- A process of its own for the parser. It holds each unknown fault too, but it changes the build of the index.

### D4: The reason comes from the file record

`Engine.SkippedSources` reads the file records with `errors` after the records of the skipped paths. One function, `extractionFailed`, says whether a record is one. `CoverageSummary` and `CoverageRows` have this rule two times today and call it too, so the web UI and `status` count the same files. Each record becomes a `SkippedFile` with the reason `extraction-failed` and the text of the error as detail, and `SkippedFile.Text` prints the detail after the reason. `coverageExtractionDetail` in `internal/query/coverage.go` gives the text: it takes the path of the repository out and cuts it at 256 bytes, as the page of the web UI shows it. The line, the list, the JSON form, the MCP tool and the note of `affected` read this one summary, so none of them needs a rule of its own.

Such a file still counts in `Files:`, because it has a file record.

Alternatives:

- A new exclusion reason in the store for each limit. The walk owns those records, and a sync compares them with the walk, so it would remove a reason that the extraction found. The sync then needs a second source of them.
- One key in JSON for each limit. The text already says which one it was, and a parse that fails for another reason needs a key too.

## Risks / Trade-offs

- [A real file goes over a limit] → The margins are 10, 8 and 3 times over the largest file found, and `status` names the file and the reason.
- [The depth check slows each file] → Most files cost one call. Task 6.1 measures it on three repositories.
- [Several files just below the text limit at the same time] → The peak is the peak of one file times the workers. Task 6.2 measures that of one file.
- [The Ruby grammar comes from a commit with no release] → Four commits after the release, from the same repository, and the generated parser is the same. Each heredoc word takes 3 bytes more than before in the state of the scanner. See `Not covered`.
- [A panic for control flow] → One private type, one function that raises it and one place that recovers it, both tested.

## Migration Plan

The indexer revision rises, so the next sync rebuilds each store one time. After a rollback, the sync of the older version refuses the newer store and says so, and the user runs `codegraph index` one time.

## Requirement map

| Requirement | Decision |
|---|---|
| A file that is nested too deeply does not stop a run | D1 |
| The text that one file gives is bounded | D2 |
| The state of a grammar scanner does not end a run | D3 |
| A sync treats a file over a limit as a full index does | D1, D2, D3 |
| Status counts the skipped source files | D4 |
| Status in JSON carries the counts of the skipped source files | D4 |
| Status lists the skipped source files on request | D4 |
| Affected says when the index skipped test files | D4 |

## Reuse

- `ErrTreeTooDeep` and `ErrTooManyIndents` follow `ErrSourceTooLarge` in `internal/parser/parser.go`.
- `TestHelperIndex` in `internal/indexer/gobuild_test.go` indexes in a child process. The tests of this change use it, with a stack limit as an option.
- The record of a failed file and its handling in a sync stay as they are.
- `coverageExtractionDetail` gives the text of the reason.
- The sync tests use `runSyncCases` of `internal/indexer`.

## Invariants

- I1: No extractor gets a tree with more than 10,000 levels. Enforced: `CGoParser.Parse`. Test: `TestParseRefusesADeepTree`.
- I2: An extraction holds at most the limit and one more text. Enforced: the count in `internal/indexer/nodeid/allocator.go`, called by `Declare`, `AddRef` and `DeclareIn`. Test: `TestCountStopsAtTheTextLimit`, and `TestTextLimit` for each language.
- I3: `extract.File` recovers no panic but that of the text limit. Enforced: `internal/indexer/extract/languages.go`. Test: `TestFileKeepsOtherPanics`.
- I4: The numbers of `byReason` add up to `sourceFiles`, with failed files too. Enforced: `internal/query/skipped.go`. Test: `TestSkippedSourcesProperty`.

## Not covered

- An unknown fault in the C code of a grammar or of tree-sitter. It still ends the run.
- The memory of a dense source. The syntax tree and the references grow with the size of the source, which is at most 4 MiB, and not with its shape. A file of 4 MiB that holds only `a();` uses about 2 GB, before this change and after it.
- Many files near the text limit in one run. Each worker holds the text of its own file, so on a machine with 16 cores ten such files use more than 3 GB.
- A chain of supertypes over many files. The resolver calls itself one time for each class of the chain. One file of 4 MiB holds about 200,000 classes, which is below the limit of the stack.
- Memory and time that grow with pairs of declarations and not with a text: long chains of embedded Go interfaces, and many Go types with many interfaces. The cause is in the synthesis of the `implements` edges, after the extraction, and a limit on one file does not reach it. The operator agreed to keep it out, and issue #639 holds it.
- A Ruby line whose heredoc words add up to about 1,000 characters. The scanner forgets the heredocs, and the parser can read their bodies as code, so the file can miss declarations or have wrong ones. The run goes on. The operator accepted this.
- A Python file with more than 380 lines that hold only a backslash. The check counts each as a width of its own and skips the file. No file of the 39,916 came near it.

## Measurements

The machine has 16 cores. Each run had a limit of 3 GB, and no two ran at the same time.

Normal code, from fresh clones, with the binary of `main` and with that of this change. The counts of nodes and edges are equal for each kind, and no file is skipped.

| Repository | Files | Nodes | Edges | Seconds, before and after | Peak in MB, before and after |
|---|---|---|---|---|---|
| ripgrep | 106 | 3,418 | 7,264 | 0.25 and 0.26 | 72 and 71 |
| pebble | 790 | 20,179 | 78,751 | 1.05 and 1.02 | 209 and 212 |
| holomush | 2,334 | 44,458 | 149,579 | 1.56 and 1.56 | 340 and 359 |

The shapes of the issue, one file in each run:

| Source | Size | Before | After |
|---|---|---|---|
| A chain of 2,000,000 names in JavaScript | 3.9 MB | the run ends, 1.81 GB | skipped, 422 MB |
| A Java class with a name of 50,000 characters and 4,000 fields | 90 KB | 2,191 MB | skipped, 101 MB |
| 4,000 calls on a Go type with a name of 50,000 characters | 72 KB | 1,704 MB | skipped, 18 MB |
| 4,000 calls on a Rust type with a name of 50,000 characters | 72 KB | 1,707 MB | skipped, 18 MB |
| One Go call with 1,000 arguments `x[0]` of a type with a name of 1,000,000 characters | 1.0 MB | stopped at 3 GB | skipped, 104 MB |

One file just below the text limit. With a limit of 100 MiB, four shapes used more than 1 GB, up to 1,146 MB (many methods of a Python class with a long name). So the limit is 64 MiB. The largest peak is then 804 MB, for the methods of a Ruby class, and the calls of each language use 497 to 548 MB.
