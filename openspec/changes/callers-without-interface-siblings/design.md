# Design

## Context

`dispatchSiblingIDs` in `internal/query/traverse.go` takes a method and returns the methods of the same name on every other type that shares an interface with its type. It compares names only, and does not ask whether the interface declares the method. `callers` uses it for each definition, and `impact` and `affected` use it for each symbol at each step of the walk.

The rule was written so that a call through an interface reaches each implementation (RES-02). It cannot do that. A call through an interface value either has no stored call, or has a stored call of the method of the interface, and the rule reads neither. It only joins the direct callers of one implementation to another implementation.

The rule against the `scip-go` answer key. A right row reaches the definition by a direct call or through an interface call:

| Query | Repository | Right rows from the rule | Wrong rows from the rule |
|---|---|---|---|
| `impact`, depth 2 | pebble | 3,575 | 63,419 |
| `impact`, depth 2 | hugo | 610 | 33,578 |
| `affected`, test files | pebble | 1,634 | 1,864 |
| `affected`, test files | hugo | 3,042 | 14,992 |

For `callers`, issue #583 counts 6,206 wrong rows and 15 right ones in pebble, against direct calls.

`affected` is the one query where the removal has a real cost, because a wide walk finds many right tests by chance:

| Repository | Precision with the rule | Precision without | Recall with the rule | Recall without |
|---|---|---|---|---|
| pebble | 0.793 | 0.993 | 0.373 | 0.289 |
| hugo | 0.385 | 1.000 | 0.686 | 0.464 |

## Goals / Non-Goals

**Goals:**

- One answer to "who calls this method" in `callers`, `impact`, `affected` and `node`.
- A user reads the limit on interface calls at the place where the short answer appears.

**Non-Goals:**

- A better recall of `affected`. That needs the calls through an interface in the graph.

## Decisions

### D1: The rule goes away in all three queries

`callers`, `impact` and `affected` read only the reverse index of the stored calls. `dispatchSiblingIDs` is deleted, and with it the two extra scans of the edges that each query makes for it.

Alternatives:

- Keep the rule only for a method that the interface declares. `closeSocket` calls `Close` of a `Socket`, and `Closer` declares `Close`, but the call still cannot reach `Close` of a `File`. The rule is wrong for these methods too.
- Keep the rule in `affected`, where it finds more tests. Its additions are mostly wrong, 14,992 of 18,034 test files in hugo, and the three queries would disagree about the same method. Sean decided against it.
- Mark the added rows as possible callers. This adds a field to a shape that agents read, for rows that are wrong with few exceptions.

### D2: The index of the containing types returns only the owners

`buildContainsIndex` returns the members of each type and the owner of each member. Only the rule reads the members. The function returns only the owners after the change, and `internal/query/detail.go` and `internal/query/seeding.go` drop the unused value.

`BuildImplementsIndex` and `implementedInterfaces` stay, because `explore` uses them to shorten the source of similar types.

### D3: The tests index real source

The three tests that pin the rule build a graph by hand. New tests index a small Go module, and one small Java package, so that they also cover what the indexer stores for an interface call. Each test compares the whole list of rows, so an empty answer fails. The test of `callers` also compares the callers in the node detail of the same method.

A property test draws a graph with types, interfaces and methods of the same name. It requires equal answers with and without the `implements` edges. The drawn callers include functions of `_test.go` files and chains of two calls. The test counts, for each of the three queries, the runs with a row that the rule would add to, and fails when one of the counts is zero.

### D4: The limit is written where the short answer appears

- The help of `codegraph affected` says that a test that reaches a file only through an interface value is not listed.
- The MCP reference texts of `callers` and `impact` say that a call through an interface value is no caller of an implementation, and that a query for the method of the interface can find it in some languages, when the index knows the type of the value.
- The agent skill says today that `impact` finds the call sites behind an interface, and that `explore` resolves the call graph across that hop. Neither is true. The skill keeps its three examples, because a test fixes their number, and the two claims become correct.
- `docs/LANGUAGE-CAPABILITY-MATRIX.md` renames its column `Dispatch` to `Implements edges`, with the same values. A new section `Calls through an interface value` says what such a call gives in each language: a caller of the method of the interface in Java, C#, PHP and Kotlin, and nothing in Go, TypeScript, TSX, Rust and Swift. In the first four languages this holds only when the index knows the type of the value: `r.run()` on a parameter `Runner r` is such a call, and `runners.get(0).run()` is not. The section also names `callers`, `impact`, `affected` and `node`.
- `docs/AGENT-CAPABILITIES.md` names the axis `dispatch` of that document in one line, which takes the new name.
- `README.md` says under the table of the languages that a call through an interface value is no caller of an implementation in `callers`, `impact` and `affected`, and links to the new section. The tier name `no interface dispatch` changes to match the new column.

Alternative: put the section into the gap lists of the languages. Each gap is a string of `internal/indexer/capability/matrix.go`, a new string raises the indexer revision, and each index is then rebuilt for a sentence.

### D5: The descriptor keeps its field name

`internal/indexer/capability/matrix.go` changes only in comments: the field `Dispatch` says that it stands for the `implements` edges and for the column of the new name. A new field name raises the revision too.

## Risks / Trade-offs

- [`affected` lists fewer tests, and a user who runs only those tests misses a failure] → The help names the limit. The list was never complete: it found 37% of the affected test files in pebble before this change.
- [For some changed files `affected` goes from many tests to none, for example `hugofs/noop_fs.go` in hugo from 341 test files to 0, of which 297 were right] → The same limit and the same help text. Calls through an interface in the graph would bring them back with evidence.
- [A reader of the changelog takes the shorter lists for a defect] → The changelog fragment says what is no longer listed.

## Requirement map

| Requirement | Decision |
|---|---|
| Callers and impact follow only stored calls | D1, D2, D3 |
| Affected follows only stored calls | D1, D3 |
| A call through an interface value is no caller of an implementation | D1, D3, D4 |
| A name with one definition keeps its output | D1 |

## Reuse

- The tests in `internal/query/interface_calls_test.go` (new) index their source with `treeEngine` of `internal/query/definitions_test.go`.
- The property test follows `TestQueryResultDoesNotDependOnNodeIDs` and the graph builder of `internal/query/definitions_test.go`.
- The help text of `internal/cli/affected.go` follows the `Long` text of `internal/cli/upgrade.go`.

## Invariants

- I1: The answers of `callers`, `impact` and `affected` are the same with and without the `implements` edges of the graph. Enforced: `internal/query/traverse.go`. Test: `TestAnswersDoNotDependOnImplementsEdges`.
- I2: `explore` still shortens the source of types that share an interface. Enforced: `internal/query/detail.go`. Test: `TestGoldensMatchLiveEngineOutput`.
- I3: No index is rebuilt. Enforced: `internal/schema/extractor_revision_gen.go`. Test: none: the required check of the indexer revision compares the hash of the sources, and task 3.1 shows that the file did not change.

## Not covered

- A call through an interface value as a caller of an implementation. The graph does not hold it, and its storage is the other direction of #583.
- A call through an interface value whose type the index does not know, such as `runners.get(0).run()`, a pattern variable or a `var` in a loop in Java. It has no stored call, so it is a caller of nothing, also not of the method of the interface.
- A direct call on a receiver whose type the index does not know, such as `d, err := Open()` and then `d.Close()`. The 15 right rows of pebble are such calls, and `callers` loses them.
- A measurement in a language other than Go. The Rust answer key of ripgrep holds no data on interfaces, and the other seven languages with `implements` edges have no answer key. Small projects in each language show that the direct callers stay.
