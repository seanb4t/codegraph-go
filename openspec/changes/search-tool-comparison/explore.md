---
name: search-tool-comparison
mode: short
status: adopted
recall: done
---
# Exploration: search-tool-comparison

## Problem

Question: How do codegraph, ripgrep and ast-grep compare on output tokens, latency, precision and recall for the same code questions on pinned corpora?

Why: The project recommends codegraph over text search to agents, and no measurement in the repository supports or limits that advice (issue #473).

If nothing is done: The advice rests on judgment, and a question type where text search is better stays unknown.

- K1: The answer key must not come from codegraph's own graph.
- K2: Results are published whether or not codegraph wins.
- K3: Tests cover only code this repository owns (engram eyva2svrcz). The benchmark measures rg and ast-grep and does not test them.
- K4: No bespoke rig where an existing tool does the work, and no test of a test (engram xrc110vyn9, fs38s5n3bt).
- K5: The methodology and the scoring are documented with the results (operator, 2026-12-28).

## Assumptions

| id | assumption | if false | status | evidence | memory |
|---|---|---|---|---|---|
| A1 | Compiler-based SCIP indexers give an independent answer key for callers on real Go, Rust and Java projects without a run of project build code | Answers need labels by hand | tested | pebble at the existing pin with scip-go: 6 s, 7265 functions. ripgrep 16.0.0 with rust-analyzer 2026-12-21, build scripts and proc macros off: 8 s, 3828 functions. Cassandra 5.0.9 made again on 2026-12-28 with scip-javac, -proc:none and the 94 jars of the checksum-verified binary release: 6 s, 2528 of 2528 main source files, 32149 functions. javac reports errors, mostly absent annotation classes, and still writes each file | none: pilot result |
| A2 | A fair ast-grep query for a Go call needs a rule file | ast-grep is scored at zero by mistake | tested | On weft-go, pattern config.Load($$$A) matched 0 calls, because Go parses it as a type conversion. A call_expression rule matched all 12 Load calls | none: pilot result |
| A3 | Codegraph does not win on each measure | A headline claim would mislead | tested | Second pilot, 2026-12-28, build of main e99a8b8b, seed 42, callers through MCP, rows filtered by definition. Precision, recall and mean o200k tokens. ripgrep, 500 functions: codegraph 1.00, 0.24, 80 (recall 0.35 with file rows), expert rg 0.09, 1.00, 2656, ast-grep rule 0.08, 0.75, 2336. pebble, 400: codegraph 1.00, 0.81, 122, expert rg 0.08, 1.00, 1807, ast-grep 0.10, 1.00, 1466. Cassandra, 150: codegraph 0.84, 0.85, 154, expert rg 0.02, 1.00, 5068, ast-grep 0.03, 1.00, 4650. For a name with one function, expert rg has a precision of 0.91 in ripgrep, 0.93 in pebble and 0.56 in Cassandra, with full recall | none: pilot result |
| A4 | Queries that run at the same time on one index give a false latency | The published latency is wrong | tested | On main, 60 CLI queries with 6 workers gave no error, because #474 is fixed. They wait for each other: the wall time stays at 4 s, and the slowest query goes from 89 ms to 2.1 s. So the harness runs one query at a time | none: pilot result |
| A5 | Codegraph is not faster than rg on these corpora | A latency claim would mislead | tested | Median of 5 runs, one query at a time, on a Mac with other load. Codegraph MCP, codegraph CLI, expert rg, ast-grep in ms: ripgrep 32, 48, 32, 40. pebble 70, 101, 50, 101. Cassandra 170, 192, 77, 187. Index time 0.2 s, 0.9 s and 1.5 s | none: pilot result |
| A6 | The same key answers where-is-X | The question needs another key | tested | Rough pilot, 150 names for each corpus. Expert rg finds each definition in pebble and Cassandra with fewer tokens than codegraph_search. The key holds functions only, so a field or a type with the name counts as wrong | none: pilot result |
| A7 | The MCP tools have a fixed cost in the context of an agent | Tokens for each query alone favor codegraph | tested | tools/list has 1348 o200k tokens for eight tools, and the server instructions have 124 | none: pilot result |

## Choices

| id | question | answer | decided | hard | notice | shown |
|---|---|---|---|---|---|---|
| C1 | How is output size measured? | o200k_base tokens with tiktoken-go, and bytes | operator | no | yes | yes |
| C2 | Which rival queries count? | A plain and an expert query for rg, and a correct rule for ast-grep | operator | no | yes | yes |
| C3 | Where does it run? | An on-demand task, and the weekly CI publish job as a report that never gates | operator | no | yes | yes |
| C4 | Is weft-go a corpus? | No. The corpora are real projects | operator | no | yes | yes |
| C5 | Which corpora? | pebble, ripgrep, and the main source files of Cassandra 5.0.9 | operator | no | yes | yes |
| C6 | Where does the answer key come from, and which questions are scored? | Compiler-based indexers: scip-go, rust-analyzer, scip-javac. The questions are who-calls-X and where-is-X. How-does-Y moves to the later test with agents, and text lookups drop out | operator | no | yes | yes |
| C7 | How is codegraph called? | Through its MCP server. The index time is a separate row | operator | no | yes | yes |
| C8 | What are the scoring rules? | Two recall numbers, without and with file rows. Results split by how many functions have the name. A fixed sample with a fixed seed. An error stops the run and is never an empty answer. The key is built on each run and not committed | operator | no | yes | yes |
| C9 | Is the method documented? | Yes, the methodology and the scoring are documented | operator | no | yes | yes |
| C10 | Which machine gives the published numbers? | The CI runner only, because the key of rust-analyzer depends on the platform. The table names the platform and the tool versions | agent | no | yes | yes |
| C11 | How does the fixed MCP cost appear? | As its own row beside the index time | agent | no | yes | yes |
| C12 | Where is the method documented? | In docs/BENCHMARKS.md, next to the results, with the queries as run and the known biases | agent | no | yes | yes |
| C13 | Does the existing publish benchmark change? | No. It keeps its two corpora, and the comparison has its own list | agent | no | yes | yes |

## Triggers

| trigger | answer | reason |
|---|---|---|
| stores | yes | The names and commits of the corpora, and the results table, are committed |
| adds | yes | A comparison harness, pins of ast-grep and rust-analyzer, and a tokenizer |
| hard | no | The harness is a development tool and can be deleted or changed with no effect on users or stored indexes |
| visible | yes | A new task and a new section of docs/BENCHMARKS.md |
| breaks | no | No existing command, output or benchmark changes |

## Stored names

| id | name | renamed | moved | copied | merged | made again |
|---|---|---|---|---|---|---|
| N1 | The name and commit of a corpus in the list of the comparison | The old results keep the old name, and the docs table is written again on the next refresh | The clone address changes, and the commit stays the key | not supported: one entry for each corpus | not supported: each corpus has its own results | A new pin gives new results, and the table names the pin, so old and new are never compared |
| N2 | A task: the file, line and name of a function at the pinned commit | not possible at a fixed commit | not possible at a fixed commit | Two functions with one name are two tasks, because file and line are part of it | not possible at a fixed commit | Tasks are drawn again on each run from the same key and seed, and none is committed |

## Prior art

| id | problem | verdict | queries | sources | reason |
|---|---|---|---|---|---|
| P1 | Method for comparing search tools fairly | borrow | benchmark of code graph or semantic code search tool versus ripgrep and ast-grep, tokens, precision, recall | https://github.com/itsDigvijaysing/agent-codesearch-bench/blob/main/docs/METHOD.md | Failed tasks score zero and are never dropped, tokens use o200k_base, paired comparison per task. It asks issue-text questions in Python, so its tasks do not fit |
| P2 | Compiler-grade answer key for who-references questions | borrow | same query | https://github.com/sina-parsania/CodeGraph/blob/main/docs/BENCHMARK.md | It scores callers against grep with SCIP ground truth, seeded samples and pinned commits. This repository already pins scip-go |
| P3 | Offline token count in Go | adopt | Go library offline tokenizer count tokens BPE tiktoken embedded vocabulary | https://github.com/tiktoken-go/tokenizer | MIT, v0.10.0 of 2026-10-21, supports o200k_base, embedded vocabulary of about 4 MB, no network at run time. Only the harness imports it, so the product binary does not grow |
| P4 | Answer key for Rust | adopt | rust-analyzer SCIP output, license and releases | https://github.com/rust-lang/rust-analyzer | Apache-2.0 or MIT, releases with a date tag, the newest of 2026-12-28. The pilot ran its SCIP output on ripgrep |
| P5 | Reading of a SCIP index | adopt | functions of this repository that read SCIP | https://github.com/seanb4t/codegraph-go/blob/main/tools/semantic-eval/reference.go | ParseSCIP and the adapters of scip-go and scip-javac exist, with their pins in mise.toml |

## Walkthrough

1. A maintainer runs `task bench:compare`. The final name of the task is settled in the proposal.
2. The task finds or clones the three corpora at their pinned commits. For Cassandra it also gets the jars of the binary release and checks their checksum.
3. It builds the answer keys with scip-go, rust-analyzer and scip-javac, and it prints how many functions each key holds. A key with no functions stops the run.
4. It builds codegraph and indexes each corpus. It records the index time.
5. It draws the sample, and asks each tool the same questions, one at a time.
6. It prints one table for each corpus and question. The values here are those of the pilot on a Mac:

   ```text
   who calls X? · pebble v2.1.6 · 400 functions · linux/amd64
   tool               precision  recall  tokens (median/mean)  bytes  ms
   codegraph (MCP)         1.00    0.81               70/122    376  70
   rg plain                0.06    1.00             240/7885  22389  50
   rg expert               0.08    1.00             151/1807   5974  50
   ast-grep rule           0.10    1.00             109/1466   4934 101
   fixed cost of codegraph: index 0.9 s, tool descriptions 1472 tokens
   ```

   A second table splits the rows by how many functions have the name. For ripgrep, codegraph has a second recall with file rows.
7. The weekly CI publish job runs the same task and uploads the report. It gates no pull request.
8. A maintainer copies the CI report into `docs/BENCHMARKS.md`. The section starts with the method: corpora, key, sample, each query as run, each scoring rule, the known biases, and the versions.

## Attack

| check | looked at | found |
|---|---|---|
| premise | C6, C7, C8, N1, N2, and the pilot script | O1, O2 |
| old-data | tools/bench/realcorpus/manifest.go, .github/workflows/bench.yml, docs/BENCHMARKS.md | O3 |
| evidence | A1 to A7 against the pilot output, C1 to C9 against the answers of the operator | O4 |
| cells | C1 to C13 | none |
| undecided | Steps 1 to 8 of the walkthrough | O5 |
| unasked | P3 to P5 and the walkthrough against the text of #473 | none |
| prior-art | P1 to P5 and their sources | none |
| contradiction | C3 against C8, and the Problem and C5, C6 against the text of #473 | O6, O7 |

## Objections

| id | against | claim | answer | evidence | shown |
|---|---|---|---|---|---|
| O1 | C7 | The comparison favors codegraph. It gets the file of the definition, which rg cannot use, and the tokens for each query leave out the tool descriptions | fixed | C11 gives the fixed cost its own row, and C12 lists the file as a known bias | yes |
| O2 | C8 | A key made on a Mac differs from one made on Linux, so the same seed draws other functions, and the numbers look like a change | fixed | C10 | yes |
| O3 | C5 | New entries in the list of realcorpus also change the weekly publish results | fixed | C13. The function Corpora() feeds the publish mode | yes |
| O4 | A4 | The row said that parallel queries fail, which was true only before #474 | fixed | A4 has the new measurement on main | no |
| O5 | C8 | Without written rules a builder scores hard rows in another way: ambiguous rows, a value use of a function, a recursive call, a call outside each function, constructors, functions with no caller | fixed | C9 and C12. The proposal writes one rule for each, and starts from the rules of the pilot: an ambiguous row counts as a named caller, and the other five are left out for each tool, except that a call outside each function counts for its file | no |
| O6 | C8 | An error stops the run, but C3 says that the report never gates | refuted | The weekly job runs on a schedule and is no required check, so a stopped run blocks no pull request | no |
| O7 | C6 | #473 still asks for labels by hand, weft-go, how-does-Y and text lookups | accepted | The operator chose C4 and C6. The correction of the issue text is a question to the operator | yes |

## Not yet specified

- The name of the task, and the form of the report file
- The size of the sample for each corpus. The pilot used 500, 400 and 150, and its confidence intervals are wide for Cassandra (precision 0.66 to 1.00), where one overloaded name gives most false positives
- Which codegraph tool answers where-is-X. `codegraph_search` also returns fields, types and names that start with X, and the key holds functions only
- The address of the Cassandra jars after Apache moves an old release to its archive

