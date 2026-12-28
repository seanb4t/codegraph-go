---
name: status-skipped-files
mode: short
status: adopted
recall: done
---
# Exploration: status-skipped-files

## Problem

Question: How does `codegraph status` show which source files the index skipped and why, and how does a user see that a test is missing from `affected`?

Why: The index skips Go files for their build constraint, and source files for their size. No command says so. An agent that asks `affected` or `callers` takes a short answer for a complete one.

If nothing is done: In holomush at 4695952df, 343 Go files are missing with no sign of it, and 329 of its 1,184 Go test files are among them.

- K1: The output of `status`, `status --json` and `codegraph_status` is a compatibility surface, and agents pay for each token.
- K2: Most skipped files have an extension that no language uses: 1,359 in holomush. They must not hide the source files.
- K3: The change needs no new index and edits no indexer source.

## Assumptions

| id | assumption | if false | status | evidence | memory |
|---|---|---|---|---|---|
| A1 | The store has a record of each skipped path with its reason. | `status` has nothing to print. | tested | internal/query/coverage.go reads the records for the local UI | none: the code holds it |
| A2 | A reason of build tag or size limit is given only to a file of a supported language that no ignore rule excludes. | The count holds other files. | tested | internal/indexer/discover/discoverexclusion.go decides both after the extension and the ignore rules | none: the code holds it |

## Choices

| id | question | answer | decided | hard | notice | shown |
|---|---|---|---|---|---|---|
| C1 | One change or two? | Two, in one pull request. This one goes first. | operator | no | yes | yes |
| C2 | What does `status` print by default? | One line with the number of skipped source files and their reasons, only when there is one. | operator | no | yes | yes |
| C3 | How does a user get the list? | With the flag `--skipped`, in the text and in JSON. The operator had proposed `--verbose` or a similar option, and took this name. | operator | no | yes | yes |
| C4 | Does `affected` say that a test can be missing? | Yes, one note when the index skipped a test file of any language. | operator | no | yes | yes |
| C5 | What does the reason of a build tag say? | What the store records: the system of the index, and not the tag. | operator | no | yes | yes |
| C6 | What does the MCP tool print? | The same line. It gets no argument. | operator | no | yes | yes |
| C7 | What are the JSON keys? | `skipped` with `sourceFiles`, `byReason`, and `files` with the flag. | agent | yes | yes | yes |
| C8 | Does a file that fails to parse count as skipped? | No. It has a file record, and it is no part of the question. | agent | no | no | no |

## Triggers

| trigger | answer | reason |
|---|---|---|
| stores | no | The change reads records that exist. |
| adds | no | It uses the records, the renderers and the notes that exist. |
| hard | yes | The JSON keys are a compatibility surface. |
| visible | yes | `status` and `affected` print a new line. |
| breaks | no | Each addition is a new line or a new key. |

## Options

| choice | option | depends on | source |
|---|---|---|---|
| C7 | One object with counts, and the list only with the flag | none | the operator, "very terse" |
| C7 | A list of all skipped paths in each answer | A1 | the page of the local UI |

## Walkthrough

1. A user runs `codegraph status` in holomush. Under the index statistics is `Skipped:   343 source files (build tag 343); list: codegraph status --skipped`.
2. The user runs `codegraph status --skipped`. The list has `test/integration/a_test.go  build tag, not in a darwin/arm64 build`, and then the counts of the other paths.
3. The user runs `codegraph affected internal/eventbus/envelope.go`. After the tests is `note: the index skipped 329 test files, so a test can be missing; see codegraph status --skipped`.
4. In a repository with no skipped source file, each command prints what it printed before.

## Attack

| check | looked at | found |
|---|---|---|
| premise | A1, A2, C2 | none |
| old-data | a store with no coverage records | O1 |
| evidence | C1 to C7 against the answers of the operator | none |
| cells | C1 to C8 | none |
| undecided | the walkthrough | none |
| unasked | C4 | none |
| prior-art | none, the trigger is no | none |
| contradiction | C3 against C6 | none |

## Objections

| id | against | claim | answer | evidence | shown |
|---|---|---|---|---|---|
| O1 | C2 | A store from before the records exist would show no line, which looks like nothing was skipped. | refuted | Such a store has an older indexer revision, and `status` already says that the next sync rebuilds it. | yes |

## Not yet specified

None.
