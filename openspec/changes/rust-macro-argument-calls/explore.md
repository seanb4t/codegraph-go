---
name: rust-macro-argument-calls
mode: short
status: adopted
recall: done
---
# Exploration: rust-macro-argument-calls

## Problem

Question: How does the Rust extractor record a call that is written inside the arguments of a macro, such as `assert_eq!(free(), 1)`, without a false edge?

Why: `callers`, `callees`, `impact` and `affected` miss these calls in Rust repositories. A Rust test usually calls the code under test inside `assert!` or `assert_eq!`, so a tested function can show no test caller. Issue 478 reports it, and the search tool comparison of issue 473 waits for it.

If nothing is done: the gap stays, and the capability matrix does not name it.

- K1: The extractor runs no macro engine. It sees the text of the invocation, not the expansion.
- K2: A new edge must name a call that the source text writes. A false edge is worse than a missing edge.
- K3: An existing store must gain the new edges without a manual rebuild, so the implementation needs the extractor revision of issue 492 on `main`.
- K4: The grammar module is the one CGo dependency. The change adds no dependency.

## Assumptions

| id | assumption | if false | status | evidence | memory |
|---|---|---|---|---|---|
| A1 | The grammar keeps macro arguments as a flat `token_tree`, so the extractor finds no `call_expression` in them | Another cause hides the calls | tested | `collectCalls` (`rustextract.go:418`) records `call_expression` nodes only. In ripgrep 16.0.0 the trees of 105 files hold 3,809 macro invocations and no call node below one | none: the code and the grammar hold it |
| A2 | The text between the delimiters of a macro invocation parses again as a Rust expression in nearly every case | The second parse finds little, and a token scan is needed | tested | Throwaway prototype on ripgrep 16.0.0: 3,808 of 3,809 invocations parse with no error. The one that fails is `serde_json::json!({...})`, and it gives no reference | none: the design holds it |
| A3 | The edges that the second parse adds are true calls | The change adds false edges, which K2 forbids | tested | ripgrep 16.0.0: 1,003 call edges today, 1,044 with the prototype. serde_json 1.0.157: 456 today, 535 with it. Each of the 41 and each of the 80 new edges has the callee's name as a call on the line that the edge cites, and I read each distinct one of ripgrep | none: the design holds it |
| A4 | A list of standard macros is enough | Project macros carry most of the gain | broken | serde_json 1.0.157: a list of the standard macros (assert, print, format, write, vec, dbg, panic, log and anyhow families) adds 2 edges. Every macro that parses adds 79, and 78 of the 80 changed edges are in `tri!`, a macro of the project. On ripgrep both give the same 41 | none: the design holds it |
| A5 | A parse of only the byte range of the token tree keeps the line and the column of each node, so no position needs a mapping | Each position needs an offset, or the text needs padding | tested | The Go binding has `Parser.SetIncludedRanges`. A prototype that parses the range of the token tree and one semicolon gives the same 1,044 edges on ripgrep as a prototype that pads the text with newlines and spaces. Full index of ripgrep, the lowest of 21 runs on a busy machine: 209 ms today, 232 ms with the range parse, 284 ms with the padding | none: the design holds it |
| A6 | The change fixes the real case of the issue, `unwrap_begin` in ripgrep `tests/json.rs` | The proposal must say that it does not | broken | With the prototype `callers unwrap_begin` still shows 0. The call is `msgs[0].unwrap_begin()` inside `assert_eq!` inside `rgtest!(basic, \|dir, cmd\| {...})` at the file root. Three things stop it. The macro is at the file root, so no function holds the call. The receiver `msgs[0]` is an index expression with no known type. The resolver never matches a method by its name alone (`LocalAlias`, `goextract/typeenv.go:168`). The repro of the issue works: `callers free` lists `plain_free` and `macro_free`, and `callers width` lists `macro_method` | none: the proposal holds it |
| A7 | Macros at the file root add many edges | The gain of a file as a caller is small | broken | ripgrep: 402 invocations at the file root hold 2,735 call references, and they add 4 edges, each with the file as the caller. serde_json: 0 edges. The calls need the types of closure parameters and of imported names, which is the gap of issue 344. The operator chose to record them all the same (C2) | none: the proposal holds it |
| A8 | Arguments in braces, such as `lazy_static! { ... }`, add edges | Skipping them loses calls | broken | ripgrep 16.0.0 and serde_json 1.0.157: the prototype gives the same count of call edges with and without the arguments in braces, 1,048 and 535 | none: the design holds it |
| A9 | A file can be the caller of a call edge without a change to a query | A query fails or hides the edge | tested | Prototype store of ripgrep: `codegraph callers json_decode` prints `tests/json.rs (file) tests/json.rs:1`, `callers --json` gives a caller with `"kind":"file"`, and `callees tests/json.rs`, `impact json_decode` and `node json_decode` list the file. No language gives a file as a caller today: a call at the top level of a Python or TypeScript file gets the variable that it initializes as its caller, or no edge | none: the proposal holds it |

## Choices

| id | question | answer | decided | hard | notice | shown |
|---|---|---|---|---|---|---|
| C1 | Which macros does the extractor read? | "Every macro that parses". Each macro whose arguments in parentheses or brackets parse as Rust with no error. A short list of macros that never run their arguments is skipped (C6). | operator | no | yes | yes |
| C2 | What happens to the calls in a macro that is an item at the file root, such as `rgtest!(name, \|dir, cmd\| { ... })`? | "File as the caller". The call edge has the file node as its source. | operator | yes | yes | yes |
| C3 | Which provenance does an edge from macro arguments get? | "ast". The same as a call outside a macro. | operator | no | no | yes |
| C4 | The change does not fix `unwrap_begin`, the real case of the issue (A6). What does the proposal do? | "Say so, file a follow-up". The proposal states it. Issue 514 asks for a method call on a receiver of unknown type. | operator | no | yes | yes |
| C5 | How does the extractor find the calls? | A second parse of the byte range of the token tree with included ranges, and the same call walk as outside a macro. No scan of tokens, and no padded copy of the text. | agent | no | no | yes |
| C6 | Which macros are in the skip list? | The macros whose arguments can look like a call and are none: `cfg`, `stringify`, `quote`, `quote_spanned`, `parse_quote`, `parse_quote_spanned`, `asm`, `global_asm`, `naked_asm`, and the pattern macros `matches`, `assert_matches` and `debug_assert_matches`. The last path segment of the macro name decides. A macro that takes only literals, such as `include_str` or `env`, needs no entry, because its arguments hold no call. | agent | no | no | yes |
| C7 | Does the extractor read arguments in braces, such as `lazy_static! { ... }`? | No. They hold items and statements more often than expressions (A8). | agent | no | no | yes |
| C8 | How deep does the extractor follow a macro inside the arguments of a macro? | 8 levels. A deeper invocation is skipped. | agent | no | no | yes |
| C9 | Does a name that is declared inside the arguments count as a local? | Yes. A closure parameter, a `let` and a `for` pattern in the parsed arguments, each with a pattern that is one name, go into an environment of that invocation, whose parent is the environment around it. A call in those arguments on such a name follows the rules for a local, and no lookup outside the arguments changes. | agent | no | no | yes |
| C10 | Which macros outside a function body and outside the file root does the change read? | None. A macro in a `const` or `static` initializer or in an inline `mod` block stays unread, as a plain call there does today. A macro in a closure or in a nested function of a body is read, and the enclosing function is its caller, as for a plain call there today. | agent | no | no | yes |
| C11 | How does the range parse reach the parser? | An optional interface in `internal/parser` that the CGo parser implements. The `Parser` interface keeps its two methods, so no test stub changes. The size limit of a parse holds for the range parse too. | agent | no | no | yes |

## Options

| choice | option | depends on | source |
|---|---|---|---|
| C2 | Leave the calls out, and name the gap in the capability matrix. No call edge has a file as its source. | none | A7 |
| C2 | The file node is the caller. `callers` can list a file, which no language does today. | A9 | A7, A9 |
| C2 | A new node for each macro invocation at the file root, such as `rgtest!(basic)`, as the caller. It needs a new node kind in the store and in each output. | none | A7 |

## Triggers

| trigger | answer | reason |
|---|---|---|
| stores | no | The change adds edges of the kind `calls` that the store already holds. The revision number of issue 492 rises through its generator |
| adds | yes | |
| hard | yes | |
| visible | yes | |
| breaks | no | The change removes no node, no edge and no output field |

## Prior art

| id | problem | verdict | queries | sources | reason |
|---|---|---|---|---|---|
| P1 | Find the calls inside the arguments of a Rust macro with a syntax tree only | borrow | "tree-sitter Rust grammar macro invocation arguments are an opaque token_tree: how syntax-only tools find function calls inside macro arguments"; "static analysis tool that parses Rust macro call arguments as expressions on a best-effort basis and falls back to tokens" | https://github.com/scanoss/reach/blob/v0.55.0/callgraph/rust_parser.go https://github.com/scanoss/reach/blob/v0.55.0/LICENSE | A Go tool with the same grammar parses only the byte range of the token tree and one semicolon after it, with `SetIncludedRanges`, so each node keeps its position in the file. It takes `(..)` and `[..]` arguments that parse with no error, and it skips macros that never run their arguments (`stringify`, `quote` and its family). MIT. The change takes the pattern and writes its own code |
| P2 | Handle arguments that are not Rust expressions | borrow | the same queries | https://github.com/returntocorp/semgrep/pull/8928 https://github.com/rust-lang/rustfmt/issues/5183 | semgrep parses the text of the arguments again as an expression. If that parse fails, it keeps its old result. rustfmt parses arguments in parentheses and brackets as Rust and leaves arguments in braces alone. Both skip what does not parse, and neither guesses |

## Walkthrough

1. A user has the crate of issue 478, with two more functions. `src/lib.rs` holds:

   ```rust
   pub struct Line { end: usize }
   impl Line { pub fn width(&self) -> usize { self.end } }
   pub fn free() -> usize { 1 }
   pub fn plain_free() -> usize { free() }
   pub fn macro_free() { assert_eq!(free(), 1); }
   pub fn macro_method(l: &Line) { println!("{}", l.width()); }
   pub fn nested(l: &Line) { assert!(vec![l.width()].len() == free(), "{}", format!("{}", free())); }
   pub fn local_in_macro() { let l = Line { end: 1 }; dbg!(l.width()); }
   ```

2. With the version before the change, `codegraph callers free` lists `plain_free` only, and `codegraph callers width` lists no caller.
3. The user upgrades and runs `codegraph sync`, or the daemon runs it. The store has a lower indexer revision than the binary, so the sync builds the graph from scratch one time.
4. `codegraph callers free` now prints:

   ```
   free has 3 caller(s):
     macro_free (function) src/lib.rs:5
     nested (function) src/lib.rs:7
     plain_free (function) src/lib.rs:4
   ```

5. `codegraph callers width` lists `local_in_macro`, `macro_method` and `nested`. `codegraph callees nested` lists `free` and `width`.
6. In ripgrep, `tests/json.rs` holds `rgtest!(basic, |dir: Dir, mut cmd: TestCommand| { ... json_decode(&cmd.stdout()) ... })` at the file root. `codegraph callers json_decode` prints a file as the caller:

   ```
   json_decode has 1 caller(s):
     tests/json.rs (file) tests/json.rs:1
   ```

   `codegraph callers json_decode --json` gives `{"name":"tests/json.rs","kind":"file","filePath":"tests/json.rs","startLine":1}`, and `codegraph callees tests/json.rs` lists `json_decode`.
7. `codegraph callers unwrap_begin` still prints 0 callers. The call is `msgs[0].unwrap_begin()`, and the type of `msgs[0]` is unknown.
8. A macro of the project works the same: in serde_json, `tri!(self.parse_whitespace())` gives `parse_whitespace` its caller.
9. `cfg!(any(unix, windows))` gives no edge to a function named `any`, because `cfg` is in the skip list.

## Attack

| check | looked at | found |
|---|---|---|
| premise | C1, C2, C5, C9, A2, A3, `rustextract.go:418-480`, `rustextract/typeenv.go:52-204`, `goextract/typeenv.go:135-166` | O1, O2 |
| old-data | K3, the triggers, the archived change `extractor-revision-rebuild` | none |
| evidence | A1 to A9 against the edge dumps and the conversation: the four answers of the operator are C1 to C4, word for word | O3 |
| cells | C1 to C11 | O4 |
| undecided | The walkthrough steps 1 to 9, the constraints K1 to K4 | O5 |
| unasked | C2, C9, C11 against the question | none |
| prior-art | P1 and P2 against the pages that I opened | none |
| contradiction | A7 against C2, K2 against C1, C4 against the question | O6 |

## Objections

| id | against | claim | answer | evidence | shown |
|---|---|---|---|---|---|
| O1 | C1 | A macro of a project can read `name(args)` as something that is no call, such as a definition. The extractor then writes a call edge to a function `name` that nothing calls there, against K2 | accepted | The operator chose "Every macro that parses" over "Standard macros only", whose text named this risk. On two corpora each new edge is a true call (A3). C6 skips the known macros of this kind | yes |
| O2 | C9 | Without C9, a local that is declared inside the arguments is no local for the extractor. A call `x.m()` on it becomes a call on a type named `x` | fixed | C9 is new. `goextract.Receiver` gives a name that is not declared as a candidate type (`goextract/typeenv.go:153-165`). The prototype did not add these names and gave no false edge, because no type has the name of a local | yes |
| O3 | A3 | The check of the 80 edges of serde_json is a script that finds the callee name as a call on the cited line. It does not prove that the edge goes to the right declaration of that name | accepted | The callee is found by the same pass 2 rules as a call outside a macro. I read each distinct new edge of ripgrep by eye, and 78 of the 80 of serde_json are calls on `self` in one macro | yes |
| O4 | C2 | A file as a caller is hard to undo, because scripts and agents read the output of `callers` | fixed | C2 has `hard: yes` and three options. A9 shows each query with a file as the caller | yes |
| O5 | C10 | The walkthrough shows macros in function bodies and at the file root. No choice said what happens to a macro in a `const` initializer or in an inline `mod` block | fixed | C10 is new: these stay unread, as plain calls there do today. `collectCalls` (`rustextract.go:418`) walks each descendant of a body, so a closure and a nested function are read already | yes |
| O6 | C2 | A7 says that file-root macros add 4 edges on ripgrep and none on serde_json, and C2 records them. The cost is a new shape of output for a small gain | accepted | The operator saw both numbers in the question and chose "File as the caller". Issue 344 raises the gain, because most of these calls go to imported names | yes |

## Not yet specified

None.
