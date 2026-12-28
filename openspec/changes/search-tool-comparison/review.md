---
verdict: approve
phase: plan
reviewed_at: 2026-12-28T15:33:49+00:00
head: cf5963c0665019e4a7c5a3da094bb9a6b16ab0d1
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
| A benchmark of codegraph against rg and ast-grep on search accuracy and output size | goal | Callers are scored by calling function; Definitions are scored by location; The cost of an answer; The report explains its numbers |
| The corpora: "All three", which are pebble, ripgrep and the main source files of Cassandra | goal | Pinned inputs |
| The answer key: "Compiler indexers" | goal | An independent answer key |
| How codegraph is called: "MCP" | goal | The cost of an answer |
| The five scoring rules of C8: two recall numbers, results split by how many functions have the name, a fixed sample, an error stops the run, a key built on each run | goal | File rows have their own recall; The report explains its numbers; A fixed sample; An error is never an empty answer; An independent answer key |
| Document the methodology and the scoring | goal | task 6.1 |
| Add the task `bench:compare`. It asks codegraph, `rg` and ast-grep the same questions about three pinned repositories: pebble (Go), ripgrep (Rust) and the main source files of Cassandra (Java). | what-changes | Pinned inputs; A fixed sample; An error is never an empty answer |
| Score each answer against a key that compiler-based indexers make on each run. The key never comes from codegraph and is not committed. | what-changes | An independent answer key |
| Ask two questions: who calls function X, and where is function X defined. | what-changes | Callers are scored by calling function; Definitions are scored by location |
| Report precision, recall, output size in o200k tokens and in bytes, and latency for each tool. Report the index time and the fixed token cost of the MCP tools apart. | what-changes | The cost of an answer; The report explains its numbers; Callers are scored by calling function; File rows have their own recall |
| Run the comparison in the weekly publish job as a report that gates nothing. | what-changes | The comparison gates nothing |
| Document the method, the scoring rules, the known biases and the results in `docs/BENCHMARKS.md`, whether or not codegraph wins. | what-changes | task 6.1 |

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
| 1 | plan | pass | 5149ff86f9be333781cc7771409b3935c9c6a0a4 | 98633f3a36037475626ff41e36c0aee395a59d54b7aaee7dc297f26b15f96bb3 | b5d82edac42d | changes-requested | 18 | 0 | 0 | 0 |  |
| 2 | plan | check | cf5963c0665019e4a7c5a3da094bb9a6b16ab0d1 | 6958a1c9e829185afa9ebdcd5c9c39fa1891ac734f6fcf3cebf0289bb33a779d | 26fba763e9b4 | approve | 0 | 0 | 0 | 0 |  |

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
| R-1 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/search-comparison/spec.md","Requirement: An error is never an empty answer"],"IF a tool fails or its answer is not complete, THEN the run SHALL stop with an error"] | fixed | a92a80ed7ad77f4e028b47f249782b43f2c5ff77 | 1 |  |  | A search answer that codegraph cuts at 1000 rows is not detected. The header prints the count after the cut, so it always equals the rows, and 1000 is also the hard maximum. A short name such as get in Cassandra matches as a substring of names and qualified names and can pass 1000. |
| R-2 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/search-comparison/spec.md","Scenario: A row for another function with the same name"],"only the rows of that definition are scored"] | fixed | a92a80ed7ad77f4e028b47f249782b43f2c5ff77 | 1 |  | severity? should-fix 0.61 | The filter cannot select the rows of one overload. For overloads of one set, codegraph prints only the Overload column, which holds the parameter text and no line. A function of the key has a symbol, a file, a name line and a range, but no parameter text to compare. |
| R-3 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/search-comparison/spec.md","Requirement: An error is never an empty answer"],"IF a tool fails or its answer is not complete, THEN the run SHALL stop with an error that names the tool, the corpus and the question."] | fixed | a92a80ed7ad77f4e028b47f249782b43f2c5ff77 | 1 |  |  | An answer that codegraph cuts at its 1000-row ceiling passes the planned completeness check, because the header prints the number of rows after the cut. The run scores the cut answer and does not stop. |
| R-4 | 1 | 1 | blocker | in-change | wrong-behaviour | ["artifact",["specs/search-comparison/spec.md","Scenario: Codegraph has no such function"],"codegraph answers that the file holds no definition of the name"] | fixed | a92a80ed7ad77f4e028b47f249782b43f2c5ff77 | 1 |  |  | ped-2: Codegraph has two not-found errors. The scenario names only the one for a file with no definition. When the name is nowhere in the index, the answer is `symbol not found`, which the next scenario makes an error of another kind, so the first such function stops the run.; pap-3: The plan knows one answer for a function that codegraph does not have, but codegraph has two. When no file holds the name, it answers symbol not found and names no file. Read as an error of another kind, that answer stops the whole run. |
| R-5 | 1 | 1 | blocker | in-change | drift | ["artifact",["specs/search-comparison/spec.md","Requirement: The cost of an answer"],"the median time of an answer over five runs"] | fixed | a92a80ed7ad77f4e028b47f249782b43f2c5ff77 | 1 |  | severity? suggestion 0.64 | The comparison needs medians of times and sizes. Median helpers already exist in the runner's main package and in graphcluster, and the design moves none of them, so it adds another copy. |
| R-6 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D1: One Go program in `tools/bench/compare`"],"`-work` names a directory that keeps the checkouts and the archive between runs"] | fixed | a92a80ed7ad77f4e028b47f249782b43f2c5ff77 | 1 |  |  | pap-4: A second run with the same work directory cannot index. The kept checkout still holds .codegraph from the first run, and codegraph init refuses such a tree. A run that skips the step would measure an old index and have no index time.; ped-3: A second run with `-work` finds the index of the earlier run in the kept checkout, and no task removes it. `codegraph init` refuses an existing index, so the run fails; a run that ignores that error would measure the index of an older build. I4 checks the commit only. |
| R-7 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/search-comparison/spec.md","Requirement: Pinned inputs"],"each downloaded archive only after its SHA-256 matches the value in that list"] | fixed | a92a80ed7ad77f4e028b47f249782b43f2c5ff77 | 1 |  |  | The archive is kept between runs, and the planned checksum test covers only a fresh download. A kept archive that is cut or changed is the case where a check placed in the download step is skipped. |
| R-8 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"An answer that the program cannot read completely stops the run."] | fixed | a92a80ed7ad77f4e028b47f249782b43f2c5ff77 | 1 |  |  | No planned test reads an empty answer of codegraph. That answer has no header count and no table (`no callers found`, `no results found`), so a reader that demands a count stops the run on the first function with no stored caller. No planned case reads an answer of codegraph_search at all. |
| R-9 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/search-comparison/spec.md","Requirement: Definitions are scored by location"],"A line is right when it lies between the first line of a definition and the line of its name."] | fixed | a92a80ed7ad77f4e028b47f249782b43f2c5ff77 | 1 |  |  | The definition rule is a range of lines, and no scenario or task tests its ends. The planned cases follow the three scenarios, which use no definition whose first line differs from the line of its name, such as a Java method under an annotation. |
| R-10 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["design.md","D4: The samples"],"The key is sorted before the draw."] | fixed | a92a80ed7ad77f4e028b47f249782b43f2c5ff77 | 1 |  |  | D4 relies on a sort before the draw, and the planned test draws twice from one key, which passes without the sort. A key built from a map, or an indexer that writes its documents in another order, then gives another sample with no failing test. |
| R-11 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Context"],"A toolchain without the component `rust-src` gives a smaller key and no error."] | fixed | a92a80ed7ad77f4e028b47f249782b43f2c5ff77 | 1 |  |  | The guard against a Rust toolchain with no standard library source has no test. The design says that its absence gives a smaller key and no error, so a broken guard shows up only as wrong numbers. The verification of task 2.3 runs the Java test alone. |
| R-12 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/search-comparison/spec.md","Scenario: The Java compiler reports errors and indexes each file"],"the run goes on, and the report shows the number of errors"] | fixed | a92a80ed7ad77f4e028b47f249782b43f2c5ff77 | 1 |  |  | No task asserts the number of compiler errors in the report. TestJavaIndexIsComplete sees a source list and an index directory, so it proves only that the run goes on. javac also prints 100 errors by default, so a count of the printed ones stays at 100 whatever the true number is. |
| R-13 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/search-comparison/spec.md","Requirement: An error is never an empty answer"],"the run SHALL stop with an error that names the tool, the corpus and the question"] | fixed | a92a80ed7ad77f4e028b47f249782b43f2c5ff77 | 1 |  |  | The requirement says that the error names the tool, the corpus and the question, and the planned tests assert only that the run stops. |
| R-14 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","D3: The answer keys"],"`javac` with `-proc:none`, the `scip-javac` plugin and the jars. The exit code can be 1."] | fixed | a92a80ed7ad77f4e028b47f249782b43f2c5ff77 | 1 |  |  | The Java step of D3 rewrites the scip-javac adapter (javac plugin arguments, target walk, UTF-16 SCIP read). The adapter cannot be called as it is, because it fails on javac exit 1, and the design plans no split of it. |
| R-15 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","Reuse"],"The MCP session: `tools/semantic-eval/query.go`."] | fixed | a92a80ed7ad77f4e028b47f249782b43f2c5ff77 | 1 |  |  | The Reuse row for the MCP session names query.go, but its connect, call-and-join-text and scratch-environment code is unexported or inline, and only PrintSCIP is exported. The comparison would copy it. |
| R-16 | 1 | 1 | should-fix | in-change | drift | ["artifact",["specs/search-comparison/spec.md","Scenario: A tool with no answers"],"the report shows its precision in that group as not available, and not as zero or one"] | fixed | a92a80ed7ad77f4e028b47f249782b43f2c5ff77 | 1 |  |  | The report needs precision and recall that are absent on a zero denominator, in a versioned JSON report. tools/semantic-eval/report.go already has this rule (ratio), and report.go of the design names no pattern. |
| R-17 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","D3: The answer keys"],"The caller is the innermost function whose range holds the reference"] | fixed | a92a80ed7ad77f4e028b47f249782b43f2c5ff77 | 1 |  | severity? suggestion 0.84 | The key finds the caller by testing whether a SCIP enclosing range holds a reference. semantic-eval already has that test over the same Span and Position types, unexported, and the design does not reuse it. |
| R-18 | 1 | 1 | suggestion | deviates-design |  | ["artifact",["design.md","D2: The corpora"],"The 94 jars of Cassandra come from the binary release at `archive.apache.org`"] | fixed | a92a80ed7ad77f4e028b47f249782b43f2c5ff77 | 1 |  | scope? in-change 0.77 | D2 and task 2.1 write their own download, digest check and extraction for the Cassandra release. mise's http backend, which the repository uses for the scip-javac jars with lockfile checksums, can pin an archive, and the design does not say why not. |

## Reviewed files

| path | content | patch |
|---|---|---|
| openspec/changes/search-tool-comparison/.openspec.yaml | 23ee4f8e292e62f6cea319dd73f4ef2fc299c680 |  |
| openspec/changes/search-tool-comparison/clarify.md | 5f85b422da7fbcb4fdf709d075429192f333c6e9 |  |
| openspec/changes/search-tool-comparison/design.md | 285d341a043c0e4e5a4d0bb9cc769cb4038212ff |  |
| openspec/changes/search-tool-comparison/explore.md | cb8ceb9f004720357bf74152fa5ae4d2a38c4dfc |  |
| openspec/changes/search-tool-comparison/proposal.md | 982fe1b404114211488633c47086fa6027e03bee |  |
| openspec/changes/search-tool-comparison/specs/search-comparison/spec.md | 78420cd17d91d652c94007003a5bea96d89a9785 |  |
| openspec/changes/search-tool-comparison/tasks.md | sha256:89f530dbdbd536d74f45562d3fc874d742660a1fcdd6c26e51a770c91fb956e3 |  |
