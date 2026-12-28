# Tasks

## 1. Shared helpers

- [ ] 1.1 Move `resolveOrClone`, `runGit` and `pinnedAt` from `tools/bench/runner/main.go` to the new package `tools/bench/checkout`, and call them from the runner. Add a function that always makes an own clone in a given directory and replaces a clone at another commit. Correct the comment in `tools/bench/realcorpus/manifest.go` that names the old place. Add the test `TestCloneReplacesOtherCommit`, which uses a local git repository with two commits: a directory at the first commit ends at the second one, and a commit that does not exist gives an error. Verify with `mise exec -- go test -count=1 ./tools/bench/...`. Covers: Pinned inputs
- [ ] 1.2 Export `printSCIP` of `tools/semantic-eval/reference.go` as `PrintSCIP`, and move the class path lines of `eval:semantic:run` into one variable of `Taskfile.yml`. Verify with `mise exec -- task eval:semantic:dev`. Covers: none

## 2. The key and the samples

- [ ] 2.1 Add `tools/bench/compare/corpora.go` with the list of D2 and the download of the archive. The check of the SHA-256 comes before the extraction. Add the test `TestArchiveChecksum` with a local HTTP server: a right archive gives its jars, and a changed one gives an error that names it and leaves no extracted file. Verify with `mise exec -- go test -count=1 -run TestArchiveChecksum ./tools/bench/compare/`. Covers: Pinned inputs
- [ ] 2.2 Add `tools/bench/compare/key.go` with the key of D3, built from `[]semanticeval.Occurrence` and the source text. Add the table test `TestKey` with one case for each of the first four scenarios of the requirement. More cases: a call outside each function, a call with type arguments in Go and in Rust, and a nested function whose call belongs to the inner function. Verify with `mise exec -- go test -count=1 -run TestKey ./tools/bench/compare/`. Covers: An independent answer key
- [ ] 2.3 Add the three indexer steps of D3. The Java step gets its source list and its index directory as arguments, so the test `TestJavaIndexIsComplete` can check the last two scenarios of the requirement on files that it writes. The Rust step stops when the toolchain has no source of the standard library. Verify with `mise exec -- go test -count=1 -run TestJavaIndexIsComplete ./tools/bench/compare/`. Covers: An independent answer key
- [ ] 2.4 Add the samples of D4. Add the test `TestSample` with one case for each scenario of the requirement, and one for a Rust function that `rgtest!` declares, which only the callers sample can hold. Verify with `mise exec -- go test -count=1 -run TestSample ./tools/bench/compare/`. Covers: A fixed sample

## 3. The queries and the scoring

- [ ] 3.1 Add `tools/bench/compare/query.go` with the queries of D5 and the readers of the answers. Add the test `TestCodegraphAnswer`, which indexes a small Go tree and a small Java tree with a built codegraph and asks through MCP: one definition, two definitions in one file, two overloads and a file that has no such function. Add the test `TestCodegraphAnswerErrors` on written answers: another error, a header count that differs from the rows, and an unknown column each stop the run. Add the test `TestSearchExitCodes` for the exit codes 0, 1 and 2 of a search process. Verify with `mise exec -- go test -count=1 -run 'TestCodegraphAnswer|TestSearchExitCodes' ./tools/bench/compare/`. Covers: An error is never an empty answer
- [ ] 3.2 Add the scoring of the callers question to `tools/bench/compare/score.go`. Add the table test `TestScoreCallers` with one case for each scenario of the two requirements, and the property test `TestScoreCounts`, which draws random keys and answers and checks I2 of the design. Verify with `mise exec -- go test -count=1 -run 'TestScoreCallers|TestScoreCounts' ./tools/bench/compare/`. Covers: Callers are scored by calling function; File rows have their own recall
- [ ] 3.3 Add the scoring of the definition question. Add the table test `TestScoreDefinitions` with one case for each scenario of the requirement. Verify with `mise exec -- go test -count=1 -run TestScoreDefinitions ./tools/bench/compare/`. Covers: Definitions are scored by location

## 4. The cost and the report

- [ ] 4.1 Add `github.com/tiktoken-go/tokenizer` with `go get`, and write its line into the direct block of `go.mod` by hand, because `go mod tidy` fails on `main`. Add the size and the time of an answer as D7 says. Add the test `TestAnswerCost`: the size counts the whole text of an answer whose rows are partly filtered, and the timer runs its queries one after the other, with one query that does not count and five that do. Verify with `mise exec -- go test -count=1 -run TestAnswerCost ./tools/bench/compare/`. Covers: The cost of an answer
- [ ] 4.2 Add `tools/bench/compare/report.go`, which writes the Markdown report and the JSON report with a version of its format. Add the test `TestReport` on fixed results: it has one case for each scenario of the requirement, one for the rows of the fixed cost, and one where codegraph has the lowest recall and the program function that ends the run returns no error. Verify with `mise exec -- go test -count=1 -run TestReport ./tools/bench/compare/`. Covers: The report explains its numbers; The cost of an answer; The comparison gates nothing

## 5. The task and the weekly run

- [ ] 5.1 Add `tools/bench/compare/mise.toml` and its lock file as D8 says, `tools/bench/compare/main.go`, and the task `bench:compare` in `Taskfile.yml`. Verify with `mise exec -- task bench:compare`. Covers: The comparison gates nothing
- [ ] 5.2 Compare the report of 5.1 with the pilot numbers in A3 of `explore.md`, and read ten random wrong and ten random missed callers of each corpus against the source. Explain each difference of more than 0.05 in precision or recall in the pull request. Verify by a read of `test-results/search-compare/report.md`: a reader learns the precision, the recall and the cost of each tool for both questions on all three corpora. Covers: none
- [ ] 5.3 Add the comparison to the publish job of `.github/workflows/bench.yml` as D9 says. Verify with `mise exec -- task lint:actions`. Verify by a read of `.github/workflows/bench.yml`: a reader learns that the publish results are uploaded before the comparison starts, and that the report goes to the summary and to an artifact. Covers: none

## 6. Documentation and integration

- [ ] 6.1 Run the publish job on the branch with `gh workflow run bench.yml -f job=publish --ref <branch>`, and write the section of D10 with the numbers of that run. Verify by a read of `docs/BENCHMARKS.md`: a reader learns how the key, the sample, each query and each score are made, which biases are known, where codegraph loses, and how to repeat the run. Covers: none
- [ ] 6.2 Run the whole suite and the linters. Verify with `mise exec -- task test lint`. Covers: none
- [ ] 6.3 Put `<!-- changelog-exempt: benchmark tooling and documentation, no change of the product -->` into the body of the pull request. Verify with `git diff --stat origin/main -- cmd internal`, which prints nothing. Covers: none

## Workflow follow-up

- Archive the change after the implementation review approves it.
- Open the issue for the test where a model works with each tool.
