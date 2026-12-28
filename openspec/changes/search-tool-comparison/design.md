# Design

## Context

See `proposal.md` for the reason and `explore.md` for the pilot and the choices of the operator. Four facts shape the design:

- `tools/semantic-eval` reads SCIP indexes and runs `scip-go`. Its `scip-javac` step stops on a compiler error. Cassandra gives 101 errors with no annotation processing, and the plugin still writes each file.
- The publish benchmark holds the code that clones a pinned commit in its `main` package, so no other package can call it.
- rust-analyzer finds the type of a receiver only with the source of the Rust standard library. The key of ripgrep has over 14,000 references into `core`. A toolchain without the component `rust-src` gives a smaller key and no error.
- Codegraph gives at most 1000 rows for one query, and the count in the header is the count after that cut. In Cassandra, a search for `get`, `set` or `serialize` reaches the limit.
- Of the 41 uses of the action `setup-tools`, 31 install each tool of the root `mise.toml`.

## Goals / Non-Goals

**Goals:**
- One command gives the whole report from an empty work directory.
- A reader can repeat each query of the report by hand.

**Non-Goals:**
- A general framework for comparisons. The tools, the corpora and the two questions are written out in the code.
- The same numbers on each platform. The key of rust-analyzer depends on the target platform.

## Decisions

### D1: One Go program in `tools/bench/compare`

The task `bench:compare` builds codegraph from the working tree and runs the program. The program gets the corpora, makes the keys, asks the questions and writes `report.md` and `report.json` to `test-results/search-compare/`. The task passes absolute paths, because `mise -C` changes the working directory. The flag `-corpus` limits a run to one corpus, and `-work` names a directory that keeps the checkouts between runs. Before each index, the program removes `.codegraph` from its own clone, because `codegraph init` refuses a tree that has an index.

The alternative is the Python of the pilot. The repository has its benchmarks and its SCIP reader in Go, and the program can call both.

### D2: The corpora

The list has three entries of the existing type `realcorpus.Entry`. The entry of pebble comes from `realcorpus.Corpora()` by its name, so its pin exists one time. ripgrep is tag `16.0.0`, commit `669cb4c755db20b26c3af3d923c042ae224c7496`. Cassandra is tag `cassandra-5.0.9`, commit `b5f2a54210d541339c2e7c17a794195cac0e67c2`, limited to `src/java`. The new entries are not in `Corpora()`, because the publish benchmark measures each entry of that list.

The clone helpers move from the runner to a new package, and the runner calls them there. The comparison always works on its own clone, because `codegraph init` writes into the tree.

The 94 jars of Cassandra come from the directory `lib` of the binary release at `archive.apache.org`, which keeps old releases at a fixed address. The archive is a tool of the `http` backend of mise in the file of D8, as the `scip-javac` jars are in the root file. mise gets it, checks it against the SHA-256 in the lock file and extracts it, so the program has no download code.

### D3: The answer keys

| Corpus | Steps |
|---|---|
| pebble | `go mod download`, then the `scip-go` reference of `tools/semantic-eval` |
| ripgrep | `cargo fetch --locked`, then `rust-analyzer scip` with build scripts and procedural macros off |
| Cassandra | `javac` with `-proc:none`, the `scip-javac` plugin and the jars. The exit code can be 1. Each source file must have an index file. `-Xmaxerrs` is higher than the number of source files, so the count of errors is not cut at 100 |

No step runs build code of a corpus. Before the Rust step, the program checks that the toolchain holds the source of the standard library, and stops without it.

The Java step and the `scip-javac` reference of `tools/semantic-eval` share one function, which runs the compiler and reads the index files. It returns the compiler errors apart from its own failures. The reference still fails on a compiler error, and the comparison counts them.

A function of the key is a SCIP symbol of a function or a method, with its file, the line of its name, its enclosing range, and the text of its parameters from the source. Constructors of Java are left out, because their name in the source is the name of the class. A reference counts as a call when the text after the name is an argument list, with type arguments before it where the language has them. The caller is the innermost function whose range holds the reference, or the file when there is none.

### D4: The samples

The sample of the callers question has 400 functions for each corpus that have a caller. The sample of the definition question has 150 names. The seed is 42. The key is sorted before the draw. The pilot had an interval of 0.66 to 1.00 for the precision on Cassandra with 150 functions, so the final sample is larger there.

A function counts only if the line of its definition holds its name. For the definition question in Rust, the word `fn` must also stand before the name, because `rgtest!(name, ...)` is no form that a definition query can know. A name is left out when one of its definitions fails these rules.

### D5: The queries

| Tool | Who calls X | Where is X |
|---|---|---|
| codegraph | `codegraph_callers` with the name and the file | `codegraph_search` with the name and the limit 1000 |
| `rg`, plain | the name as a whole word | the name as a whole word |
| `rg`, expert | the name before an argument list, in files of the language | the declaration form of the language |
| ast-grep | a call whose function has the name | a function or method declaration with the name |

`codegraph_search` answers where-is-X and not `codegraph_node`, because a search gives locations only, as the other tools do. The full text of each query is in the report.

The MCP session, the call and the environment come from `tools/semantic-eval/query.go`, which exports them. One server runs for each corpus. A tool list without the two tools stops the run.

### D6: The scoring

The specification has the rules. The program turns each answer into a set of places, and one function scores the sets of all tools. So no tool has its own scoring, apart from the two rules for the rows of codegraph: the filter by definition, and the file rows.

The filter by definition works in three ways:

- The column `Definition` holds a file and a line, which must lie in the definition in the question.
- The column `Overload` holds the parameters. The filter compares them with the parameter text of the key, without white space. In a check on Cassandra, all 779 cells that were not ambiguous matched a function of the key. A cell that matches none stops the run.
- With no such column, codegraph found one definition. If the key has more than one function of the name in the files whose path contains the file in the question, the program asks `codegraph_node` for the location of that definition. This call is not part of the measured answer.

An unknown column stops the run, so a change of the output shape cannot turn into a wrong score. An answer with 1000 rows is scored as it is, because an agent gets the same rows, and the report counts such answers.

The 95% interval comes from 400 bootstrap samples of the questions with a fixed seed. A bootstrap sample with a zero denominator is left out. A ratio with a zero denominator is `null` in the JSON report and `n/a` in the Markdown report.

### D7: The cost

The token counts come from `github.com/tiktoken-go/tokenizer` with the vocabulary `o200k_base`, which the module holds. The size of an answer is the text that an agent gets: the text of the MCP result, or the standard output of `rg`. ast-grep prints JSON for the scoring, so its size is counted on the lines `file:line:text`, the same form as `rg`.

The time is measured after the scoring, on 30 functions of the sample, with one query that does not count and then five runs each. The time of codegraph is one call on the open MCP session. The time of `rg` and ast-grep includes the start of the process, and the report says so.

### D8: Tool pins in a file of the comparison

`tools/bench/compare/mise.toml` pins `ripgrep`, `ast-grep`, `rust-analyzer`, the archive of D2, and `rust` with the component `rust-src`. The task runs the program with `mise -C tools/bench/compare exec`. It first installs the tools that it needs by name, because `mise install` with no name also installs each tool of the root file and of the global file of the user. mise joins this file with the root file, so Go, Java and the SCIP tools keep their one pin. Renovate reads a `mise.toml` in each directory.

The alternative is the root file. Then `mise install` and 31 uses in CI install a Rust toolchain that only this task needs.

### D9: The weekly run

The publish job of `.github/workflows/bench.yml` gets the comparison as its last steps, after the upload of the publish results. So a failure of the comparison cannot lose those results. The report goes to the job summary and to an artifact. The job is no required check. The job installs only `go` today, so its tool list gets `task`, and the task `bench:compare` installs the rest.

### D10: The documentation

A new section of `docs/BENCHMARKS.md` holds the method, the scoring rules, the known biases and the results. The results come from a run of the CI runner only, and name its date and commit. The section names these biases:

- codegraph gets the file of the definition, which the other tools cannot use.
- Codegraph gives at most 1000 rows, and the report counts the answers that reach this limit.
- The answers of codegraph do not include the fixed cost of the MCP tools, which has its own row.
- The time of `rg` and ast-grep includes the start of a process.
- The output of ast-grep is counted in its shortest form.
- In the definition question, rows of codegraph for fields and types are neither right nor wrong.
- The key of Cassandra covers the main sources only, and constructors are in no question.

## Risks / Trade-offs

- [The key is wrong in places, because an indexer has defects too] → The report names the indexer and its version, and the documentation says that the key is evidence and not proof.
- [A new version of rust-analyzer changes the key and so the sample] → The version is pinned and in the report. Results of two versions are not compared.
- [The archive of Apache or a clone is not available] → The run stops with an error. The next weekly run tries again.
- [Codegraph changes the shape of its answer] → The run stops (D6). The comparison uses the shape that the MCP tests of the repository fix.

## Requirement map

| Requirement | Decision |
|---|---|
| An independent answer key | D3 |
| Pinned inputs | D2 |
| A fixed sample | D4 |
| Callers are scored by calling function | D3, D6 |
| File rows have their own recall | D6 |
| Definitions are scored by location | D5, D6 |
| An error is never an empty answer | D5, D6 |
| The cost of an answer | D7 |
| The report explains its numbers | D1, D6 |
| The comparison gates nothing | D1, D9 |

## Reuse

- The SCIP reader, the `scip-go` step and the positions: `ParseSCIP`, `ReferenceFor` and `Occurrence` in `tools/semantic-eval/reference.go` and `tools/semantic-eval/adapters.go`. The change exports `printSCIP`, and the test whether a span holds a position in `tools/semantic-eval/compare.go`.
- The Java index: the body of the `scip-javac` reference in `tools/semantic-eval/adapters.go` becomes one exported function that both callers use.
- The MCP session, the call that joins the text, and the environment with a private home: `tools/semantic-eval/query.go`. The change exports them, and `CompareQueries` calls the same functions.
- The ratio with no value for a zero denominator, and a JSON report with a version: `ratio` in `tools/semantic-eval/report.go`, which the change exports.
- The median: the two helpers of `tools/bench/runner/main.go` become one generic function in `internal/bench/median.go` (new), which the runner and the comparison call. The helper of `tools/graphcluster/main.go` stays, because it takes the upper of two middle values, and a committed verdict rests on that rule.
- A property test with random input: `internal/bfs/bfs_test.go`.
- The type of a corpus and the pin of pebble: `tools/bench/realcorpus/manifest.go`.
- The clone at a pinned commit: `resolveOrClone`, `runGit` and `pinnedAt` of `tools/bench/runner/main.go` move to `tools/bench/checkout/checkout.go` (new). No second copy stays.
- The class path of the `scip-javac` plugin: the shell lines of the task `eval:semantic:run` in `Taskfile.yml` become one variable that both tasks use, as `INDEXREV_LIB` does there.
- The program: `tools/bench/compare/main.go` (new) follows `tools/bench/runner/main.go`.
- The corpora: `tools/bench/compare/corpora.go` (new).
- The archive with a checksum: the `http` tools in `mise.toml`.
- The key and the samples: `tools/bench/compare/key.go` (new).
- The queries and the readers of the answers: `tools/bench/compare/query.go` (new).
- The scoring and the report: `tools/bench/compare/score.go` (new) and `tools/bench/compare/report.go` (new).
- The tool pins: `tools/bench/compare/mise.toml` (new) and `tools/bench/compare/mise.lock` (new) follow `mise.toml` and `mise.lock`.
- The weekly job and its summary step: `.github/workflows/bench.yml`.

## Invariants

- I1: Each tool is scored by the same function on the same key. Enforced: `tools/bench/compare/score.go`. Test: `TestScoreCallers`.
- I2: Right and wrong answers together are the scored answers, and right and missed answers together are the answers of the key. Enforced: `tools/bench/compare/score.go`. Test: `TestScoreCounts`.
- I3: An answer that the program cannot read completely stops the run. Enforced: `tools/bench/compare/query.go`. Test: `TestCodegraphAnswerErrors`.
- I4: The program measures a corpus only at its pinned commit. Enforced: `tools/bench/checkout/checkout.go`. Test: `TestCloneReplacesOtherCommit`.
- I5: The program measures only an index of the same run. Enforced: `tools/bench/compare/corpora.go`. Test: `TestIndexIsNew`.
- I6: The Rust key is made only with the source of the standard library. Enforced: `tools/bench/compare/key.go`. Test: `TestRustSourceIsRequired`.

## Not covered

- The rows past 1000 that codegraph leaves out. Codegraph gives no sign of the cut, and #473 does not change its output. The definitions in those rows count as missed.
- Callers through an interface or a trait. The key names the method that the compiler resolves, which can be the interface method. A tool that lists the implementation is then scored as the key says.
- Test sources of Cassandra. They need more jars than the binary release has.
- The memory use of the tools. The publish benchmark has it for codegraph.
- Windows, which the repository does not support.
- A comparison of two reports over time. #269 has that subject.
- Uncommon source forms in the test of an argument list, such as a comment between the name and the parenthesis. The reference then counts as a value use, for each tool in the same way.
