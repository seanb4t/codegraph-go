# Proposal: one source file cannot end the index run or use up the memory

Issue: #621

## Why

One source file can end an index run, and then the repository has no index:

- A JavaScript file with a chain of 2 million names overflows the Go stack. The extractor calls itself one time for each level of the syntax tree. Go cannot recover from this.
- A Ruby file with a heredoc word of 300 characters aborts the process. So does a Python file with 520 nested blocks that has an open string at its deepest point. An `assert` in the C code of the grammar ends the process. The Ruby file is smaller than 1 KB.

One source file can also use gigabytes of memory. A Go file with a type name of 50,000 characters and 4,000 calls uses 1.6 GB, because the spill file and each later pass hold a copy of the name for each call. A Java class with a long name and many fields uses 2.3 GB from 87 KB of source, because each field holds the name of its class. The same shapes grow in most other languages. Many short references do the same: 200 functions inside each other with 1,000 calls in the innermost one are 7 KB of JavaScript and give 200,000 references, one for each function around each call.

## What Changes

- The parser refuses a file whose syntax tree is more than 10,000 levels deep. This is one check for all languages, before an extractor sees the tree.
- An extraction stops when the symbols and references of one file reach more than 64 MiB. Each one counts 96 bytes, 16 bytes for each argument of a call, and the length of its names, types and paths. This is one check for all languages too.
- A file over one of these limits is skipped whole. It keeps its file record with the reason, as a file with an extraction error does today. All other files are indexed.
- A Ruby file that aborts the process today is indexed. The Ruby grammar moves to a commit that holds the fix of its maintainers, which no release has yet.
- A Python file with more than 380 different indentation widths is skipped before the parse. The fix for the Python grammar is not merged yet. Python itself refuses more than 100 levels of indentation.
- `codegraph status` counts each file whose extraction failed as a skipped source file, and `codegraph status --skipped` gives the reason:

  ```
    Skipped:   1 source file (extraction failed 1); list: codegraph status --skipped
  ```
  ```
    gen/deep.js  extraction failed, nested more than 10,000 levels deep
  ```

- `codegraph affected` counts such a test file in its note about skipped test files. It also has a new note when the index skipped a file that the user gave to it.

## Limits and their margin

| Limit | Value | Largest in real files | Margin |
|---|---|---|---|
| Levels of the syntax tree | 10,000 | 968, `tables17.0.0.go` of `golang.org/x/text` | 10 times |
| Symbols and references of a file | 64 MiB | 28.0 MiB, a build of sql.js | 2.3 times |
| Indentation widths of a Python file | 380 | 105, `test_email.py` of Python | 3 times |

The first row comes from 85,761 files: the locked corpora, pebble, ripgrep, a Go module cache and 40 npm packages. The second comes from 752,985 files: the same kinds of source, and a Cargo registry and installed tools. The next largest file of it, after three builds of sql.js, has 18.5 MiB. The third comes from 39,916 Python files of the corpora and of installed Python versions. The test suites of the Go compiler are in the second row. Those of other compilers, which hold files made to be deep, were not measured.

One file below the limits uses at most 1.1 GB in a run. A higher limit gives a wider margin and a higher peak.

## Out of scope

- The time that deep nesting costs below the limit (#609). About 5,000 nested classes stay possible, and they are slow.
- Memory that grows with pairs of declarations and not with one name: many Go types that each implement many interfaces, and a long chain of embedded Go interfaces. A chain of 4,000 interfaces in 137 KB uses 0.6 GB and 18 seconds. The cause is in a later step than the extraction, and issue #639 holds it.
- A limit on the sum over several files. Each worker can hold one file just below a limit.
- A process of its own for the parser. An unknown fault in the C code of a grammar still ends the run.
- Splitting or cutting a file, so that a part of it is indexed.
- A setting for the limits.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `index-build`: what a full index and a sync do with a file that goes over a limit.
- `index-status`: a file whose extraction failed counts as a skipped source file.
- `graph-queries`: the note of `affected` counts such a test file, and a second note tells of a given file that the index skipped.

## Impact

- Code: `internal/parser` and `internal/parser/cgo` (the depth check and the check of a Python source), `internal/indexer/nodeid`, `internal/indexer/goextract` and `internal/indexer/extract` (the size limit), `internal/query` (the summary of the skipped files).
- Store: no new record and no new field. The indexer revision rises, so each store is rebuilt one time.
- Output: a new reason in the line, the list and the JSON form of `status`.
- Dependencies: `tree-sitter-ruby` moves from `v0.23.1` to commit `ad907a69` of its main branch, four commits later. Its grammar is the same, and 9 lines of its scanner differ. No new module.
