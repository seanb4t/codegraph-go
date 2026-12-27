---
verdict: approve
phase: plan
reviewed_at: 2026-12-27T22:23:57+00:00
head: 78e7882a791c23f8c8857a8d3abff28e5dadc0e0
round: 4
next_id: 22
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
| Record Rust calls that appear in macro arguments. | goal | A Rust call in macro arguments gets its call edge; A function that macro arguments declare gives its calls to the caller of the invocation; A name that macro arguments declare is a local; A name that macro arguments bind hides an import in those arguments only |
| The plan gives it a proposal and a capability matrix line. | goal | task 4.1 |
| Which macros the extractor reads: "Every macro that parses". | goal | A Rust call in macro arguments gets its call edge; Macro arguments that are not Rust give no edge; A macro that does not run its arguments gives no edge |
| A macro at the top level of a file, which has no function around it: "File as the caller". | goal | A call in a macro at the top level of a file has the file as its caller |
| The label of an edge found inside macro arguments: "ast". | goal | A Rust call in macro arguments gets its call edge |
| The real case of the issue, `unwrap_begin`, which this change does not fix: "Say so, file a follow-up". | goal | task 4.1 |
| The Rust extractor reads the arguments of a macro invocation as Rust. A call there gets the same call edge as a call outside a macro, with the same rules for its receiver and its arguments, and with the provenance `ast`. | what-changes | A Rust call in macro arguments gets its call edge |
| This holds for each macro whose arguments are in parentheses or brackets and parse as Rust with no error, also for a macro that the project declares. A macro inside the arguments of a macro is read too. | what-changes | A Rust call in macro arguments gets its call edge; Macro arguments that are not Rust give no edge |
| The extractor reads no arguments that do not parse as Rust, no arguments in braces, and no arguments of a macro that never runs them, such as `cfg!`, `stringify!` and `quote!`, or that holds a pattern, such as `matches!`. It never guesses from tokens. | what-changes | Macro arguments that are not Rust give no edge; A macro that does not run its arguments gives no edge |
| A name that is declared inside macro arguments, such as a closure parameter, is a local for the calls there. It hides an import of the same name there, and nowhere else. | what-changes | A name that macro arguments declare is a local; A name that macro arguments bind hides an import in those arguments only |
| A function that is declared inside macro arguments is read too. Its calls have the same caller as the other calls of the invocation, as the calls of a nested function have today. | what-changes | A function that macro arguments declare gives its calls to the caller of the invocation |
| A macro invocation that is an item at the top level of a file has no function around it. A call in its arguments gets the file as its caller. `codegraph callers` can then list a file, which it does not do for any language today. | what-changes | A call in a macro at the top level of a file has the file as its caller |
| The capability matrix names what the extractor reads in macro arguments and what it does not read. | what-changes | task 4.1 |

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
| 1 | plan | pass | a321b370be191278be2f4530b5c3ac05dcc09741 | 952f7bb1375c5a9e0529d36d57944f3e6f51423377a8872117970302e25b516c | 315b3939b661 | changes-requested | 11 | 0 | 0 | 0 |  |
| 2 | plan | check | fd9c83b9141ac7f288a229a23eeed85df41fe7d5 | 29f63a00966f96d3b6e4761665db0bd163a51d11e088e268d6b667a1d447be93 | 0b2344265bff | approve | 0 | 0 | 0 | 0 |  |
| 3 | plan | pass | 53de34686e4113220bb6f30ee71c91f2b4f4937b | 151344ebe28a1b8005d4cadad052c4bb57d038d469440f9f5b2a4cfafb3a9b07 | 7c96ec04e07c | changes-requested | 10 | 0 | 0 | 11 | The plan changed after pull request 581 replaced the name resolution, and the operator asked for a new plan review |
| 4 | plan | check | 78e7882a791c23f8c8857a8d3abff28e5dadc0e0 | 138ce28331561c6cd725a2fded17755712592813be326e990a93d1463d0c0fa1 | c9fd7f4e60e5 | approve | 0 | 0 | 0 | 0 |  |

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
| R-1 | 1 | 3 | blocker | deviates-design | wrong-behaviour | ["artifact",["proposal.md","What Changes"],"A name that is declared inside macro arguments, such as a closure parameter, is a local for the calls there."] | resolved | resolved in round 3 from fixed fd9c83b9141ac7f288a229a23eeed85df41fe7d5 | 1 |  | scope? in-change 0.89 | D5 declares a macro-argument name for the whole body, so an edge of today goes away. In `fn f(line: &Line) { line.width(); assert!(v.iter().all(\|line\| line > 0)); }` the two declarations of `line` disagree, its type becomes unknown, and the plain call `line.width()` loses its edge. The proposal makes the name a local only for the calls in the arguments, and the goal of the design, I2 and task 5.2 say that no edge or reference of today is lost. |
| R-2 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: A name that macro arguments declare is a local"],"the indexer SHALL treat that name as a local for the calls in those arguments"] | resolved | resolved in round 3 from fixed fd9c83b9141ac7f288a229a23eeed85df41fe7d5 | 1 |  | severity? should-fix 0.78 | D5 does not declare the names of a macro inside a nested function. The call walk reads that macro (D3), but `bodyEnv` stops at a `function_item`. So in `fn outer() { fn inner() { run!(\|l: &Line\| l.width()); } }` the name `l` is no local, and the call gets no edge. With `\|item\| item.width()` and a struct `item`, the call gets a false edge. `Not covered` does not list this. |
| R-3 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"The first sync after the upgrade rebuilds each store one time, through the indexer revision of #492."] | resolved | resolved in round 3 from fixed fd9c83b9141ac7f288a229a23eeed85df41fe7d5 | 1 |  |  | No requirement and no read check of this change carries the rebuild item of What Changes. The behaviour itself is planned: D7 and the tasks 1.1 and 5.3 produce it, and the change extractor-revision-rebuild requires it. The defect is only the missing carrier in this delta. |
| R-4 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Scenario: A path call with a type"],"a file declares `Line` with the associated function `new`, and a function `built` holds `assert_eq!(Line::new(1).width(), 1);`"] | resolved | resolved in round 3 from fixed fd9c83b9141ac7f288a229a23eeed85df41fe7d5 | 1 |  |  | The scenario `A path call with a type` does not give the return type of `new`. With the usual `-> Self`, pass 2 fills the receiver of `.width()` with the type name `Self`, which no declaration has, so `callees built` does not list `width`. The design changes nothing in pass 2, and `Not covered` does not name this limit. |
| R-5 | 1 | 3 | should-fix | deviates-design | wrong-behaviour | ["artifact",["design.md","Invariants"],"I2: Reading macro arguments only adds references."] | resolved | resolved in round 3 from fixed fd9c83b9141ac7f288a229a23eeed85df41fe7d5 | 1 |  |  | I2 cannot hold with D5. A name that macro arguments declare joins the one scope of the body, and TypeEnv.Lookup gives no type when two declarations of a name disagree. In `fn f(l: &Line) { l.width(); assert!(xs.iter().all(\|l\| ok(l))); }` the untyped closure parameter `l` removes the type of the parameter `l`, so the edge f -> width that exists today goes away. Two invocations with `\|l: &Line\|` and `\|l: &Other\|` in one body both lose their edges. The section Not covered names the wide scope, but not that an edge of today is lost. |
| R-6 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/graph-index/spec.md","Requirement: A name that macro arguments declare is a local"],"A name with no known type SHALL NOT resolve as a type or a module of that name."] | resolved | resolved in round 3 from fixed fd9c83b9141ac7f288a229a23eeed85df41fe7d5 | 1 |  |  | A macro in a nested function is read for calls but not for names. The walk of bodyEnv stops at a function_item, and collectCalls does not. In `fn outer() { fn inner() { run!(\|item\| item.width()); } }` the name `item` is not declared, so goextract.Receiver takes it as the type `item` and the call gets the false edge that the requirement forbids. A plain closure in a nested function has the same gap today, but for macro arguments the edge is new. |
| R-7 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/graph-index/spec.md","Requirement: A name that macro arguments declare is a local"],"declare a name as a closure parameter, as a `let` binding or as a `for` pattern"] | resolved | resolved in round 3 from fixed fd9c83b9141ac7f288a229a23eeed85df41fe7d5 | 1 |  |  | The visitor that D5 reuses declares a closure parameter or a `for` pattern only when the pattern is one identifier. `run!(\|(i, item)\| item.width())`, `run!(\|&item\| item.width())` and `for (i, item) in rows()` in macro arguments leave `item` undeclared, so it resolves as the type `item`. The requirement excludes no pattern shape, and Not covered does not name one. Each planned case uses a plain identifier. |
| R-8 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D1: A second parse of the byte range of the arguments"],"It makes the copy at the first macro invocation of a file, one byte longer than the file."] | resolved | resolved in round 3 from fixed fd9c83b9141ac7f288a229a23eeed85df41fe7d5 | 1 |  |  | A file of exactly MaxSourceBytes is indexed today, but the copy of D1 is one byte longer, so ParseRange refuses each range of it with ErrSourceTooLarge and every call in its macro arguments is lost with no message. TestCGoParseRange tests a source over the limit only, and no task tests the file at the limit. |
| R-9 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["specs/graph-index/spec.md","Requirement: A macro that does not run its arguments gives no edge"],"`parse_quote_spanned`, `matches`, `assert_matches`, `debug_assert_matches`, `asm`, `global_asm` or `naked_asm`"] | resolved | resolved in round 3 from fixed fd9c83b9141ac7f288a229a23eeed85df41fe7d5 | 1 |  |  | The requirement names twelve macros, and the planned cases use three of them: cfg, stringify and matches. A missing or misspelled entry for one of the other nine, such as parse_quote_spanned, passes each test and gives false edges. No case has a listed name in another place than the last segment, such as `quote::run!(free())`, which must be read. |
| R-10 | 1 | 3 | should-fix | in-change | drift | ["artifact",["design.md","D6: A macro at the top level of a file"],"The environment starts empty and gets the names of D5. There is no `self` type."] | resolved | resolved in round 3 from fixed fd9c83b9141ac7f288a229a23eeed85df41fe7d5 | 1 |  |  | D6 needs the declaration walk of bodyEnv for a root macro, but bodyEnv takes a function item and returns early without a body field, and the design names no shared walk. D6 then needs a second copy of the closure, let and for rules. |
| R-11 | 1 | 3 | suggestion | in-change |  | ["artifact",["design.md","Invariants"],"I6: The extractor does not fail on any bytes."] | resolved | resolved in round 3 from fixed fd9c83b9141ac7f288a229a23eeed85df41fe7d5 | 1 |  | severity? should-fix 0.71 | I2 and I6 hold for any bytes, but the plan runs FuzzMacroArguments on its six seeds only. The weekly fuzz workflow names its targets and one package by hand, and no task adds the new target to it. |
| R-12 | 3 | 3 | blocker | in-change | wrong-behaviour | ["artifact",["specs/graph-index/spec.md","Requirement: A Rust call in macro arguments gets its call edge"],"the rules for the receiver and the arguments SHALL be the same"] | fixed | 78e7882a791c23f8c8857a8d3abff28e5dadc0e0 | 3 |  | severity? should-fix 0.73 | A typed closure parameter in macro arguments gives a wrong edge to a call before it that uses a typed name of the function around it. In `fn f(l: &Line) { run!(l.width(), \|l: &Page\| l.count()); }`, where Line and Page both declare `width`, the child TypeEnv covers the whole invocation, so the lookup of `l` in `l.width()` stops at the child and gives Page. The call gets the edge f -> Page.width, and Line.width loses its caller. The same code in a plain call gives no edge, because one environment holds both types and the lookup gives none. The two requirements disagree on this input, and Not covered does not list it. |
| R-13 | 3 | 3 | should-fix | in-change | false-test | ["artifact",["proposal.md","Impact"],"`internal/indexer/capability/matrix.go`, `docs/LANGUAGE-CAPABILITY-MATRIX.md`: the Rust rows."] | fixed | 78e7882a791c23f8c8857a8d3abff28e5dadc0e0 | 3 |  |  | The file list of Impact is incomplete at head: neither it nor a task names corpora/observations.json. The locked corpus pydantic/pydantic holds 131 Rust files, with calls in macro arguments such as `format!("Url('{}')", self.serialized(py))` in pydantic-core/src/url.rs. The new call edges change its recorded edge counts. The corpora workflow runs on each pull request that touches internal/indexer, so task corpora:drift fails there with the graph correct. Task 4.2 runs the golden suite only, and task 4.4 does not run corpora:drift. |
| R-14 | 3 | 3 | should-fix | in-change | false-test | ["artifact",["specs/graph-index/spec.md","Scenario: A closure parameter with the name of a typed parameter"],"holds `line.width();` and `run!(\|line\| line.trim());`"] | fixed | 78e7882a791c23f8c8857a8d3abff28e5dadc0e0 | 3 |  |  | No planned case has a call on a typed local after a macro invocation, so no test fails when the macro case does not put the old TypeEnv back. The scenario about the typed parameter holds `line.width()` before the macro, and the call walk goes in source order. In TestRustMacroArgumentNames the call after the macro is a bare call, which reads only bodyNames. With the restore missing, `run!(\|line\| line.trim()); line.width();` loses an edge of today. |
| R-15 | 3 | 3 | should-fix | in-change | false-test | ["artifact",["design.md","D1: A second parse of the byte range of the arguments"],"For that one invocation the extractor parses a second copy that is one byte longer."] | fixed | 78e7882a791c23f8c8857a8d3abff28e5dadc0e0 | 3 |  |  | No test checks that an invocation at the last byte of a file gives its edge. D1 plans a second copy, one byte longer, for this case. The one planned input is a fuzz seed, and the fuzz properties allow missing references, so the seed passes when the extractor drops the invocation. |
| R-16 | 3 | 3 | should-fix | in-change | false-test | ["artifact",["specs/graph-index/spec.md","Requirement: A name that macro arguments bind hides an import in those arguments only"],"A function, a type or a `use` declaration in the arguments SHALL hide an import of its name in the same way."] | fixed | 78e7882a791c23f8c8857a8d3abff28e5dadc0e0 | 3 |  |  | The requirement says that a function or a type in the arguments hides an import of its name, and no scenario or planned case declares one with that name. Task 2.5 tests a `use` declaration and a parameter of a declared function, and not the name of the function or of a type. The walk that becomes a shared method compares each function item with the function that it starts at, so this branch changes with the move. |
| R-17 | 3 | 3 | should-fix | in-change | false-test | ["artifact",["specs/graph-index/spec.md","Requirement: Macro arguments that are not Rust give no edge"],"IF macro invocations nest more than eight deep, THEN the indexer SHALL record no call from the ninth invocation or from one inside it."] | fixed | 78e7882a791c23f8c8857a8d3abff28e5dadc0e0 | 3 |  |  | The two depth scenarios nest `dbg!` directly in `dbg!`. No case reaches the ninth invocation through a function that macro arguments declare, where D3 says that the depth goes on. That path goes through the nested loop of readCalls and not through the walk of the arguments. An implementation that starts the count again for each nested function passes every planned test, and records a call that the requirement forbids. |
| R-18 | 3 | 3 | suggestion | in-change |  | ["artifact",["design.md","D5: The names that the arguments declare"],"`\|mut item\|` is a pattern of another form: `TypeEnv` does not get the name, but `bodyNames` does"] | fixed | 78e7882a791c23f8c8857a8d3abff28e5dadc0e0 | 3 |  |  | An untyped `\|mut item\|` gets no entry in the child TypeEnv (D5), so a lookup falls back to the parent. In a function with the parameter `line: &Line`, `run!(\|mut line\| line.width())` gets an edge to Line.width through the outer type. The requirement counts `mut` as a pattern of one name, and the two items of Not covered name only patterns that are no single name, so a reader takes this case as handled. |
| R-19 | 3 | 3 | suggestion | in-change |  | ["artifact",["design.md","D2: An optional interface for the range parse"],"Each of the fifteen test stubs of the interface needs it"] | fixed | 78e7882a791c23f8c8857a8d3abff28e5dadc0e0 | 3 |  | severity? should-fix 0.64 | D2 rejects a third method of Parser because fifteen test stubs need it. At head, a search for each `Parse(` method in the Go files finds 13 test implementations: 11 stubOversizedParser, countingParser and stubParser. The reason still holds, only the number is wrong. |
| R-20 | 3 | 3 | suggestion | in-change |  | ["artifact",["design.md","Invariants"],"I5: A sync leaves the same nodes and edges as a fresh index of the same tree, also for a call edge whose source is a file node."] | fixed | 78e7882a791c23f8c8857a8d3abff28e5dadc0e0 | 3 |  |  | I5 must hold for each sequence of edits, and its test has three fixed edits. The repository has a rapid property that compares a sync with a fresh index over random edits of Rust files, tests/t.rs among them. Its list of Rust declarations holds no macro, so no generated tree has a call edge from a file node, also not one whose callee appears in another file later. |
| R-21 | 3 | 3 | suggestion | in-change |  | ["artifact",["design.md","D5: The names that the arguments declare"],"With no type, `\|mut item\|` is a pattern of another form"] | fixed | 78e7882a791c23f8c8857a8d3abff28e5dadc0e0 | 3 |  | severity? should-fix 0.75 | D5 says that TypeEnv does not get the name of an untyped `\|mut item\|`. In a function with the parameter `line: &Line`, `run!(\|mut line\| line.width())` then takes the type of the outer `line`, and the call gets an edge to Line.width. A plain closure does the same. Not covered lists this only for a pattern that is no single name, and the requirement counts a name with `mut` as one name. |

## Reviewed files

| path | content | patch |
|---|---|---|
| openspec/changes/rust-macro-argument-calls/.openspec.yaml | 2df566717353a3b60b8c2a4c877a5a331cd1c708 |  |
| openspec/changes/rust-macro-argument-calls/clarify.md | 11c40d57c7b3f0d51be14c75746bfab2e8d56a48 |  |
| openspec/changes/rust-macro-argument-calls/design.md | 35658510108996fdc95e5769780409bed7c680dd |  |
| openspec/changes/rust-macro-argument-calls/explore.md | 8781b18b27bc4de287e3670bccc7a08ec395c7f0 |  |
| openspec/changes/rust-macro-argument-calls/proposal.md | 6d9324dacf86732172e09cb5bdad0cd8fc81c97f |  |
| openspec/changes/rust-macro-argument-calls/specs/graph-index/spec.md | 5967853b84fae7e7d33bf678fc047b4af2f49802 |  |
| openspec/changes/rust-macro-argument-calls/tasks.md | sha256:d39fcf3341d6ef1c8fe1224a8dd2767808b8eb0af1289d5043dc3f02b76de974 |  |
