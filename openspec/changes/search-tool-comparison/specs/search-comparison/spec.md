# Spec Delta

## Purpose

Gives maintainers repeatable numbers on how well codegraph, a text search and a syntax search answer the same code questions, and on what each answer costs an agent.

## ADDED Requirements

### Requirement: An independent answer key

The comparison SHALL build the answer key of each corpus from the output of a compiler-based indexer on each run. It SHALL take no fact of the key from codegraph.

#### Scenario: Two functions have one name
- **WHEN** an indexer reports two functions with the name `Next` in one file, each with its own callers
- **THEN** the key holds two functions, and each has only its own callers

#### Scenario: A reference that is no call
- **WHEN** a function passes `parse` as a value and does not call it
- **THEN** the key does not count that function as a caller of `parse`
- **AND** an answer that lists it is neither right nor wrong

#### Scenario: A Go type conversion
- **WHEN** the source holds `SeqNum(x)`, and `SeqNum` is a type
- **THEN** the key holds no call for it

#### Scenario: A key with no functions
- **WHEN** an indexer ends without an error and its output holds no function
- **THEN** the run stops with an error that names the corpus

#### Scenario: The Java indexer skips a source file
- **WHEN** the compiler reports errors and writes no index for one of the source files
- **THEN** the run stops with an error that names the file

#### Scenario: The Java compiler reports errors and indexes each file
- **WHEN** the compiler reports errors and writes an index for each source file
- **THEN** the run goes on, and the report shows the full number of errors, also when it is over 100

#### Scenario: A Rust toolchain without the standard library source
- **WHEN** the Rust toolchain does not hold the source of the standard library
- **THEN** the run stops before it makes the key, with an error that names the missing part

### Requirement: Pinned inputs

The comparison SHALL measure each corpus at the commit in its list, with an index that the codegraph under test makes in the same run.

#### Scenario: A checkout at another commit
- **WHEN** the work directory holds a corpus at another commit
- **THEN** the comparison does not measure that checkout, and gets the pinned commit

#### Scenario: An index of an earlier run
- **WHEN** the work directory holds the corpus at the pinned commit, with an index of an earlier run
- **THEN** the comparison removes that index, makes a new one and reports the time of the new one

### Requirement: A fixed sample

The comparison SHALL draw its questions from the key with a fixed seed. The same key SHALL give the same questions in the same order.

#### Scenario: Two runs on one key
- **WHEN** the comparison draws the sample two times from one key
- **THEN** both samples hold the same functions in the same order

#### Scenario: An indexer writes its files in another order
- **WHEN** two outputs of an indexer hold the same facts in a different order
- **THEN** both give the same sample

#### Scenario: A function with no caller
- **WHEN** the key holds a function that nothing calls
- **THEN** the sample for the callers question does not hold it

#### Scenario: A name that a macro makes
- **WHEN** the source line of a function in the key does not hold the name of the function
- **THEN** no sample holds that function

### Requirement: Callers are scored by calling function

The comparison SHALL score an answer to the callers question by calling functions, where a function is its file and the line of its definition. It SHALL sum the right, wrong and missed callers over the sample for precision and recall.

#### Scenario: Two hits in one function
- **WHEN** `rg` prints two lines that lie in one function that calls X
- **THEN** the answer has one right caller

#### Scenario: A call outside each function
- **WHEN** a variable at the top level of a file gets its value from a call of X, and a tool prints that line
- **THEN** the file counts as one right caller

#### Scenario: A function that calls itself
- **WHEN** X calls itself, and a tool lists X as its own caller
- **THEN** the row is neither right nor wrong

#### Scenario: A row for another function with the same name
- **WHEN** codegraph lists callers for two definitions of `Next`, and the question is about one of them
- **THEN** only the rows of that definition are scored
- **AND** the output size counts the whole answer

#### Scenario: Two overloads in one Java class
- **WHEN** a class has `add(int a)` and `add(String a)`, and codegraph lists callers with the parameters of the overload that each one calls
- **THEN** only the rows with the parameters of the overload in the question are scored

#### Scenario: Codegraph knows only another definition
- **WHEN** codegraph does not have the function in the question, and answers with the callers of the only other function of that name in the matching files
- **THEN** no row is scored, and the report counts the question as a function that codegraph does not have

#### Scenario: A row with an ambiguous overload
- **WHEN** codegraph marks a row as ambiguous between overloads
- **THEN** the row counts as a caller that codegraph named

#### Scenario: A hit in a file outside the key
- **WHEN** a tool prints a line of a file that the key does not cover
- **THEN** the line is neither right nor wrong, and the output size counts it

### Requirement: File rows have their own recall

WHEN codegraph names a file as a caller, the comparison SHALL report one result that leaves such rows out and one result that counts them.

#### Scenario: A file row for calls in a macro
- **WHEN** codegraph lists a file as a caller, and two functions that a macro in that file declares call X
- **THEN** the result without file rows misses both callers
- **AND** the result with file rows has both callers

#### Scenario: A file row with no such call
- **WHEN** codegraph lists a file as a caller, and the key has no call of X there outside a function or in a function that a macro declares
- **THEN** the result with file rows has one wrong caller

### Requirement: Definitions are scored by location

The comparison SHALL score an answer to the definition question against each function in the key that has the name. A line is right when it lies between the first line of a definition and the line of its name.

#### Scenario: A name with three definitions
- **WHEN** the key holds three functions with the name `Close`, and a tool prints two of them and one call
- **THEN** the answer has two right locations, one wrong location and one missed location

#### Scenario: A definition of more than one line
- **WHEN** a Java method has an annotation on line 10 and its name on line 12
- **THEN** a tool that prints line 10, 11 or 12 is right, and a tool that prints line 9 or 13 is wrong

#### Scenario: A row of a kind that the key does not hold
- **WHEN** codegraph lists a struct field with the name in the question
- **THEN** the row is neither right nor wrong, and the output size counts it

#### Scenario: A longer name
- **WHEN** the question is about `ReadAmp`, and codegraph lists the function `computeReadAmp`
- **THEN** the row counts as a wrong location

### Requirement: An error is never an empty answer

IF a tool fails or the comparison cannot read its whole answer, THEN the run SHALL stop with an error that names the tool, the corpus and the question.

#### Scenario: The search finds nothing
- **WHEN** `rg` ends with exit code 1 and prints nothing
- **THEN** the answer is empty, and the run goes on

#### Scenario: The search fails
- **WHEN** `rg` ends with exit code 2
- **THEN** the run stops with an error

#### Scenario: Codegraph has no such function
- **WHEN** codegraph answers that the file holds no definition of the name, or that no file holds the symbol
- **THEN** the answer is empty, and the report counts it as a function that codegraph does not have

#### Scenario: Codegraph finds no callers
- **WHEN** codegraph has the function and answers that it found no callers
- **THEN** the answer is empty, and the run goes on

#### Scenario: Codegraph gives another error
- **WHEN** codegraph answers with an error result of another kind
- **THEN** the run stops with an error

#### Scenario: A row that the comparison cannot read
- **WHEN** the count in the header of an answer of codegraph differs from the number of rows that the comparison read
- **THEN** the run stops with an error

#### Scenario: An answer at the row limit
- **WHEN** codegraph answers with the 1000 rows that are its maximum
- **THEN** the comparison scores the rows as an agent gets them, and the report shows the number of such answers

### Requirement: The cost of an answer

The comparison SHALL report the size of the answers of each tool in o200k tokens and in bytes, and the median time of an answer over five runs. WHILE it measures time, it SHALL run one query at a time.

#### Scenario: The size of an answer
- **WHEN** the comparison reports a tool
- **THEN** the report shows the median and the mean of the tokens, and the median and the mean of the bytes, for one answer

#### Scenario: The fixed cost
- **WHEN** the comparison reports codegraph
- **THEN** rows apart from the answers show the index time, the start time of the MCP server, and the tokens of the tool list and the server instructions

### Requirement: The report explains its numbers

The report SHALL show, for each corpus and question, the platform, the tool versions, the pinned commit, the seed, the size of the sample, the counts behind each precision and recall, and the results split by how many functions have the name.

#### Scenario: A tool with no answers
- **WHEN** a tool names nothing for each question of a group
- **THEN** the Markdown report and the JSON report show its precision in that group as not available, and not as zero or one

#### Scenario: Names with many functions
- **WHEN** the sample holds names of one function, of two to five and of six or more
- **THEN** the report has one group for each, with the number of questions in it

#### Scenario: The uncertainty of a result
- **WHEN** the report shows a precision or a recall of a whole sample
- **THEN** it also shows a 95% interval that comes from the questions of the sample

### Requirement: The comparison gates nothing

WHEN each measurement is complete, the comparison SHALL end with success, whatever the numbers are.

#### Scenario: Codegraph loses
- **WHEN** codegraph has the lowest recall of all tools
- **THEN** the run ends with success, and the report shows that recall in the same table as the others
