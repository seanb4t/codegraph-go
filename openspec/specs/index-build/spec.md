# index-build Specification

## Purpose
How a full index runs. It covers the limit on the work in flight and on each write batch. It also covers how a new store replaces the old one and how a run keeps other writers out. Last, it covers how a run ends on an error.

## Requirements

### Requirement: Work in flight is bounded by the worker count
A full index reads each file in three passes: extract, structure and resolve. Route detection reads files between the first two. In each of these steps, a file holds working state from the moment a worker claims it until the step is done with it. A full index SHALL let at most W files hold working state at any time. For a `--workers` value above zero, W SHALL be that value. Otherwise W SHALL be `runtime.GOMAXPROCS(0)`.

#### Scenario: Where working state ends in each pass
- **WHEN** a full index with 2 workers runs over a tree of 3 Go files and one Express file
- **AND** it reports that a file stopped holding working state in a step
- **THEN** for the extract pass, a read of the spill file at the offset of that file returns its record
- **AND** for route detection, the route result of the run holds the route nodes of that file
- **AND** for the structure pass, the structural edge list of the run holds the edges of that file
- **AND** for the resolve pass, after the run ends, the store holds the records of that file

#### Scenario: Two workers over many files
- **WHEN** `codegraph index --workers 2` runs over a tree of 500 Go source files
- **THEN** no more than 2 files hold working state at the same time in any pass
- **AND** 2 files hold working state at the same time at least once

#### Scenario: Default worker count follows the CPU limit
- **WHEN** `codegraph index` runs without `--workers`, or with `--workers 0` or `--workers -1`, in a process whose `GOMAXPROCS` is 3
- **THEN** no more than 3 files hold working state at the same time
- **AND** 3 files hold working state at the same time at least once

#### Scenario: One worker
- **WHEN** `codegraph index --workers 1` runs in a process whose `GOMAXPROCS` is 3
- **THEN** no more than 1 file holds working state at any time

#### Scenario: More workers than files
- **WHEN** a full index runs with a worker count of 2^40 over a tree of 3 Go source files
- **THEN** the run succeeds, and no more than 3 files hold working state at the same time

### Requirement: Write batches are bounded
A full index SHALL write the graph in batches under a fixed cap. Before it adds a record to a batch that is already above the cap, the writer SHALL commit that batch. So a batch SHALL exceed the cap by at most its last record. Each batch SHALL hold at least one record. A run SHALL commit at least one batch, the one that holds the metadata record.

#### Scenario: A large graph spans several batches
- **WHEN** a full index of a tree of 500 Go source files runs with a batch cap of 64 KiB
- **THEN** it commits more than one batch
- **AND** each batch without its last record is at or below 64 KiB, and no batch is empty

#### Scenario: A small graph still commits
- **WHEN** a full index runs over a tree with one Go source file
- **THEN** it commits at least one batch, and the store holds the node of that file

#### Scenario: An empty tree
- **WHEN** a full index runs over a tree with no source files
- **THEN** it commits exactly one batch, which holds the metadata record

### Requirement: An import writes in bounded batches
`graphstore.Import` SHALL write the records of an export stream in batches under the same cap as a full index. When the stream holds a metadata record, `Import` SHALL commit it in its last batch. `Import` SHALL commit no empty batch.

#### Scenario: A large export
- **WHEN** `graphstore.Import` reads an export of 5,000 nodes into an empty store with a batch cap of 64 KiB
- **THEN** it commits more than one batch, and each batch without its last record is at or below 64 KiB
- **AND** a new export of that store is byte-identical to the input

#### Scenario: An empty export
- **WHEN** `graphstore.Import` reads an export stream with no records into an empty store
- **THEN** it returns no error, commits no batch, and the store holds no record

### Requirement: A failed full index leaves the previous store unchanged
A full index SHALL build the new store apart from the live store and SHALL replace the live store in one atomic step. A run that fails, is cancelled or stops halfway SHALL leave the previous store readable, with the same records it held before the run.

#### Scenario: A commit error halfway through
- **WHEN** a full index of an indexed tree of 500 Go source files runs with a batch cap of 64 KiB
- **AND** its third batch commit returns an error
- **THEN** the run returns that error
- **AND** the store holds the same records as before the run, its metadata record included

#### Scenario: The exchange cannot take the live store
- **WHEN** a full index of an indexed tree runs
- **AND** another handle holds the store open from the start of the resolve pass until the run returns
- **THEN** the run returns the store-locked error
- **AND** the store holds the same records as before the run, and the `.codegraph` directory holds no scratch directory of that run

#### Scenario: The process is killed before the exchange
- **WHEN** a full index of an indexed tree of 500 Go source files runs with a batch cap of 64 KiB
- **AND** its process gets `SIGKILL` after its second batch commit
- **THEN** the next command that opens the store reads the records that the store held before the run

#### Scenario: The process is killed after the exchange
- **WHEN** the process of a full index gets `SIGKILL` right after the exchange and before it removes the old store
- **THEN** the next command that opens the store reads the new graph

#### Scenario: A first index fails
- **WHEN** a tree of 500 Go source files has a `.codegraph` directory and no indexed graph
- **AND** a full index of that tree runs with a batch cap of 64 KiB, and its third batch commit returns an error
- **THEN** the run returns that error, and the store holds no node, edge, file record or metadata record

#### Scenario: A reader opens the store during a first index
- **WHEN** a full index runs over a tree with no store, and another handle opens and closes the store during the extract pass
- **THEN** the run succeeds, and the store holds the new graph

#### Scenario: A full index succeeds
- **WHEN** a tree is indexed, one of its files is deleted, and a full index runs again
- **THEN** the store holds the same records as a fresh index of the changed tree, and no record of the deleted file remains

### Requirement: A full index is the only writer of its store
While a full index runs, no other writer SHALL commit to its store. A sync that starts during the run SHALL fail with the store-locked error and SHALL leave the store unchanged. A read of the store during the run SHALL see the previous graph. The run SHALL write a coverage generation one more than the generation that the store held at the start of the run.

#### Scenario: A sync during a full index
- **WHEN** a sync of the same tree starts while a full index of its store is in the extract pass
- **THEN** the sync returns the store-locked error
- **AND** after the full index ends, the store holds its graph, with a coverage generation one more than before

#### Scenario: A read during a full index
- **WHEN** a handle opens and reads the store while a full index of an indexed tree is in its resolve pass
- **THEN** it reads the same records as before the full index started

### Requirement: A full index leaves no scratch data
After a full index ends, with success or with an error, no scratch directory or spill file of that run SHALL remain. A run creates its scratch directory under a pending name, and locks it before it renames it. A full index SHALL NOT remove a scratch directory whose lock another process holds. When the store is in a real `.codegraph` directory, and not behind a link, the next full index SHALL remove the scratch directories that a killed run left there.

#### Scenario: After a commit error
- **WHEN** a full index of a tree of 500 Go source files runs with a batch cap of 64 KiB
- **AND** its third batch commit returns an error
- **THEN** the `.codegraph` directory holds no scratch directory of that run

#### Scenario: After a success
- **WHEN** a full index succeeds
- **THEN** the `.codegraph` directory holds no scratch directory, and the store directory holds no spill file

#### Scenario: After a killed run
- **WHEN** a full index of a tree of 500 Go source files runs with a batch cap of 64 KiB
- **AND** its process gets `SIGKILL` after its second batch commit, and the next full index runs to its end
- **THEN** the scratch directory of the killed run does not exist, and the store holds the records of a fresh index

#### Scenario: A run killed while it created its scratch directory
- **WHEN** the `.codegraph` directory holds a pending scratch directory whose lock file no process holds, and a full index runs to its end
- **THEN** that pending directory does not exist

#### Scenario: A scratch directory that another process holds
- **WHEN** another process holds the lock file of a scratch directory in the `.codegraph` directory, and a full index runs to its end
- **THEN** that scratch directory and its lock file still exist

### Requirement: The first error stops the whole run
When any worker or the writer of a full index fails, the run SHALL stop every pass and SHALL return that first error. After the run returns, no goroutine of the run SHALL remain.

#### Scenario: A writer error
- **WHEN** a full index of a tree of 500 Go source files runs with a batch cap of 64 KiB
- **AND** its second batch commit returns an error while workers still resolve files
- **THEN** the run returns that commit error
- **AND** after it returns, no goroutine of the run remains

#### Scenario: A worker error
- **WHEN** a full index runs, and one worker returns an internal error for one file
- **AND** the step of that worker is the extract pass, route detection, the structure pass or the resolve pass
- **THEN** the run returns that error
- **AND** after it returns, no goroutine of the run remains, and the `.codegraph` directory holds no scratch directory of that run

#### Scenario: A cancel while workers wait
- **WHEN** the writer stops reading, every worker waits for a token, and the context of the run is cancelled
- **THEN** the run returns the cancel error
- **AND** after it returns, no goroutine of the run remains

### Requirement: A full index removes nothing in another directory
In any other directory, such as the directory beside a store that a link moved, or the target of a `.codegraph` that is a link, a full index SHALL NOT remove any directory except the scratch directory of this run and the store that it replaces, because the directory may hold files of a person. It SHALL report each directory that has the name of a scratch directory and that no process holds, in a warning that names the path and says to remove it by hand. The run SHALL go on.

#### Scenario: A scratch directory beside a linked store
- **WHEN** `<repo>/.codegraph` is a directory, `<repo>/.codegraph/store` is a link to `<repo>/store-real`, and `<repo>/store-real.scratch-123/` holds a file
- **AND** a full index runs to its end
- **THEN** `<repo>/store-real.scratch-123/` and its file still exist, and the run reports a warning that names that path

#### Scenario: A .codegraph that is a link
- **WHEN** `<repo>/.codegraph` is a link to `<repo>/cg-real`, and `<repo>/cg-real/store.scratch-123/` holds a file
- **AND** a full index runs to its end
- **THEN** `<repo>/cg-real/store.scratch-123/` and its file still exist, and the run reports a warning that names that path

### Requirement: A worktree index leaves old seed directories
The preparation of the index of a worktree SHALL NOT remove the old `.codegraph.seed-<digits>` directories under the worktree root. It SHALL name each one in a warning, one line for each directory.

#### Scenario: An old seed directory in a worktree
- **WHEN** a linked worktree has no index, and its root holds `.codegraph.seed-123/` with a file
- **AND** the preparation of its index runs
- **THEN** `.codegraph.seed-123/` and its file still exist, and a warning line names that path

### Requirement: A scratch name has an exact shape
A name is the name of a scratch directory only when it is the prefix of the store and the decimal digits of a 32-bit number, or the same with the pending prefix. A discovery of the files of the repository SHALL skip a directory with such a name, and SHALL index a directory whose name only starts like one.

#### Scenario: A directory whose name only starts like a scratch directory
- **WHEN** `<repo>/.codegraph/store` is a link to `<repo>/store-real`, and `<repo>/store-real.scratch-notes/` holds a Go file
- **AND** a full index runs to its end
- **THEN** the directory and its file still exist, and the store holds the symbols of the Go file

### Requirement: A file that is nested too deeply does not stop a run

IF the syntax tree of a source file, or that of the arguments of a Rust macro in it, has more than 10,000 levels, THEN a full index and a sync SHALL skip the declarations and the references of that file, SHALL record the reason in its file record, and SHALL index all other files. This SHALL hold for each supported language.

#### Scenario: A long chain of names

- **WHEN** `deep.js` holds one expression with a chain of 2,000,000 names, `a.js` declares `function run()`, and a user runs `codegraph index`
- **THEN** the command succeeds, and the index holds `run`
- **AND** the file record of `deep.js` holds the error `nested more than 10,000 levels deep`, and the index holds no declaration of `deep.js`

#### Scenario: Each language

- **WHEN** a tree holds, for each supported language, one file with an expression that is nested 11,000 levels deep and one file with a function, and a user runs `codegraph index`
- **THEN** the command succeeds, the index holds each function, and the file record of each deep file holds the error

#### Scenario: Deep arguments of a Rust macro

- **WHEN** `deep.rs` holds a macro call whose argument is a chain of 11,000 names, `a.rs` declares `fn run()`, and a user runs `codegraph index`
- **THEN** the index holds `run` and no declaration of `deep.rs`, and the file record of `deep.rs` holds the error

#### Scenario: A deep file below the limit

- **WHEN** `table.go` declares `var T = "a" + "a" + ...` with 5,000 operands and then `func After() {}`, and a user runs `codegraph index`
- **THEN** the index holds `T` and `After`, and the file record holds no error

### Requirement: The size of what one file gives is bounded

IF the declarations and the references that the extraction of a source file in any supported language gives have a size of more than 64 MiB, THEN a full index and a sync SHALL skip the declarations and the references of that file, SHALL record the reason in its file record, and SHALL index all other files. The extraction SHALL stop before it holds much more than the limit.

#### Scenario: A long type name and many calls

- **WHEN** `big.go` declares a type whose name has 50,000 characters, a variable of that type and 4,000 calls through the variable, `a.go` declares `func Run()`, and a user runs `codegraph index`
- **THEN** the command succeeds, and the index holds `Run`
- **AND** the file record of `big.go` holds the error `its symbols and references add up to more than 64 MiB`

#### Scenario: A long class name and many members

- **WHEN** `Big.java` declares a class whose name has 1,000,000 characters and 100,000 fields, and a user runs `codegraph index`
- **THEN** the command succeeds, the file record of `Big.java` holds the error, and the extraction makes no more than 200 MiB of names

#### Scenario: One long text that many names share

- **WHEN** `big.php` imports 100,000 classes in one group whose prefix has 1,000,000 characters, `big.c` declares 100,000 pointers in one declaration whose type name has 1,000,000 characters, `a.go` declares `func Run()`, and a user runs `codegraph index`
- **THEN** the command succeeds, the index holds `Run`, and the file records of `big.php` and `big.c` hold the error

#### Scenario: Many short declarations

- **WHEN** a Go file at a path of 200 characters declares one struct with 100,000 fields of 4 characters, and a user runs `codegraph index`
- **THEN** the index holds each field, and the file record holds no error

#### Scenario: A large generated file

- **WHEN** a file of 4 MB holds 40,000 functions with names of 60 characters, and a user runs `codegraph index`
- **THEN** the index holds each of the 40,000 functions

### Requirement: Each declaration and each reference counts for the size of a file

The size of what a file gives SHALL be 96 bytes for each declaration and each reference, 16 bytes for each argument of a call, and the length of each name, type and path that they hold, counted as often as it is held. In a Rust file, each path that a glob import can give for a name SHALL count 32 bytes and its length. The type of a variable SHALL count when it is longer than 512 bytes.

#### Scenario: Calls in nested functions

- **WHEN** a JavaScript file of less than 100 KB holds 150 functions inside each other with 6,000 calls `a();` in the innermost one, so that each function around a call gives a reference of its own, and a user runs `codegraph index`
- **THEN** the command succeeds, and the file record holds the error

#### Scenario: Many names and many values

- **WHEN** a Go file of less than 100 KB declares 150 variables in one declaration with 6,001 values, so that each pair of a name and a value gives a reference, and a user runs `codegraph index`
- **THEN** the command succeeds, and the file record holds the error

#### Scenario: Many glob imports and many names

- **WHEN** a Rust file of less than 100 KB has 1,500 glob imports and calls 1,500 different functions that it does not declare, so that each pair of an import and a name gives a path, and a user runs `codegraph index`
- **THEN** the command succeeds, and the file record holds the error

### Requirement: The state of a grammar scanner does not end a run

A full index and a sync SHALL NOT end because a Ruby or a Python file gives the scanner of its grammar more state than the scanner can save. The run SHALL index such a Ruby file with the declarations that the parser finds in it. IF the lines of a Python file have more than 380 different indentation widths, THEN the run SHALL skip the declarations and the references of that file, SHALL record the reason in its file record, and SHALL index all other files.

#### Scenario: A long heredoc word

- **WHEN** `a.rb` opens a heredoc with a word of 300 characters and then declares `def after`, and a user runs `codegraph index`
- **THEN** the command succeeds, and the index holds `after`

#### Scenario: Several heredocs on one line

- **WHEN** `a.rb` opens five heredocs on one line, with words of 200, 200, 200, 200 and 203 characters, and then declares `def after`, and a user runs `codegraph index`
- **THEN** the command succeeds, and the index holds `after`

#### Scenario: Many nested Python blocks

- **WHEN** `a.py` has 520 nested `if` blocks with an f-string in the deepest one, `b.py` declares `def run()`, and a user runs `codegraph index`
- **THEN** the command succeeds, and the index holds `run`
- **AND** the file record of `a.py` holds the error `more than 380 indentation widths`

#### Scenario: Python blocks below the limit

- **WHEN** `a.py` has 100 nested `if` blocks and then declares `def after()`, and a user runs `codegraph index`
- **THEN** the index holds `after`, and the file record holds no error

### Requirement: A sync treats a file over a limit as a full index does

After a sync, the store SHALL be equal to that of a full index of the same tree, also for a file that goes over a limit or comes back below it. A file over a limit that did not change SHALL NOT be extracted again by a sync, and SHALL NOT make `codegraph status` recommend a sync.

#### Scenario: A file goes over the limit

- **WHEN** `a.js` declares `run`, `b.js` calls `run`, and an edit after the index nests an expression in `a.js` 11,000 levels deep
- **THEN** after `codegraph sync` the index holds no `run` and no call of it, and the store is equal to that of a full index

#### Scenario: A file comes back below the limit

- **WHEN** the user then takes that expression out of `a.js` and runs `codegraph sync`
- **THEN** the index holds `run` and its call from `b.js`, the file record holds no error, and the store is equal to that of a full index

#### Scenario: Nothing changed

- **WHEN** the index holds the record of a file over a limit, no file changed, and a user runs `codegraph sync` and then `codegraph status`
- **THEN** the sync extracts no file, and the output recommends no sync
