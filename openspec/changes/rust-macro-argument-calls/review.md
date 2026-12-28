---
verdict: changes-requested
phase: implementation
reviewed_at: 2026-12-28T13:33:04+00:00
head: 68d613b815e7d5a124021fbd932a860e707866f6
round: 5
next_id: 25
lenses:
  spec-lint: not-applicable
  plan-approach: not-applicable
  plan-fit: not-applicable
  plan-edges: not-applicable
  verify: ok
  second-opinion: not-applicable
---
# Review

## Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|
| R-22 | verify | blocker | in-change | The case `a whole parse after a range parse that fails` cannot see a missing reset. Its range ends after the shortened source, so the bounds check of ParseRange refuses it before SetIncludedRanges runs. The parser never has a range, and the whole parse works with the reset removed, or with a reset on success only. Design D2 and I3 state the reset also after a parse that fails, and no other case proves that. | internal/parser/cgo/parse_range_test.go:92 — "if _, err := p.ParseRange([]byte(rangeSource)[:r.EndByte-1], r); err == nil {" | Make the parse fail after the range is set. The test is in package cgo, so it can build a CGoParser on tree_sitter.NewParser() with no language: ParseRange then sets the range and returns ErrParseFailed. Check that error, set the Rust language on p.inner, and call wantWhole. The case then fails when the reset does not run on the error path. |  | scope? beyond-scope 0.62 | false-test |
| R-23 | verify | blocker | in-change | A top-level macro with a comment between its closing delimiter and its semicolon gives no edge. In `check!(setup()) /* note */;` the comment is a grammar extra, so the expression_statement has two named children, the macro_invocation and the block_comment. collectRootMacros unwraps the statement only when it has exactly one, so it skips the macro. The same line in a function body gives its edge, because collectCalls walks every descendant. `Not covered` of design.md does not list this input. | internal/indexer/mainstream/rustextract/macroargs.go:132 — "if item.Kind() == "expression_statement" && item.NamedChildCount() == 1 {" | In collectRootMacros, take the first named child of an expression_statement that has at least one, with no check that it is the only one. The kind check on macro_invocation still refuses each other expression. Add a case with `check!(setup()) /* note */;` to TestRustFileRootMacroCalls. |  | severity? should-fix 0.87 | unmet-requirement |
| R-24 | verify | blocker | in-change | the requirement 'A call in a macro at the top level of a file has the file as its caller' is PARTIAL: All ten scenarios hold and each has a test that fails without its behavior. The sentence `the indexer SHALL record each call in them with the file node as the caller` breaks on one input: `check!(setup()) /* note */;` at the top level gives no edge, because collectRootMacros skips an expression_statement with a second named child, the comment (ver-1). | review > requirement — "A call in a macro at the top level of a file has the file as its caller" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |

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
| 5 | implementation | pass | 68d613b815e7d5a124021fbd932a860e707866f6 | 03e0d03463ece0c612c80f0c84c4888a18b9a9ce1671818a56c419fae07572b0 | c9fd7f4e60e5 | changes-requested | 3 | 0 | 0 | 10 |  |

## Judge

judge: 4 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| A Rust call in macro arguments gets its call edge | MET | internal/indexer/mainstream/rustextract/rustextract.go:465 — "ex.readMacro(fromID, n)"; internal/indexer/mainstream/rustextract/macroargs.go:121 — "ex.readCalls(fromID, root)"; internal/indexer/rustmacros_test.go:43 — "{"a function call in an assertion", assertion, callsIn(map[string][]string{"macro_free": {"free"}})},"; internal/indexer/rustmacros_test.go:77 — "if len(got) != 1 \|\| got[0] != "ast" {"; internal/indexer/mainstream/rustextract/macroargs_test.go:74 — "if diff := cmp.Diff(want, callSpans(result), cmp.AllowUnexported(span{})); diff != "" {" |  | 5 |
| Macro arguments that are not Rust give no edge | MET | internal/indexer/mainstream/rustextract/macroargs.go:48 — "if open := args.Child(0); open != nil && (open.Kind() == "(" \|\| open.Kind() == "[") {"; internal/indexer/mainstream/rustextract/macroargs.go:87 — "if native, ok := tree.Inner().(*tree_sitter.Tree); !ok \|\| native.RootNode().HasError() {"; internal/indexer/mainstream/rustextract/macroargs.go:98 — "if ex.ranges == nil \|\| ex.macroDepth == maxMacroDepth {"; internal/indexer/rustmacros_test.go:97 — "notRead("arguments in braces that parse as Rust", "fn braced() { run! { free() } }\\n"),"; internal/indexer/rustmacros_test.go:101 — "notRead("nine invocations deep", "fn deep9() { "+nested(9, "free()")+"; }\\n")," |  | 5 |
| A macro that does not run its arguments gives no edge | MET | internal/indexer/mainstream/rustextract/macroargs.go:43 — "if name == nil \|\| unreadMacros[name.Utf8Text(ex.src)] {"; internal/indexer/rustmacros_test.go:117 — "cases = append(cases, notRead("the macro "+name, "fn listed() { "+name+"!(free()); }\\n"))"; internal/indexer/rustmacros_test.go:110 — "notRead("a macro inside a listed macro", "fn named() { let s = stringify!(dbg!(free())); }\\n")," |  | 5 |
| A function that macro arguments declare gives its calls to the caller of the invocation | MET | internal/indexer/mainstream/rustextract/rustextract.go:447 — "nested = append(nested, ex.collectCalls(fromID, b)...)"; internal/indexer/rustmacros_test.go:68 — "callsIn(map[string][]string{"outer": {"Line.width", "free"}})}," |  | 5 |
| A name that macro arguments declare is a local | MET | internal/indexer/mainstream/rustextract/macroargs.go:119 — "ex.declareLocals(ex.env, root)"; internal/indexer/mainstream/rustextract/typeenv.go:140 — "if around, ok := env.Lookup(name); ok {"; internal/indexer/mainstream/rustextract/macroargs.go:123 — "ex.body, ex.env = body, env"; internal/indexer/rustmacros_test.go:137 — "line("a closure parameter with a written type", "checked", "fn checked() { run!(\|l: &Line\| l.width()); }\\n"),"; internal/indexer/rustmacros_test.go:145 — "page+plainLine+"fn first(l: &Line) { run!(l.width(), \|l: &Page\| 1); }\\n")," |  | 5 |
| A name that macro arguments bind hides an import in those arguments only | MET | internal/indexer/mainstream/rustextract/macroargs.go:117 — "ex.body.add(root, ex.src)"; internal/indexer/mainstream/rustextract/rustextract.go:524 — "if !ex.body.hasValue(name) && !ex.names.values[name] {"; internal/indexer/rustmacros_test.go:178 — ""fn hidden() { run!(\|helper\| helper(1)); }\\nfn inside() { run!(\|helper\| dbg!(helper(1))); }\\n"),"; internal/indexer/rustmacros_test.go:181 — "), imported("plain", "next")}," |  | 5 |
| A call in a macro at the top level of a file has the file as its caller | PARTIAL | internal/indexer/mainstream/rustextract/macroargs.go:132 — "if item.Kind() == "expression_statement" && item.NamedChildCount() == 1 {"; internal/indexer/mainstream/rustextract/macroargs.go:136 — "ex.readMacro(ex.fileID, item)"; internal/query/traverse.go:32 — "return e.Kind == goextract.RefKindCalls"; internal/indexer/rustmacros_test.go:216 — "{"the file as the caller", rootMacroTree(), rootMacroCalls},"; internal/query/file_caller_test.go:51 — "if diff := cmp.Diff([]Location{file}, callers.Callers); diff != "" {"; internal/indexer/rustmacros_test.go:247 — "{"the callee goes away in another file", rootMacroPathTree()" | All ten scenarios hold and each has a test that fails without its behavior. The sentence `the indexer SHALL record each call in them with the file node as the caller` breaks on one input: `check!(setup()) /* note */;` at the top level gives no edge, because collectRootMacros skips an expression_statement with a second named child, the comment (ver-1). | 5 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| A function call in an assertion | internal/indexer/rustmacros_test.go: TestRustMacroArgumentCalls/a function call in an assertion, TestRustMacroArgumentCalls/the provenance | covered | pass | 5 |
| A method call on a typed parameter | internal/indexer/rustmacros_test.go: TestRustMacroArgumentCalls/a method call on a typed parameter | covered | pass | 5 |
| A method call on a local of the function | internal/indexer/rustmacros_test.go: TestRustMacroArgumentCalls/a method call on a local of the function | covered | pass | 5 |
| A method call on self in a macro of the project | internal/indexer/rustmacros_test.go: TestRustMacroArgumentCalls/a method call on self in a macro of the project | covered | pass | 5 |
| Arguments in brackets | internal/indexer/rustmacros_test.go: TestRustMacroArgumentCalls/arguments in brackets | covered | pass | 5 |
| A macro inside the arguments of a macro | internal/indexer/rustmacros_test.go: TestRustMacroArgumentCalls/a macro inside the arguments of a macro | covered | pass | 5 |
| A macro with a path | internal/indexer/rustmacros_test.go: TestRustMacroArgumentCalls/a macro with a path | covered | pass | 5 |
| A call in a closure in macro arguments | internal/indexer/rustmacros_test.go: TestRustMacroArgumentCalls/a call in a closure in macro arguments | covered | pass | 5 |
| A path call with a type | internal/indexer/rustmacros_test.go: TestRustMacroArgumentCalls/a path call with a type | covered | pass | 5 |
| A call to an imported function | internal/indexer/rustmacros_test.go: TestRustMacroArgumentCalls/a call to an imported function | covered | pass | 5 |
| Arguments that do not parse | internal/indexer/rustmacros_test.go: TestRustMacroArgumentsNotRead/arguments that do not parse | covered | pass | 5 |
| Arguments of which one part parses | internal/indexer/rustmacros_test.go: TestRustMacroArgumentsNotRead/arguments of which one part parses | covered | pass | 5 |
| Arguments in braces | internal/indexer/rustmacros_test.go: TestRustMacroArgumentsNotRead/arguments in braces, TestRustMacroArgumentsNotRead/arguments in braces that parse as Rust | covered | pass | 5 |
| The other calls of the function | internal/indexer/rustmacros_test.go: TestRustMacroArgumentsNotRead/the other calls of the function | covered | pass | 5 |
| Eight invocations deep | internal/indexer/rustmacros_test.go: TestRustMacroArgumentsNotRead/eight invocations deep | covered | pass | 5 |
| Nine invocations deep | internal/indexer/rustmacros_test.go: TestRustMacroArgumentsNotRead/nine invocations deep | covered | pass | 5 |
| A configuration predicate | internal/indexer/rustmacros_test.go: TestRustMacroArgumentsNotRead/a configuration predicate | covered | pass | 5 |
| Tokens that the macro turns into text | internal/indexer/rustmacros_test.go: TestRustMacroArgumentsNotRead/tokens that the macro turns into text | covered | pass | 5 |
| A pattern macro | internal/indexer/rustmacros_test.go: TestRustMacroArgumentsNotRead/a pattern macro | covered | pass | 5 |
| A name with a path | internal/indexer/rustmacros_test.go: TestRustMacroArgumentsNotRead/a name with a path | covered | pass | 5 |
| A listed macro inside a macro that is read | internal/indexer/rustmacros_test.go: TestRustMacroArgumentsNotRead/a listed macro inside a macro that is read | covered | pass | 5 |
| A macro inside a listed macro | internal/indexer/rustmacros_test.go: TestRustMacroArgumentsNotRead/a macro inside a listed macro | covered | pass | 5 |
| A function that the arguments declare | internal/indexer/rustmacros_test.go: TestRustMacroArgumentCalls/a function that the arguments declare | covered | pass | 5 |
| A closure parameter with a written type | internal/indexer/rustmacros_test.go: TestRustMacroArgumentTypes/a closure parameter with a written type | covered | pass | 5 |
| A mutable closure parameter with a written type | internal/indexer/rustmacros_test.go: TestRustMacroArgumentTypes/a mutable closure parameter with a written type | covered | pass | 5 |
| A let binding in a block | internal/indexer/rustmacros_test.go: TestRustMacroArgumentTypes/a let binding in a block | covered | pass | 5 |
| A closure parameter with no type and the name of a type | internal/indexer/rustmacros_test.go: TestRustMacroArgumentTypes/a closure parameter with no type and the name of a type | covered | pass | 5 |
| A for pattern with the name of a type | internal/indexer/rustmacros_test.go: TestRustMacroArgumentTypes/a for pattern with the name of a type | covered | pass | 5 |
| A closure parameter with the name of a typed parameter | internal/indexer/rustmacros_test.go: TestRustMacroArgumentTypes/a closure parameter with the name of a typed parameter | covered | pass | 5 |
| A call before a closure parameter with the same name and another type | internal/indexer/rustmacros_test.go: TestRustMacroArgumentTypes/a call before a closure parameter with the same name and another type | covered | pass | 5 |
| Two invocations declare one name with two types | internal/indexer/rustmacros_test.go: TestRustMacroArgumentTypes/two invocations declare one name with two types | covered | pass | 5 |
| A typed closure parameter in a nested function | internal/indexer/rustmacros_test.go: TestRustMacroArgumentTypes/a typed closure parameter in a nested function | covered | pass | 5 |
| A closure parameter with the name of a type in a nested function | internal/indexer/rustmacros_test.go: TestRustMacroArgumentTypes/a closure parameter with the name of a type in a nested function | covered | pass | 5 |
| A closure parameter with the name of an import | internal/indexer/rustmacros_test.go: TestRustMacroArgumentNames/a closure parameter with the name of an import | covered | pass | 5 |
| The import outside the arguments that hide it | internal/indexer/rustmacros_test.go: TestRustMacroArgumentNames/the import outside the arguments that hide it | covered | pass | 5 |
| A pattern of more than one name with the name of a type | internal/indexer/rustmacros_test.go: TestRustMacroArgumentNames/a pattern of more than one name with the name of a type | covered | pass | 5 |
| Callers lists the file | internal/indexer/rustmacros_test.go: TestRustFileRootMacroCalls/the file as the caller; internal/query/file_caller_test.go: TestFileCallerRows | covered | pass | 5 |
| The JSON row of a file | internal/query/file_caller_test.go: TestFileCallerRows | covered | pass | 5 |
| Callees of the file | internal/query/file_caller_test.go: TestFileCallerRows | covered | pass | 5 |
| Impact reaches the file | internal/query/file_caller_test.go: TestFileCallerRows | covered | pass | 5 |
| A closure in a macro at the top level | internal/indexer/rustmacros_test.go: TestRustFileRootMacroCalls/a closure in a macro at the top level | covered | pass | 5 |
| A method call on a typed closure parameter at the top level | internal/indexer/rustmacros_test.go: TestRustFileRootMacroCalls/a method call on a typed closure parameter at the top level | covered | pass | 5 |
| A closure parameter with the name of an import at the top level | internal/indexer/rustmacros_test.go: TestRustFileRootMacroCalls/a closure parameter with the name of an import at the top level | covered | pass | 5 |
| A macro in a function of the same file | internal/indexer/rustmacros_test.go: TestRustFileRootMacroCalls/a macro in a function of the same file | covered | pass | 5 |
| A sync after the macro changes | internal/indexer/rustmacros_test.go: TestRustMacroCallSyncEquivalence/the macro changes | covered | pass | 5 |
| A sync after the callee goes away in another file | internal/indexer/rustmacros_test.go: TestRustMacroCallSyncEquivalence/the callee goes away in another file | covered | pass | 5 |

### Not run

None.

## Verification runs

- exit 0: `mise exec -- go test -count=1 -run TestCGoParseRange ./internal/parser/cgo/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run TestMacroArgumentReferencePositions ./internal/indexer/mainstream/rustextract/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run TestRustMacroArgumentCalls ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run TestRustMacroArgumentsNotRead ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run TestRustMacroArgumentTypes ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run TestRustMacroArgumentNames ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run FuzzMacroArguments ./internal/indexer/mainstream/rustextract/` (round 5)
- exit 0: `env FUZZ_PKG=./internal/indexer/mainstream/rustextract FUZZ_TARGET=FuzzMacroArguments FUZZ_TIME=30s mise exec -- task test:fuzz` (round 5)
- exit 0: `mise exec -- go test -count=1 -run TestRustFileRootMacroCalls ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run TestFileCallerRows ./internal/query/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run 'TestRustMacroCallSyncEquivalence|TestSyncEqualsFreshIndex' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -run TestMatrix ./internal/indexer/capability/` (round 5)
- exit 0: `mise exec -- task test:golden` (round 5)
- exit 0: `mise exec -- task corpora:drift` (round 5)
- exit 0: `mise exec -- task indexer:revision:drift` (round 5)
- exit 0: `git status --short .changes/unreleased` (round 5)
- exit 0: `mise exec -- task test lint` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustFileRootMacroCalls/a closure in a macro at the top level' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustFileRootMacroCalls/a closure parameter with the name of an import at the top level' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustFileRootMacroCalls/a macro in a function of the same file' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustFileRootMacroCalls/a method call on a typed closure parameter at the top level' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustFileRootMacroCalls/the file as the caller' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentCalls/a call in a closure in macro arguments' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentCalls/a call to an imported function' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentCalls/a function call in an assertion' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentCalls/a function that the arguments declare' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentCalls/a macro inside the arguments of a macro' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentCalls/a macro with a path' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentCalls/a method call on a local of the function' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentCalls/a method call on a typed parameter' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentCalls/a method call on self in a macro of the project' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentCalls/a path call with a type' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentCalls/arguments in brackets' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentCalls/the provenance' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentNames/a closure parameter with the name of an import' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentNames/a pattern of more than one name with the name of a type' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentNames/the import outside the arguments that hide it' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentTypes/a call before a closure parameter with the same name and another type' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentTypes/a closure parameter with a written type' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentTypes/a closure parameter with no type and the name of a type' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentTypes/a closure parameter with the name of a type in a nested function' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentTypes/a closure parameter with the name of a typed parameter' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentTypes/a for pattern with the name of a type' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentTypes/a let binding in a block' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentTypes/a mutable closure parameter with a written type' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentTypes/a typed closure parameter in a nested function' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentTypes/two invocations declare one name with two types' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentsNotRead/a configuration predicate' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentsNotRead/a listed macro inside a macro that is read' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentsNotRead/a macro inside a listed macro' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentsNotRead/a name with a path' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentsNotRead/a pattern macro' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentsNotRead/arguments in braces' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentsNotRead/arguments in braces that parse as Rust' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentsNotRead/arguments of which one part parses' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentsNotRead/arguments that do not parse' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentsNotRead/eight invocations deep' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentsNotRead/nine invocations deep' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentsNotRead/the other calls of the function' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroArgumentsNotRead/tokens that the macro turns into text' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroCallSyncEquivalence/the callee goes away in another file' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestRustMacroCallSyncEquivalence/the macro changes' ./internal/indexer/` (round 5)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestFileCallerRows' ./internal/query/` (round 5)

## Dropped

None.

## Lens notes

- verify: unlisted-edge: a typed closure parameter in macro arguments whose name the code around declares with no known type, such as `for l in rows() { run!(\|l: &Line\| l.width()); }`. declareLocal first declares the unknown type in the child, so the two disagree and the call gets no edge. The same closure outside a macro gets no edge either, which is what the first requirement asks, so this is no defect. The requirement about locals says only `another type`, and Not covered lists the known type around, not the unknown one.
- verify: The case `a range that starts after its end` of TestCGoParseRange also passes without the StartByte check of ParseRange, because SetIncludedRanges of the binding refuses the same range and ParseRange returns that error. The behavior that the case names holds either way, so it is no finding.
- verify: Both read checks hold: `.github/workflows/fuzz.yml` names FuzzMacroArguments with its package, and `docs/LANGUAGE-CAPABILITY-MATRIX.md` line 252 states what is read and each limit of Not covered.
- verify: ver-1 rests on a read of the grammar and of the code, not on a run. The input is rare: a comment must stand between the closing delimiter and the semicolon of a top-level macro. A comment before the macro or after the semicolon is a sibling of the statement and does no harm.
- verify: The case `a whole parse after a range parse that fails` of TestCGoParseRange fails at the bounds check, before a range is set. It therefore does not reach the reset after a set range, and the case after a successful range parse is the one that proves the reset.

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
| R-12 | 3 | 5 | blocker | in-change | wrong-behaviour | ["artifact",["specs/graph-index/spec.md","Requirement: A Rust call in macro arguments gets its call edge"],"the rules for the receiver and the arguments SHALL be the same"] | resolved | resolved in round 5 from fixed 78e7882a791c23f8c8857a8d3abff28e5dadc0e0 | 3 |  | severity? should-fix 0.73 | A typed closure parameter in macro arguments gives a wrong edge to a call before it that uses a typed name of the function around it. In `fn f(l: &Line) { run!(l.width(), \|l: &Page\| l.count()); }`, where Line and Page both declare `width`, the child TypeEnv covers the whole invocation, so the lookup of `l` in `l.width()` stops at the child and gives Page. The call gets the edge f -> Page.width, and Line.width loses its caller. The same code in a plain call gives no edge, because one environment holds both types and the lookup gives none. The two requirements disagree on this input, and Not covered does not list it. |
| R-13 | 3 | 5 | should-fix | in-change | false-test | ["artifact",["proposal.md","Impact"],"`internal/indexer/capability/matrix.go`, `docs/LANGUAGE-CAPABILITY-MATRIX.md`: the Rust rows."] | resolved | resolved in round 5 from fixed 78e7882a791c23f8c8857a8d3abff28e5dadc0e0 | 3 |  |  | The file list of Impact is incomplete at head: neither it nor a task names corpora/observations.json. The locked corpus pydantic/pydantic holds 131 Rust files, with calls in macro arguments such as `format!("Url('{}')", self.serialized(py))` in pydantic-core/src/url.rs. The new call edges change its recorded edge counts. The corpora workflow runs on each pull request that touches internal/indexer, so task corpora:drift fails there with the graph correct. Task 4.2 runs the golden suite only, and task 4.4 does not run corpora:drift. |
| R-14 | 3 | 5 | should-fix | in-change | false-test | ["artifact",["specs/graph-index/spec.md","Scenario: A closure parameter with the name of a typed parameter"],"holds `line.width();` and `run!(\|line\| line.trim());`"] | resolved | resolved in round 5 from fixed 78e7882a791c23f8c8857a8d3abff28e5dadc0e0 | 3 |  |  | No planned case has a call on a typed local after a macro invocation, so no test fails when the macro case does not put the old TypeEnv back. The scenario about the typed parameter holds `line.width()` before the macro, and the call walk goes in source order. In TestRustMacroArgumentNames the call after the macro is a bare call, which reads only bodyNames. With the restore missing, `run!(\|line\| line.trim()); line.width();` loses an edge of today. |
| R-15 | 3 | 5 | should-fix | in-change | false-test | ["artifact",["design.md","D1: A second parse of the byte range of the arguments"],"For that one invocation the extractor parses a second copy that is one byte longer."] | resolved | resolved in round 5 from fixed 78e7882a791c23f8c8857a8d3abff28e5dadc0e0 | 3 |  |  | No test checks that an invocation at the last byte of a file gives its edge. D1 plans a second copy, one byte longer, for this case. The one planned input is a fuzz seed, and the fuzz properties allow missing references, so the seed passes when the extractor drops the invocation. |
| R-16 | 3 | 5 | should-fix | in-change | false-test | ["artifact",["specs/graph-index/spec.md","Requirement: A name that macro arguments bind hides an import in those arguments only"],"A function, a type or a `use` declaration in the arguments SHALL hide an import of its name in the same way."] | resolved | resolved in round 5 from fixed 78e7882a791c23f8c8857a8d3abff28e5dadc0e0 | 3 |  |  | The requirement says that a function or a type in the arguments hides an import of its name, and no scenario or planned case declares one with that name. Task 2.5 tests a `use` declaration and a parameter of a declared function, and not the name of the function or of a type. The walk that becomes a shared method compares each function item with the function that it starts at, so this branch changes with the move. |
| R-17 | 3 | 5 | should-fix | in-change | false-test | ["artifact",["specs/graph-index/spec.md","Requirement: Macro arguments that are not Rust give no edge"],"IF macro invocations nest more than eight deep, THEN the indexer SHALL record no call from the ninth invocation or from one inside it."] | resolved | resolved in round 5 from fixed 78e7882a791c23f8c8857a8d3abff28e5dadc0e0 | 3 |  |  | The two depth scenarios nest `dbg!` directly in `dbg!`. No case reaches the ninth invocation through a function that macro arguments declare, where D3 says that the depth goes on. That path goes through the nested loop of readCalls and not through the walk of the arguments. An implementation that starts the count again for each nested function passes every planned test, and records a call that the requirement forbids. |
| R-18 | 3 | 5 | suggestion | in-change |  | ["artifact",["design.md","D5: The names that the arguments declare"],"`\|mut item\|` is a pattern of another form: `TypeEnv` does not get the name, but `bodyNames` does"] | resolved | resolved in round 5 from fixed 78e7882a791c23f8c8857a8d3abff28e5dadc0e0 | 3 |  |  | An untyped `\|mut item\|` gets no entry in the child TypeEnv (D5), so a lookup falls back to the parent. In a function with the parameter `line: &Line`, `run!(\|mut line\| line.width())` gets an edge to Line.width through the outer type. The requirement counts `mut` as a pattern of one name, and the two items of Not covered name only patterns that are no single name, so a reader takes this case as handled. |
| R-19 | 3 | 5 | suggestion | in-change |  | ["artifact",["design.md","D2: An optional interface for the range parse"],"Each of the fifteen test stubs of the interface needs it"] | resolved | resolved in round 5 from fixed 78e7882a791c23f8c8857a8d3abff28e5dadc0e0 | 3 |  | severity? should-fix 0.64 | D2 rejects a third method of Parser because fifteen test stubs need it. At head, a search for each `Parse(` method in the Go files finds 13 test implementations: 11 stubOversizedParser, countingParser and stubParser. The reason still holds, only the number is wrong. |
| R-20 | 3 | 5 | suggestion | in-change |  | ["artifact",["design.md","Invariants"],"I5: A sync leaves the same nodes and edges as a fresh index of the same tree, also for a call edge whose source is a file node."] | resolved | resolved in round 5 from fixed 78e7882a791c23f8c8857a8d3abff28e5dadc0e0 | 3 |  |  | I5 must hold for each sequence of edits, and its test has three fixed edits. The repository has a rapid property that compares a sync with a fresh index over random edits of Rust files, tests/t.rs among them. Its list of Rust declarations holds no macro, so no generated tree has a call edge from a file node, also not one whose callee appears in another file later. |
| R-21 | 3 | 5 | suggestion | in-change |  | ["artifact",["design.md","D5: The names that the arguments declare"],"With no type, `\|mut item\|` is a pattern of another form"] | resolved | resolved in round 5 from fixed 78e7882a791c23f8c8857a8d3abff28e5dadc0e0 | 3 |  | severity? should-fix 0.75 | D5 says that TypeEnv does not get the name of an untyped `\|mut item\|`. In a function with the parameter `line: &Line`, `run!(\|mut line\| line.width())` then takes the type of the outer `line`, and the call gets an edge to Line.width. A plain closure does the same. Not covered lists this only for a pattern that is no single name, and the requirement counts a name with `mut` as one name. |
| R-22 | 5 | 5 | blocker | in-change | false-test | ["path","internal/parser/cgo/parse_range_test.go",92] | fixed | bc40fe9cb33d1141027aefc521ae317da3535760 | 5 |  | scope? beyond-scope 0.62 | The case `a whole parse after a range parse that fails` cannot see a missing reset. Its range ends after the shortened source, so the bounds check of ParseRange refuses it before SetIncludedRanges runs. The parser never has a range, and the whole parse works with the reset removed, or with a reset on success only. Design D2 and I3 state the reset also after a parse that fails, and no other case proves that. |
| R-23 | 5 | 5 | blocker | in-change | unmet-requirement | ["path","internal/indexer/mainstream/rustextract/macroargs.go",132] | fixed | aa2162618f55783cb67d18624871de3b57036077 | 5 |  | severity? should-fix 0.87 | A top-level macro with a comment between its closing delimiter and its semicolon gives no edge. In `check!(setup()) /* note */;` the comment is a grammar extra, so the expression_statement has two named children, the macro_invocation and the block_comment. collectRootMacros unwraps the statement only when it has exactly one, so it skips the macro. The same line in a function body gives its edge, because collectCalls walks every descendant. `Not covered` of design.md does not list this input. |
| R-24 | 5 | 5 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A call in a macro at the top level of a file has the file as its caller"] | fixed | aa2162618f55783cb67d18624871de3b57036077 | 5 |  |  | the requirement 'A call in a macro at the top level of a file has the file as its caller' is PARTIAL: All ten scenarios hold and each has a test that fails without its behavior. The sentence `the indexer SHALL record each call in them with the file node as the caller` breaks on one input: `check!(setup()) /* note */;` at the top level gives no edge, because collectRootMacros skips an expression_statement with a second named child, the comment (ver-1). |

## Reviewed files

| path | content | patch |
|---|---|---|
| .changes/unreleased/Features-20261228-073514.972839000.yaml | a115ea5e28a16cc48aa8470167fb1605cafa1805 | sha256:802e390ff976c8c530d4c4233725e48d5bef624aca46a8cca70176266dd0d99a |
| .github/workflows/fuzz.yml | 13fcd9ac3ba2bc6e600e807f78412d2a23650f35 | sha256:998a330ffac961068d1d09ed272f50cce11c31dbc528dbda294b6b8c249c3724 |
| docs/LANGUAGE-CAPABILITY-MATRIX.md | b037953d68f41324201dd63df0a58ddf48fc3d25 | sha256:417c2692a76caf4bc17b57b7828364924df670e4626f39ae9ebc5f66dc509868 |
| internal/indexer/capability/matrix.go | f072e549965094c99234fb82fbd746e5370df999 | sha256:fa8d8f851fa275e5d8619d7c52267193387b89688f7c33e8bf776bde95a42c4e |
| internal/indexer/mainstream/rustextract/macroargs.go | ed73cb87d9fe35c3966a7288f35ce17f34c531e0 | sha256:2a7ebc0bc06958bfdf0761a92a1f709de05fa588a6aa321377418b23e2ed2880 |
| internal/indexer/mainstream/rustextract/macroargs_test.go | 987c9786020a06e42a637152746b25f5d2f9117e | sha256:3b81012edb1ed3c292bd0c8865802b333e2a9afa8354161c9249a09ca5887e7c |
| internal/indexer/mainstream/rustextract/names.go | edb49fdf70556261ba00aff42341c697afe30d79 | sha256:391556c0ec42b42967993e2a072d64ebda47d35ec9fe684005c1a725c5cf4d9d |
| internal/indexer/mainstream/rustextract/rustextract.go | a87baa608c0ff449e5c17fc75cec293ec53d0080 | sha256:d35d6ed3b7a8d38e80fb8d56764e5320ab508b68e50fc8c91f8a7600c83b00d8 |
| internal/indexer/mainstream/rustextract/rustextract_test.go | 940f007dceb4568c0c900c2e004ff28f10a0b517 | sha256:ad552961a42d92251b53c5d4b468a65b1dc7bbc86dcd7b61a3eb9d44e49d2506 |
| internal/indexer/mainstream/rustextract/typeenv.go | a291286b5ab0fd4f4ee3a6b8e420ce0a53f4d713 | sha256:bf736fe2c6937df60e63bfff632aefdf3ebfb861a4d535b3324d2442bf462ed4 |
| internal/indexer/mainstream/rustextract/types.go | 2d27d8a1f7b0d364cb20496aee91c1843b1f394e | sha256:1fbec29355490d2dc2c397dac72e44f1ae45d9c4c1107992b256892c3454293c |
| internal/indexer/rustmacros_test.go | c9ddfd31ac681854460970074b2feb34aa9dda21 | sha256:420222eb0c34ee681b59bebd60d5b5e80824c90721e1c240dddb18072a5cff63 |
| internal/indexer/sync_property_test.go | aece530a3a85671f8146b8da7fab1cd6f8af144a | sha256:0cbe74e85047479e8a14a885fcfa99bb128da897cba787176fc49166e46ce288 |
| internal/parser/cgo/parse_range_test.go | 0f500346fffcbfef5a0cbcf2e5f20007fb7bd4eb | sha256:da159b7147df1e50fb7985038a42e31d0416b4db679d6f82cc4982b4549cc5ab |
| internal/parser/cgo/parser_cgo.go | f7b5168a00fcc203402f79aed13c414bc4c270cc | sha256:3e7f43b9e626cd49d6d7c54dd8e497e935268b31558bd122714081295b181ff5 |
| internal/parser/parser.go | 94fe35abf1161d3b88b112c417fd0460120dcde7 | sha256:bb434d61a22a2a820bd3bc9f480996b3f2dfb5cc7daccc9818d64b9da24d4a6e |
| internal/query/file_caller_test.go | f3ebc97c5e66a043db20c5c3587d6be5e6f8ef7f | sha256:f2d0c9b7ea4eb32d4566aa4626c518e0c0208f00c765988d243ba6658117cc33 |
| internal/schema/extractor_revision_gen.go | 2aede4b8c75684a5d02baff96adb5601d83aff44 | sha256:cbe7527f533718936b76b131e80db276e83a1f48c28ef03ab12cb9c21ded5ba5 |
| openspec/changes/rust-macro-argument-calls/.openspec.yaml | 2df566717353a3b60b8c2a4c877a5a331cd1c708 |  |
| openspec/changes/rust-macro-argument-calls/clarify.md | 11c40d57c7b3f0d51be14c75746bfab2e8d56a48 |  |
| openspec/changes/rust-macro-argument-calls/design.md | d4157cd1f7532bddc377c48e65d2aa044458c5ac |  |
| openspec/changes/rust-macro-argument-calls/explore.md | 8781b18b27bc4de287e3670bccc7a08ec395c7f0 |  |
| openspec/changes/rust-macro-argument-calls/proposal.md | 5ce0cac2f94ddbaa2dcf61b6f89bf086b085f561 |  |
| openspec/changes/rust-macro-argument-calls/specs/graph-index/spec.md | 5967853b84fae7e7d33bf678fc047b4af2f49802 |  |
| openspec/changes/rust-macro-argument-calls/tasks.md | sha256:39d7f983ffaae332cf856bbad8d707c97fca96250b7e0eb610826d8c02627455 |  |
| openspec/review.json | absent |  |

## Plan review (2026-12-27)

Verdict approve at head 78e7882a791c23f8c8857a8d3abff28e5dadc0e0.

### Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

### Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.
