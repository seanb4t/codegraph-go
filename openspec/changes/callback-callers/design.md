# Design: a caller for a call that no named function makes

## Context

See proposal.md for the reason and the numbers, and explore.md for the facts (F), the choices (C) and the risks (R) that this design cites.

Pass 1 gives each call a `calls` reference from the node of the function or method that holds it. Two more nodes are callers today:

- A variable or a constant is the caller of each call that its initializer makes when it runs. `captureInitializer` in `internal/indexer/tsextract/data.go` and in `internal/indexer/goextract/goextract.go` reads those calls, and stops at each function value. One function value is an exception today: the method of an object literal in TypeScript and JavaScript, whose calls the variable already has (F43).
- In Rust, the file node is the caller of a call in a macro at the top level of a file (F2). Pass 2, the sync, `callers`, `callees`, `impact` and `affected` already handle a `calls` edge whose source is a file node.

Each other call outside a named function is dropped. `emitConstVarSpec` skips a Go declaration of the blank name, and the TypeScript extractor reads no statement at the top level of a file except declarations and imports (F1, F3).

Three things bind the design. A wrong edge is worse than a missing edge (K1). A sync gives the store of a new index (K2). The fix of #621 adds limits for deep syntax trees to the extractors, and this change goes on top of it (K6).

## Goals / Non-Goals

**Goals:**

- Each call in the scope of the proposal gets exactly one caller, from the syntax alone: the function or method around it that has a node, else the variable whose initializer holds it, else the file.
- The call walk, the rules for the receiver and the rules for hidden names are the ones that the body of a named function has today.
- No change to pass 2, to the sync, to the store format, to a node id or to the shape of an output.

**Non-Goals:**

- A node for a callback, and a row with the title of a test (C1).
- A limit on the rows of an output (C9, #619).
- A rule of this change for a Go conversion (C2, #623).

## Decisions

### D1: The file node is the caller

A call that no function, method or variable owns gets the file node as its caller. The file node exists for each indexed file, so the edge depends on nothing in another file.

The other option was a node for each callback with a title, such as `it("runs")`. The prototype built it. It finds the same pairs of a caller file and a callee file as the file node does (F23). It adds 61% of nodes and 64% of store size in Nest (F7), and it needs an id that stays stable when a title changes, repeats or comes from a loop. No evidence shows an agent that runs one test from a row (A1). The operator chose the file (C1). A later change can add the node, because the file node stays correct beside it.

### D2: The statements that the TypeScript extractor reads

After the declarations of a file, the extractor walks each statement at the top level that is none of these: an import, a declaration of a variable, of a function, of a class, of an interface or of a type alias, and an `export` of one of them. For `export default <expression>`, it walks the expression.

The walk records each call it meets with the file node as the caller. It goes into each function value: an arrow function, a function expression, a generator function and a method of an object literal. It does not go into these, which keep what they have today:

- a function declaration, which has a node of its own and its own calls
- a class declaration and a class expression, whose methods have nodes

The same walk serves TypeScript, TSX and JavaScript, because one extractor reads all three.

The other option was a list of known test functions, such as `it`, `test` and `describe`. It would miss each other tool and each plain call, and the names are not reserved, so a project can declare its own `it`. The prototype needed no such list: the key confirms 687 of 688 new edges in Nest and calls none wrong (F31).

### D3: The value of the Go blank variable

`emitConstVarSpec` skips a name `_` today. With this change, when the declaration has as many values as names, it walks the value at the position of the blank name. The walk records each call with the file node as the caller, and goes into each function literal.

A declaration with another count, such as `var _, x = f()`, stays as today: each named variable gets each value, and the blank name gets nothing.

An interface check, `var _ I = (*T)(nil)`, has a call expression in the syntax tree whose function is a type in parentheses. It names no function, so it gives no edge, as the same expression in a function body gives none today.

### D4: A function value in an initializer gives its calls to the variable

`captureInitializer` stops at a function value today. With this change it goes on into the function value, and records each call there with the variable as the caller. This holds for a variable that a TypeScript or JavaScript module declares with one name, and for a named variable of a Go package (C4).

This follows what the extractor does today for the method of an object literal: `export const o = { m() { f(); } }` already gives `o` as the caller of `f` (F43). An arrow function in the same object gives nothing today, which is the gap that D4 closes.

Three cases stay as today:

- A TypeScript constant whose value is a function, `const helper = () => { ... }`, is a function node, and keeps its own calls.
- A name of a destructuring pattern, `const { a } = make(() => f())`, takes one part of the value. `captureInitializer` gets `whole` as false for it and reads no function value.
- A field of a class. The prototype read its function value with the field as the caller, but no repository of the three has such an edge, so nothing measures it (F37, C6). The extractor calls the new walk for a variable of the module only.

The requirement "Ownership and initialization relationships" of `data-symbols` says today that an initializer creates a call edge only when it invokes a callable. Its new text names the function value.

The other option was the file as the caller of these calls too. The variable is the more exact answer, and a row such as `updateCharacterProfileMaskablePaths (variable)` tells an agent what to read. In holomush, the key confirms all 33 such edges (F33).

### D5: The names that a function value declares

A call in the body of a named function is read with an environment of the names that the body declares, which `bodyEnv` builds: `internal/indexer/tsextract/typeenv.go` and `internal/indexer/goextract/gotypeenv.go`. A name of that environment hides a function, a variable and an import of the same name.

The walks of D2, D3 and D4 build the same environment for the outermost function value that they enter, and set it while they record a call below it. `bodyEnv` already reads the parameters and the locals of each function value inside a body, because the body of a named function can hold them too. So a parameter of an inner callback and a local of an outer callback hide a name as they do in a named function (F17). For a statement with no function value, the TypeScript walk builds the environment of the statement itself, so a name of a block at the top level hides a name too.

No new rule for names comes with this change. A call that resolves in the body of a named function resolves the same way in a callback, and a call that gets no edge there gets none here.

### D6: One walk with a stack of its own

Each extractor gets one walk for D2 to D4. It keeps a stack of its own, as `walkDescendants` does in both extractors, and each item of the stack holds the caller and the environment for its subtree. The Go stack of the process does not grow with the depth of the syntax tree. The walk adds no node, no name and no text that grows with the input, so the limits of #621 for long names do not apply to it. The prototype indexes a file with 5000 callbacks, each inside the one before, in both languages (F43).

The walk records a call with `recordCall`, the function that the body of a named function uses. It adds no second way to read a call.

### D7: No change after pass 1

The new references are `calls` references of pass 1 with the file node or a variable node as their source. Pass 2 resolves them as each other call. The sync reparses a file that did not change when a name that it waits on appears or goes away (F18), and the source node of the reference plays no part in that. The prototype gave the store of a new index after each of 15 edits (F40).

The record of the indexer revision grows through `task indexer:revision`, so the next sync or index rebuilds each store one time. A binary from before this change refuses the newer store, as the requirement "A sync refuses a store from a newer indexer" says.

No node id changes, because the change adds no node and no key (N1, F4).

### D8: The queries show the rows that they show for Rust

`callers`, `callees` and `impact` need no change: `TestFileCallerRows` in `internal/query/file_caller_test.go` already holds the row of a file node for each language. `affected` takes a row as a test by the path of its file (F38), so the file node of `a.test.ts` is a test and the file node of `plain.ts` is not. This is what keeps a callback of product code out of the list (K4, R4). For Go, the walk of `affected` ends at a test file, as today.

The variable rows need no change either. A variable in a test file is a row of `affected` today, when its initializer makes a call.

### D9: The note and the documents

`callbackLimit` in `internal/query/testfile.go` gets a new text and a name that fits it:

`codegraph follows calls only, and not each call through an import of a directory or of a package name, so it can miss a test`

It names the two causes that hide most of the tests that stay unseen in Nest (F25, F26, F32). The note stays for TypeScript, TSX and JavaScript, because with this change the index still holds 577 of the 2,034 pairs of the key (C8). Go gets no note: the index holds 7,042 of 7,791 pairs (F34), and the limit that the help names today goes away. The notes of Ruby and PHP keep their texts.

These documents change with it. A read check in the tasks covers each one:

- The help of `affected` in `internal/cli/affected.go` loses the sentence on Ginkgo. `docs/CLI-REFERENCE.md` is generated from it with `task docs:cli`.
- The comment on Go in `internal/query/testfile.go`.
- "Test files" in `docs/LANGUAGE-CAPABILITY-MATRIX.md`: the sentence on callbacks names Ruby, PHP, Kotest and Catch2 only, and a new sentence says what TypeScript, JavaScript and Go do. `internal/indexer/capability/matrix.go` gets a gap line for TypeScript and JavaScript on the members of a class that stay unread, as the Rust entry has one for macros.
- `internal/mcp/resources/callers.md` and `internal/mcp/resources/impact.md` get a paragraph that says what a caller of the kind `file` is.

### D10: The order of the work

The fix of #623 merges before the implementation starts (C2). GitHub records #623 as a blocker of #613, and the apply guidance of the project starts no change whose issue an open issue blocks. The implementation starts from a `main` that holds the fix of #621.

### D11: No limit on rows

The change adds no limit (C9). `affected` gets one row for a test file, where a node for each callback would give one row for each test (F8, F19). The blast radius of `explore` names the test files among the direct callers of a symbol: its longest list grows from 226 to 246 files in holomush and from 1 to 7 in Nest (F42). #619 covers that list.

## Risks / Trade-offs

- [The new edges carry the Go conversion of #623 to more call sites: 10 of 2,241 new edges in holomush (F33)] → D10. The implementation starts after the fix.
- [A name that a callback declares gets an edge to a function of the module (K1)] → D5 uses the environment of a named function. The tests of the requirement hold a case for each form, and each case that expects no edge has a call beside it that expects one.
- [The output of `callers`, `impact`, `affected` and `explore` grows] → The proposal gives the numbers. The longest list of `callers` grows by 30% in Nest and by 3% in holomush (F36). #619 covers the list of test files in `explore`.
- [The index time grows] → The prototype shows no clear difference on Nest (F41). The implementation pull request gives the times of a full index of Nest and of holomush before and after.
- [The recorded counts of the goldens, of the corpora and of the semantic evaluation change] → The tasks run each suite and read each difference: a new `calls` edge has a file or a variable as its source, and no edge of today goes away (F10, F16).
- [A row names the test file and not the test] → Accepted with C1 and A1.
- [The index holds an edge from a file that only loads code, such as a script that calls `main()`] → Intended (C3). `affected` lists it only when its path is a test path.

## Migration Plan

The new revision of the indexer makes each store rebuild at the next sync or index. Nothing else migrates. To go back, install the older binary and run `codegraph index`, because the older binary refuses the newer store.

## Requirement map

| Requirement | Decision |
|---|---|
| A call at the top level of a TypeScript or JavaScript file has the file as its caller | D1, D2, D6 |
| A call in the value of a Go blank variable has the file as its caller | D1, D3, D6 |
| A call in a function that a variable holds has the variable as its caller | D4, D6 |
| A name that a callback declares hides a function of the module | D5 |
| A TypeScript, JavaScript or Go file that is a caller has the row of a file | D8 |
| A sync keeps the calls of a file and of a variable equal to a fresh index | D7 |
| Ownership and initialization relationships | D4 |
| Affected lists a test file whose calls no named function makes | D8 |
| The note of TypeScript and JavaScript names the limits that remain | D9 |

## Reuse

- The walk of D2 and D4 for TypeScript, `internal/indexer/tsextract/filecalls.go` (new), follows `captureInitializer` in `internal/indexer/tsextract/data.go` and the stack of `walkDescendants` in `internal/indexer/tsextract/tsextract.go`. It records with `recordCall` of `internal/indexer/tsextract/tsextract.go` and builds its environment with `bodyEnv` of `internal/indexer/tsextract/typeenv.go`.
- The walk of D3 and D4 for Go, `internal/indexer/goextract/filecalls.go` (new), follows `captureInitializer` and `walkDescendants` in `internal/indexer/goextract/goextract.go`, and builds its environment with `bodyEnv` of `internal/indexer/goextract/gotypeenv.go`.
- The file node as a caller follows the Rust extractor, `internal/indexer/mainstream/rustextract/macroargs.go`.
- The extraction tests, `internal/indexer/filecalls_test.go` (new), use `indexTree` of `internal/indexer/cinclude_test.go` and `edgesByName` of `internal/indexer/rustimports_test.go`.
- The sync tests, `internal/indexer/sync_filecalls_test.go` (new), use `runSyncCases` of `internal/indexer/sync_cinclude_test.go`, which compares the store with a fresh index through `requireSyncEqualsRun` of `internal/indexer/sync_test.go`.
- The tests of the rows and of the note extend `internal/query/testfile_test.go` and `internal/cli/query_cli_test.go`.

## Invariants

- I1: One call site gives at most one `calls` reference, and its caller is the function or method around it that has a node, else the variable whose initializer holds it, else the file. Enforced: `internal/indexer/tsextract/filecalls.go` (new), `internal/indexer/goextract/filecalls.go` (new). Test: `TestTopLevelCalls` and `TestVariableFunctionCalls`, whose cases name every `calls` edge of their tree.
- I2: A call in a function value that names a parameter or a local of that function value, or of one around it, gets no edge to a declaration of the module or of the package. Enforced: `internal/indexer/tsextract/filecalls.go` (new), `internal/indexer/goextract/filecalls.go` (new). Test: `TestCallbackNames`.
- I3: The store after a sync equals the store of a fresh index. Enforced: `internal/indexer/sync.go`. Test: `TestFileCallSyncEquivalence`.
- I4: The walk ends for each input, and the Go stack of the process does not grow with the depth of the syntax tree. Enforced: `internal/indexer/tsextract/filecalls.go` (new), `internal/indexer/goextract/filecalls.go` (new). Test: the case of `TestTopLevelCalls` with 2000 callbacks, each inside the one before, in TypeScript and in Go.
- I5: `affected` lists a file node only for a file whose path is a test path. Enforced: `internal/query/traverse.go`. Test: `TestAffectedListsCallbackTests`.

## Not covered

- A call in a member of a class that no named function makes: a static block and the arguments of a decorator are not read. A function in the value of a field gets no edge, which the spec states. No repository of the prototype measures these (C6).
- A class with no name, such as `export default class { m() { f(); } }`. Its methods have no node today, and the walk does not go into a class.
- A name of a destructuring pattern at the top level, `const { a } = make(() => f())`. The function value is not read (D4).
- A Go declaration of the blank name whose count of values differs from its count of names (D3).
- A statement at the top level that is an `enum` or a `namespace`. The walk of D2 reads it as each other statement, and the prototype gives the file as the caller, but no scenario holds it.
- A Go conversion that the index reads as a call of a method (#623). After the fix of #623 it gives no edge here either.
- A use of a class or a function that is no call, and an import of a directory or of a package name. The note of D9 names them.
- A call that gets no edge in the body of a named function, such as a method call on a value of unknown type. It gets none in a callback either.
- The title of a test in a row, and a limit on the rows of an output.
- Each language other than TypeScript, TSX, JavaScript and Go.
