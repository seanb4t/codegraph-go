## ADDED Requirements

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
