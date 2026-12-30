---
verdict: approve
phase: plan
reviewed_at: 2026-12-30T20:13:02+00:00
head: 9879beefcfbf760c81be775193b16d2ef5b83fd9
round: 2
next_id: 18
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

- osr-plan-approach: May a Ruby file lose its tree when the heredocs of one line pass the 1,024 bytes of the scanner state? The spec says such a file SHALL be indexed, and a risk of design.md says that four words of 250 characters lose the tree. The scenario with five heredocs also passes the room (1,040 bytes), so its THEN depends on what the parser recovers after the state is lost.

## Intent

| item | source | requirements |
|---|---|---|
| One bad file never ends the run | goal | A file that is nested too deeply does not stop a run; The state of a grammar scanner does not end a run |
| One bad file never uses up the memory | goal | The text that one file gives is bounded |
| The rest of the repository gets its index | goal | A file that is nested too deeply does not stop a run; The text that one file gives is bounded; The state of a grammar scanner does not end a run |
| The user can see which file was skipped or cut, and why | goal | Status counts the skipped source files; Status in JSON carries the counts of the skipped source files; Status lists the skipped source files on request; Affected says when the index skipped test files |
| This holds for each language, and one rule for all languages is preferred over a limit per extractor | goal | A file that is nested too deeply does not stop a run; The text that one file gives is bounded |
| Choose each limit from measurements with a wide margin; no real file may lose a declaration or an edge | goal | A file that is nested too deeply does not stop a run; The text that one file gives is bounded; The state of a grammar scanner does not end a run |
| An incremental sync must give the same store as a new index | goal | A sync treats a file over a limit as a full index does |
| The operator then chose a limit of 10,000 levels | goal | A file that is nested too deeply does not stop a run |
| The parser refuses a file whose syntax tree is more than 10,000 levels deep. This is one check for all languages, before an extractor sees the tree. | what-changes | A file that is nested too deeply does not stop a run |
| An extraction stops when the names and types of one file reach more than 100 MiB of text. This is one check for all languages too. | what-changes | The text that one file gives is bounded |
| A file over one of these limits is skipped whole. It keeps its file record with the reason, as a file with an extraction error does today. All other files are indexed. | what-changes | A file that is nested too deeply does not stop a run; The text that one file gives is bounded; A sync treats a file over a limit as a full index does |
| A Ruby file that aborts the process today is indexed. The Ruby grammar moves to a commit that holds the fix of its maintainers, which no release has yet. | what-changes | The state of a grammar scanner does not end a run |
| A Python file with more than 380 different indentation widths is skipped before the parse. The fix for the Python grammar is not merged yet. Python itself refuses more than 100 levels of indentation. | what-changes | The state of a grammar scanner does not end a run |
| `codegraph status` counts each file whose extraction failed as a skipped source file, and `codegraph status --skipped` gives the reason | what-changes | Status counts the skipped source files; Status in JSON carries the counts of the skipped source files; Status lists the skipped source files on request |
| `codegraph affected` counts such a test file in its note about skipped test files. | what-changes | Affected says when the index skipped test files |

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
| 1 | plan | pass | ff029dedc130a04f51f94f8a9ff93ee3c447a5f3 | 562c3a416bafa834da1c10c52031f501e619d5ff6b3266724da64043d36cd302 | b34eb8641358 | changes-requested | 17 | 0 | 0 | 0 |  |
| 2 | plan | check | 9879beefcfbf760c81be775193b16d2ef5b83fd9 | 477e58d2f60456edc9a29a4fdba74988310f819e21da8fec55fe6cb64f053145 | c7aeeb9f327c | approve | 0 | 0 | 0 | 0 |  |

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
| R-1 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/index-build/spec.md","Requirement: The text that one file gives is bounded"],"The extraction SHALL stop before it holds much more text than that. This SHALL hold for each supported language."] | fixed | e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  |  | pap-1: D2 stops an extraction early only in Declare, but PHP and C/C++ build new long strings that never pass Declare: a PHP group use repeats its prefix for each clause, and a C declaration repeats its type name for each pointer declarator. A prefix or type name of 1 MB with 100,000 short entries builds about 100 GB before Finalize runs.; ped-1: A PHP group import builds prefix times clauses of text before any count runs: emitUseClause makes a new string for each clause and never calls Declare. A prefix of 2 MB and 500,000 short clauses fit in 4 MiB and give about 1 TB before Finalize.; ped-2: The type environments copy a type text for each variable, and no count sees it. In C, `Long *a, *b, ...;` makes one copy of Long per declarator, and TypeEnv keeps it. A type name of 2 MB with some 300,000 declarators gives hundreds of GB before Finalize, with no Declare call between. |
| R-2 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/index-build/spec.md","Requirement: The text that one file gives is bounded"],"each counted as often as it is held, THEN a full index and a sync SHALL skip the declarations and the references of that file"] | fixed | e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  |  | FinalizeIDs does not clear Imports or GlobNames, so a file that Finalize refuses still goes to the spill with that text. A JavaScript or Python import of many names from one long module path shares one string in memory, passes no Declare, and is written once for each name: 1 MB times 100,000 names is about 100 GB, after the limit has fired. |
| R-3 | 1 | 1 | blocker | in-change | drift | ["artifact",["design.md","D2: The allocator of the ids counts the text"],"`extract.File` builds the same cleared result after a panic, with the path, the language, the module key and the content hash."] | fixed | e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  | severity? suggestion 0.61 | D2 has extract.File build a failed result with its own content hash and skeleton. All 11 extractors already build that hash and skeleton before the parse, and sync.go computes the hash too. ## Reuse names no helper. |
| R-4 | 1 | 1 | blocker | in-change | drift | ["artifact",["design.md","D4: The reason comes from the file record"],"`Engine.SkippedSources` reads the file records with `errors` after the records of the skipped paths."] | fixed | e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  | severity? should-fix 0.61 | D4 adds a third read of failed file records in SkippedSources. CoverageSummary and CoverageRows each already apply the same 'has errors' rule, and the design reuses only the detail text. |
| R-5 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D4: The reason comes from the file record"],"read this one summary, so none of them changes on its own."] | fixed | e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  |  | D4 says that no output changes on its own once the summary holds the failed files, but SkippedFile.Text prints the detail only for a build tag and the size for a size limit. For extraction-failed it prints the reason alone, so the row of the list lacks the error text. |
| R-6 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["proposal.md","Out of scope"],"Memory that grows with pairs of declarations and not with one name: many Go types that each implement many interfaces, and a long chain of embedded Go interfaces."] | fixed | e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  |  | The goal says that one bad file never uses up the memory, but the proposal puts memory that grows with pairs of declarations out of scope and gives no reason. Its own example takes 0.6 GB from 137 KB, and a file can have 4 MiB. No choice of explore.md, no answer of clarify.md and no item of Not covered records the exception. |
| R-7 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Migration Plan"],"A rollback rebuilds it again."] | fixed | e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  | scope? deviates-design 0.71 | The migration plan says that a rollback rebuilds the store again, but the sync of an older binary refuses a store with a higher revision. After a rollback the index stays as it is and each sync fails until the user runs a full index. |
| R-8 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/index-status/spec.md","Requirement: Status lists the skipped source files on request"],"with no path outside the repository and at most 256 bytes long"] | fixed | e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  |  | The spec limits the text of an error in the list to 256 bytes and to paths inside the repository, and no scenario and no task tests it for status --skipped. A build that joins the stored errors as they are passes each planned test, because the text of the scenario is short and has no path. |
| R-9 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D2: The allocator of the ids counts the text"],"`Finalize` adds the length of each string that it reads, and stops with `ErrTooMuchText` above the limit."] | fixed | e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  | scope? deviates-design 0.64 | Finalize counts each string it reads, so also ids, kinds, file paths and edge ends, and not only names and types. A Go struct of 4 MiB with 800,000 fields `Aab0,` has about 10 MB of names, but over 100 MiB of counted strings. The file is skipped with a false reason. |
| R-10 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D1: The parser refuses a deep tree"],"Each caller of the parser gets the check with this, also `ParseRange`."] | fixed | e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  |  | The depth check in ParseRange drops references with no reason. The Rust macro reader turns each parse error into no calls. `m!(a.a.a...)` is flat in the tree of the file and deep in the tree of the range, so the file stays indexed, its macro calls are lost, and status shows nothing. |
| R-11 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D2: The allocator of the ids counts the text"],"`FinalizeIDs` clears the result for an error today and marks it as an internal error, which ends the run."] | fixed | e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  |  | The result of a file over the text limit is not cleared in FinalizeIDs: Imports and GlobNames stay. A file that is refused because its import paths pass 100 MiB still puts them into the spill file, and the later passes read them back. |
| R-12 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/index-build/spec.md","Requirement: The state of a grammar scanner does not end a run"],"Such a Ruby file SHALL be indexed."] | fixed | e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  |  | The Ruby pin does not meet the requirement for all files that pass the state of the scanner. Each heredoc word now takes 7 bytes and not 4, so four words of 250 characters fit 1,024 bytes before the move and do not after it. The scanner then forgets its heredocs, and their bodies parse as code. |
| R-13 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/index-build/spec.md","Scenario: A long class name and many members"],"the extraction makes no more than 200 MiB of names"] | fixed | e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  |  | No task checks how much text the extraction makes. The scenario for Big.java ends in `no more than 200 MiB of names`, and task 2.3 names no such assertion. A build that drops the stop in Declare still ends with the right error in Finalize, so a small case with a lowered limit passes. |
| R-14 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/index-build/spec.md","Requirement: The text that one file gives is bounded"],"add up to more than 100 MiB"] | fixed | e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  |  | No task tests the two sides of the text limit. The requirement skips a file above 100 MiB, so a file at exactly the limit is indexed. Task 2.1 tests only that the total stays below the limit plus one name, and a repeated string far past it. |
| R-15 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/index-build/spec.md","Scenario: Nothing changed"],"the sync extracts no file, and the output recommends no sync"] | fixed | e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  |  | The scenario `Nothing changed` ends in a status that recommends no sync, and its covering task checks only that the sync parses no file. The test in internal/indexer does not run status. |
| R-16 | 1 | 1 | should-fix | in-change | drift | ["artifact",["tasks.md","1. The depth of a tree"],"For each grammar it parses an expression in 11,000 pairs of parentheses, or the deepest form that the grammar has"] | fixed | e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  | severity? suggestion 0.77 | Tasks 1.1 and 1.2 each need a per-language table of deeply nested source, in two packages. The plan names no shared generator. |
| R-17 | 1 | 1 | suggestion | in-change |  | ["artifact",["tasks.md","3. The scanners"],"Each case indexes in a child process, because the fault of today ends the process."] | fixed | e6bd78d266988c61f06cc0a295563dbc8e9680e6 | 1 |  |  | Tasks 1.2 and 3.1 index in a child process, but neither ## Reuse nor the tasks name the existing helper TestHelperIndex for it. |

## Reviewed files

| path | content | patch |
|---|---|---|
| openspec/changes/bounded-extraction/.openspec.yaml | 79f5993be61bb21fa909cc918628c5939110f4cc |  |
| openspec/changes/bounded-extraction/clarify.md | c3828e2cc57e7e029acc58512bbbd7dafec03399 |  |
| openspec/changes/bounded-extraction/design.md | 59c0380930d5a6c41ec51cf73aba49b6c8ab6afc |  |
| openspec/changes/bounded-extraction/explore.md | 557cf4b89c00f7298f659979cf6841f9a7182632 |  |
| openspec/changes/bounded-extraction/proposal.md | b145c7e135ae5ed51027732f5100fce42ad1f761 |  |
| openspec/changes/bounded-extraction/specs/graph-queries/spec.md | 4eaaf09e9d3322324063180773153c19b105d471 |  |
| openspec/changes/bounded-extraction/specs/index-build/spec.md | c62913936642676cb039cb11edd7cbaf5bb9481c |  |
| openspec/changes/bounded-extraction/specs/index-status/spec.md | f2be5857927e93b0058f898f819ec50ed4722fe9 |  |
| openspec/changes/bounded-extraction/tasks.md | sha256:cd80cb70cdc81360c7a5381517c44525d102689c523b5add6829913e55e65880 |  |
