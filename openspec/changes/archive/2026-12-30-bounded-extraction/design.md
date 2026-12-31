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

`CGoParser.Parse` checks the depth after the parse and returns `parser.ErrTreeTooDeep` for a tree with more than `parser.MaxTreeDepth` = 10,000 levels. It closes the tree first. Each caller of the parser gets the check with this, also `ParseRange`. The Rust extractor drops the calls of a macro whose arguments do not parse. For an error of the parser it keeps the error, and returns the empty result of `goextract.NewFileResult` with it, so that no call is lost without a reason. The contract of `parser.Parser` names it, next to the limit on the size.

The check walks with a `TreeCursor` in a loop. It enters only a node whose `DescendantCount` is at least the number of levels that are left, because no other node can hold a deep enough path. A tree with less than 10,000 nodes costs one call.

The stack of Go ends at 1 GB, and it grows by doubling, so a walk can use 512 MB. At 10,000 levels that is 50 KB for each level. The walk that fails today for 2 million names uses less than 1 KB for a level, so it needs less than 10 MB at the limit, and 40,000 levels ran without a fault in the measurements.

Alternatives:

- Rewrite each function as a loop. About 50 groups change, and the next one brings the fault back.
- A lower limit, such as 2,000. The deepest real file has 968 levels, so the margin is then 2 times.
- A larger stack with `debug.SetMaxStack`. It moves the fault and does not remove it.

### D2: One count for the size of what a file gives

An extraction holds names and types in three places: its declarations, its references and its tables of variable types (`TypeEnv`). Each of them adds to one count in the `nodeid.Allocator` of the file, with the limit `nodeid.MaxSize` = 64 MiB:

- `Allocator.Declare` adds the qualified name, the signature key and the path of the file, because each node of the store holds the path.
- `FileResult.AddRef` adds the strings of the reference and then appends it. The extractors call it in place of their own `append` to `Unresolved`.
- `BindInitializer` counts each unknown write of a Go declaration.
- `CallArgs.AddType` adds `nodeid.ArgumentSize` = 16 bytes and the type of one argument, before `AddRef` gets the call. One call can have many arguments, and the type of an expression such as `x[0]` or `x[:]` can be a new string for each of them.
- `NewTypeEnv` and `NewMemberEnv` take the allocator, and `TypeEnv.DeclareIn` adds a type longer than 512 bytes (`MaxRecordedTypeLen`). A shorter one does not count: some extractors make the table of the fields again for each method, so the sum would grow with a class of normal size. The variables of one declaration share one copy of the type.
- `SignatureKeyOf` compares the types of the parameters with the limit before it joins them. `SignatureKeyOfNode`, which a sync calls for a node of the store, has no check, because no extraction runs around it.
- `Allocator.Finalize` already reads every string of the result to look for a provisional id. It adds them to everything that the points above counted and that the result does not hold: the bytes for each record and each argument, the long types of variables, and the paths of a Rust file. This is the whole size of the file. It holds the fields that no other point counts, such as `Imports` and `GlobNames`, and a field that somebody adds later. It leaves out the ids, which are hashes of a fixed length.

Each declaration, each reference and each unknown write also counts `nodeid.RecordSize` = 96 bytes. Without this, short references are free, and their number can grow with a product: each function around a call gives a reference of its own, and so does each pair of a name and a value in a Go declaration. 200 functions inside each other with 1,000 calls are 7 KB and gave 200,000 references and a peak of 334 MB, so a file of 100 KB could use up the memory. A reference with a short name uses up to 2 KB in a run, and a byte of text about 13 bytes. With 96, the worst file of both kinds uses about the same memory at the limit. With 128, the largest real file, `sql-asm-memory-growth.js`, has a margin of 1.9 times and not 2.3.

An argument with no type, such as `null`, has no text, and each function around the call repeats it. It uses about 50 bytes in a run. By the ratio of the text, 4 bytes are enough. The value is 16, because the largest real file has only 143,000 arguments, and because a hostile file then stops four times sooner.

The paths of the modules of a Rust file add to the same count (`scope.takeText`), because a lookup can make a path that no symbol and no reference holds. The largest of 42,534 real Rust files counts 6.9 MiB with them. A path that a reference then gets counts again there, so the count of a Rust file can be above its size, but never below. Each path that a glob import can give for a name counts 32 bytes besides its text (`globPathSize`), also when the module is in the same file: 2,300 glob imports and 2,300 names are 42 KB, give 5.3 million paths, and use 1,050 MB on `main`. Above it the file is refused like any other. On `main` such a file loses imports with no reason in its file record.

Above the limit each of these points stops the extraction with a panic of a private type of `nodeid`, and `nodeid.Bounded` turns this panic into `ErrTooLarge`. Without a stop, a class name of 2 MB with 500,000 members builds a terabyte of names. `extract.File` runs the extractor in `Bounded`, drops the whole result of the extractor, and returns a new empty one with `ErrTooLarge`. A panic of any other kind goes on. So there is one route to a refused file, no part of the result reaches the spill file, and `FinalizeIDs` does not change.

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

`Engine.SkippedSources` reads the file records with `errors` besides the records of the skipped paths. One function, `extractionFailed`, says whether a record is one. `CoverageSummary` and `CoverageRows` have this rule two times today and call it too, so the web UI and `status` count the same files. Each record becomes a `SkippedFile` with the reason `extraction-failed` and the text of the error as detail, and `SkippedFile.Text` prints the detail after the reason. `coverageExtractionDetail` in `internal/query/coverage.go` gives the text: it takes the path of the repository out and cuts it at 256 bytes, as the page of the web UI shows it. The line, the list, the JSON form, the MCP tool and the notes of `affected` read this one summary, so none of them needs a rule of its own.

`affected` has a second note, for the given files. The index holds no symbol of a skipped file, so `affected` finds no test for it, and the answer `no test files affected` would be wrong. One function, `affectedNotes`, writes both notes.

Such a file still counts in `Files:`, because it has a file record.

Alternatives:

- A new exclusion reason in the store for each limit. The walk owns those records, and a sync compares them with the walk, so it would remove a reason that the extraction found. The sync then needs a second source of them.
- One key in JSON for each limit. The text already says which one it was, and a parse that fails for another reason needs a key too.

## Risks / Trade-offs

- [A real file goes over a limit] → The margins are 10, 2.3 and 3 times over the largest file found, and `status` names the file and the reason.
- [The depth check slows each file] → Most files cost one call. Task 6.1 measures it on three repositories.
- [Several files just below the size limit at the same time] → The peak is the peak of one file times the workers. Task 6.2 measures that of one file.
- [The Ruby grammar comes from a commit with no release] → Four commits after the release, from the same repository, and the generated parser is the same. Each heredoc word takes 3 bytes more than before in the state of the scanner. See `Not covered`.
- [A panic for control flow] → One private type, one function that raises it and one place that recovers it, both tested.

## Migration Plan

The indexer revision rises, so the next sync rebuilds each store one time. After a rollback, the sync of the older version refuses the newer store and says so, and the user runs `codegraph index` one time.

## Requirement map

| Requirement | Decision |
|---|---|
| A file that is nested too deeply does not stop a run | D1 |
| The size of what one file gives is bounded | D2 |
| Each declaration and each reference counts for the size of a file | D2 |
| The state of a grammar scanner does not end a run | D3 |
| A sync treats a file over a limit as a full index does | D1, D2, D3 |
| Status counts the skipped source files | D4 |
| Status in JSON carries the counts of the skipped source files | D4 |
| Status lists the skipped source files on request | D4 |
| Affected says when the index skipped a given file | D4 |
| Affected says when the index skipped test files | D4 |

## Reuse

- `ErrTreeTooDeep` and `ErrTooManyIndents` follow `ErrSourceTooLarge` in `internal/parser/parser.go`.
- `TestHelperIndex` in `internal/indexer/gobuild_test.go` indexes in a child process. The tests of this change use it, with a stack limit as an option.
- The record of a failed file and its handling in a sync stay as they are.
- `coverageExtractionDetail` gives the text of the reason.
- The sync tests use `runSyncCases` of `internal/indexer`.

## Invariants

- I1: No extractor gets a tree with more than 10,000 levels. Enforced: `CGoParser.Parse`. Test: `TestParseRefusesADeepTree`.
- I2: An extraction holds at most the limit and one more text. Enforced: the count in `internal/indexer/nodeid/allocator.go`, called by `Declare`, `AddRef`, `AddType`, `BindInitializer` and `DeclareIn`, but not for a variable type of up to 512 bytes. `internal/indexer/nodeid/size.go` holds the limit. Test: `TestCountStopsAtTheLimit`, `TestReferencesCount`, and `TestSizeLimit` for each language.
- I3: `extract.File` recovers no panic but that of the size limit. Enforced: `nodeid.Bounded` in `internal/indexer/nodeid/size.go`. Test: `TestBoundedKeepsOtherPanics`.
- I4: The numbers of `byReason` add up to `sourceFiles`, with failed files too. Enforced: `internal/query/skipped.go`. Test: `TestSkippedSourcesProperty`.

## Not covered

- An unknown fault in the C code of a grammar or of tree-sitter. It still ends the run.
- The memory of the syntax tree of a dense source. It grows with the size of the source, which is at most 4 MiB. A file of 4 MiB that holds only `a();` goes over the size limit, but the tree is there before the first reference. It uses 1.4 to 1.6 GB and is then skipped. Before this change it used 1.9 to 2.3 GB.
- Many files near the size limit in one run. Each worker holds the result of its own file, so on a machine with 16 cores ten such files use more than 3 GB. Four of them used 2.8 GB with the binary of the first size rule. This was not measured again.
- A chain of supertypes over many files. The resolver calls itself one time for each class of the chain. One file of 4 MiB holds about 200,000 classes, which is below the limit of the stack.
- The time of calls with many arguments in nested functions. Each function around the call reads the arguments again, as on `main`. The last row of the second table of the measurements is the slowest file found below the limit that is no dense source.
- Memory and time that grow with pairs of declarations and not with a text: long chains of embedded Go interfaces, and many Go types with many interfaces. The cause is in the synthesis of the `implements` edges, after the extraction, and a limit on one file does not reach it. The operator agreed to keep it out, and issue #639 holds it.
- A Ruby line whose heredoc words add up to about 1,000 characters. The scanner forgets the heredocs, and the parser can read their bodies as code, so the file can miss declarations or have wrong ones. The run goes on. The operator accepted this.
- A Python file with more than 380 lines that hold only a backslash. The check counts each as a width of its own and skips the file. No file of the 39,916 came near it.

## Measurements

The machine has 16 cores. Each run had a limit of 3 GB, and no two ran at the same time.

Normal code, from fresh clones, with the binary of `main` and with that of this change. The counts of nodes and edges are equal for each kind, and no file is skipped.

| Repository | Files | Nodes | Edges | Seconds, before and after | Peak in MB, before and after |
|---|---|---|---|---|---|
| ripgrep | 106 | 3,418 | 7,264 | 0.25 and 0.26 | 74 and 75 |
| pebble | 790 | 20,179 | 78,758 | 1.05 and 1.01 | 215 and 212 |
| holomush | 2,334 | 44,458 | 149,581 | 1.50 and 1.53 | 348 and 343 |

Each value is the median of 5 runs. `main` is commit `03d929bb`. `codegraph status` on holomush takes 198 ms before and 204 ms after.

The shapes of the issue, one file in each run:

| Source | Size | Before | After |
|---|---|---|---|
| A chain of 2,000,000 names in JavaScript | 3.9 MB | the run ends, 1.81 GB | skipped, 423 MB |
| A Java class with a name of 50,000 characters and 4,000 fields | 90 KB | 2,191 MB | skipped, 114 MB |
| 4,000 calls on a Go type with a name of 50,000 characters | 72 KB | 1,704 MB | skipped, 18 MB |
| 4,000 calls on a Rust type with a name of 50,000 characters | 72 KB | 1,707 MB | skipped, 19 MB |
| One Go call with 1,000 arguments `x[0]` of a type with a name of 1,000,000 characters | 1.0 MB | stopped at 3 GB | skipped, 106 MB |

One file with the largest number of members, calls or imports that stays below the size limit, for each language and with names of 16,000 characters: the largest peak is 735 MB, for the members of a Python class. The calls of each language use 481 to 518 MB. The first limit was 100 MiB of text, and four such files used more than 1 GB, up to 1,146 MB.

One file with many short records, just below the size limit:

| Source | Size | Peak |
|---|---|---|
| A Java class with 220,000 fields | 1.6 MB | 1,103 MB |
| 620,000 calls `a();` in one Go function | 2.4 MB | 1,055 MB |
| 1,040,000 calls `a();` in JavaScript, outside each function, which give no reference | 4.0 MB | 1,042 MB |
| 6,400 calls inside 100 nested JavaScript functions | 26 KB | 867 MB |
| 500 Go variables with 1,151 values | 4 KB | 708 MB |
| 1,200 glob imports and calls of 1,200 names in Rust | 21 KB | 554 MB |
| 41,000 times `null` as an argument inside 100 nested JavaScript functions | 201 KB | 229 MB, in 11 seconds |

A tree just below 10,000 levels uses 43 MB. A file of 968 KB with 50 such chains uses 842 MB, and one with 120 of them is skipped at 807 MB. The largest peak of a file that is skipped is 1,558 MB, for 4 MiB of `a();` in Go.

The size of real files, with the final code: 752,985 files of the locked corpora, pebble, ripgrep, holomush, a Go module cache, a Cargo registry, installed tools and npm packages. No file is refused. The largest has 28.0 MiB, `sql-asm-memory-growth.js` of sql.js 1.13.0, with 223,236 references in 1.4 MB. The next different one has 18.5 MiB. The largest number of declarations is 16,482.

The four locked corpora have 8,860 of these files. Their deepest tree has 112 levels, in `PublicSuffixPatterns.java` of guava, and no file of them has a size of 2 MiB. `corpora:drift` gives the recorded measurement, byte for byte. The deepest tree of all, 968 levels, is `tables17.0.0.go` of `golang.org/x/text`, among the 85,761 files whose depth was counted.
