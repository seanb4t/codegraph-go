---
verdict: approve
phase: plan
reviewed_at: 2026-12-30T19:00:28+00:00
head: d9a1e380998e180b28b454f444294cafd610bc1b
round: 2
next_id: 19
lenses:
  spec-lint: ok
  plan-approach: ok
  plan-fit: ok
  plan-edges: ok
  verify: not-applicable
  second-opinion: not-applicable
---
# Review

## Questions

None.

## Intent

| item | source | requirements |
|---|---|---|
| The index records a caller for a call in a top-level callback, such as the body of `it()` | goal | A call at the top level of a TypeScript or JavaScript file has the file as its caller; A call in the value of a Go blank variable has the file as its caller |
| `affected` tells an agent which tests to run after a change, also for tests in callbacks without a name | goal | Affected lists a test file whose calls no named function makes |
| Which node is the caller, what a row of `callers` and of `affected` looks like, and whether it names the test | goal | A call at the top level of a TypeScript or JavaScript file has the file as its caller; A TypeScript, JavaScript or Go file that is a caller has the row of a file; Affected lists a test file whose calls no named function makes |
| Whether a plain call at the top level of a file gets the same caller, such as `main();` in a script, a decorator or the value of a variable | goal | A call at the top level of a TypeScript or JavaScript file has the file as its caller; A call in a function that a variable holds has the variable as its caller; Ownership and initialization relationships |
| Which languages come first, and a correct note for each | goal | A call at the top level of a TypeScript or JavaScript file has the file as its caller; A call in the value of a Go blank variable has the file as its caller; The note of TypeScript and JavaScript names the limits that remain |
| How the output of `impact` and the blast radius of `explore` stays short | goal | A TypeScript, JavaScript or Go file that is a caller has the row of a file; Affected lists a test file whose calls no named function makes |
| `affected` must not present a callback in product code as a test | goal | Affected lists a test file whose calls no named function makes |
| An incremental sync must give the same store as a new index | goal | A sync keeps the calls of a file and of a variable equal to a fresh index |
| The notes of #611, the matrix and the text of the MCP resources change with this | goal | The note of TypeScript and JavaScript names the limits that remain; task 5.2; task 5.3 |
| A wrong edge is worse than a missing edge | goal | A name that a callback declares hides a function of the module |
| In TypeScript, TSX and JavaScript, a call in a statement at the top level of a file gets the node of the file as its caller. This holds for a call in a callback there, at each depth, and for a plain call, such as `bootstrap();`. | what-changes | A call at the top level of a TypeScript or JavaScript file has the file as its caller |
| In Go, a call in the initializer of the blank variable gets the node of the file as its caller, such as the calls in `var _ = Describe("a", func() { ... })`. The index drops that initializer today. | what-changes | A call in the value of a Go blank variable has the file as its caller |
| In these languages, a call in a function that a variable of the module or of the package holds gets the variable as its caller. | what-changes | A call in a function that a variable holds has the variable as its caller; Ownership and initialization relationships |
| A function with a node of its own keeps its calls. This holds for a function declaration inside a callback too. | what-changes | A call at the top level of a TypeScript or JavaScript file has the file as its caller; A call in the value of a Go blank variable has the file as its caller; A call in a function that a variable holds has the variable as its caller |
| A name that a callback, one of its parameters or a callback around it declares hides a function of the module with the same name, as it does in the body of a named function. Such a call gets no edge to the function of the module. | what-changes | A name that a callback declares hides a function of the module |
| `callers`, `callees`, `impact`, `affected` and `explore` show the file with the kind `file` and its path as its name. No output gets a new field. | what-changes | A TypeScript, JavaScript or Go file that is a caller has the row of a file; Affected lists a test file whose calls no named function makes |
| `affected` lists a test file whose tests are callbacks. A file is a test file by its path, as today, so a callback in a product file gives no test. | what-changes | Affected lists a test file whose calls no named function makes |
| The note of `affected` and `explore` for TypeScript, TSX and JavaScript gets a new text. It names the limits that remain. | what-changes | The note of TypeScript and JavaScript names the limits that remain |
| The help of `affected`, the capability matrix and the texts of the MCP resources for `callers` and `impact` no longer say that a Ginkgo test or a test in a callback of TypeScript or JavaScript is not listed. They describe a caller of the kind `file`. | what-changes | task 5.1; task 5.2; task 5.3 |
| The revision of the indexer grows, so each store is rebuilt one time. | what-changes | A sync keeps the calls of a file and of a variable equal to a fresh index |

## Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | 07ba68781b0354f6ce08bdec819b2975835f93b6 | 607274bdd368e0355c95d6713960e4bdf257e10ba899bf8fb1a9477be381a98e | 4dcde053d872 | changes-requested | 18 | 0 | 0 | 0 |  |
| 2 | plan | check | d9a1e380998e180b28b454f444294cafd610bc1b | a52c7e479a7b923be5572a407d9691da5ebe566587f8ea6a0bf1f363febedd2b | f10cb9968e3f | approve | 0 | 0 | 0 | 0 |  |

## Judge

judge: 0 questions, 0.000 USD

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.

## Verification runs

None.

## Dropped

None.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 1 | blocker | deviates-design | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: A name that a callback declares hides a function of the module"],"Such a call SHALL get no edge to a function of the module or of the package with the same name."] | fixed | d9a1e380998e180b28b454f444294cafd610bc1b | 1 |  | scope? in-change 0.95 | pap-1: D5 does not hide each local of a TypeScript callback. bodyEnv declares no name of a function that the callback declares, and it declares a const or let only from the end of its declarator. With `import { run } from "./a"`, the call in `it("x", () => { function run() {} run(); })` gets the import alias and an edge to `run` of a.ts. A callback that stands before `const run = ...` in the same describe, and a recursive call inside that declarator, reach the imported function too. The requirement forbids each of these edges.; ped-1: A function that a TypeScript callback declares, and a constant that it declares after a closure that calls it, do not hide an import of the same name, so the file gets a wrong edge. Inputs, with `run` imported from ./a: `it("x", () => { function run() {} run(); });` and `describe("a", () => { beforeEach(() => { run(); }); const run = () => {}; });`. bodyEnv records no name of a function declaration, and a constant only from the end of its declarator. The bare-call branch of recordCall reads only that environment, so pass 2 takes the import. |
| R-2 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: A call in a function that a variable holds has the variable as its caller"],"The indexer SHALL record no such edge for a field of a class."] | fixed | d9a1e380998e180b28b454f444294cafd610bc1b | 1 |  | severity? should-fix 0.62 | pap-2: The requirement says that a field of a class gets no edge for a call in a function value of its initializer, but D4 keeps the field as it is today, and today it gets one. emitField calls captureInitializer, whose walk stops at arrow functions, function expressions, generators and classes, and not at the method of an object literal. So `class S { o = { m() { f(); } } }` gives the field `o` as the caller of `f`, before and after the change.; ped-5: The requirement says that a field of a class never gets a call in a function value, and task 2.2 keeps the call for a field as today. Today emitField calls captureInitializer, which goes into the method of an object literal. So `class S { h = { m() { run(); } }; }` gives the field `S.h` as a caller of `run`, against the requirement. The planned case holds only an arrow function. |
| R-3 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"`callers`, `callees`, `impact`, `affected` and `explore` show the file with the kind `file` and its path as its name."] | fixed | d9a1e380998e180b28b454f444294cafd610bc1b | 1 |  | severity? should-fix 0.65 | The proposal promises that `explore` shows the file with the kind `file` and its path as its name. No requirement says what `explore` shows for a caller that is a file, and D8 names only the other four commands. The blast radius of `explore` prints the path of a calling test file and no kind, and no decision changes that. |
| R-4 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D6: One walk with a stack of its own"],"The walk records a call with `recordCall`, the function that the body of a named function uses."] | fixed | d9a1e380998e180b28b454f444294cafd610bc1b | 1 |  |  | The walk records the calls of a callback and not its assignments, which a named function records too. Pass 2 resolves a call through a variable to the one function that all recorded writes give. For `let run = real; beforeEach(() => { run = stub; }); it("x", () => { run(); });`, only `real` is recorded, so the new call gets a definite edge from the file to `real`. A Ginkgo `BeforeEach` that sets a package variable has the same result. This departs from the rule that a wrong edge is worse than a missing one, and the design gives no reason. |
| R-5 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D5: The names that a function value declares"],"For a statement with no function value, the TypeScript walk builds the environment of the statement itself"] | fixed | d9a1e380998e180b28b454f444294cafd610bc1b | 1 |  |  | D5 builds the environment of the statement only when the statement holds no function value. A top-level statement with both a block name and a callback, such as `for (const run of impls) { it("x", () => { run(); }); }`, gets the environment of the callback alone. The loop variable is not in it, so `run()` reaches an imported or module function `run`. A call beside the callback in that statement has no environment at all. This is the wrong edge that the ask ranks below a missing one, and the design gives no reason for the split. |
| R-6 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D2: The statements that the TypeScript extractor reads"],"a class declaration and a class expression, whose methods have nodes"] | fixed | d9a1e380998e180b28b454f444294cafd610bc1b | 1 |  |  | pap-6: D2 leaves out a class expression because its methods have nodes. They have none: collectMethods and collectTypes read only `class_declaration` and `abstract_class_declaration`. So a call in a method of `jest.mock("./b", () => ({ B: class Fake { m() { f(); } } }))` has no caller, while the requirement gives it the file, because no function with a node holds it. `Not covered` lists only a class with no name.; ped-10: A class expression with a name in a callback, such as `it("x", () => { const K = class Fake { m() { run(); } }; });`, gives no caller for `run`. D2 says that the methods of a class expression have nodes, and the extractor emits methods of class declarations only. `## Not covered` lists only a class with no name. |
| R-7 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["tasks.md","6. Integration"],"Only the `calls` counts of corpora with TypeScript, JavaScript or Go files change, and none goes down."] | fixed | d9a1e380998e180b28b454f444294cafd610bc1b | 1 |  |  | Tasks 6.1 and 6.3 say that only `calls` edges are new. Pass 2 also writes a `references` edge for each variable or field that the receiver of a call reads, and for each call through a data symbol. So `svc.run()` in a callback, with `svc` a variable of the module, adds a `references` edge from the file. The goldens and the `references` counts of the corpora then change, and the two read checks fail on a correct build. |
| R-8 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D5: The names that a function value declares"],"build the same environment for the outermost function value that they enter"] | fixed | d9a1e380998e180b28b454f444294cafd610bc1b | 1 |  |  | D5 builds the environment from the outermost function value, and from the statement only when it holds no function value. So a name of a block or loop at the top level does not hide a name inside a callback in it. Input, with `run` imported: `for (const run of cases) { it("x", () => { run(); }); }`, or the same with `if (x) { const run = ...; it(...) }`. The file gets a wrong edge to the import. No scenario or task holds a name of a top-level block. |
| R-9 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: A name that a callback declares hides a function of the module"],"WHEN a call that gets the file or a variable as its caller names a parameter or a local of the function value that holds it"] | fixed | d9a1e380998e180b28b454f444294cafd610bc1b | 1 |  |  | No scenario or task tests a hidden name in the method of an object literal, the one function value whose calls the variable already gets. Today captureInitializer reads it with no environment, so `export const o = { m(run) { run(); } }` gives `o` an edge to an imported `run`. The requirement forbids that edge, and tasks 6.1 and 6.3 say that no edge of before goes away, so they would reject the right result. |
| R-10 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"I1: One call site gives at most one `calls` reference, and its caller is the function or method around it that has a node"] | fixed | d9a1e380998e180b28b454f444294cafd610bc1b | 1 |  |  | I1 has no test for a function or a class declared inside a function value that a variable holds. Input: `export const o = { m() { function h() { run(); } h(); } };`. Today the walk of captureInitializer does not stop at a function declaration or a class declaration, so `run` gets both `h` and `o` as callers. The scenarios for a nested function and a nested class exist only for the file as the caller. |
| R-11 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Goals / Non-Goals"],"Each call in the scope of the proposal gets exactly one caller, from the syntax alone"] | fixed | d9a1e380998e180b28b454f444294cafd610bc1b | 1 |  |  | I1 and the first goal say one caller for each call. A Go spec whose count of values differs from its count of names gives each name every value, so with D4 `var a, b = f(func() { g() })` makes both `a` and `b` a caller of `g`. No enforcement point stops it, no planned case holds it, and `## Not covered` lists the count mismatch for the blank name only. |
| R-12 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/graph-index/spec.md","Scenario: The callee gets its name back"],"gives the function the name `run` again before a second sync"] | fixed | d9a1e380998e180b28b454f444294cafd610bc1b | 1 |  |  | The case for "The callee gets its name back" cannot prove its THEN with runSyncCases. That helper makes all edits and then runs one sync. The two edits of the scenario cancel out, so the sync has nothing to do, and the edge of the first index passes the check. A sync that never restores the edge passes too. |
| R-13 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/graph-queries/spec.md","Scenario: A callback in a product file is no test"],"the first line of the output is `no test files found`"] | fixed | d9a1e380998e180b28b454f444294cafd610bc1b | 1 |  |  | The task for "A callback in a product file is no test" adds a test file that `affected` lists, so its result can never be the empty one of the scenario. TestAffectedListsCallbackTests also reads the result and not the text. No task asserts that the first line is `no test files found`. |
| R-14 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["design.md","Invariants"],"Test: the case of `TestTopLevelCalls` with 2000 callbacks, each inside the one before, in TypeScript and in Go."] | fixed | d9a1e380998e180b28b454f444294cafd610bc1b | 1 |  |  | The test of I4 uses 2000 callbacks, each inside the one before. A walk that recurses passes it, because a Go stack grows on demand up to 1 GB on a 64-bit system, and some ten thousand frames need only a few MB. So the test does not show that the stack stays flat. |
| R-15 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","D2: The statements that the TypeScript extractor reads"],"the extractor walks each statement at the top level that is none of these: an import, a declaration of a variable, of a function, of a class"] | fixed | d9a1e380998e180b28b454f444294cafd610bc1b | 1 |  |  | D2 restates which top-level statements are module code, a filter collectModuleWrites already has. Reuse does not name it, so two skip lists can change apart. |
| R-16 | 1 | 1 | should-fix | deviates-design | drift | ["artifact",["design.md","D6: One walk with a stack of its own"],"each item of the stack holds the caller and the environment for its subtree"] | fixed | d9a1e380998e180b28b454f444294cafd610bc1b | 1 |  |  | In each extractor D6 re-does the traversal of that package's walkDescendants. No own stack is needed: the caller is fixed per walk and recordCall reads ex.env. |
| R-17 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Invariants"],"One call site gives at most one `calls` reference"] | fixed | d9a1e380998e180b28b454f444294cafd610bc1b | 1 |  | severity? should-fix 0.61 | I1 says that one call site gives at most one `calls` reference, whatever the input. D3 keeps a case that breaks it: in `var a, b = f(func() { g() })` each name gets the whole value, so `f`, and with D4 also `g`, gets two callers. A call in a function declaration inside a named function also has two today, the inner and the outer function, because the walk over a body does not stop there. |
| R-18 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Risks / Trade-offs"],"[The output of `callers`, `impact`, `affected` and `explore` grows] \\u2192 The proposal gives the numbers."] | fixed | d9a1e380998e180b28b454f444294cafd610bc1b | 1 |  | severity? should-fix 0.68 | The risk that the output of `impact` grows is answered with the numbers of the proposal, and the proposal has none for `impact`. The exploration says that this length is not measured, and the numbers that the pull request must give leave `impact` out too. The goal names `impact` first among the outputs that can grow much. |

## Reviewed files

| path | content | patch |
|---|---|---|
| openspec/changes/callback-callers/.openspec.yaml | f2582053bb2881bd71b5ac94a36cbd76544ce038 |  |
| openspec/changes/callback-callers/clarify.md | c3828e2cc57e7e029acc58512bbbd7dafec03399 |  |
| openspec/changes/callback-callers/design.md | 8fee4d7efce210e4fadb08783373336312f0778f |  |
| openspec/changes/callback-callers/explore.md | 4172158f245a009e8025a3cef373f2e96161917b |  |
| openspec/changes/callback-callers/proposal.md | 5ab66a459e0b14390a0999080dd2349702ed98ac |  |
| openspec/changes/callback-callers/specs/data-symbols/spec.md | 5fb79b054b6e229100090a1eb58041b6b4247f46 |  |
| openspec/changes/callback-callers/specs/graph-index/spec.md | c62c0a5da4859c0ad46799a161e39eacde965f1c |  |
| openspec/changes/callback-callers/specs/graph-queries/spec.md | 799fa0619f70ed0c09b26433d7930c0abbc3c8e8 |  |
| openspec/changes/callback-callers/tasks.md | sha256:72e6a47ea392e1877a27517feae6c2f0419c1015bc7b5d6bd773c23e6e2ef5dd |  |
