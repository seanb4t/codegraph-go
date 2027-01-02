# Language Capability Matrix

This is the D-11 language capability matrix ([`.planning/milestones/v0.1-phases/05-language-coverage-resolution-breadth/05-CONTEXT.md`](https://github.com/seanb4t/codegraph-go/blob/planning-archive-v0.15.0/.planning/milestones/v0.1-phases/05-language-coverage-resolution-breadth/05-CONTEXT.md))
— the human-readable half of the coverage contract. The machine-readable
half lives in `internal/indexer/capability/matrix.go`, and
`internal/indexer/capability/matrix_test.go` proves the two stay identical:
every coverage value below matches the Go descriptor exactly, and every gap
bullet below is a byte-for-byte copy of a `Gaps` entry in `matrix.go`. If
this table and the Go descriptor ever drift, `go test ./internal/indexer/capability/...`
fails — this document cannot silently overclaim.

**Coverage legend:** `full` = validated end-to-end (priority-4 via a
corresponding behavioral test in `testdata/golden/`, mainstream-tier via
that axis's own dedicated test coverage); `partial` = works within an
explicitly bounded, named scope (see that language's gaps below); `none` =
does not apply or is not implemented (always paired with a named gap
explaining why).

## Coverage Table

| Language | Extraction | Resolution | Implements edges | Routing |
|---|---|---|---|---|
| `go` | full | full | full | full |
| `java` | full | full | full | full |
| `csharp` | full | full | full | full |
| `python` | full | full | none | full |
| `typescript` | full | full | full | full |
| `tsx` | full | full | full | full |
| `javascript` | full | full | none | full |
| `rust` | full | partial | partial | none |
| `ruby` | full | partial | none | none |
| `php` | full | partial | partial | none |
| `c` | full | partial | none | none |
| `cpp` | full | partial | none | none |
| `swift` | full | partial | partial | none |
| `kotlin` | full | partial | partial | none |

This covers exactly the 14 languages registered in
`internal/indexer/extract/languages.go`'s `LanguageSpec` registry (Go +
priority-4 [Java, C#, Python, TypeScript, TSX, JavaScript] + mainstream-6
[Rust, Ruby, PHP, C, C++, Swift, Kotlin]) — `matrix_test.go` asserts this
set is exact, no missing, no extra.

**Requirement mapping:** priority-4 (`java`/`csharp`/`python`/`typescript`/`tsx`/`javascript`)
= LANG-02..05, validated against Phase-1-locked corpora through hermetic
internal/corpora resolution, failing loudly on absence (02-03, D-10).
Mainstream-6 = LANG-06, documented-partial per
D-04/D-11. Implements edges = RES-02/RES-03 (05-09). Routing = LANG-07 (05-12),
covering the five priority frameworks only: Gin (Go), Spring (Java),
ASP.NET (C#), Django/Flask/FastAPI (Python), Express/NestJS
(TypeScript/TSX/JavaScript).

---

## Repeated names and overloads

Each declaration gets one node. Two methods with one name under one type are overloads. The indexer gives them one `overload_set` node. The type contains the set, and the set contains each overload. A name with one declaration gets no set.

A call resolves among the candidates of its name under its owner. The arity filter runs first. An optional, default or variadic parameter widens the range, and a spread argument sets a lower bound. The argument types that the extractor knows filter second. A type mismatch rejects a candidate in two cases. One of the two types is final, such as `int` or `String`. Or both types are in the index. When one candidate remains, the call gets an edge to it. When one candidate is more specific than the others, it wins. For example, `add(String)` wins over `add(Object)` for a `String` argument. When several candidates remain, the call gets an edge to the set, marked `ambiguous`. When none remains, the call stays unresolved.

A receiver resolves through a type environment, not through its name. The extractor records the declared type of each parameter, local, field and receiver word. A call through a local that holds the result of another call takes that call's return type in a second pass. The extractor never reads the case of a name to decide what the name means.

A same-file reference resolves to the innermost declaration of its name whose scope holds the reference. Only module-level declarations enter the cross-file index. In TypeScript, only exported declarations enter it. A JavaScript file with no ESM export keeps every module-level declaration reachable, because the extractor does not read `module.exports`.

The `node`, `callers`, `callees` and `impact` commands accept `--signature`. The MCP tools with the same names accept the `signature` input. The value is the parameter types of one overload, such as `"String, Throwable"`. Without it, `callers`, `callees` and `impact` report across every overload of the name, and each row carries the overload it belongs to. The output marks an ambiguous caller as `ambiguous`. Without it, `node` lists each overload as a definition. The `explore` command folds a set into one row that names the overloads.

A name can also have several definitions that are not one overload set, for example two functions of one name in two files, or a typing stub and the real function. Then `callers`, `callees` and `impact` report across every definition. The output lists the definitions, and each row names the definition it belongs to by its file and line. The `--file` flag, and the `file` input of the MCP tools, keeps the definitions in the files whose path contains the value. If no definition matches, the query fails and lists each file that holds a definition.

The rules for two declarations with one name under one owner differ by language.

| Language | Rule |
|---|---|
| Java, C#, Kotlin, C++, Swift | The two are overloads. |
| Python, Ruby, JavaScript | At module level the last definition wins, as at run time. |
| C, C++ and C# under `#if`, PHP under a `function_exists` guard | The two are alternatives. A call to the name reaches their set as ambiguous. |
| C, C++ | A prototype whose definition is in the same file gets no node. |
| Ruby | A class or module that a file reopens is one node in that file. |
| Swift | The qualified name carries the argument labels, so `move(to:)` and `move(by:)` are two functions. |
| Go | A repeated `init` and any other repeat get ordinal ids. |

Two limits remain. In Go, TypeScript, Java and C#, a local is visible from the end of its declaration to the end of its block. In the other languages a local is visible in the whole body. There, a local that shadows an import alias hides the alias in the whole body. A reference by path across languages, such as a route handler named in a string, is not resolved. The follow-up is [issue #249](https://github.com/seanb4t/codegraph-go/issues/249).

## Calls through an interface value

The column `Implements edges` says whether the index connects a type to the interfaces that it implements. It says nothing about the calls through a value of an interface type.

A call through an interface value is never a caller of a method that implements the interface. `callers`, `impact`, `affected` and `node` follow only the calls that the index stores, and the index does not know which type the value holds. What the call gives depends on the language:

| Language | A call through an interface value |
|---|---|
| Java, C#, PHP, Kotlin | It is a caller of the method of the interface, when the index knows the type of the value. |
| Go, TypeScript, TSX, Rust, Swift | It gives no caller. |

In Java, the index knows the type of a parameter `Runner r`, so `r.run()` is a caller of `run` of `Runner`. It does not know the type of `runners.get(0)`, so `runners.get(0).run()` is a caller of nothing. To find the calls that it knows, query the method of the interface.

A test that reaches a changed file only through an interface value is not in the list of `affected`.

## Test files

`affected` lists tests, and `explore` names the test files among the callers of a symbol. Both read the path of a file to decide whether it is a test file. The names are the ones that the test tools of the language use by default. Where the tools accept every name, they come from a guideline or a template:

| Language | A test file | Source of the names |
|---|---|---|
| Go | `*_test.go` | `go help test` |
| Java, Kotlin | `*Test`, `*Tests`, `*TestCase`, `*ITCase`, `*IT` after a lowercase letter or a digit, and `Test*` before a capital letter, a digit or `_` below a directory `test` or `tests`; each only outside a production root such as `src/main` or `src/commonMain` | [Surefire](https://maven.apache.org/surefire/maven-surefire-plugin/test-mojo.html#includes), [Failsafe](https://maven.apache.org/surefire/maven-failsafe-plugin/integration-test-mojo.html#includes) |
| C# | `*Test.cs`, `*Tests.cs` | [ASP.NET Core guidelines](https://github.com/dotnet/aspnetcore/wiki/Engineering-guidelines#unit-test-class-naming), [ASP.NET Core samples](https://learn.microsoft.com/aspnet/core/mvc/controllers/testing) |
| Python | `test_*.py`, `*_test.py`, `tests.py` | [pytest](https://docs.pytest.org/en/stable/explanation/goodpractices.html#conventions-for-python-test-discovery), [Django](https://docs.djangoproject.com/en/stable/topics/testing/overview/) |
| TypeScript, TSX, JavaScript | `*.test.*`, `*.spec.*`, `*-test.*`, `*_test.*`, `*-spec.*`, `*_spec.*`, each file below `__tests__`, and `test.*` at the root | [Jest](https://jestjs.io/docs/configuration#testmatch-arraystring), [Vitest](https://vitest.dev/config/include), [Node.js](https://nodejs.org/api/test.html#running-tests-from-the-command-line), [NestJS](https://docs.nestjs.com/fundamentals/testing) |
| JavaScript only | also `*Spec.js` and `*Spec.mjs` below a directory `spec`, `test` or `tests`, and each `.js`, `.mjs` and `.cjs` file directly in a directory `test` outside `src` | [Jasmine](https://jasmine.github.io/setup/nodejs.html), [Mocha](https://mochajs.org/running/test-globs/) |
| Rust | each file directly in a directory `tests`, `tests/*/main.rs`, and the file `tests.rs` of a module `tests` | [Cargo](https://doc.rust-lang.org/cargo/reference/cargo-targets.html#integration-tests), [the Rust book](https://doc.rust-lang.org/book/ch11-03-test-organization.html) |
| Ruby | `*_spec.rb`, `*_test.rb`, and `test_*.rb` below a directory `test`, without `test_helper.rb` | [RSpec](https://github.com/rspec/rspec/blob/main/rspec-core/lib/rspec/core/configuration.rb), [Minitest](https://github.com/minitest/minitest), [Rails](https://guides.rubyonrails.org/testing.html) |
| PHP | `*Test.php` | [PHPUnit](https://docs.phpunit.de/en/12.5/organizing-tests.html) |
| Swift | `*Tests.swift` | the template of [`swift package init`](https://github.com/swiftlang/swift-package-manager/blob/main/Sources/Workspace/InitPackage.swift) |
| C++ | `*_test.cc`, `*_unittest.cc`, also with `.cpp` and `.cxx` | [Google C++ Style Guide](https://google.github.io/styleguide/cppguide.html#File_Names) |
| C | no known convention | |

- Every symbol of a test file counts, also a helper in it.
- A helper in a file with another name, such as `tests/conftest.py`, is no test. The exceptions are the directories that the table names, such as `__tests__`.
- `affected` stops at a Go test file. It does not list a test in another file that reaches the change only through a helper in that file. Both files are in the same directory, so `go test` on that package runs both. In the other languages, `affected` lists a helper with the name of a test, such as `TestUtils.java`, and goes on to the tests behind it.
- The name of a function does not make a test. A production class can have the name `TestConnectionPool`. Except below a production root of Java or Kotlin, a production file with the name of a test does count, such as `src/jinja2/tests.py` of Jinja2 or `src/Node/Expression/Test/NullTest.php` of Twig.
- Some default names are left out, because they are also common names of other files. Examples are `test-*.js` of Node.js (`test-utils.js`), `test*.py` of unittest (`testing.py`), and `IT*.java` of Failsafe (`ITask.java`).
- Neither command lists a test in a file with another name. Projects in Java, Kotlin, C#, Swift and C++ can have such tests, because their build tools accept every name.
- In TypeScript, JavaScript and Go, a call that no named function makes has the file as its caller, or the variable whose value holds the call. The call in `it("runs", () => { run(); })` is an example, and so is a call in a Ginkgo suite, `var _ = Describe(...)`. The row of `affected` then has the kind `file` and names the test file, not the test. `affected` lists a variable of a test file by its own name.
- In TypeScript and JavaScript, `affected` follows calls only. It does not list a test that only names a class or a function, makes an object with `new`, or reads a variable. It also misses a call through an import of a directory (`./utils`) or of a package name.
- In Ruby and PHP, the index records no caller for a call that no named function makes, such as a call in an RSpec block or in `test "runs" do` of Rails. If a test calls a function only there, neither command lists it. The same holds for Kotest in Kotlin and Catch2 in C++.
- In PHP, the index misses calls from another namespace, such as `App\Tests`. In Ruby, it misses many calls into another file. In Python, it misses a call on a value without a known type, such as `client.get()` on a parameter that a pytest fixture fills.
- In Rust, neither command lists a unit test inside a source file. It also lists no test in a module of an integration test, such as `tests/suite/login.rs`.
- In every language, the index can skip a test file or a given file for its size, or because its extraction failed. `affected` then prints a note with the number of such files. `codegraph status --skipped` lists them.
- In Go, `affected` ends the row of a test in a file with a build constraint with the constraint. A plain `go test` does not run a test with a tag of the project, such as `[integration]`: `go test -tags=integration` does.
- In every language but Go, `affected` also prints a note that names a limit of the language that can hide a test. `explore` prints it when a caller of a symbol is in a file that is no test file. At a symbol with no caller, `explore` says nothing about tests.

## Semantic Evaluation Evidence

The semantic evaluation checks what the graph says about source. `task eval:semantic` compares CodeGraph with authored facts that independent tools qualify, and prints the current precision and recall. The format and the rules are in [`testdata/semantic/README.md`](../testdata/semantic/README.md).

A `full` cell above and a construct below answer different questions. A `full` cell says that the axis works end to end. A construct row says that a named case passes or a named issue holds the exact difference. A case proves its own facts and makes no claim for a whole repository.

| Language | Passing evidence | Exact limit |
|---|---|---|
| Go | `go/source-boundaries`, `go/nested-owners-and-aliases`, `go/grouped-bindings`, `go/lifecycle`, `go/public-queries`, `go/resolution` | No case holds a known gap. |
| Java | `java/resolution`, `java/inherited-methods`, `java/fields-and-owners`, `java/lifecycle`, `java/public-queries` | `TestSemanticCorpusSamples/java` |
| Python | `python/same-file-resolution`, `python/malformed-input`, `python/module-and-class-attributes`, `python/lifecycle`, `python/public-queries`, `python/resolution` | No case holds a known gap. |
| TypeScript | `typescript/class-hierarchy`, `typescript/module-bindings-and-fields`, `typescript/lifecycle`, `typescript/public-queries`, `TestSemanticTypeScriptCorpusEdges`, `typescript/resolution` | No case holds a known gap. |
| TSX | `tsx/components`, `tsx/nested-components` | No case evaluates lifecycle or public queries for TSX. |
| JavaScript | `javascript/module-functions`, `javascript/callable-declarations` | No case evaluates lifecycle or public queries for JavaScript. |

Four groups of constructs are outside the target specification, so they have the `unsupported` status. These are Go interface dispatch, Java records and enum-specific declarations, Python decorators and dynamic attributes, and TypeScript decorators. Each group has an `unsupported` case that records what the graph emits.

## Data Symbols and Callable Bindings

In Go, Java, Python, TypeScript, TSX and JavaScript, the index holds variables, constants and fields as symbols. A field is a data member of a type, and its owner is that type. `codegraph node` and `codegraph_node` show the owner and the language of a field. `--kind field` limits a search to fields.

A function that reads or writes a data symbol has a `references` edge to it. The edge records the access as `read`, `write` or `read_write`. A data symbol has a `references` edge to the name that its initializer holds. A call in an initializer is a call of the data symbol.

A call through a data symbol becomes a read of that symbol. It also becomes a call of a function when the binding evidence names exactly one function. The binding evidence is every value that the index sees written to the symbol. The rules are these:

- Every write must name the same function. Two different functions, or a value that is not a resolved name, withhold the call.
- A symbol can hold another data symbol. The index follows such a chain for a bounded number of steps and stops at a cycle.
- A field that a subclass can write establishes no function, because the index does not know all of its writes.
- A data symbol in a module with a syntax error establishes no function, and a write from such a module writes an unknown value. In Go the module is the package, without the files that the build of the reader leaves out. In Python, TypeScript and JavaScript it is the file.
- A function that code reassigns, as `let f = function () {}` and then `f = g`, holds every value written to it. A call into it is a read of it until every write assigns the function itself.
- A field that two base classes supply from different declaring types does not resolve.
- In Go, a call outside a `_test.go` file uses only the writes outside test files. A call inside a test file also uses the writes of test files. A test that replaces a function variable therefore does not change the production callers.
- In Java, two source roots can declare one package, as `guava/src` beside `android/guava/src`. A call or a type name then resolves in the source root of the calling file.
- In Go, a keyed composite-literal element writes its field. A write through a receiver of unknown type writes every field it can reach. That is a field of that name in the same package, or an exported field of that name in any package. Its value is unknown, so it withholds a call through the field.

The read reference stays when the call is withheld. A data read never makes a caller. `callers`, `callees` and `impact` follow only calls, so they do not list a function that only reads a symbol. `explore` can list a field and shows it inside the source of its owner. A field that matches a query only through the name of its owner does not take the place of a function.

The limits of each language are under Per-Language Gaps below. Record components and enum constants of Java, which declare no field, are one example.

## Per-Language Gaps

### `go`

- The value of a composite-literal element is not recorded as a read. A keyed element still records its write to the field.
- A method call through a field of a struct or through a package variable resolves through the type that the declaration records. The declaration can be in another file or in another package of the module. A field that an embedded struct declares resolves the same way.
- A variable or a constant records its written type, or the type of a composite literal, of the address of one, or of `new(T)`. With another initializer, such as a call, it records no type, and a method call on it stays unresolved.
- In a declaration such as `left, right struct{ ... }`, only the first name gives its fields to a call from another file. A struct with no name below the depth `maxNestedFieldDepth` gives none.
- A struct with no name that embeds a struct gives no field of the embedded struct to a call. With `mu struct{ Base }`, the call `d.mu.set.Inc(1)` stays unresolved.
- A struct that another struct embeds with a tag or with type arguments, such as `Base[int]`, gives no field and no method to a call on the outer struct.
- A type that a dot import brings in records the package of the declaring file. So a call from another file through a field of that type stays unresolved.
- A call on the result of a call whose return type has a package qualifier resolves only when the calling file imports that package under the same name.
- A package name can differ from the last element of its import path, as in `example.com/dep/v2`. Without a name in the import, a type of such a package records no type. A call on a value of that type stays unresolved.
- A read or a write of a field of a struct with no name gets no edge in the file that declares the struct. `d.mu.versions = x` is such a write.
- The index holds each Go file, whatever its build constraint says. A reference reaches only a declaration in the build of its own file: the default build of the machine that made the index, with the fewest changes that the constraint of the file needs, and with a system and an architecture that Go supports together. So a call in a file with no constraint reaches the copy of that machine, such as `open_darwin.go`, and a call in a file with the tag `integration` reaches the declarations behind that tag too. A reference with no declaration in its build gets no edge. A sync on another system builds the index again.
- A type can have one copy for each system and its methods in a file with no constraint. The methods then belong to the copy of the default build. A call on the type in a file of another system finds none of them and gets no edge. The same holds for a method that the type gets from a struct that the build of the caller does not have.
- A type whose methods are in files of different systems implements an interface when its methods together have the names. The check reads the build constraint of the file of the type, and not of each method.
- The experiments that a Go release turns on, such as `goexperiment.jsonv2`, count as off.
- A file whose constraint has more than 10 custom tags sees the default build and its own declarations. Two files whose constraints have more than 10 custom tags together give no `implements` edge, unless the default build has both.
- A `//go:build` line that is not valid, a second such line, and a constraint that is too long for the parser of Go count as no line. In a repository with thousands of different constraints, the check that one build can hold a type and an interface stops after a fixed amount of work. After that, only two files of the default build give an `implements` edge.
- When a file sees two declarations of one name, such as `main` in two scripts with `//go:build ignore`, a reference reaches one of them. A file sees its own declarations first.
- When two systems write one index in a shared folder, each sync that follows a write by the other system builds it again.
- A slice, an array, a map, a channel, a function, a tuple, a union or an intersection names no owner as a recorded type. `Counter | null` is such a union. So a call through an element of a field of another file, such as `x.items[0].m()`, stays unresolved.
- A method that depends on the type argument of a generic field type does not resolve through the field.
- A local name with no known type hides a variable of the module, and a method call on it stays unresolved. A parameter, a name of a pattern and a name that a function around the call declares are such names.
- A read or a write of a field through a field of another file does not use the recorded type. `d.set.count = 1` is such a write. Only a call uses it.
- A receiver that is an element or the result of a call records no read of a field that it names. `d.sets[0].Inc(1)` records no read of `sets`.
- A receiver with more fields in its chain than `goextract.MaxReceiverSteps`, or with a longer form than `goextract.MaxReceiverFormLen`, gets no receiver path. Only the types that the calling file knows resolve it. A declaration whose type text is longer than `goextract.MaxRecordedTypeLen` records no type.
- The sync rules for a recorded type follow a field and a variable, also after a method of the type or of a supertype changes. They do not follow a receiver whose type the calling file writes, such as a parameter.

### `java`

- A bare name that is not a local, a parameter or a field of the enclosing class resolves as a read through `this` does. Inside an anonymous or local class, the receiver is the enclosing named class. A method of the class with the same name as the field stops this lookup.
- Record components and enum constants declare no field. Case `java/records-and-enums` records what the graph emits.
- A call through a parameter, a local or a field resolves through the declared type of that name. The field can be one that another file declares, a static field such as `Holder.shared`, or a constant of an interface. A field of a superclass resolves the same way. A static import of a method from another package does not resolve.
- A pattern variable of `instanceof` or of `switch` has no type, so a method call on it stays unresolved.
- When an anonymous class does not declare a bare name, the index reads the name as a field of the class around it. So a call through a field that the anonymous class inherits can resolve to the wrong field.
- The index reads the qualifier of a type as a package. So a call through a field of a type that a class qualifies, such as `Outer.Node`, stays unresolved.
- A type that a wildcard import brings in records the package of the declaring file. So a call from another file through a field of that type stays unresolved.
- An enum and a record have no node. So a method call on a value of such a type stays unresolved.
- A slice, an array, a map, a channel, a function, a tuple, a union or an intersection names no owner as a recorded type. `Counter | null` is such a union. So a call through an element of a field of another file, such as `x.items[0].m()`, stays unresolved.
- A method that depends on the type argument of a generic field type does not resolve through the field.
- A read or a write of a field through a field of another file does not use the recorded type. `d.set.count = 1` is such a write. Only a call uses it.
- A receiver that is an element or the result of a call records no read of a field that it names. `d.sets[0].Inc(1)` records no read of `sets`.
- A receiver with more fields in its chain than `goextract.MaxReceiverSteps`, or with a longer form than `goextract.MaxReceiverFormLen`, gets no receiver path. Only the types that the calling file knows resolve it. A declaration whose type text is longer than `goextract.MaxRecordedTypeLen` records no type.
- The sync rules for a recorded type follow a field and a variable, also after a method of the type or of a supertype changes. They do not follow a receiver whose type the calling file writes, such as a parameter.
- TestCorpusBehavior_Java now resolves the Phase-1-locked guava corpus through hermetic internal/corpora resolution and FAILS LOUDLY on absence (02-03, D-10) — the old source-as-specification self-consistency fallback is retired.

### `csharp`

- A bare using-imported cross-namespace call or inheritance reference — C#'s dominant idiom — is an accepted, documented gap: only fully-qualified cross-namespace references and same-namespace references resolve, since no global symbol table is built at parse time.
- The extractor reads the members under each branch of an `#if`. Two branches that declare one member are alternatives, and a call to that member is ambiguous.
- partial class/struct/record/interface fragments share one node keyed by (qualifiedName, namespace) with a deterministic sentinel FilePath/StartLine, rather than a resolve.go-coordinated first-fragment-by-path tie-break (Pitfall 5, scheme-b variant).
- TestCorpusBehavior_CSharp now resolves the Phase-1-locked serilog corpus through hermetic internal/corpora resolution and FAILS LOUDLY on absence (02-03, D-10) — the old source-as-specification self-consistency fallback is retired.

### `python`

- Only the class body and the receiver of a method declare a field. An attribute that code sets on another object, or through `setattr`, declares no field. Case `python/decorators-and-dynamic-attributes` records what the graph emits.
- A class attribute that holds an instance of a descriptor class declares no field. The index finds a descriptor class only in the same file, so an attribute that holds a descriptor from another file is an ordinary field.
- pyextract emits no KindInterface nodes — Python has no declared-interface construct, so base-class RefKindEmbeds refs never promote to an implements edge; interface->implementation dispatch traversal does not apply to Python.
- A plain unaliased `import foo.bar` populates no Imports entry (Python's own binding semantics bind only the top-level name); only an aliased plain import or a from-import populates Imports.
- Wildcard from-imports (`from x import *`) are not resolved.
- At module level the last definition of a name wins, as at run time.
- TestCorpusBehavior_Python now resolves the Phase-1-locked requests corpus through hermetic internal/corpora resolution and FAILS LOUDLY on absence (02-03, D-10) — the old self-skip source-as-specification fallback is retired.

### `typescript`

- A class field with a computed or quoted name declares no field, and an assignment through `this` alone declares no field.
- A method call through a class field or through a variable that another file declares resolves through the type that the declaration records. That type is the type annotation, or the class of a `new` expression. An object type, an indexed access type, a conditional type and a type query record no type. A type whose qualifier names no import of the file, such as `NodeJS.Timeout`, records none.
- A constructor parameter property, such as `constructor(private x: T)`, declares no field.
- A slice, an array, a map, a channel, a function, a tuple, a union or an intersection names no owner as a recorded type. `Counter | null` is such a union. So a call through an element of a field of another file, such as `x.items[0].m()`, stays unresolved.
- A method that depends on the type argument of a generic field type does not resolve through the field.
- A named import can give a name that records no type. A call on that name resolves to a callable of its module that has the name of the method.
- A local name with no known type hides a variable of the module, and a method call on it stays unresolved. A parameter, a name of a pattern and a name that a function around the call declares are such names.
- A read or a write of a field through a field of another file does not use the recorded type. `d.set.count = 1` is such a write. Only a call uses it.
- A receiver that is an element or the result of a call records no read of a field that it names. `d.sets[0].Inc(1)` records no read of `sets`.
- A receiver with more fields in its chain than `goextract.MaxReceiverSteps`, or with a longer form than `goextract.MaxReceiverFormLen`, gets no receiver path. Only the types that the calling file knows resolve it. A declaration whose type text is longer than `goextract.MaxRecordedTypeLen` records no type.
- The sync rules for a recorded type follow a field and a variable, also after a method of the type or of a supertype changes. They do not follow a receiver whose type the calling file writes, such as a parameter.
- A call in a static block of a class, in the arguments of a decorator, or in an arrow function or a function expression that a class field holds has no caller. A call in a class expression has none either. A method of an object literal in the value of a field gives its calls to the field, and a name that the method declares does not hide an import there.
- A renamed default import (`import Renamed from './foo'`) is an accepted gap — a default import only resolves when the local binding text coincides with the target's own declared symbol name.
- Directory-style imports (`./utils` resolving to `utils/index.ts`) and node_modules/package.json main/exports-map resolution are not implemented — only relative-specifier and tsconfig paths/baseUrl-aliased specifiers resolve.
- TestCorpusBehavior_TSJS reads the JavaScript files of the Phase-1-locked hugo corpus through hermetic internal/corpora resolution and FAILS LOUDLY on absence. That corpus holds no cross-file JavaScript call, so TestSemanticTypeScriptCorpusEdges takes cross-file TypeScript evidence from the pinned zustand corpus.

### `tsx`

- A class field with a computed or quoted name declares no field, and an assignment through `this` alone declares no field.
- A method call through a class field or through a variable that another file declares resolves through the type that the declaration records. That type is the type annotation, or the class of a `new` expression. An object type, an indexed access type, a conditional type and a type query record no type. A type whose qualifier names no import of the file, such as `NodeJS.Timeout`, records none.
- A constructor parameter property, such as `constructor(private x: T)`, declares no field.
- A slice, an array, a map, a channel, a function, a tuple, a union or an intersection names no owner as a recorded type. `Counter | null` is such a union. So a call through an element of a field of another file, such as `x.items[0].m()`, stays unresolved.
- A method that depends on the type argument of a generic field type does not resolve through the field.
- A named import can give a name that records no type. A call on that name resolves to a callable of its module that has the name of the method.
- A local name with no known type hides a variable of the module, and a method call on it stays unresolved. A parameter, a name of a pattern and a name that a function around the call declares are such names.
- A read or a write of a field through a field of another file does not use the recorded type. `d.set.count = 1` is such a write. Only a call uses it.
- A receiver that is an element or the result of a call records no read of a field that it names. `d.sets[0].Inc(1)` records no read of `sets`.
- A receiver with more fields in its chain than `goextract.MaxReceiverSteps`, or with a longer form than `goextract.MaxReceiverFormLen`, gets no receiver path. Only the types that the calling file knows resolve it. A declaration whose type text is longer than `goextract.MaxRecordedTypeLen` records no type.
- The sync rules for a recorded type follow a field and a variable, also after a method of the type or of a supertype changes. They do not follow a receiver whose type the calling file writes, such as a parameter.
- A call in a static block of a class, in the arguments of a decorator, or in an arrow function or a function expression that a class field holds has no caller. A call in a class expression has none either. A method of an object literal in the value of a field gives its calls to the field, and a name that the method declares does not hide an import there.
- A renamed default import (`import Renamed from './foo'`) is an accepted gap — a default import only resolves when the local binding text coincides with the target's own declared symbol name.
- Directory-style imports (`./utils` resolving to `utils/index.ts`) and node_modules/package.json main/exports-map resolution are not implemented — only relative-specifier and tsconfig paths/baseUrl-aliased specifiers resolve.
- TestCorpusBehavior_TSJS reads the JavaScript files of the Phase-1-locked hugo corpus through hermetic internal/corpora resolution and FAILS LOUDLY on absence. That corpus holds no cross-file JavaScript call, so TestSemanticTypeScriptCorpusEdges takes cross-file TypeScript evidence from the pinned zustand corpus.

### `javascript`

- A class field with a computed or quoted name declares no field, and an assignment through `this` alone declares no field.
- A method call through a class field or through a variable of another file resolves through the class of its `new` expression. A field or a variable with another initializer records no type, and a parameter has no type.
- A slice, an array, a map, a channel, a function, a tuple, a union or an intersection names no owner as a recorded type. `Counter | null` is such a union. So a call through an element of a field of another file, such as `x.items[0].m()`, stays unresolved.
- A named import can give a name that records no type. A call on that name resolves to a callable of its module that has the name of the method.
- A local name with no known type hides a variable of the module, and a method call on it stays unresolved. A parameter, a name of a pattern and a name that a function around the call declares are such names.
- A read or a write of a field through a field of another file does not use the recorded type. `d.set.count = 1` is such a write. Only a call uses it.
- A receiver that is an element or the result of a call records no read of a field that it names. `d.sets[0].Inc(1)` records no read of `sets`.
- A receiver with more fields in its chain than `goextract.MaxReceiverSteps`, or with a longer form than `goextract.MaxReceiverFormLen`, gets no receiver path. Only the types that the calling file knows resolve it. A declaration whose type text is longer than `goextract.MaxRecordedTypeLen` records no type.
- The sync rules for a recorded type follow a field and a variable, also after a method of the type or of a supertype changes. They do not follow a receiver whose type the calling file writes, such as a parameter.
- A call in a static block of a class, in the arguments of a decorator, or in an arrow function or a function expression that a class field holds has no caller. A call in a class expression has none either. A method of an object literal in the value of a field gives its calls to the field, and a name that the method declares does not hide an import there.
- JavaScript's own grammar has no interface_declaration node and no implements clause — class heritage is extends-only, so RefKindEmbeds refs never resolve to an interface target and never promote to an implements edge for pure-JavaScript files.
- A renamed default import (`import Renamed from './foo'`) is an accepted gap — a default import only resolves when the local binding text coincides with the target's own declared symbol name.
- Directory-style imports and node_modules/package.json main/exports-map resolution are not implemented — only relative-specifier and tsconfig paths/baseUrl-aliased specifiers resolve.
- TestCorpusBehavior_TSJS reads the JavaScript files of the Phase-1-locked hugo corpus through hermetic internal/corpora resolution and FAILS LOUDLY on absence. That corpus holds no cross-file JavaScript call, so the evidence for a cross-file JavaScript call is the fixture case `javascript/module-functions`.

### `rust`

- A call or a type of another file resolves through a `use`, `extern crate` or `mod` declaration of the module that holds it, or through a full path such as `crate::util::helper()`. The names of crates and modules come from each `Cargo.toml` and from the place of the file. A name with no import and no path resolves in its own module only, which is the file or an inline `mod` block. A glob import (`use a::*`) gives the names of its module. A name of the own module comes first, then a named import, then the globs. A name that the globs give two declarations for gets no edge.
- Some imports give no edge. A glob gives none when it names an enum (`use Color::*`) or a module of another file that re-exports. A path gives none when its first module comes from a glob of another file, or when it goes through a re-export or a private `use` of another file. A `use` path of the 2015 edition gives none when it starts at the crate root, outside a root file. A `use` in a function body gives none, and neither does a crate outside the repository or one that a dependency line renames with `package = "..."`.
- A module that a `#[path]` attribute, an `include!` or a macro places has the name of its place on disk. In a module file of a binary, a test, a bench or an example with a directory of its own, such as `src/bin/x/util.rs`, a path that starts with `crate` misses or reaches a module of another binary.
- The manifest scan does not read `[lib]` or a target as an inline table, the keys that turn off target discovery (such as `autobins`), or a `Cargo.toml` above the index root. After an edit of a `Cargo.toml` with no edit of a Rust file, `codegraph index --force` is needed to read the new names.
- A path to a name that two files of one module path declare can reach either one, such as `run` in `src/lib.rs` and `src/main.rs`, or in two packages with one library name. A `use` path of the 2015 edition, or a crate outside the repository, reaches a crate of the repository that has its name. This holds too when one file re-exports the name and the other declares it. After a glob import in a function body, a name that the glob gives can reach a declaration or an import of the file with that name, and a module name that a glob gives can reach a crate of the repository with that name. When a module or type and a function of two other files are imported with one local name, only the first import counts. A glob also takes the private imports of another module in the same file, which Rust refuses. When one glob gives a function and another gives a type of that name, a call to the name gets no edge.
- A path with type arguments (`Vec::<u8>::new()`) or angle brackets (`<T as Trait>::f()`) does not resolve. An `impl` block in another file than its type gives methods with no owner. The fields of a struct of another file have no type, and neither has a field of the result of a call (`p.line` after `let p = Page::new()`), a name that a function declares twice with different types, or the result of a function whose return type is imported, or has a lifetime, or has a path that does not start with `crate`, `self` or `super`. A local that shadows an import hides it in the whole function.
- The calls in the arguments of a macro invocation are read when the arguments are in parentheses or brackets and parse as Rust, up to eight invocations deep. A macro at the top level of a file or of an inline `mod` block has the file as the caller of its calls. These arguments give no edge: arguments in braces, arguments that are no Rust expression (such as `json!({ "a": f() })` and the `%id` of `tracing`), and the arguments of `cfg`, `stringify`, `quote`, `quote_spanned`, `parse_quote`, `parse_quote_spanned`, `matches`, `assert_matches`, `debug_assert_matches`, `asm`, `global_asm` and `naked_asm`, also the first argument of `matches`, which is an expression. A macro in a `const` or `static` initializer gives none either, and neither does an invocation at the last byte of a file of exactly 4 MiB. A path that only a macro can write (`$crate::name`) and a name that a macro builds from parts give no edge. Any other macro that takes `name(args)` as something that is no call gives a wrong edge. These limits hold inside macro arguments as outside them. An import that gives no edge gives none here. A name of a pattern that is no single name, such as `|(i, item)|` or `|&item|`, has no type, so a method call on it gives no edge. When a local around it has the same name and a type, the call resolves with that type, also for `|mut line|` with no written type. A name that is declared again with another type or with none gives no edge. When the first declaration has no known type, as in `for (i, l) in rows()`, a call before the second one resolves with the type of the second. A name that a pattern binds and that is also a function of the file reaches that function. A method call on a receiver of unknown type, such as `items[0].run()`, and one on the result of a function that returns `Self` give no edge.
- A declaration in an inline `mod` block has a node, up to 64 nested blocks. Of the copies of a module that `#[cfg]` selects, a call reaches one. A name behind more than 64 `use` declarations in a row gets no edge, and neither does a path of more than 128 names or a name inside more than 128 `use` lists. `rustextract/scope.go` also limits the memory for the paths and the globs of one file. Past these limits, a name gets no edge, and a module gets no nodes. An item in a function body has no node. Macro-generated items are invisible. The callees generic_function and macro_invocation stay unresolved; trait default-method inheritance is not resolved (no conformance-retry pass for Rust).
- No framework route detector exists for Rust — LANG-07 covers only the five priority frameworks (Gin/Spring/ASP.NET/Django-Flask-FastAPI/Express-NestJS).

### `ruby`

- Ruby's moduleKey is per-file (like Python's), so there is no same-module (directory-shared) resolution tier; require binds no local alias, and require_relative populates Imports but only helps when the required file's basename happens to textually match the referenced constant.
- A bare, no-parens, no-argument method call (`helper`) is grammatically ambiguous with a local-variable reference in tree-sitter-ruby's own grammar — a verified real grammar limitation, not an oversight (`helper()`, with parens, extracts correctly).
- `include`/`extend`/`prepend` mixins are not extracted as edges; dynamic method definition (`define_method`, `method_missing`) is invisible; Ruby has no declared-interface construct in this extractor, so dispatch synthesis never fires.
- No framework route detector exists for Ruby (e.g. Rails) — LANG-07 covers only the five priority frameworks.

### `php`

- Cross-module resolution works only when a use-imported simple name's target moduleKey matches exactly; a fully-qualified inline reference (`extends \App\Base`) is recorded by simple name only, not as an alternate lookup key.
- Trait inclusion (`use TraitName;` inside a class body) is not extracted as an edge; `object_creation_expression` (`new Widget()`) is not tracked as a calls edge; magic methods (`__call`, `__get`) are invisible.
- A namespace-less file falls back to a less-precise composer.json PSR-4/path-derived moduleKey.
- No framework route detector exists for PHP (e.g. Laravel/Symfony) — LANG-07 covers only the five priority frameworks.

### `c`

- A quoted `#include` links the file to the header beside it, or else to that path from the repository root. An angle-bracket include and the include directories of build files link nothing. A bare call resolves in its own file, then in the included files, one include depth at a time. A call through a prototype goes to the one definition in another file with the same name and parameter types. A `static` function stays internal to its file. Macros, calls through function pointers, implicit declarations, and structs or globals across headers stay unresolved. A top-level qualifier of a parameter stays in the match key, so `int f(int);` does not match `int f(const int x)`.
- A prototype whose definition is in the same file gets no node. Two definitions under the branches of one `#if` are alternatives, and a call to them is ambiguous.
- Anonymous structs, preprocessor-macro-generated symbols, and multi-declarator declaration lines (only the first declarator is considered) are not extracted.
- C has no interface/dispatch construct — not applicable to a procedural language; no implements synthesis is attempted.
- No framework route detector exists for C — LANG-07 covers only the five priority frameworks.
- `.h` files default to the C grammar (a documented default disposition for the C/C++ header-extension ambiguity) — a C++-only header using C++-specific syntax will misparse under the C grammar unless renamed .hpp/.hh.

### `cpp`

- Includes and calls across files follow the C rules, and the prototype match also ignores default arguments. The index reads every `.h` header as C. An out-of-line method whose qualifying type lives in a different file resolves through a cross-file RefKindContains reference. Namespace-qualified names do not disambiguate, because the index flattens namespace bodies. So a prototype can match a definition with the same name in another namespace.
- Template declarations/instantiations, pure-virtual/bodyless method prototypes, operator overloads, and qualified-identifier base classes (`class A : ns::Base`) are not extracted/resolved.
- cextract never emits KindInterface for C++ (no interface/pure-virtual distinction) — base_class_clause embeds edges never promote to an implements edge.
- No framework route detector exists for C++ — LANG-07 covers only the five priority frameworks.
- `.h` files default to the C grammar (a documented default disposition for the C/C++ header-extension ambiguity); C++ claims only unambiguous extensions (.cpp/.cc/.cxx/.hpp/.hh).

### `swift`

- No module-scoped symbol index exists at this tier — the SPM Sources/<Target>/... ModuleKey is a discovery-time placeholder only; import never populates Imports, so only same-file resolution succeeds.
- Extension member extraction/merge is not implemented (an extension's own member declarations are recognized but never walked); protocol-witness resolution, enum cases/associated values, property declarations, and generic constraints are not extracted.
- self-qualified calls are not specially recognized — routed through the generic local-alias path like any other lowercase receiver.
- swift is a `[SUS]`-tier community grammar (alex-pinkus/tree-sitter-swift), pinned by exact commit only after a blocking human-verify supply-chain checkpoint (05-08); its function_declaration binds its own "name" field twice (once to the real identifier, once to the return-type node) — a verified grammar rough edge this extractor relies on tree-sitter's first-bound-value behavior to work around.
- No framework route detector exists for Swift (e.g. Vapor) — LANG-07 covers only the five priority frameworks.

### `kotlin`

- Cross-module resolution works only when an import-qualified simple name's target package computes a matching key; there is no fully-qualified-inline-reference alternate lookup.
- Extension functions, companion objects, and `object` singleton declarations are not extracted; data-class auto-generated members and property declarations are not extracted.
- this-qualified calls are not specially recognized — routed through the generic local-alias path like any other lowercase receiver.
- kotlin is a `[SUS]`-tier community grammar (tree-sitter-grammars/tree-sitter-kotlin@v1.1.0), pinned by exact semver only after a blocking human-verify supply-chain checkpoint (05-08), replacing an originally-approved fwcd fork that failed to build.
- No framework route detector exists for Kotlin (e.g. Ktor, or Spring Boot written in Kotlin — the Spring detector's opt-in Signature is gated on the "java" LanguageSpec only) — LANG-07 covers only the five priority frameworks.

---

## Shared Caveats

These apply across multiple languages and are not repeated per-row above.
This document names plan and summary files such as `05-05-SUMMARY.md`. They
are in the planning archive, in the directory of the `05-CONTEXT.md` that the
first paragraph links.

- **External-scanner in-process crash risk (Pitfall 4, T-05-DoS).** The
  grammars of these languages have an external C scanner: C#, Python
  (INDENT/DEDENT), TypeScript/TSX/JavaScript, Rust, Ruby, PHP, C++, Swift
  and Kotlin. The Go, Java and C grammars have none. A pathological or adversarial input crashing one of these
  scanners in-process is NOT `recover()`-able — `parser.MaxSourceBytes`
  (4 MiB, Phase 1) is the front-line, accepted-risk-with-mitigation bound,
  not an elimination of the risk. The scanner of Python cannot save more
  than 383 open blocks, so a Python file with more than 380 different
  indentation widths does not reach it, and the index skips the file.
- **C# partial-class node-identity decision (Pitfall 5).** See the
  `csharp` row above — a `partial class`/`struct`/`record`/`interface`
  fragment's node id is keyed by `(qualifiedName, namespace)` with a
  deterministic sentinel location, not a cross-file "first fragment by
  path" tie-break.
- **`.h` C/C++ extension disposition.** `.h` is claimed by the C
  `LanguageSpec` only; C++ claims only unambiguous extensions
  (`.cpp`/`.cc`/`.cxx`/`.hpp`/`.hh`). A C++-only header using C++-specific
  syntax (templates, classes) will misparse under the C grammar unless
  renamed to one of C++'s claimed extensions.
- **Swift/Kotlin `[SUS]` grammar provenance (T-05-SC, 05-08).** Both
  grammars are community-maintained (not `tree-sitter`-org), pinned by
  exact commit/semver only after a blocking human-verify supply-chain
  checkpoint — never `@latest`, never silently substituted. Kotlin's final
  pin (`tree-sitter-grammars/tree-sitter-kotlin@v1.1.0`) differs from
  05-RESEARCH.md's original `fwcd` recommendation because the originally-
  approved source failed to build; the revised source was re-submitted for
  and received explicit human re-approval before being pinned (05-08).
- **The cross-language `modulePath` imports-edge limitation
  for non-Go repos.** `isIntraModule`'s `modulePath` parameter
  (`internal/indexer/resolve/helpers.go`) is
  populated ONLY from the `"go"` `LanguageSpec`'s own descriptor
  (`internal/indexer/discover/discover.go`). In a repo with no `go.mod` (or
  where Go's own descriptor did not resolve), a `RefKindImports` unresolved
  ref never becomes a committed `"imports"` edge. The one exception is a
  quoted include in C or C++, which becomes an edge before that check. This is
  orthogonal to `calls`/`embeds` resolution, which every extractor's own
  `Imports` map handles independently (and which the corresponding
  behavioral/self-consistency tests do prove resolves). First
  documented in 05-05-SUMMARY.md (C#) and re-confirmed identically by
  05-07-SUMMARY.md (TS/JS); not fixed in Phase 5 — pre-existing, outside
  every individual language plan's own file scope (`resolve.go` is a
  shared file no single language plan owns).
- **Route detection runs on full (`codegraph index`) indexing only.**
  Framework routing (LANG-07, 05-12) runs in the full index
  (`detectRoutes` in `internal/indexer/fullindex.go`), not in `sync.go`'s
  incremental `Sync` path. A repo whose routes changed
  will not have them re-detected until the next full re-index — an
  accepted, documented v1 scope boundary (05-12-SUMMARY.md).
