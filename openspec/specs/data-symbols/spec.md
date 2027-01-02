# data-symbols Specification

## Purpose
Let users find statically named variables and fields and follow their relationships. Preserve useful reference paths without inventing runtime call targets.

## Requirements

### Requirement: Module and package data declarations

CodeGraph MUST expose statically named package or module bindings in Go, TypeScript, JavaScript, TSX, and Python. Declaration lists MUST preserve each binding. Go `_` and JavaScript or TypeScript destructuring holes MUST NOT become symbols. Python, JavaScript, and TypeScript `_` identifiers within this declaration scope MUST remain symbols. Callable declarations MUST NOT acquire duplicate data nodes.

#### Scenario: Grouped and destructured bindings
- **WHEN** supported source declares multiple package or module bindings in one statement
- **THEN** each statically named binding is discoverable with its owner and source location
- **AND** unrelated declarations retain their identities

#### Scenario: Existing exported arrow function
- **WHEN** an exported TypeScript constant already represents an arrow function
- **THEN** its existing callable identity remains the single declaration identity

### Requirement: Deterministic declaration kinds

Go package var/const MUST use variable/constant. JavaScript/TypeScript/TSX module var/let/const MUST use variable/variable/constant, except direct arrow/function expressions MUST use function. Callable aliases MUST retain their data kind. Python module assignments and annotations MUST use variable. Go struct fields, Java/TypeScript/JavaScript/TSX class fields, Java interface fields, and Python class/receiver attributes MUST use field. Methods MUST retain their callable kind.

#### Scenario: Modifiers do not invent new declaration kinds
- **WHEN** source declares an uppercase Python assignment, a Java static final field, and a TypeScript readonly field
- **THEN** their kinds are variable, field, and field respectively
- **AND** supported modifiers remain metadata

#### Scenario: A module callable is not exported
- **WHEN** a JavaScript module binds a direct function expression to a nonexported constant
- **THEN** that declaration has one function identity
- **AND** a separate alias to that function retains its variable or constant kind

#### Scenario: A Python module binding has only an annotation
- **WHEN** a module declares `x: int` without an initializer
- **THEN** CodeGraph emits one variable declaration for `x`

### Requirement: Statically named fields

CodeGraph MUST expose named Go struct fields, TypeScript and JavaScript class fields, Java class and interface fields, and Python class attributes. It MUST expose Python instance attributes assigned through the declared instance receiver. Repeated writes MUST resolve to one logical field per owner and name.

#### Scenario: Multiple fields share a declaration
- **WHEN** a Go struct or Java class declares several named fields together
- **THEN** each field is discoverable under the correct containing type

#### Scenario: Python instance attribute repeats
- **WHEN** two methods assign the same attribute through their declared instance receiver
- **THEN** both assignments reference one field owned by that class
- **AND** a same-named field in another class remains distinct

#### Scenario: A Python instance write shadows a base class attribute
- **WHEN** a subclass method assigns `self.value` and its base declares class attribute `value`
- **THEN** the assignment establishes the subclass field and does not become a write to the base attribute

#### Scenario: A field name is computed dynamically
- **WHEN** a field name depends on runtime computation
- **THEN** CodeGraph does not invent a named field from the expression text

#### Scenario: A field and method share a name
- **WHEN** a Java class declares field `size` and method `size()`
- **THEN** owner-qualified data lookup resolves field reads while calls to `size()` resolve to the method
- **AND** the field does not enter the bare-name call index in fresh or incremental indexing

### Requirement: Ownership and initialization relationships

Data symbols MUST retain their declaring owner and statically resolvable initializer references. A callable value stored in a variable MUST retain a binding relationship to its target. Initialization MUST NOT create a call edge unless the initializer actually invokes a callable, or holds a function whose body invokes one in a language for which the capability `graph-index` gives that call to the variable.

#### Scenario: Function value assignment
- **WHEN** a Go package declares `var daemonList = daemon.List`
- **THEN** the graph links the variable to `daemon.List` as a reference
- **AND** the assignment alone does not create a caller of `daemon.List`

#### Scenario: Initializer invokes a function
- **WHEN** a data initializer calls a statically resolved function
- **THEN** the graph records that call separately from the initializer's value references

#### Scenario: Initializer holds a function that invokes a function
- **WHEN** a Go package declares `func Other() {}` and `var hooks = map[string]func(){"o": func() { Other() }}`
- **THEN** the graph records a call edge from the variable `hooks` to `Other`

#### Scenario: A function value in an initializer that calls nothing
- **WHEN** a Go package declares `func Other() {}` and `var keep = map[string]func(){"o": Other}`
- **THEN** the variable `keep` is no caller of `Other`

### Requirement: Scoped data references

CodeGraph MUST link statically resolvable reads and writes to the correct data declaration. Reference metadata MUST distinguish read, write, and combined access. Local shadowing and equal names in other owners MUST NOT create incorrect data references.

#### Scenario: A local binding shadows a module variable
- **WHEN** a function reads a local name that shadows an indexed module variable
- **THEN** the graph does not link that read to the module variable

#### Scenario: One function reads and writes a field
- **WHEN** one source symbol both reads and writes the same field
- **THEN** the graph preserves both access roles even if storage combines the references into one edge

### Requirement: Bounded inherited field resolution

Java, TypeScript, JavaScript, and TSX field lookup MUST follow uniquely established base-class chains to accessible declaring owners, unless a derived field shadows the name. Python receiver assignments MUST belong to the lexical class. Python reads MUST prefer established instance fields, then uniquely established class chains. Ambiguous ownership, inaccessible private fields, descriptors, and dynamic method resolution MUST remain unresolved.

#### Scenario: An inherited Java, TypeScript, JavaScript, or TSX field is read
- **WHEN** a derived class reads an accessible field declared only in its established base class
- **THEN** the reference targets the base field
- **AND** adding a same-named derived field changes that reference to the derived owner

#### Scenario: A Python descriptor controls an attribute
- **WHEN** an attribute read depends on descriptor behavior rather than an established data field
- **THEN** CodeGraph leaves the data target unresolved

### Requirement: Conservative calls through bindings

CodeGraph MUST resolve calls through a unique static callable binding within a named analysis context. Evidence MUST retain the binding path and context. Competing assignments within that context, unknown receivers, or ambiguous targets MUST prevent a definitive target. Caller queries MUST represent calls rather than arbitrary references. Equal call edges MUST merge direct and derived evidence deterministically.

#### Scenario: A unique imported function binding is invoked
- **WHEN** a call invokes a variable bound to one imported function without competing writes in the analyzed scope
- **THEN** callers, callees, and impact can follow the call to that function
- **AND** the graph retains the variable's binding relationship

#### Scenario: A mutable binding has competing targets
- **WHEN** the analyzed source assigns different callable values to one variable
- **THEN** CodeGraph retains the known value references
- **AND** it does not claim one definitive call target from the initializer alone

#### Scenario: A mutable function-kind binding changes value
- **WHEN** a JavaScript or TypeScript module reassigns a function-expression binding declared with `let` or `var`
- **THEN** calls through that binding pass the same competing-write analysis regardless of its function kind
- **AND** no direct name lookup bypasses that analysis

#### Scenario: A data binding is invoked
- **WHEN** a caller invokes a variable that uniquely binds a function
- **THEN** its access to the variable is a read reference and its call targets the function
- **AND** no calls edge targets the variable node

#### Scenario: Direct and alias calls share endpoints
- **WHEN** one function calls a target directly and through a supported alias
- **THEN** one call edge retains direct evidence and the alias path with its context
- **AND** reversed extraction order produces the same evidence

### Requirement: Go production and test binding contexts

Go production binding analysis MUST exclude `_test.go` writes without excluding test files from indexing. Test analysis MUST include production and test writes. Test callers MUST use test context. Non-test callers MUST carry evidence only for contexts that establish a unique target. Evidence MUST distinguish `go-production` from `go-test` and MUST NOT imply equivalent runtime behavior.

#### Scenario: Tests replace the daemon function binding
- **WHEN** `internal/cli/daemon.go` calls `daemonList` and `internal/cli/daemon_test.go` assigns a competing stub
- **THEN** production evidence connects the non-test caller to `daemon.List`
- **AND** conflicting test-context call evidence is absent while test declarations and known value references remain indexed

#### Scenario: Production code replaces the binding
- **WHEN** non-test source assigns a competing target to `daemonList`
- **THEN** the initializer alone cannot establish the production call target

### Requirement: User-visible data symbol access

Definitions and explore MUST expose the new data symbols and their reference relationships. CLI and MCP MUST preserve their existing response envelopes. Kind filters and graph presentation MUST accept the new field kind. A data read MUST NOT become a function caller.

#### Scenario: A user requests a field definition
- **WHEN** a user selects an indexed field through CLI or MCP
- **THEN** the response identifies its owner, kind, language, and source location

#### Scenario: A user asks for callers of a referenced function
- **WHEN** the function is stored in a variable but never invoked
- **THEN** the variable initializer does not appear as a caller

### Requirement: Fresh and updated index agreement

Existing indexes MUST gain the new data facts after the supported rebuild path. Adding, editing, renaming, and deleting data declarations MUST remove stale facts. A fresh index and an incrementally updated index MUST agree on the resulting semantic facts.

#### Scenario: An unchanged source file gains extraction support
- **WHEN** a user opens an index built before this capability
- **THEN** the index rebuilds through the existing migration mechanism
- **AND** unchanged files gain their supported data declarations and references

#### Scenario: A field moves to another owner
- **WHEN** an edit removes a field from one class and adds it to another
- **THEN** queries show the new owner and contain no references to the removed field

### Requirement: Dependency-aware reference updates

Synchronization MUST persist binding-write contributions and lookup dependencies, including unresolved bindings and inherited owner/name chains. Changes to write sets, owners, or shadowing declarations MUST re-resolve unchanged dependent files. Added and removed conflicts MUST update call evidence for each analysis context. The batch MUST commit dependency metadata and resulting facts together.

#### Scenario: Another file adds then removes a competing write
- **WHEN** a production file adds a competing assignment to a binding used by an unchanged caller
- **THEN** synchronization removes the caller's unsupported derived call evidence
- **AND** removing that assignment restores the same evidence as a fresh index

#### Scenario: A subclass gains a shadowing field
- **WHEN** a class edit adds a field that shadows its base field
- **THEN** unchanged files that used the inherited lookup re-resolve to the subclass field

### Requirement: Explicit completeness boundary

Acceptance evidence MUST cover each supported language and declaration form with independently expected facts. Documentation MUST distinguish supported static forms from dynamic or deferred forms. Unrestricted locals, reflection, Java record components, enum-specific declarations, and general overload resolution remain outside this change.

#### Scenario: Unsupported forms appear beside supported fields
- **WHEN** a source file contains both supported fields and deferred constructs
- **THEN** the supported fields pass exact acceptance cases
- **AND** the evaluation retains deferred constructs as visible coverage gaps

### Requirement: Node lists the readers and writers of a data symbol

For a variable, a constant or a field, `node` and `codegraph_node` MUST print the line `**Accessed by ←**` after `**Called by ←**`. The line MUST list each source of a `references` edge with an access role to the symbol, once, as `name (path:line, role)`. A source is a definition, or the file of module-level code, whose name is its path. The role MUST be the stored `read`, `write` or `read_write`. The entries MUST be ordered by file, then name, then line.

#### Scenario: A method reads and writes a field

- **WHEN** `p/Account.java` declares the field `balance` and the method `deposit` at line 7, `deposit` runs `balance += amount` and `return balance`, and a user runs `codegraph node balance`
- **THEN** the output contains the line `**Accessed by ←** deposit (p/Account.java:7, read_write)`

#### Scenario: Readers in two files

- **WHEN** `b.go` declares `func second()` and `a.go` declares `func first()`, both read the package variable `count`, and a user runs `codegraph node count`
- **THEN** `**Accessed by ←**` lists `first (a.go:...)` before `second (b.go:...)`

#### Scenario: Module-level code writes a variable

- **WHEN** `main.go` declares `var x = f()`, no function reads or writes `x`, and a user runs `codegraph node x`
- **THEN** the output contains the line `**Accessed by ←** main.go (main.go:1, write)`

### Requirement: Node lists the initializer value of a data symbol

For a variable, a constant or a field, `node` and `codegraph_node` MUST print the line `**Initialized to →**` after `**Accessed by ←**`. The line MUST list the targets of the symbol's `references` edges with `binding=init`, as `name (path:line)`.

#### Scenario: A variable holds a function

- **WHEN** `main.go` declares `func start()` at line 3 and `var run = start`, and a user runs `codegraph node run`
- **THEN** the output contains the line `**Initialized to →** start (main.go:3)`

### Requirement: The data lines appear only for data symbols

The single-definition view of a data symbol MUST print `**Accessed by ←**` and `**Initialized to →**`, also for an empty list. If a list is empty, a section of the multi-definition view MUST NOT print its line. The section of any kind other than a variable, a constant or a field MUST NOT change. In the multi-definition view, a data section with entries uses more of the body budget, so a later section can move to the list of other definitions.

#### Scenario: Nothing accesses a constant

- **WHEN** a Go file declares `const limit = 3`, no code reads `limit`, and a user runs `codegraph node limit`
- **THEN** the output ends with the lines `**Accessed by ←** ` and `**Initialized to →** `, each with an empty list

#### Scenario: A field and a method share a name

- **WHEN** `p/Account.java` declares the field `size` and the method `size()` at line 12, the method returns the field, and a user runs `codegraph node size`
- **THEN** the field's section contains the line `**Accessed by ←** size (p/Account.java:12, read)`
- **AND** the method's section contains no `**Accessed by ←**` line and no `**Initialized to →**` line

#### Scenario: A function keeps its output

- **WHEN** a user runs `codegraph node deposit` on the `p/Account.java` fixture
- **THEN** the output contains no `**Accessed by ←**` line and no `**Initialized to →**` line

### Requirement: The graph UI carries the data lines

For a data symbol, the graph UI's node detail MUST carry the entries of `**Accessed by ←**` with their roles, and the entries of `**Initialized to →**`. The browse view MUST show each of the two lists that has an entry.

#### Scenario: The graph UI asks for a field

- **WHEN** the graph UI calls `GetNodeDetail` for `balance` on the `p/Account.java` fixture
- **THEN** the response's `accessed_by` holds one entry, whose node is `deposit` and whose access is `read_write`
- **AND** its `initialized_to` is empty
