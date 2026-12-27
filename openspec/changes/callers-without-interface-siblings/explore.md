---
name: callers-without-interface-siblings
mode: short
status: adopted
recall: done
---
# Exploration: callers-without-interface-siblings

## Problem

Question: Which of `callers`, `impact` and `affected` stop listing the callers of another type's method of the same name, when the two types share an interface, and what must a user then be able to read?

Why: `codegraph callers` on `File.Reset` lists `closeSocket`, which calls only `Socket.Reset` and cannot reach `File.Reset`. In pebble the rule adds 6,206 wrong callers and 15 right ones (#583).

If nothing is done: An agent that asks who calls a method gets a list where 3 of 10 rows are wrong in a repository with many interfaces, and `callers` and `node` disagree about the same method.

- K1: The other direction of the issue, to store interface methods and the calls through them, is not part of this change.
- K2: No code of a non-test Go file under `internal/indexer` changes. Such a change raises the indexer revision, and each index is rebuilt one time. A change of a comment does not count.
- K3: The `implements` edges stay in the graph, and `explore` keeps its use of them.

## Assumptions

| id | assumption | if false | status | evidence | memory |
|---|---|---|---|---|---|
| A1 | The callers that the rule adds are almost never right in `callers` and `impact`. | The removal loses right rows | tested | Compared with the `scip-go` answer key, where a call through an interface counts as a call of each implementation. `impact` at depth 2 gains 3,575 right and 63,419 wrong rows in pebble, and 610 right and 33,578 wrong rows in hugo | none: a measurement that the design holds |
| A2 | The 15 right callers of pebble are no interface calls. | The rule does the work that it was written for | tested | Each call site was read. Each one is a direct call on a receiver whose type the index does not know: a local from a call with several results, a local that holds a field, or an element of a slice | none: a fact of the code |
| A3 | No golden file, wire transcript, UI test or semantic case holds a row that the rule adds. | The change must update them | tested | A build with the rule switched off passed the golden, wire, `internal/mcp`, `internal/uiserver`, `internal/cli` and semantic suites. In `internal/query` three tests failed, one for each command | none: a fact of the code |
| A4 | `node` and `explore` do not use the rule. | They change too | tested | `codegraph node Close --file file.go` lists one caller where `callers` lists two. `dispatchSiblingIDs` has three call sites, all in `callers`, `impact` and `affected` | none: a fact of the code |
| A5 | A call through an interface value is no caller of an implementation in any language with `implements` edges. | The text for users is wrong for a language | tested | A small project in each of Go, Java, C#, TypeScript, TSX, Rust, PHP, Swift and Kotlin. In Java, C#, PHP and Kotlin the call is a caller of the method of the interface. In the other five it has no edge | none: the capability matrix holds it |

## Choices

| id | question | answer | decided | hard | notice | shown |
|---|---|---|---|---|---|---|
| C1 | Does `callers` stop listing these callers? | Yes, and calls through an interface stay out of this change. | operator | no | yes | yes |
| C2 | Do `impact` and `affected` stop too? | Yes, in both. | operator | no | yes | yes |
| C3 | How does the capability document say what is left? | The column `Dispatch` of the document becomes `Implements edges`, and a new section says what a call through an interface value gives in each language. | agent | no | yes | yes |
| C4 | Does the Go descriptor in `internal/indexer/capability/matrix.go` change? | Only its comments, because of K2. The section is prose of the document and no gap of the descriptor. | agent | no | no | no |
| C5 | Where else does a user or an agent read the limit? | In the help of `affected`, in the MCP reference texts of `callers` and `impact`, and in the agent skill, which says today that these queries follow an interface call. | agent | no | yes | yes |

## Triggers

| trigger | answer | reason |
|---|---|---|
| stores | no | The stored graph, its keys and its format stay as they are |
| adds | no | The change removes code and adds no dependency, component or pattern |
| hard | no | The rule is query code of one binary, no stored data depends on it, and git holds the old version |
| visible | yes | |
| breaks | yes | |

## Walkthrough

- A user indexes a Go module. `File` and `Socket` each have `Close` and `Reset`, and both implement `Closer`.
- The user asks who calls `Reset`:

```
$ codegraph callers Reset
Reset has 2 caller(s):
2 definitions named "Reset": file.go:8, socket.go:6
  closeFile (function) file.go:10 (definition file.go:8)
  closeSocket (function) socket.go:8 (definition socket.go:6)
```

- The user changes `file.go` and asks which tests it reaches. `TestAny` calls `closeAny(File{})`, which closes the file through a `Closer` value, and it is not in the list:

```
$ codegraph affected file.go
1 affected test(s):
  TestFile (function) file_test.go:5
```

- `codegraph affected --help` says that a test that reaches the file only through an interface value is not listed.

## Risks

| id | risk | outcome | evidence |
|---|---|---|---|
| R1 | `affected` misses tests that it lists today. | accepted | The operator accepted it with C2. With interface calls counted, it finds 29% of the affected test files in pebble and not 37%, and 46% in hugo and not 69%. The share of right files in its list goes from 79% to 99%, and from 39% to 100% |
| R2 | An agent reads the shorter list as complete. | designed-out | C3 and C5 name the limit where the agent and the user read |
| R3 | A test that checks only for an absent row passes on an empty answer. | designed-out | Each scenario names the rows that the answer holds |

## Attack

| check | looked at | found |
|---|---|---|
| premise | A1 to A5, C1, C2 | none |
| old-data | C1, C2 and an index from before the change: the stored edges are the same, so the new binary answers from it without a rebuild | none |
| evidence | A1 to A5, C1, C2 against the conversation | none |
| cells | C1 to C5 | O1 |
| undecided | the walkthrough, R1 to R3 | none |
| unasked | C3, C5 | none |
| prior-art | None: `adds` is no | none |
| contradiction | K1 to K3, C2 and the main spec `graph-queries` | O2 |

## Objections

| id | against | claim | answer | evidence | shown |
|---|---|---|---|---|---|
| O1 | C5 | The operator will notice the new help text and did not see it. | fixed | The session showed the texts to the operator after it wrote the plan and before the plan review | yes |
| O2 | C2 | The main spec promises that a name with one definition keeps its output byte for byte. `impact flush` has one definition and loses the row `closeSocket`. | fixed | The change modifies that requirement and names the exception. The session showed it to the operator at the same time | yes |

## Not yet specified

None.
