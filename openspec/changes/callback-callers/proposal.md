# Proposal: record a caller for a call that no named function makes

Issue: #613

## Why

The index stores a call as an edge from the function that makes it. A call that no named function makes has no caller, so the index stores no edge for it. Most test tools of TypeScript and JavaScript put each test into a callback without a name, such as that of `it()`, and Ginkgo does the same in Go with `var _ = Describe(...)`. So `callers` shows no test for a tested function, and `affected` lists no test for a changed file. An agent that trusts the output then runs too few tests.

A prototype on the code of 2026-12-29 gives the node of the file as the caller of such a call. Answer keys of `scip-typescript` and `scip-go` list each pair of a test file and a function or method of a source file that the test file calls:

| Repository | Pairs in the key | In the index today | With this change |
|---|---|---|---|
| Nest at `a112f3f` | 2,034 | 10 | 577 |
| holomush at `4695952` | 7,791 | 5,600 | 7,042 |

- In Nest, `affected` lists a test for 232 of 1,284 source files, and for 21 today. In holomush it names 1,035 of 1,184 test files, and 915 today.
- No pair of a caller and a callee of today goes away in Nest, Zustand or holomush.
- In Nest, the key confirms 687 of the 688 new edges in its files and calls none wrong. The last one is a call of a field that holds a function.
- In holomush, the key confirms 2,176 of the 2,241 new edges in its files and calls 10 wrong. Each of the 10 is a Go conversion, such as `eventbus.Type("say")`, that the index reads as a call of a method. That is the defect of #623, which the index of today has too. The key does not judge 55 edges, which are all in files with the build line `integration`.

The plan review found four rules where this proposal must differ from the prototype, and the design lists them. Each one can only take an edge away, or give it a more exact caller. So the counts above are an upper limit, and the implementation gives them again.

## What Changes

- In TypeScript, TSX and JavaScript, a call in a statement at the top level of a file gets the node of the file as its caller. This holds for a call in a callback there, at each depth, such as the calls in `describe("a", () => { it("runs", () => { run(); }); })`, and for a plain call, such as `bootstrap();`.
- In Go, a call in the initializer of the blank variable gets the node of the file as its caller, such as the calls in `var _ = Describe("a", func() { ... })`. The index drops that initializer today.
- In these languages, a call in a function that a variable of the module or of the package holds gets the variable as its caller. Examples are the functions in a map of handlers, and `RunE: func(...) { ... }` in a struct value of a Go command. Today the index stores an edge for such a call only for the method of an object literal in TypeScript or JavaScript. That method now gets the rules of each other function of a variable, so two results of today change: a parameter or a variable of the method hides an import of the same name, and a function that the method declares is the only caller of its calls.
- A function with a node of its own keeps its calls. This holds for a function declaration inside a callback too.
- A parameter of a callback, and a variable that a callback, a block or a loop around the call declares before the call, hide a function of the module with the same name, as they do in the body of a named function. Such a call gets no edge to the function of the module. Two forms do not hide it, in a callback as in a named function today: a function that the callback declares, and a variable that it declares after the call. #637 holds that defect.
- An assignment in a callback counts as it does in a named function. A call through a variable that a callback gives a second function gets no edge, because the index cannot name one target.
- `callers`, `callees`, `impact` and `affected` show the file with the kind `file` and its path as its name. That is the row that a Rust file has today as the caller of a call in a macro at the top level. The blast radius of `explore` names a test file by its path among the test files of a symbol, as today. No output gets a new field.
- `affected` lists a test file whose tests are callbacks. A file is a test file by its path, as today, so a callback in a product file gives no test.
- The note of `affected` and `explore` for TypeScript, TSX and JavaScript gets a new text. It names the limits that remain: a test that uses a class or a function without a call of it, and an import of a directory or of a package name.
- The help of `affected`, the capability matrix and the texts of the MCP resources for `callers` and `impact` no longer say that a Ginkgo test or a test in a callback of TypeScript or JavaScript is not listed. They describe a caller of the kind `file`.
- The revision of the indexer grows, so each store is rebuilt one time.

Out of scope:

- A node for each callback, with the title of its test. A row names the test file and not `it("runs")`. Both forms find the same files, and the node is a possible later change.
- Each other language. Ruby, PHP, Kotlin (Kotest), C++ (Catch2), Python, Java, C# and Swift stay as they are, and each keeps its note. Rust keeps its rule for a macro at the top level of a file. The prototype has no usable result for Ruby.
- A call in a member of a class that no named function makes: an arrow function, a function expression or a generator function in the value of a field, a static block, and the arguments of a decorator. These stay as they are today. A call inside a class expression stays without a caller too.
- A test that uses a class or a function without a call of it, such as `providers: [CatsService]`, a type, a decorator or `new`. `affected` follows calls only. In Nest, this hides most of the source files that a test imports and that `affected` still does not find.
- An import of a directory or of a package name, such as `import { create } from 'zustand'`. In Zustand, no stored call goes from a test into `src` before or after this change.
- The Go conversion that reaches a method (#623). The fix of #623 merges before the implementation of this change starts, because this change gives the defect more call sites.
- A limit on the rows of `callers`, `impact`, `affected` or `explore` (#619).
- The two name forms of #637, which that issue fixes for a named function and for a callback. It does not block this change.
- The tests that an annotation or an attribute marks (#612), the notes in the web UI (#614), the field `module` (#608), Go calls with several results (#588) and files with no package line (#586).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `graph-index`: new requirements for the caller of a call that no named function makes in TypeScript, TSX, JavaScript and Go, for the caller of a call in a function that a variable holds, for the names that a callback declares, for the assignments of a callback, and for the sync of these edges.
- `data-symbols`: the requirement "Ownership and initialization relationships" says which call an initializer gives to its variable.
- `graph-queries`: new requirements for the rows of a test file in `affected`, for the test files in the blast radius of `explore`, and for the note of TypeScript, TSX and JavaScript in `affected` and `explore`.

## Impact

- `internal/indexer/tsextract`, `internal/indexer/goextract`: the walk over the statements at the top level of a file, over the initializer of the blank variable, and over the function values of an initializer. It records calls and assignments. The rules of a call, of a name and of an assignment are the ones of a named function. Some of them change for a named function too, where today they give a wrong edge: the write of a loop header, of a Go select case and of a target with a type assertion, and a `var` of an inner block.
- `internal/indexer`: no change to the sync. Pass 2 gets one rule: a callback that replaces a method or an imported function takes no caller from it. A `calls` edge can have a file node as its source today, in Rust.
- `internal/query/expand.go`: the walk of `explore` takes a file after each other node and does not go on from it.
- `internal/query/testfile.go`: the text of the note for TypeScript, TSX and JavaScript, and the comment on Go.
- `internal/cli/affected.go`, `docs/CLI-REFERENCE.md`: the help of `affected`.
- `internal/mcp/resources/callers.md`, `internal/mcp/resources/impact.md`: a paragraph on a caller of the kind `file`.
- `internal/indexer/capability/matrix.go`, `docs/LANGUAGE-CAPABILITY-MATRIX.md`: the sentences on callbacks under "Test files".
- `internal/schema/extractor_revision_gen.go`: the revision of the indexer grows, so each store is rebuilt one time.
- `testdata` goldens and `corpora/observations.json`: the counts of `calls` and of `references` edges of the TypeScript, JavaScript and Go corpora change.
- The size and the time of an index. The prototype adds no node. It adds 7% of edges and 5% of store size in Nest, and 2% and 2% in holomush. Three index runs of Nest in each form took 4.3 to 5.8 seconds as today and 5.8 to 6.3 seconds with the change, on a machine with other load, so the difference is not clear.
- The length of the output. The longest list of `callers` of one function grows from 1,714 to 2,229 bytes in Nest and from 76,991 to 79,433 in holomush. The longest output of `affected` for one file grows from 216 to 3,222 bytes in Nest and from 113,326 to 121,134 in holomush. The output of `impact` is not measured.
- No new dependency, no new node kind and no new field of an output.
