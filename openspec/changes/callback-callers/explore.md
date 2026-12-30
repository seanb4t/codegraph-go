---
name: callback-callers
mode: full
status: adopted
recall: done
---
# Exploration: callback-callers

## Problem

Question: Which node does the index record as the caller of a call that stands in a top-level callback, such as the body of `it()`, and for which languages first?

Why: An agent uses `affected` to choose the tests to run after a change. Most tests in TypeScript, JavaScript and Ruby, and Ginkgo tests in Go, are callbacks with no name, so their calls have no caller and `affected` does not list them.

If nothing is done: `affected` keeps missing most of these tests. At Nest `a112f3f` it lists a test for 21 of 1284 source files.

- K1: A wrong edge is worse than a missing edge.
- K2: An incremental sync gives the same store as a new index.
- K3: The shapes of the CLI and MCP output are a compatibility surface.
- K4: `affected` does not present a callback in product code as a test.
- K5: #586, #588, #608, #612, #614 and #623 stay outside this change.
- K6: The change fits the limits that #621 adds for deep trees and long names.

## Parts

<!-- The top-level parts of the work, as a list -->

- Extraction for TypeScript, TSX and JavaScript: the calls in a statement at the top level of a file, and in a function value of a module variable
- Extraction for Go: the calls in `var _ = ...`, and in a function literal of a package variable
- Sync: the new edges equal those of a new index
- Queries and output: rows of the kinds `file` and `variable` in `callers`, `callees`, `impact`, `affected` and `explore`
- The notes of `affected` and `explore`, and the sentence of the matrix
- The specs: `graph-index`, `graph-queries`, and "Ownership and initialization relationships" in `data-symbols`
- The order of the work: after #623

## Facts

<!-- F1, F2. The source is a path, a command or a link -->

| id | fact | source |
|---|---|---|
| F1 | A call edge needs a source node. The extractors read calls from the bodies of named functions and methods and from some initializers only | `internal/indexer/tsextract/tsextract.go`, `internal/indexer/goextract/goextract.go`, `internal/indexer/mainstream/rubyextract/rubyextract.go` |
| F2 | Rust already records the file node as the caller of a call in a macro at the top level | `openspec/specs/graph-index/spec.md` |
| F3 | Go drops each initializer of the blank name, such as `var _ = Describe(...)` | `emitConstVarSpec` in `internal/indexer/goextract/goextract.go` |
| F4 | A node id is a hash of the kind, the qualified name, the file path and a key. Equal declarations get an ordinal in source order. A line is no part of it | `internal/indexer/nodeid` |
| F5 | Each run of `affected` reads every node and every edge of the store | `Affected` in `internal/query/traverse.go` |
| F6 | Nest `a112f3f`, today / file as caller / node for each titled callback: source files with a test 21 / 232 / 232 of 1284; rows over all files 29 / 628 / 3503; test files named 5 / 212 / 212 of 410 | prototype of 2026-12-29 |
| F7 | Nest, same order: nodes 8929 / 8929 / 14391; edges 11769 / 12601 / 19326; `calls` edges 2173 / 2982 / 4225; store 3.23 / 3.38 / 5.31 MB | prototype of 2026-12-29 |
| F8 | Nest, output of `affected` for one file, same order: 90th percentile 0 / 165 / 795 bytes; longest 216 / 3222 / 20947 bytes | prototype of 2026-12-29 |
| F9 | Of the 5462 callback nodes of Nest, 1643 make a stored call | prototype of 2026-12-29 |
| F10 | No caller pair of today goes away in Zustand or Nest, with the file or with callback nodes | prototype of 2026-12-29 |
| F11 | Zustand `382d29c`: a source file with a test stays at 1 of 27 in each form, although `calls` edges go from 26 to 150 | prototype of 2026-12-29 |
| F12 | Rack `9ea4721` and Sinatra `2e3f791`: a source file with a test stays at 0 of 95 and 0 of 72 in each form | prototype of 2026-12-29, first run |
| F13 | holomush `4695952`, today / file as caller / node for each titled callback: source files with a test 714 / 720 / 720 of 908; test files named 915 / 1035 / 1035 of 1184; rows over all files 46939 / 55374 / 67080 | prototype of 2026-12-29 |
| F14 | holomush, same order: nodes 44133 / 44133 / 46954; `calls` edges 34173 / 36746 / 41337; store 24.12 / 24.49 / 25.98 MB. The index times are not usable, because the machine was busy | prototype of 2026-12-29 |
| F15 | holomush, output of `affected` for one file, same order: median 2362 / 2579 / 3080 bytes; longest 113326 / 121134 / 144007 bytes | prototype of 2026-12-29 |
| F16 | holomush: no caller pair of today goes away, 7164 pairs are new, and 1917 of the 2821 callback nodes make a stored call | prototype of 2026-12-29 |
| F17 | A name that a callback or its parameters declare hides a function of the same name: seven cases in TypeScript and Go gave no wrong edge | prototype of 2026-12-29 |
| F18 | A sync reparses an unchanged file that waits on a name when that name appears | `filesWaitingOn` in `internal/indexer/sync.go` |
| F19 | Longest text output of `affected` for one file when each test file shows at most all / 5 / 3 / 1 callback rows: Nest 20947 / 10674 / 8074 / 4400 bytes, holomush 144007 / 137415 / 133450 / 125355 bytes. On holomush, 113326 bytes of it are rows that exist today | prototype of 2026-12-29 |
| F20 | holomush has 243 test files that import Ginkgo. 94 have a `calls` edge today, and 214 with callback nodes. No callback caller in Go is in a product file | prototype of 2026-12-29 |
| F21 | The file as the caller of a plain call at the top level adds 55 pairs in Nest and 63 in holomush | prototype of 2026-12-29 |
| F22 | The new pairs were checked by eye in samples of 14 for each repository. No answer key was used, and Ruby was measured once, before the reset | prototype of 2026-12-29 |
| F23 | The file as the caller and a node for each titled callback give the same pairs of a caller file and a callee file: 3 and 3 in Zustand, 648 and 648 in Nest, 6088 and 6088 in holomush. The node adds the title of the test and nothing else | the files `stores/<repository>-file.tsv` and `-callback.tsv` of the prototype, counted again on 2026-12-30 |
| F24 | The prototype makes a node for each titled callback: Nest goes from 8929 to 14391 nodes, which is all 5462 callbacks. The rule "a node only for a callback that makes a recorded call" was not built, so no size, time or sync result exists for it | `stores/nest-off.log`, `stores/nest-callback.log`, F9 |
| F25 | Nest: a test file imports 477 of the 1274 source files by their path, and `affected` with callback nodes finds 215 of them. 218 more source files are only behind a directory import or a package-name import of a test, and it finds 6 of those. At most 1040 source files can be reached from a test through imports. The prototype counts 1284 source files, because it takes each file that has a node of the index. The same count of found files, 232, comes out of the stored calls | `ceiling.py` in the prototype directory, on the source text and `stores/nest-callback.tsv`, 2026-12-30 |
| F26 | Nest: for the 262 files that a test imports by path and `affected` does not find, the test uses the imported name mostly as a value, such as `providers: [X]` (165 files), as a type (59), as a decorator (25) or with `new` (15). The count reads text patterns, so it is approximate | `uses.py` in the prototype directory, 2026-12-30 |
| F27 | Nest: 657 of the 1274 source files are in `integration` and `sample`, and `affected` with callback nodes finds 48 of them. In `packages` it finds 184 of 601 | `ceiling.py`, 2026-12-30 |
| F28 | Zustand: each test imports the source by the package name `zustand`, which `tsconfig.json` maps to `src/index.ts`. That file holds only `export * from` lines, and the names that the tests call, such as `create`, are constants that hold an arrow function behind a cast. No stored call goes from a test file into `src` in any form. Which of these things stops the edge is not tested | `repos/zustand` of the prototype directory and `stores/zustand-callback.tsv`, 2026-12-30 |
| F29 | The clones and the result files of Rack and Sinatra did not survive 2026-12-29, so F12 cannot be counted again, and its cause is not tested | the prototype directory holds `repos/holomush`, `repos/nest` and `repos/zustand` only |
| F30 | `affected` follows only stored `calls` edges, so a test that only names a class as a value, constructs it or decorates with it does not reach its file | "Affected follows only stored calls" in `openspec/specs/graph-queries/spec.md`, `BuildReverseAdjacency` in `internal/query/traverse.go` |
| F31 | Nest, answer key of `scip-typescript` for `packages` and `integration`, built with no installed dependencies: of the 688 new edges that have the file as the caller in the files of the key, the key confirms 687 and calls none wrong. The last one is a call of a field that holds the function `noop`, where the key names the field. 121 new edges are in `sample` and `tools`, outside the key. The scorer calls 197 of 200 edges wrong after their callee file is changed | `score.py` in the prototype directory with `key/nest-all.json` and `stores/nest-file.tsv`, 2026-12-30 |
| F32 | Nest, same key: a test file calls a function or a method of a source file in 2034 pairs of a test file and a callee. The index of today holds 10 of them, and with the file as the caller it holds 577 | `score.py`, 2026-12-30 |
| F33 | holomush, answer key of `scip-go` with the tag `integration`: of the 2241 new edges that have the file as the caller in the files of the key, the key confirms 2176, calls 10 wrong and does not judge 55. Each of the 10 is a Go conversion, such as `eventbus.Type("say")` or `dek.RequestID(x)`, that the index reads as a call of a method with that name, which is the defect of #623. The key calls 89 edges of today wrong, and the 8 that were read are of the same kind. The 55 are all in files with the build line `integration`. In the three that were read, the key gives the callee the path of another imported package, and the edge of the index agrees with the source text. The key confirms all 33 new edges that have a variable as the caller. 299 new edges are in TypeScript and JavaScript files, outside the key | `score.py`, `key/inspect.py` and `key/inspect2.py` in the prototype directory with `key/holomush.json` and `stores/holomush-file.tsv`, 2026-12-30 |
| F34 | holomush, same key: a test file calls a function or a method of a source file in 7791 pairs of a test file and a callee. The index of today holds 5600 of them, and with the file as the caller it holds 7042 | `score.py`, 2026-12-30 |
| F35 | Nest: 10 of the new edges from a plain call or from a callback with no title are in the files of the key, and the key confirms each one. holomush: the 33 new edges with a variable as the caller are all in product files, in a function literal of a package variable such as a map of functions | `score.py` with `stores/nest-callback.tsv`; `stores/holomush-file.tsv`, 2026-12-30 |
| F36 | With the file as the caller, the list of `callers` of one callee grows a little. In Nest the 90th percentile goes from 156 to 234 bytes, and the longest list from 1714 to 2229. In holomush they go from 920 to 985 and from 76991 to 79433. 297 callees of Nest and 760 of holomush get their first caller | `stores/<repository>-off.tsv` and `-file.tsv`, counted on 2026-12-30 |
| F37 | The prototype in the form `file` gives these calls a caller. In TypeScript and JavaScript, a call in a statement at the top level of a file that is no declaration has the file, with the callbacks below it, and a call in a function value in the initializer of a module variable has the variable. In Go, a call in the initializer of `var _` has the file, and a call in a function literal in the initializer of a named package variable has the variable. The walk stops at a named function and at a class. The prototype also reads a function value in the initializer of a class field, with the field as the caller. No repository of the three has such an edge among its new edges, so that case is not measured. Of the new edges, a variable or a constant is the caller of 4 in Zustand, 1 in Nest and 33 in holomush. The walk keeps a stack of its own and does not recurse | `internal/indexer/tsextract/callback.go` and `internal/indexer/goextract/callback.go` of the prototype |
| F38 | `affected` takes a row as a test by the path of its file only | `isTestSymbol` in `internal/query/traverse.go` |
| F39 | The note of TypeScript and JavaScript is one text, `callbackLimit`. The notes of Ruby and PHP name the same limit in texts of their own. The matrix has one sentence for all of them under "Test files" | `internal/query/testfile.go`, `docs/LANGUAGE-CAPABILITY-MATRIX.md` |
| F40 | A sync gives the same nodes, edges and calls as a new index, in the form `file`, after each of 15 edits: 9 on a fixture of TypeScript and Go files, and 6 on Zustand. The edits give a callee a new name while its callers do not change, add and delete the file of a callee, move and delete a test file, and change the calls of a callback, of a plain call and of a variable. Before each sync the old store differed from the new index, so the comparison can fail. It compares the count of nodes, the count of edges and each `calls` edge, and no edge of another kind | `synccheck.py` in the prototype directory, 2026-12-30 |
| F41 | Nest, index time of the prototype, three runs for each form in turn, at background priority on two cores, with a load of about 14: 4.3, 5.7 and 5.8 seconds as today, and 5.8, 6.3 and 5.8 seconds in the form `file`. The medians are 5.7 and 5.8 seconds, and the ranges overlap. The peak of memory is 89 to 100 MB in both forms | the runs of 2026-12-30 under `guard.py` |
| F42 | The blast radius of `explore` lists the test files among the direct callers of a symbol. With the file as the caller, the longest such list goes from 1 to 7 files in Nest and from 226 to 246 in holomush. The 90th percentile stays at 1 and at 3. In holomush, 34 callees have more than 20 test files, and 19 have today | `stores/<repository>-off.tsv` and `-file.tsv`, counted on 2026-12-30; `ExploreBlast` in `internal/query/explore.go` |
| F43 | The prototype indexes a TypeScript file and a Go file with 5000 callbacks, each inside the one before, in 3.3 seconds as today and 4.8 seconds in the form `file`, with a peak of 84 MB, and the innermost call has the file as its caller. In both forms, the method of an object literal in the initializer of a constant already has the constant as the caller of its calls. A call site has one caller in each case that was tried: a named function expression, a generator, a class expression and a function declared in a callback | fixtures of 2026-12-30, indexed with the prototype under `guard.py` |
| F44 | On the release v0.25.0, in the body of a named TypeScript function, two declarations do not hide an import of the same name: a function that the body declares, and a constant that the body declares after a closure that calls it. `callers` lists the named function as a caller of the imported function. The prototype gives the file the same two edges for a callback. `bodyEnv` holds no name of a function declaration, and holds a constant only from the end of its declarator. #637 holds the defect | the tree of #637 on the release binary, and `specfix/v6` on the prototype, 2026-12-30, and `bodyEnv` in `internal/indexer/tsextract/typeenv.go` |
| F45 | The prototype builds the names of a statement at the top level of a TypeScript file from the whole statement. So a variable of a loop and a constant of a block hide an import of the same name, for a call in a callback in that statement and for a plain call there. A call beside it with no such name has the file as its caller | `collectLoose` in `proto/internal/indexer/tsextract/callback.go`, and `specfix/v6` and `specfix/v8`, 2026-12-30 |
| F46 | The prototype records no assignment in a callback. With `let run = real`, a callback that sets `run = stub` and a callback that calls `run()`, it gives the file an edge to `real`, in TypeScript and in a Ginkgo suite of Go. When a named function makes the assignment, the call gets no edge, in both languages. When a statement at the top level of the TypeScript file makes it, `collectModuleWrites` records a write by the file, and the call in the callback gets no edge either | `specfix/v7`, `specfix/v11` and `specfix/v12`, 2026-12-30, and `collectModuleWrites` in `internal/indexer/tsextract/data.go` |
| F47 | Today, for the method of an object literal in the initializer of a TypeScript constant: a parameter of the method does not hide an import of the same name, so the constant gets an edge to the import, and a call in a function or in a class that the method declares has two callers, the inner function or method and the constant. In the body of a named function, and in a statement at the top level in the prototype, a parameter of such a method hides the import. For the same method in the value of a class field, the field is the caller of its calls | `specfix/v6` and `specfix/v8`, 2026-12-30, and `captureInitializer` in `internal/indexer/tsextract/data.go` |
| F48 | In the prototype, a function that an arrow function of a constant declares is the only caller of its calls, and the constant is the caller of the call of that function. A method of a class that such an arrow function declares is the only caller of its calls. A call inside a class expression in a callback has no caller, today and in the prototype. For `var a, b = pair(func() { Twice() })` the prototype gives `a` and `b` as callers of `Twice` | `specfix/v8` and the Go fixture of F43, 2026-12-30 |
| F49 | With the file as the caller, and when only a callback of a product file calls a function of `a.ts`, `affected a.ts` prints `no test files found` and then the note. The blast radius of `explore run` has the line ``- `run` (a.ts:1) — 2 callers in `a.ts`; tests: `a.test.ts` `` when `go` of `a.ts` and a callback of `a.test.ts` call `run`. For a function that only a product file calls, the line ends with `no test file among the callers` | `specfix/v9` and `specfix/v10`, 2026-12-30, and `render_markdown.go` in `internal/query` |

## Assumptions

<!-- A1, A2. The status is open, tested, accepted or broken. The memory is the id of the engram record, or none: <reason> -->

| id | assumption | if false | status | evidence | memory |
|---|---|---|---|---|---|
| A1 | A row that names the test file is enough for an agent that chooses the tests to run | A later change adds a node for each titled callback, which C1 leaves open | accepted | The operator chose the file on 2026-12-30 after reading that no evidence shows an agent that runs one test from a row | none: the operator chose on 2026-12-30 to store no engram record, because this record goes into the repository with the change |

## Choices

<!-- C1, C2. A thing that the change leaves out is a choice too. decided is operator or agent. hard (hard to undo), notice (the operator notices it in use) and shown (the operator saw it) are yes or no -->

| id | question | answer | decided | hard | notice | shown |
|---|---|---|---|---|---|---|
| C1 | Which node is the caller of a call in a callback at the top level, such as `it("runs", ...)` | The file. This change adds no node for a callback, and such a node can be a later change. The operator said yes on 2026-12-30 to this recommendation, which rested on F23 and F24 | operator | yes | yes | yes |
| C2 | The new edges carry the defect of #623 to more call sites (F33). Does this change wait for #623 | Yes. The fix of #623 merges before the implementation of this change starts. This change holds no rule of its own for a Go conversion | operator | no | yes | yes |
| C3 | Which node is the caller of a plain call at the top level of a file, such as `bootstrap();` | The file, as for a call in a callback | operator | no | yes | yes |
| C4 | Which node is the caller of a call in a function that a variable of the module or the package holds, such as a map of functions or `RunE` of a cobra command | The variable. Where the variable has no name, as in `var _ = Describe(...)`, the file. The requirement "Ownership and initialization relationships" in `data-symbols` gets a new text for it | operator | no | yes | yes |
| C5 | Which languages come first | TypeScript, TSX, JavaScript and Go. Each other language stays as it is and keeps its note | operator | no | yes | yes |
| C6 | A call in a member of a class with no named function around it: an arrow function in a field, a static block, the argument of a decorator | Left out. It stays as it is today, because no repository of the three measures it (F37) | agent | no | no | yes |
| C7 | The two other causes of a missed test: a use that is no call (F26, F30), and an import of a directory or of a package name (F25, F28) | Left out. The proposal names both as out of scope and promises the gain of F32 and F34 only | agent | no | yes | yes |
| C8 | The notes about tests that the index cannot see | The note of TypeScript, TSX and JavaScript stays and gets a new text that names the limits that remain (F25, F26, F32). Go gets no note. The notes of Ruby and PHP keep their texts. The sentence of the matrix names only the languages that stay | agent | no | yes | yes |
| C9 | The length of the output with the new callers | No limit on rows in this change. `affected` gets one row for a test file (F8, F15), and `callers` grows as in F36. #619 stays apart | agent | no | yes | yes |
| C10 | Two declarations in a callback do not hide an import, as in a named function today (F44). Does this change correct the name rules | No. The change promises only the names that the rules of today hide, and lists the two forms as not covered. #637 holds the defect for a named function and for a callback, and does not block #613. The operator said yes on 2026-12-30 | operator | no | no | yes |
| C11 | The plan review found four rules where the plan must differ from the prototype (F46, F47, F48) | An assignment in a callback is recorded, so a call through a variable that a callback sets gets no edge. The method of an object literal of a module variable gets the names and the limits of each other function value. A Go declaration whose count of values differs from its count of names keeps its function literals unread. The operator said yes on 2026-12-30 to the fix of each review row | operator | no | no | yes |

## Options

<!-- Two rows or more for each choice with hard: yes. One of them does not take for granted what the others do. depends on holds assumption ids, or none -->

| choice | option | depends on | source |
|---|---|---|---|
| C1 | A node for each callback with a title | none | P1, F6, F8 |
| C1 | The file as the caller | none | P2, F2, F6 |

## Stored names

<!-- N1, N2. Each thing whose name or key is stored, and what happens for each event. "not supported: <reason>" is an answer -->

| id | name | renamed | moved | copied | merged | made again |
|---|---|---|---|---|---|---|
| N1 | A `calls` edge whose source is a file node or a variable node. Its key is the source id, the kind and the target id. The change stores no new node and no new id | The sync sees a deleted file and a new file. The edges of the old file go, and the new file gets its own | As renamed | Each file has its own node and its own edges | not supported: a file has one node | A new index writes the same ids, because an id holds no line (F4) |

## Prior art

<!-- P1, P2. The verdict is adopt, wrap, borrow, build or not-searched. A source is an https link that was opened -->

| id | problem | verdict | queries | sources | reason |
|---|---|---|---|---|---|
| P1 | Name a callback that has no name | borrow | call hierarchy caller for a call inside an anonymous callback at module top level | https://github.com/microsoft/TypeScript/blob/v5.9.3/src/services/navigationBar.ts | The outline of TypeScript shows the callee, the string arguments and the word callback, and cuts the text at 150 characters |
| P2 | Choose the caller of a call in a callback with no name | borrow | call hierarchy caller for a call inside an anonymous callback at module top level | https://github.com/microsoft/TypeScript/blob/v5.9.3/src/services/callHierarchy.ts https://github.com/golang/go/issues/64451 | TypeScript goes up to the next named function or else to the file. The maintainers of gopls chose to read a function literal as part of what is around it |
| P3 | Choose the caller of a call in a function literal of a Go package variable | borrow | call hierarchy caller for a call inside an anonymous callback at module top level | https://github.com/colbymchenry/codegraph/issues/693 https://github.com/colbymchenry/codegraph/pull/744 | The original CodeGraph moved the caller from the file to the variable, because the file was no useful answer |
| P4 | Avoid wrong edges from a callback at the top level | borrow | call hierarchy caller for a call inside an anonymous callback at module top level | https://github.com/Graphify-Labs/graphify/issues/4448 | Another tool made 110 wrong edges in one repository, because a parameter of the callback did not hide a function with the same name. The tests of this change need this case |

## Walkthrough

<!-- One real session of use from its first command, as a list, with each visible thing -->

1. A user upgrades and runs `codegraph sync` in a TypeScript repository. The store is rebuilt one time, because the revision of the extractor is new.
2. `codegraph callers run` prints `run has 2 caller(s):`, then `go (function) a.ts:2` and `a.test.ts (file) a.test.ts:1`. The row of the file has the form that Rust rows have today (F2).
3. `codegraph affected a.ts` lists `a.test.ts (file) a.test.ts:1`. The user runs that file with the test tool. The note below the list has its new text (C8).
4. `codegraph impact run` lists `a.test.ts` with the kind `file`. Nothing calls a file, so the list ends there.
5. In holomush, `codegraph affected internal/totp/service.go` lists the Ginkgo file `test/integration/totp/totp_e2e_test.go` with the kind `file`. The calls of that file stand in `var _ = Describe(...)`.
6. `codegraph callers GetPronouns` lists `updateCharacterProfileMaskablePaths (variable) internal/grpc/characteraccess_write.go:142`.
7. The user changes a test and runs `codegraph sync`. The store equals a new index.

## Risks

<!-- R1, R2. The outcome is tested, designed-out or accepted -->

| id | risk | outcome | evidence |
|---|---|---|---|
| R1 | A sync gives another store than a new index for the new edges | tested | F40 |
| R2 | The new edges carry the wrong edges of #623 to more call sites | designed-out | C2, F33 |
| R3 | A name that a callback or its parameters declare hides a function of the same name, and the call gets a wrong edge (P4) | tested | F17, F31, F33, F45. Two forms give a wrong edge, as in a named function today, and stay with #637 (F44, C10) |
| R4 | `affected` presents a callback of product code as a test (K4) | designed-out | F38. The file node of a product file is no test, and the change adds no other kind of node |
| R5 | The output of `callers` and `affected` gets too long for an agent | tested | F8, F15, F36 |
| R6 | A deep syntax tree or a long name breaks the limits of #621 (K6) | designed-out | F37. The walk does not recurse, and the change adds no node and no name |
| R7 | The index grows much, or takes much longer to build | tested | F7, F14, F41. In the form `file` the nodes stay, the edges grow by 7% in Nest and 2% in holomush, and the store by 5% and 2% |
| R8 | A store from before the change has none of the new edges | designed-out | The change raises the revision of the extractor with `task indexer:revision`, so the next sync rebuilds the store |

## Attack

<!-- The session attacks its own record. looked at names the rows and files that you read for the check. found is none, or ids of ## Objections -->

| check | looked at | found |
|---|---|---|
| premise | C1 to C5 with the options of C1, A1, N1, F4, F37 | none |
| old-data | R8, N1, `task indexer:revision` in `Taskfile.yml` | none |
| evidence | F6 to F36 against the result files and the scripts of the prototype directory; R1 to R8; C1 to C5 against the answers of the operator in the conversations of 2026-12-29 and 2026-12-30 | O1 |
| cells | C1 to C9 | none |
| undecided | the walkthrough, the parts, R1 to R8 | none |
| unasked | C3, C4 and C6 to C9 against the issue and the request of the operator | none |
| prior-art | P2, P3 and P4 with their pages, opened again on 2026-12-30. P1 was not opened again, and it supports only the option of C1 that lost | none |
| contradiction | K1 and K5 against C2; the reason of the problem, which names Ruby, against C5 and F12; F6 against F25 | none |

## Objections

<!-- O1, O2. What the attack found. A point that a builder can settle alone is no objection. against is a row id. The answer is fixed, refuted or accepted. shown is yes or no -->

| id | against | claim | answer | evidence | shown |
|---|---|---|---|---|---|
| O1 | R1 | The prototype ran no sync with the new edges, so no result shows that a sync equals a new index. F2 and F18 say only that the code has a path for it | fixed | F40. The check ran on 2026-12-30, and R1 names it | yes |

## Not yet specified

- The index time is measured for Nest only, on a machine with other load (F41). holomush has no usable time (F14).
- The length of the output of `impact` with the new callers is not measured. For `explore`, F42 counts the test files and not the bytes.
- The prototype does not hold the four rules of C11 and has no record of an assignment in a callback (F46). So the counts of F31 to F36 can go down by the calls through a variable that a callback sets, and no run shows the planned result for the method of an object literal of a variable.
- The two forms of F44 stay wrong edges until the fix of #637 (C10).
- Ruby has no result and no answer key (F29). 52 of the 55 holomush edges that the key does not judge were not read (F33). The 121 new edges of Nest and the 299 of holomush outside the keys are not judged.
