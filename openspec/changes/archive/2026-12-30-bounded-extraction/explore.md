---
name: bounded-extraction
mode: short
status: adopted
recall: done
---
# Exploration: bounded-extraction

## Problem

Question: How does one source file stop short of ending an index run or using up the memory, in every language, and how does the user see it?

Why: A JavaScript file with a chain of 2 million names ends the run with a stack overflow. A Go file of about 200 KB with one long type name and 4,000 calls uses 1.6 GB. Neither can be caught once it happens.

If nothing is done: One generated or hostile file leaves a repository with no index, or the machine with no memory.

- K1: A stack overflow of Go and an `assert` of C cannot be recovered from. Each check comes before them.
- K2: No real file may lose a declaration or an edge.
- K3: A sync gives the same store as a full index.
- K4: The output of `status` and its JSON form are a compatibility surface.

## Assumptions

| id | assumption | if false | status | evidence | memory |
|---|---|---|---|---|---|
| A1 | No real source file is nested deeper than 10,000 levels. | Such a file loses its declarations. | tested | The deepest of 85,761 files has 968 levels: `tables17.0.0.go` of `golang.org/x/text`. The stress tests of compiler repositories were not measured. | none: the design holds it |
| A2 | No real source file gives more than 100 MiB of names and types. | Such a file loses its declarations. | tested | The largest of the same files gives 12.1 MB: a build of sql.js with 1.4 MB of source. | none: the design holds it |
| A3 | A file whose extraction failed has a file record with its content hash. | A sync would take it for a new file each time. | tested | `internal/indexer/resolve/types.go` writes the record with `errors`, and each of the 11 extractors sets the hash before the parse. | none: the code holds it |
| A4 | The fix in the main branch of the Ruby grammar removes both aborts and changes no grammar rule. | Ruby files still end a run. | tested | 9 inputs parse with commit `ad907a69`, and 3 of them abort with `v0.23.1`. The comparison of the two shows a change in `scanner.c` only. | none: the design holds it |
| A5 | A Python file must have more than 380 indentation widths to abort the scanner. | Such a file ends a run. | tested | The state is 2 bytes, up to 255 open strings and 2 bytes for each level, and it aborts at 1,025 bytes. That takes 383 levels or more, and each open level has its own width. | none: the design holds it |

## Choices

| id | question | answer | decided | hard | notice | shown |
|---|---|---|---|---|---|---|
| C1 | How deep can a file be nested? | 10,000 levels of the syntax tree. | operator | no | yes | yes |
| C2 | How is the memory of long names bounded? | By the text that a file gives: 100 MiB. | operator | no | yes | yes |
| C3 | Is a file over a limit skipped or cut? | Skipped whole, with a reason. | operator | no | yes | yes |
| C4 | How does a Ruby file stop aborting the C parser? | With the fix of the maintainers, from a commit that no release has. The file is indexed. The operator had accepted a skip. | agent | no | yes | yes |
| C8 | How does a Python file stop aborting it? | A file with more than 380 indentation widths is skipped, until a release holds the fix. | operator | no | yes | yes |
| C5 | Where is the reason stored? | In the file record, as `errors`, as today. No new reason in the store. The operator had accepted new stored reasons. | agent | no | yes | yes |
| C6 | What does `status` call it? | `extraction failed`, with the text of the reason in the list. The key in JSON is `extraction-failed`. | agent | yes | yes | yes |
| C7 | Does the slow walk of nested classes (#609) belong here? | No. | operator | no | yes | yes |

## Triggers

| trigger | answer | reason |
|---|---|---|
| stores | no | The file record and its field `errors` exist, and the layout of the store stays. |
| adds | yes | The Ruby grammar comes from a commit and not from a release. |
| hard | yes | The key in JSON is a compatibility surface. |
| visible | yes | `status` names the skipped file. |
| breaks | no | A file that is indexed today stays indexed, except above the limits. |

## Prior art

| id | problem | verdict | queries | sources | reason |
|---|---|---|---|---|---|
| P1 | The scanner of the Ruby grammar aborts | adopt | assert OR abort OR crash scanner; serialize OR heredoc length | https://github.com/tree-sitter/tree-sitter-ruby/pull/287 | MIT. Merged on 2026-03-10, and in no release: the last one, v0.23.1, is from 2024-11-11. The code and 9 inputs show the behavior. |
| P2 | The scanner of the Python grammar aborts | build | assert OR abort OR crash scanner; serialize OR heredoc length | https://github.com/tree-sitter/tree-sitter-python/pull/351 | Open and not merged. A check of the source holds until a release has it. |

## Options

| choice | option | depends on | source |
|---|---|---|---|
| C6 | `extraction-failed` for each file with an error, with the text as detail | A3 | the page of the web UI, which has this name |
| C6 | One key for each limit, such as `nesting-limit` | none | the names of the exclusion reasons |

## Walkthrough

1. A user runs `codegraph index` in a repository with `gen/deep.js`, which holds a chain of 2 million names. The run succeeds.
2. `codegraph status` prints `Skipped:   1 source file (extraction failed 1); list: codegraph status --skipped`.
3. `codegraph status --skipped` prints `gen/deep.js  extraction failed, nested more than 10,000 levels deep`.
4. `codegraph sync` changes nothing, and `codegraph status` recommends no sync.
5. The user shortens the chain. The next sync indexes the file, and the line is gone.

## Attack

| check | looked at | found |
|---|---|---|
| premise | A1 to A5 | O1 |
| old-data | the file records of an existing store | none |
| evidence | C1 to C8 against the answers of the operator | none |
| cells | C1 to C8 | none |
| undecided | the walkthrough | none |
| unasked | C5, C6 | none |
| prior-art | the two pull requests | none |
| contradiction | C4 and C5 against the first recommendation | none |

## Objections

| id | against | claim | answer | evidence | shown |
|---|---|---|---|---|---|
| O1 | C8 | A line that a backslash continues adds its width to the next line, so a count of widths can miss a level. | fixed | The check counts each such line as one more width. | yes |

## Not yet specified

- The peak memory of a file just below each limit. A task of the change measures it.
