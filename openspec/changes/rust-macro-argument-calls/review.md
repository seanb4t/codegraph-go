---
verdict: approve
phase: plan
reviewed_at: 2026-12-23T02:02:20+00:00
head: fd9c83b9141ac7f288a229a23eeed85df41fe7d5
round: 2
next_id: 12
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
| Issue 478 asks to record Rust calls that appear in macro arguments. | goal | A Rust call in macro arguments gets its call edge; Macro arguments that are not Rust give no edge; A macro that does not run its arguments gives no edge; A name that macro arguments declare is a local |
| The plan gives it a proposal and a capability matrix line. | goal | task 5.1 |
| Which macros the extractor reads: "Every macro that parses". | goal | A Rust call in macro arguments gets its call edge; Macro arguments that are not Rust give no edge; A macro that does not run its arguments gives no edge |
| A macro at the top level of a file, which has no function around it: "File as the caller". | goal | A call in a macro at the top level of a file has the file as its caller |
| The label of an edge found inside macro arguments: "ast". | goal | A Rust call in macro arguments gets its call edge |
| The real case of the issue, `unwrap_begin`, which this change does not fix: "Say so, file a follow-up". | goal | task 5.1 |
| The Rust extractor reads the arguments of a macro invocation as Rust. A call there gets the same call edge as a call outside a macro, with the same rules for its receiver and its arguments, and with the provenance `ast`. | what-changes | A Rust call in macro arguments gets its call edge |
| This holds for each macro whose arguments are in parentheses or brackets and parse as Rust with no error, also for a macro that the project declares. A macro inside the arguments of a macro is read too. | what-changes | A Rust call in macro arguments gets its call edge; Macro arguments that are not Rust give no edge |
| The extractor reads no arguments that do not parse as Rust, no arguments in braces, and no arguments of a macro that never runs them, such as `cfg!`, `stringify!` and `quote!`, or that holds a pattern, such as `matches!`. It never guesses from tokens. | what-changes | Macro arguments that are not Rust give no edge; A macro that does not run its arguments gives no edge |
| A name that is declared inside macro arguments, such as a closure parameter, is a local for the calls there. | what-changes | A name that macro arguments declare is a local |
| A macro invocation that is an item at the top level of a file has no function around it. A call in its arguments gets the file as its caller. `codegraph callers` can then list a file, which it does not do for any language today. | what-changes | A call in a macro at the top level of a file has the file as its caller |
| The capability matrix names what the extractor reads in macro arguments and what it does not read. | what-changes | task 5.1 |
| The first sync after the upgrade rebuilds each store one time, through the indexer revision of #492. | what-changes | none |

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
| R-1 | 1 | 1 | blocker | deviates-design | wrong-behaviour | ["artifact",["proposal.md","What Changes"],"A name that is declared inside macro arguments, such as a closure parameter, is a local for the calls there."] | fixed | fd9c83b9141ac7f288a229a23eeed85df41fe7d5 | 1 |  | scope? in-change 0.89 | D5 declares a macro-argument name for the whole body, so an edge of today goes away. In `fn f(line: &Line) { line.width(); assert!(v.iter().all(\|line\| line > 0)); }` the two declarations of `line` disagree, its type becomes unknown, and the plain call `line.width()` loses its edge. The proposal makes the name a local only for the calls in the arguments, and the goal of the design, I2 and task 5.2 say that no edge or reference of today is lost. |
| R-2 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: A name that macro arguments declare is a local"],"the indexer SHALL treat that name as a local for the calls in those arguments"] | fixed | fd9c83b9141ac7f288a229a23eeed85df41fe7d5 | 1 |  | severity? should-fix 0.78 | D5 does not declare the names of a macro inside a nested function. The call walk reads that macro (D3), but `bodyEnv` stops at a `function_item`. So in `fn outer() { fn inner() { run!(\|l: &Line\| l.width()); } }` the name `l` is no local, and the call gets no edge. With `\|item\| item.width()` and a struct `item`, the call gets a false edge. `Not covered` does not list this. |
| R-3 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"The first sync after the upgrade rebuilds each store one time, through the indexer revision of #492."] | fixed | fd9c83b9141ac7f288a229a23eeed85df41fe7d5 | 1 |  |  | No requirement and no read check of this change carries the rebuild item of What Changes. The behaviour itself is planned: D7 and the tasks 1.1 and 5.3 produce it, and the change extractor-revision-rebuild requires it. The defect is only the missing carrier in this delta. |
| R-4 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Scenario: A path call with a type"],"a file declares `Line` with the associated function `new`, and a function `built` holds `assert_eq!(Line::new(1).width(), 1);`"] | fixed | fd9c83b9141ac7f288a229a23eeed85df41fe7d5 | 1 |  |  | The scenario `A path call with a type` does not give the return type of `new`. With the usual `-> Self`, pass 2 fills the receiver of `.width()` with the type name `Self`, which no declaration has, so `callees built` does not list `width`. The design changes nothing in pass 2, and `Not covered` does not name this limit. |
| R-5 | 1 | 1 | should-fix | deviates-design | wrong-behaviour | ["artifact",["design.md","Invariants"],"I2: Reading macro arguments only adds references."] | fixed | fd9c83b9141ac7f288a229a23eeed85df41fe7d5 | 1 |  |  | I2 cannot hold with D5. A name that macro arguments declare joins the one scope of the body, and TypeEnv.Lookup gives no type when two declarations of a name disagree. In `fn f(l: &Line) { l.width(); assert!(xs.iter().all(\|l\| ok(l))); }` the untyped closure parameter `l` removes the type of the parameter `l`, so the edge f -> width that exists today goes away. Two invocations with `\|l: &Line\|` and `\|l: &Other\|` in one body both lose their edges. The section Not covered names the wide scope, but not that an edge of today is lost. |
| R-6 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/graph-index/spec.md","Requirement: A name that macro arguments declare is a local"],"A name with no known type SHALL NOT resolve as a type or a module of that name."] | fixed | fd9c83b9141ac7f288a229a23eeed85df41fe7d5 | 1 |  |  | A macro in a nested function is read for calls but not for names. The walk of bodyEnv stops at a function_item, and collectCalls does not. In `fn outer() { fn inner() { run!(\|item\| item.width()); } }` the name `item` is not declared, so goextract.Receiver takes it as the type `item` and the call gets the false edge that the requirement forbids. A plain closure in a nested function has the same gap today, but for macro arguments the edge is new. |
| R-7 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/graph-index/spec.md","Requirement: A name that macro arguments declare is a local"],"declare a name as a closure parameter, as a `let` binding or as a `for` pattern"] | fixed | fd9c83b9141ac7f288a229a23eeed85df41fe7d5 | 1 |  |  | The visitor that D5 reuses declares a closure parameter or a `for` pattern only when the pattern is one identifier. `run!(\|(i, item)\| item.width())`, `run!(\|&item\| item.width())` and `for (i, item) in rows()` in macro arguments leave `item` undeclared, so it resolves as the type `item`. The requirement excludes no pattern shape, and Not covered does not name one. Each planned case uses a plain identifier. |
| R-8 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D1: A second parse of the byte range of the arguments"],"It makes the copy at the first macro invocation of a file, one byte longer than the file."] | fixed | fd9c83b9141ac7f288a229a23eeed85df41fe7d5 | 1 |  |  | A file of exactly MaxSourceBytes is indexed today, but the copy of D1 is one byte longer, so ParseRange refuses each range of it with ErrSourceTooLarge and every call in its macro arguments is lost with no message. TestCGoParseRange tests a source over the limit only, and no task tests the file at the limit. |
| R-9 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/graph-index/spec.md","Requirement: A macro that does not run its arguments gives no edge"],"`parse_quote_spanned`, `matches`, `assert_matches`, `debug_assert_matches`, `asm`, `global_asm` or `naked_asm`"] | fixed | fd9c83b9141ac7f288a229a23eeed85df41fe7d5 | 1 |  |  | The requirement names twelve macros, and the planned cases use three of them: cfg, stringify and matches. A missing or misspelled entry for one of the other nine, such as parse_quote_spanned, passes each test and gives false edges. No case has a listed name in another place than the last segment, such as `quote::run!(free())`, which must be read. |
| R-10 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","D6: A macro at the top level of a file"],"The environment starts empty and gets the names of D5. There is no `self` type."] | fixed | fd9c83b9141ac7f288a229a23eeed85df41fe7d5 | 1 |  |  | D6 needs the declaration walk of bodyEnv for a root macro, but bodyEnv takes a function item and returns early without a body field, and the design names no shared walk. D6 then needs a second copy of the closure, let and for rules. |
| R-11 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Invariants"],"I6: The extractor does not fail on any bytes."] | fixed | fd9c83b9141ac7f288a229a23eeed85df41fe7d5 | 1 |  | severity? should-fix 0.71 | I2 and I6 hold for any bytes, but the plan runs FuzzMacroArguments on its six seeds only. The weekly fuzz workflow names its targets and one package by hand, and no task adds the new target to it. |

## Reviewed files

| path | content | patch |
|---|---|---|
| openspec/changes/rust-macro-argument-calls/.openspec.yaml | 2df566717353a3b60b8c2a4c877a5a331cd1c708 |  |
| openspec/changes/rust-macro-argument-calls/clarify.md | 11c40d57c7b3f0d51be14c75746bfab2e8d56a48 |  |
| openspec/changes/rust-macro-argument-calls/design.md | 3d2248417fb3138e156aa4d6d6303e7bc551685d |  |
| openspec/changes/rust-macro-argument-calls/explore.md | 8781b18b27bc4de287e3670bccc7a08ec395c7f0 |  |
| openspec/changes/rust-macro-argument-calls/proposal.md | 6237a86c42125fcbd11daf43fd3003b55f0c329b |  |
| openspec/changes/rust-macro-argument-calls/specs/graph-index/spec.md | ba3123480d11a73f259a3b186cc5a9050130f14d |  |
| openspec/changes/rust-macro-argument-calls/tasks.md | sha256:5f1c4d56f012dea1e5dea735e0155845077db9b93c48ebb87a1504d96cefe21e |  |
