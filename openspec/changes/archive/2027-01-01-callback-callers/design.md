# Design: a caller for a call that no named function makes

## Context

See proposal.md for the reason and the numbers, and explore.md for the facts (F), the choices (C) and the risks (R) that this design cites.

Pass 1 gives each call a `calls` reference from the node of the function or method that holds it. For the body of a named function, the extractor sets the names that `bodyEnv` builds and runs two walks: `collectCalls`, and `collectReferencesAndInstantiates`, which also records each assignment. Two more nodes are callers today:

- An initializer makes calls at the time it runs, and its variable or constant is the caller of each of them. `captureInitializer` in `internal/indexer/tsextract/data.go` and in `internal/indexer/goextract/goextract.go` reads those calls, and stops at each function value. One function value is an exception today: the method of an object literal in TypeScript and JavaScript, whose calls the variable already has (F43).
- In Rust, the file node is the caller of a call in a macro at the top level of a file (F2). Pass 2, the sync, `callers`, `callees`, `impact` and `affected` already handle a `calls` edge whose source is a file node.

The file node is also the source of a write today. `collectModuleWrites` in `internal/indexer/tsextract/data.go` walks each statement at the top level of a TypeScript file that is no import and no declaration, and records each assignment there as a write by the file. It stops at each function value.

Each other call outside a named function is dropped. `emitConstVarSpec` skips a Go declaration of the blank name, and the TypeScript extractor reads no call in a statement at the top level of a file (F1, F3).

Three things bind the design. A wrong edge is worse than a missing edge (K1). A sync gives the store of a new index (K2). The fix of #621 adds limits for deep syntax trees to the extractors, and this change goes on top of it (K6).

## Goals / Non-Goals

**Goals:**

- A call in the scope of the proposal that no function or method with a node holds gets at most one caller from this change, from the syntax alone: the variable whose initializer holds it, else the file.
- The rules for a call, for its receiver, for hidden names and for assignments are the ones that the body of a named function has. Where a rule of today gave a wrong edge in a callback, the change corrects it for both: the header of a loop, a Go select case, a target with a type assertion, and a `var` of an inner block (D5, D6).
- No change to the sync, to the store format, to the id of a node of today or to the shape of an output. Pass 2 has one new rule, for a callback that replaces a method or an imported function (D6).

**Non-Goals:**

- A node for a callback, and a row with the title of a test (C1).
- A limit on the rows of an output (C9, #619).
- A rule of this change for a Go conversion (C2, #623).
- A fix of the name rules of TypeScript and JavaScript (C10, #637).

## Decisions

### D1: The file node is the caller

A call that no function, method or variable owns gets the file node as its caller. The file node exists for each indexed file, so the edge depends on nothing in another file.

The other option was a node for each callback with a title, such as `it("runs")`. The prototype built it. It finds the same pairs of a caller file and a callee file as the file node does (F23). It adds 61% of nodes and 64% of store size in Nest (F7), and it needs an id that stays stable through a changed title, a repeated title and a title from a loop. No evidence shows an agent that runs one test from a row (A1). The operator chose the file (C1). A later change can add the node, because the file node stays correct beside it.

### D2: The statements that the TypeScript extractor reads

`collectModuleWrites` selects today each statement at the top level that is none of these: an import, an `export`, and a declaration of a variable, of a function, of a class, of an interface or of a type alias. This change keeps that one selection in one function, and adds the value of an export to it: the expression of `export default <expression>` and of `export = <expression>`. An exported declaration follows the rule of the same declaration with no `export`, so `export namespace` is read as `namespace` is. The walk of the assignments and the walk of the calls become one walk over each selected statement, so no second list of statement kinds exists.

The walk records each call and each assignment with the file node as the source (D6). It goes into each function value: an arrow function, a function expression, a generator function and a method of an object literal. It does not go into these:

- a function declaration, which has a node of its own and its own calls
- the body and the decorators of a class declaration, whose methods have nodes of their own. The heritage of the class is read, so `class K extends mix(Base) {}` in a callback gives a call of `mix`.
- a class expression. Its methods have no node today, because the extractor reads the methods of a class declaration only. So a call inside a class expression gets no caller, today and with this change (F48), and `## Not covered` lists it.

The same walk serves TypeScript, TSX and JavaScript, because one extractor reads all three.

The other option was a list of known test functions, such as `it`, `test` and `describe`. It misses each other tool and each plain call, and the names are not reserved, so a project can declare its own `it`. The prototype needed no such list: the key confirms 687 of 688 new edges in Nest and calls none wrong (F31).

### D3: The value of the Go blank variable

`emitConstVarSpec` skips a name `_` today. With this change, when the declaration has as many values as names, it walks the value at the position of the blank name. The walk records each call with the file node as the caller, and goes into each function literal, where it also records each assignment (D6).

A declaration of the blank name with another count, such as `var _, x = f()`, stays as today: each named variable gets each value, and the blank name gets nothing.

A line that asserts an interface, `var _ I = (*T)(nil)`, has a call expression in the syntax tree whose function is a type in parentheses. It names no function, so it gives no edge, as the same expression in a function body gives none today. An assertion with a type that is no pointer, `var _ I = (T)(nil)`, is a conversion, so the file gets an edge to the type `T`.

### D4: A function value in an initializer gives its calls to the variable

`captureInitializer` stops at a function value today. With this change it runs the walk of D6 for each outermost function value of the initializer, with the variable as the source. This holds for a variable that a TypeScript or JavaScript module declares with one name, and for a named variable of a Go package whose declaration has as many values as names (C4).

One function value has calls today, the method of an object literal in TypeScript and JavaScript: `export const o = { m() { f(); } }` gives `o` as the caller of `f` (F43). `captureInitializer` reads that method without the names of the method, and it goes on into a function or a class that the method declares. So today a parameter of the method does not hide an import of the same name, and a call in a function that the method declares has two callers (F47). With this change the walk of D6 reads that method as it reads each other function value of a module variable, and `captureInitializer` stops at it. Two results of today change, and the specs hold a scenario for each: the name hides the import, and the inner function is the only caller of its calls.

Four cases stay as today:

- A TypeScript constant whose value is a function, `const helper = () => { ... }`, is a function node, and keeps its own calls.
- A name of a destructuring pattern, `const { a } = make(() => f())`, takes one part of the value. `captureInitializer` gets `whole` as false for it and reads no function value.
- A field of a class. `emitField` calls `captureInitializer`, which keeps its walk of today for a field. An arrow function, a function expression and a generator function in the value stay unread, and the method of an object literal there keeps the field as its caller, with the two limits of F47. The prototype read a function value of a field with the field as the caller, but no repository of the three has such an edge, so nothing measures it (F37, C6).
- A Go declaration whose count of values differs from its count of names, such as `var a, b = f(func() { g() })`. Each name gets each value today, so a function literal there gives its calls two callers in the prototype (F48). The function literal stays unread, and the plain calls of the value stay as today (C11).

Today the requirement "Ownership and initialization relationships" of `data-symbols` says that only an initializer that invokes a callable creates a call edge. Its new text names the function value.

The other option was the file as the caller of these calls too. The variable is the more exact answer, and a row such as `updateCharacterProfileMaskablePaths (variable)` tells an agent what to read. In holomush, the key confirms all 33 such edges (F33).

### D5: The names that hide a function of the module

A call in the body of a named function is read with the names that `bodyEnv` builds: `internal/indexer/tsextract/typeenv.go` and `internal/indexer/goextract/gotypeenv.go`. A name of that environment hides a function, a variable and an import of the same name.

The walk of D6 sets such an environment while it records:

- For a statement at the top level of a TypeScript file, one environment from the whole statement, as the prototype builds it (F45). `bodyEnv` reads the parameters and the variables of each function value below, and the variables of each block and each loop. So a parameter of an inner callback, a constant of an outer callback and a variable of a loop around a callback each hide a name (F17, F45).
- For a function value of an initializer in TypeScript, and for a function literal in Go, one environment from the outermost function value. The part of an initializer outside a function value declares no name.

A `var` of an inner block or loop belongs to its function, and `bodyEnv` ended it with the block. The requirement promises a variable that a statement before the call declares, so `bodyEnv` now keeps such a `var` to the end of the function, with no known type after the block. This holds in a named function too, because both use `bodyEnv`.

No other rule for names comes with this change. So the two gaps of `bodyEnv` in TypeScript hold in a callback as they hold in a named function (F44). A name that a function declaration gives hides nothing. A variable hides a name only after the end of its declarator, so a call before the declaration and a call inside its own value still reach the import. The operator chose to leave both to #637, which does not block this change (C10). The requirement of this change promises a parameter, and a variable that a statement before the call declares.

### D6: One walk, built from `walkDescendants`

Each extractor gets one function for the walk. It takes the source node and a subtree, and it traverses only with `walkDescendants`, the walk with a stack of its own that both extractors have. It adds no traversal code. Its visitor does three things:

- It records a call with `recordCall`, the function that the body of a named function uses.
- It records an assignment as the body of a named function does. In TypeScript this is `captureAssignment`. In Go it is the case `assignment_statement` of `collectReferencesAndInstantiates`, which moves into a function that both walks call. The header of a loop that assigns to a name and declares none, such as `for (run of fakes)` and `for _, run = range l`, and a Go case `case run = <-c` are writes with no known value. They count in a named function too, because both walks use the same function. In TypeScript, the target of an assignment can have a type assertion or a non-null mark, as in `(run as any) = stub`, and the name inside it is the target.
- In Go, it records the field writes of a composite literal, such as `Config{Run: Stub}`, one time for each literal. Without them, a call through the field gets an edge to the function that the product code gives it. The value of a blank variable gets the same, because a table of a Ginkgo suite holds such literals outside a function literal.
- In TypeScript, it returns false at a function declaration, at the body and a decorator of a class declaration, and at a class expression, so the walk does not go below them.

The walk reads nothing else of a function value. A read of a variable and a `new` stay out of scope, except in the value of an assignment.

The assignments are part of the walk because of K1. When each recorded write of a variable gives one function, pass 2 resolves a call through that variable to that function, and in no other case. A callback that sets the variable, such as `beforeEach(() => { run = stub; })`, must count. Without it, the call `run()` in the next callback gets a definite edge to the first value (F46). An assignment at the top level of a TypeScript file is a write by the file today, so an assignment in a callback there gets the same source.

An assignment in a callback does not count for a method. Pass 2 keeps a call of a method as a call only when each recorded write of that method gives the method itself. A test often replaces a method of its own object, such as `moduleRef.addCustomProvider = sinon.spy()`. If that write counted, each caller of the method in the product code would lose its edge. In Nest, 9 such edges went away with the first form of this change. The requirement names a variable of the module or of the package, and a method is neither. The same holds for a function of another module, such as `api.get = jest.fn()` after `import * as api`. So pass 1 marks a write in a function value, and pass 2 keeps the edge of a marked write to a method, or through an import to a function, without its access role. One function of pass 2 holds the rule, because two places make these edges: one for the members of a type, and one for the members that it inherits. A write to a bare name counts, because a variable that holds an arrow function has the kind of a function. A write to a field counts, because a field can hold a function, and a call through it would get a wrong edge. A write that is not in a function value keeps the rule of today. Go needs no mark, because Go code cannot assign a method.

The value of an assignment is read as in a named function. So `service = new Service()` in a callback also gives the file an `instantiates` edge.

The Go stack of the process does not grow with the depth of the syntax tree, because `walkDescendants` keeps its items in a slice. The two limits of #621 hold for the walk. The parser refuses a tree with more levels than `parser.MaxTreeDepth` before an extractor sees it. Each new reference counts toward `nodeid.MaxSize`, because `recordCall` and `captureAssignment` use the allocator of the file. An environment of D5 counts only its types that are longer than `MaxRecordedTypeLen`, as today. One environment can now hold each function of a bundled file, so `TypeEnv` keeps the declarations of a name in order and finds the one in scope with a binary search. The time then grows with the size of the file, and not with its square. The prototype, which had no limit on the depth, indexed a file with 5000 callbacks, each inside the one before, in both languages (F43). Such a file is now over the limit, so the tests use as many callbacks as the limit lets through.

### D7: One change after pass 1

The new references are references of pass 1 with the file node or a variable node as their source: a `calls` reference for each call, and the write and read references of each assignment. Pass 2 resolves them as it resolves each other reference, except for the write to a method in D6. When a name that an unchanged file waits on appears or goes away, the sync reparses that file (F18), and the source node of the reference plays no part in that. The prototype gave the store of a new index after each of 15 edits (F40).

The record of the indexer revision grows through `task indexer:revision`, so the next sync or index rebuilds each store one time. A binary from before this change refuses the newer store, as the requirement "A sync refuses a store from a newer indexer" says.

No node id of today changes (N1, F4). The change adds a node in one case: in a Go declaration with a comment between its names, such as `var a, /* c */ b = 1, 2`, each name after the comment now has its node.

### D8: The queries show the rows that they show for Rust

`callers`, `callees` and `impact` need no change: `TestFileCallerRows` in `internal/query/file_caller_test.go` already holds the row of a file node for each language. `affected` takes a row as a test by the path of its file (F38), so the file node of `a.test.ts` is a test and the file node of `plain.ts` is not. This is what keeps a callback of product code out of the list (K4, R4). For Go, the walk of `affected` ends at a test file, as today.

The blast radius of `explore` names the test files among the direct callers of a symbol, by the same test of the path. So it names `a.test.ts` by its path, with no kind, and it never names `plain.ts` (F49). This part needs no change.

The walk that collects the symbols of `explore` has a limit of 200 nodes. A test file calls many symbols that have no other relation, so the new edges used that limit for the neighbors of the test files, and files of the product left the answer. The walk now takes a file after each other node, and it does not go on from a file. Of the 40 symbols with the most test files among their callers in Nest and holomush, 36 keep each product file in the answer. The other four lose 14 files in total. Nine of these belong to `WaitForEvent` in holomush, which is a helper of the tests.

The variable rows need no change either. Today a variable in a test file whose initializer makes a call is a row of `affected`.

### D9: The note and the documents

`callbackLimit` in `internal/query/testfile.go` gets a new text and a name that fits it:

`codegraph follows calls only, and not each call through an import of a directory or of a package name, so it can miss a test`

It names the two causes that hide most of the tests that stay unseen in Nest (F25, F26, F32). The note stays for TypeScript, TSX and JavaScript, because with this change the index still holds 577 of the 2,034 pairs of the key (C8). Go gets no note: the index holds 7,042 of 7,791 pairs (F34), and the limit that the help names today goes away. The notes of Ruby and PHP keep their texts.

These documents change with it. A read check in the tasks covers each one:

- The help of `affected` in `internal/cli/affected.go` loses the sentence on Ginkgo. `docs/CLI-REFERENCE.md` is generated from it with `task docs:cli`.
- The comment on Go in `internal/query/testfile.go`.
- "Test files" in `docs/LANGUAGE-CAPABILITY-MATRIX.md`: the sentence on callbacks names Ruby, PHP, Kotest and Catch2 only, and a new sentence says what TypeScript, JavaScript and Go do. `internal/indexer/capability/matrix.go` gets a gap line for TypeScript and JavaScript on the members of a class and on the class expression, which stay unread, as the Rust entry has one for macros.
- `internal/mcp/resources/callers.md` and `internal/mcp/resources/impact.md` get a paragraph that says what a caller of the kind `file` is.

### D10: The order of the work

The fix of #623 merges before the implementation starts (C2). GitHub records #623 as a blocker of #613, and the apply guidance of the project starts no change whose issue an open issue blocks. The implementation starts from a `main` that holds the fix of #621. #637 does not block this change (C10).

### D11: No limit on rows

The change adds no limit (C9). `affected` gets one row for a test file, and a node for each callback gives one row for each test (F8, F19). The blast radius of `explore` names the test files among the direct callers of a symbol: its longest list grows from 226 to 246 files in holomush and from 1 to 7 in Nest (F42). #619 covers that list. The length of the output of `impact` is not measured, and the implementation pull request gives it.

### D12: Four rules that the prototype does not hold

The numbers of the proposal come from the prototype. The plan review found four rules where the plan must differ from it (C11):

- The prototype records no assignment in a callback (F46). The plan records each one (D6), so a call through a variable that a callback sets loses the edge that the prototype gave it.
- The prototype leaves the method of an object literal of a module variable to `captureInitializer` (F47). The plan reads it with the walk of D6 (D4).
- The prototype reads a function literal of a Go declaration with unequal counts for each name (F48). The plan leaves it unread (D4).
- The prototype reads a function value of a class field (F37). The plan does not (D4).

Each rule can only take an edge away, or change its source to the more exact node. So the counts of the proposal are an upper limit for the first and the third rule. The implementation pull request gives the counts again.

## Risks / Trade-offs

- [The new edges carry the Go conversion of #623 to more call sites: 10 of 2,241 new edges in holomush (F33)] → D10. The implementation starts after the fix.
- [A name that a callback declares gets an edge to a function of the module (K1)] → D5 uses the environment of a named function. The tests of the requirement hold a case for each form, and each case that expects no edge has a call beside it that expects one. Two forms still give a wrong edge, in a callback as in a named function today (F44). The key of Nest found no such edge among 688 (F31), and #637 holds the fix.
- [A call through a variable that a callback sets gets an edge to its first value (K1)] → D6 records the assignments of a callback. The requirement holds a case with the assignment and a case without it.
- [The output of `callers`, `impact`, `affected` and `explore` grows] → The proposal gives the numbers for `callers` and `affected`. The longest list of `callers` grows by 30% in Nest and by 3% in holomush (F36). #619 covers the list of test files in `explore`. The output of `impact` is not measured yet (D11).
- [The index time grows] → The prototype shows no clear difference on Nest (F41). The implementation pull request gives the times of a full index of Nest and of holomush before and after.
- [The recorded counts of the goldens, of the corpora and of the semantic evaluation change] → The tasks run each suite and read each difference. A new edge has a file or a variable as its source: a `calls` edge, or a `references` or an `instantiates` edge for a variable that a new call goes through or for a name in an assignment. An edge of today goes away in three cases only. The first is a call through a variable that a callback sets (D6). The second is a call in the method of an object literal that names a parameter or a variable of the method, or that a function with a node holds (D4). The third is a write at the top level to a name that a block there declares, which the environment of D5 now reads as that local.
- [The numbers come from a prototype that differs from the plan in four rules] → D12.
- [A row names the test file and not the test] → Accepted with C1 and A1.
- [The index holds an edge from a file that only loads code, such as a script that calls `main()`] → Intended (C3). `affected` lists it only for a path that is a test path.

## Migration Plan

The new revision of the indexer makes each store rebuild at the next sync or index. Nothing else migrates. To go back, install the older binary and run `codegraph index`, because the older binary refuses the newer store.

## Requirement map

| Requirement | Decision |
|---|---|
| A call at the top level of a TypeScript or JavaScript file has the file as its caller | D1, D2, D6 |
| A call in the value of a Go blank variable has the file as its caller | D1, D3, D6 |
| A call in a function that a variable holds has the variable as its caller | D4, D6 |
| A name that a callback declares hides a function of the module | D5 |
| An assignment in a callback counts for a call through its variable | D6 |
| A TypeScript, JavaScript or Go file that is a caller has the row of a file | D8 |
| A sync keeps the calls of a file and of a variable equal to a fresh index | D7 |
| Ownership and initialization relationships | D4 |
| Affected lists a test file whose calls no named function makes | D8 |
| Explore names a test file whose calls no named function makes | D8 |
| The note of TypeScript and JavaScript names the limits that remain | D9 |

## Reuse

- The walk for TypeScript, `internal/indexer/tsextract/filecalls.go` (new), traverses with `walkDescendants` of `internal/indexer/tsextract/tsextract.go`. It records with `recordCall` of `internal/indexer/tsextract/tsextract.go` and with `captureAssignment` of `internal/indexer/tsextract/data.go`, and builds its names with `bodyEnv` of `internal/indexer/tsextract/typeenv.go`.
- The selection of the statements at the top level is the one of `collectModuleWrites` in `internal/indexer/tsextract/data.go`. That function and the walk of D2 use one selection.
- The walk for Go, `internal/indexer/goextract/filecalls.go` (new), traverses with `walkDescendants` of `internal/indexer/goextract/goextract.go`. It records with `recordCall` and with the assignment case of `collectReferencesAndInstantiates` in `internal/indexer/goextract/goextract.go`, and builds its names with `bodyEnv` of `internal/indexer/goextract/gotypeenv.go`.
- The file node as a caller follows the Rust extractor, `internal/indexer/mainstream/rustextract/macroargs.go`.
- The extraction tests, `internal/indexer/filecalls_test.go` (new), use `indexTree` of `internal/indexer/cinclude_test.go` and `edgesByName` of `internal/indexer/rustimports_test.go`.
- The sync tests, `internal/indexer/sync_filecalls_test.go` (new), use `runSyncCases` of `internal/indexer/sync_cinclude_test.go` for a scenario with one sync. It compares the store with a fresh index through `requireSyncEqualsRun` of `internal/indexer/sync_test.go`. A scenario with two syncs follows the loop over `[][]syncStep` of `internal/indexer/sync_overload_test.go`, which runs a sync after each step.
- The tests of the rows and of the note extend `internal/query/testfile_test.go` and `internal/cli/query_cli_test.go`.

## Invariants

- I1: A call that no function or method with a node holds gets at most one `calls` reference from this change, and its caller is the variable whose initializer holds it, else the file. A call that a function or a method with a node holds gets no reference from this change. Enforced: `internal/indexer/tsextract/filecalls.go` (new), `internal/indexer/goextract/filecalls.go` (new). Test: `TestTopLevelCalls` and `TestVariableFunctionCalls`, whose cases name every `calls` edge of their tree.
- I2: A call with the file or a variable as its caller that names a parameter of a function value around it, or a variable that a function value, a block or a loop around it declares before the call, gets no edge to a declaration of the module or of the package. Enforced: `internal/indexer/tsextract/filecalls.go` (new), `internal/indexer/goextract/filecalls.go` (new). Test: `TestCallbackNames`.
- I3: The store after a sync equals the store of a fresh index. Enforced: `internal/indexer/sync.go`. Test: `TestFileCallSyncEquivalence`.
- I4: The walk ends for each input and holds no recursion: it traverses only with `walkDescendants`. Enforced: `internal/indexer/tsextract/filecalls.go` (new), `internal/indexer/goextract/filecalls.go` (new). Test: `TestFileCallWalkKeepsAFlatStack` in each of the two extractor packages. It lowers the limit of the Go stack with `debug.SetMaxStack`, calls the walk on the tree of a file with nested callbacks, and puts the limit back.
- I5: `affected` lists a file node only for a file whose path is a test path. Enforced: `internal/query/traverse.go`. Test: `TestAffectedListsCallbackTests`.
- I6: When a function value with the file or a variable as its caller assigns a second function to a variable, a call through that variable gets no `calls` edge to one function. Enforced: `internal/indexer/tsextract/filecalls.go` (new), `internal/indexer/goextract/filecalls.go` (new). Test: `TestCallbackAssignments` and `TestAssignmentsThroughATypeAssertion`.

## Not covered

- A call in a member of a class that no named function makes. A static block and the arguments of a decorator are not read. In the value of a field, an arrow function, a function expression and a generator function are not read, which the spec states. The method of an object literal in the value of a field keeps the field as its caller, as today, without the names of the method (F47). No repository of the prototype measures these (C6).
- A class expression, with or without a name, such as `export default class { m() { f(); } }` or `const K = class Fake { m() { f(); } }` in a callback. Its methods have no node today, and the walk does not go into a class, so a call there has no caller (F48).
- A function that a TypeScript callback declares, and a variable that it declares after the call. Neither hides an import of the same name, so the call gets a wrong edge, as in a named function today (F44, #637).
- A name of a destructuring pattern at the top level, `const { a } = make(() => f())`. The function value is not read (D4).
- A Go declaration whose count of values differs from its count of names. The blank name gets nothing (D3), and a function literal of the value is not read for a named variable (D4).
- A statement at the top level that is an `enum` or a `namespace`. The walk of D2 reads it as each other statement, and the prototype gives the file as the caller, but no scenario holds it.
- A rule of this change for a Go conversion (C2). Since the fix of #623, a conversion such as `pkg.T(x)` has a `calls` edge to the type, as in a named function. Here the edge has the file or the variable as its source.
- A Go test file that reaches a function only through a helper, in the same test file or in another one. The walk of `affected` ends at the first symbol of a Go test file, as today, so the list holds the helper and no row for the file that calls it (D8, #653). The depth of the walk also limits the list, as today.
- A use of a class or a function that is no call, and an import of a directory or of a package name. The note of D9 names them. The walk records no read of a variable and no `new` in a callback.
- A call that gets no edge in the body of a named function, such as a method call on a value of unknown type. It gets none in a callback either.
- An assignment in a function value inside a named function, such as `function setup() { beforeEach(() => { run = stub; }); }`, and a Go variable that code sets through its address, such as `swap(&run, Stub)`. Neither is recorded today, so a call through the variable keeps its edge to the first value, in a callback as in a named function (#654).
- The title of a test in a row, and a limit on the rows of an output.
- Each language other than TypeScript, TSX, JavaScript and Go.
