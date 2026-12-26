---
name: receiver-types-from-declarations
mode: full
status: adopted
recall: done
---
# Exploration: receiver-types-from-declarations

## Problem

Question: How does the indexer give a call edge to a method call whose receiver is a field of a typed value, or a variable of a module or a class, in each language that has a type environment?

Why: `codegraph callers` and `codegraph impact` miss these calls today, so an agent that trusts the output changes a method without its callers. Issues #483 and #485 report the Go forms. In cockroachdb/pebble, `type DB struct` is in `db.go` and 34 of its methods are in `compaction.go`, and each call there through a field of `DB` has no edge.

If nothing is done: Go repositories that declare a struct in one file and its methods in others keep a graph with holes. In the seven other languages a call `x.field.m()` gets an edge only for `this`.

- K1: The binary stays one static file, and CGo is only for tree-sitter. No compiler and no type checker of a language runs.
- K2: The output shapes of the CLI and of the MCP tools are a compatibility surface. New call edges add rows. No row changes its shape.
- K3: A change of the store format is additive. An older binary must read a newer store or refuse it.
- K4: A sync gives the same graph as a full index of the same tree.
- K5: The rebuild of an old store depends on the indexer revision of #492, which is proposed and not merged.

## Parts

- The declared type on the node of a field and of a variable, written by pass 1 in eight extractors.
- A receiver form that pass 1 cannot type from one file: a field of a typed value, a variable that another file declares, and a chain of these.
- The lookup in pass 2 that fills such a form from the stored types, in the lookup order of each language.
- The sync: a changed declaration in one file changes call edges in files that did not change.
- The rebuild of a store from before the change.
- The spec requirement, the capability matrix and the fixtures of each language.
- The measurement on the corpora: edges, index size and time.

## Facts

| id | fact | source |
|---|---|---|
| F1 | With v0.20.2, a call through a parameter of a type from another file gets an edge in Go, TypeScript, Java, C#, Kotlin and PHP. It gets none in Swift and Rust. | `codegraph callers bump` on a fixture of two files for each language |
| F2 | A call `x.field.m()` on a parameter `x` gets an edge only in Go. There, one file must declare the type of `x` and hold the call. The seven other languages give no edge, also with all code in one file. | `codegraph callers bump` on fixtures of one file and of two files |
| F3 | A call `this.field.m()` or a bare `field.m()` in the body of the type that declares the field gets an edge in all eight languages. | `codegraph callers bump` on the same fixtures |
| F4 | A call on a variable of a module in the same file gets no edge in Go, TypeScript, Kotlin, Swift and Rust. A call on a static field through its class, such as `Holder.typed.m()`, gets none in Java, C# and PHP. TypeScript gives an edge for a binding that the file imports. | `codegraph callers bump` on the same fixtures |
| F5 | The Go extractor keeps the field types of each struct in a table of one file, and `exprType` reads only that table. | `internal/indexer/goextract/gotypeenv.go` |
| F6 | A function node stores the name of its return type. Pass 2 fills the deferred type of a call from the node of the callee, through a view of the store that holds the nodes of each file. | `internal/schema/graph.proto`, `fillDeferred` in `internal/indexer/resolve/resolver.go` |
| F7 | The Go extractor writes a node for each struct field and for each variable of a package. A variable with a written type has a `type_of` reference to its type. A field has none. | `internal/indexer/goextract/goextract.go` |
| F8 | The id of a node comes from its kind, its qualified name and its file path. The type of a node is not part of the id. | engram `n12df1we0a` |
| F9 | The requirement "A call through a variable resolves through its declared type" names a parameter, a local, a field and `this`. Its field scenario is a field of the class that holds the call. | `openspec/specs/graph-index/spec.md` |
| F10 | Go, TypeScript and JavaScript, and Java write a node for each field and for each variable of a module or a class. C#, Kotlin, Swift, PHP and Rust write no node for a field and none for a variable. Their field types are only in a table of the enclosing type body. | `internal/indexer/goextract/goextract.go`, `internal/indexer/tsextract/data.go`, `internal/indexer/javaextract/data.go`, and the `Declare` calls of the five other extractors |
| F11 | A sync resolves only the files that it extracts again. Two things bring an unchanged file into the sync: an edge of kind calls or references from that file into a node of a changed file, and a name that the file waits on and that the sync adds. | `internal/indexer/sync.go` |
| F12 | The extractors skip the callee of a call in the collection of reads. So a call `v.m()` or `x.f.m()` leaves no edge to `v` or to the field `f`, and a changed type of `v` or `f` in one file does not bring the calling file into the sync. | `internal/indexer/goextract/goextract.go`, `internal/indexer/tsextract/tsextract.go`, `internal/indexer/javaextract/javaextract.go`, `internal/indexer/csharpextract/csharpextract.go` |
| F13 | No extractor finds the type of a field that a superclass, another part of a partial class, an extension or a trait declares. Each fields table reads the body of the enclosing type in the current file. | the `fieldsOf` function of each `typeenv.go` |
| F14 | Pass 2 already walks the chain of owners for a member of a type, for data references in TypeScript, JavaScript, Python and Java. | `ownMembers` and `InheritsMembers` in `internal/indexer/resolve/resolver.go` |
| F15 | A prototype of the Go part ran on cockroachdb/pebble v2.1.6, with the tree of the fix for #476 as the base. The base index has 16,901 nodes, 15,905 call edges and 8,952 KB, and a full index takes 0.87 s. The prototype index has 17,343 nodes, 16,689 call edges and 9,364 KB, and a full index takes 0.92 s. It adds 784 call edges, 606 references edges and 442 nodes. `codegraph callers InvalidateLevelAnnotation` goes from 0 to 3 callers, and `codegraph callers incrementCompactions` from 0 to 3. In a sample of 700 function names, 53 gain a caller and none loses one. | a prototype of the Go extractor and of pass 2 on a copy of the tree, which is not committed |
| F16 | `Declare` returns a provisional node id, and `Finalize` rewrites it in the id fields that it knows. A node id inside the text of another field stays provisional. | `internal/indexer/nodeid/allocator.go` |
| F17 | Pass 2 resolves the calls of each file with its own resolver, and the map of call targets belongs to that resolver. So the deferred type of a call fills only for a call in the same file. In the prototype, 301 of the 309 lookups of a variable whose initializer is a call did not fill. | `internal/indexer/resolve/resolver.go`, `internal/indexer/resolve/calls.go`, and the counters of the prototype |
| F18 | The field `mu` of pebble's `DB` has a struct type with no name, and `versions` is a field of that struct. The Go extractor writes no node for a field of such a struct. The key of its fields table is a byte position in the declaring file. | `namelessStructType` in `internal/indexer/goextract/gotypeenv.go`, `emitStructFields` in `internal/indexer/goextract/goextract.go` |
| F19 | Pass 2 resolves a type text with a package qualifier, such as `*manifest.Version`, through the imports of the calling file. The declaring file knows the module that the qualifier names. The calling file can lack that import. | `findType` in `internal/indexer/resolve/resolver.go` |
| F20 | A sync deletes each node of a changed file and writes it again. Each file with a calls edge or a references edge into one of these nodes is extracted again. | `pruneFileSubgraph` and the loop over `goneIDs` in `internal/indexer/sync.go` |
| F21 | A file records each name that its calls wait on, with a module key. A sync extracts the file again when a changed file declares a node of that name in that module under an id that the store does not hold. A field node counts. | `newNames` and `filesWaitingOn` in `internal/indexer/sync.go` |
| F22 | In the prototype on pebble, 5,939 lookups of a field find a typed field, and 320 more find a field that an embedded struct promotes. 1,241 find no node for the owner type, which is a type of the standard library or of a dependency. 801 find no field of that name. | the counters of the prototype |

## Assumptions

| id | assumption | if false | status | evidence | memory |
|---|---|---|---|---|---|
| A1 | The type text of a field or a variable, with the module that its qualifier names, is enough for pass 2 to find the type node. Pass 2 does not need the imports of the declaring file. | The lookup fails for a type of a third package, and the call gets no edge | tested | F15: the prototype stores the two values and finds the types. F19 gives the reason for the module | none: a fact of the code |
| A2 | A references edge from the caller to the field or the variable brings the calling file into a sync when the declaring file changes. | A sync keeps a call edge that a full index removes, against K4 | tested | F20: a sync records each node id of a changed file, and each file with a references edge into one of them is extracted again | none: a fact of the code |
| A3 | A calling file that waits on the name of a field or a variable comes into a sync when a changed file adds that name. | A sync misses a call edge that a full index adds, against K4 | tested | F21: `newNames` takes each node of a result that the store does not hold, of any kind but a file | none: a fact of the code |
| A4 | More nodes and more edges for Go fields are acceptable: about 3% more nodes and 3% more edges on pebble, and about 5% more index size. | Users with large Go repositories see a larger index for edges that they do not need | accepted | The operator chose the type on the node (C2) and the references edge (C5). F15 has the numbers. The task list measures the corpora again with the references edges | none: the OpenSpec change records it |

## Choices

| id | question | answer | decided | hard | notice | shown |
|---|---|---|---|---|---|---|
| C1 | Do #483 and #485 go into one change? | "One change for both". | operator | no | no | yes |
| C2 | Where does the indexer keep the declared type of a variable or a field? | "Type field on nodes": the node stores the type as written, as a function node stores its return type. | operator | yes | no | yes |
| C3 | Which languages does the change cover? | "All eight extractors" was the first answer. After F10 the operator chose "Two changes": this change covers Go, TypeScript and JavaScript, and Java, which write the nodes already. A second change with its own issue adds field and variable nodes for C#, Kotlin, Swift, PHP and Rust, and then their receiver forms. | operator | no | yes | yes |
| C4 | Does a call on a variable of another Go package, `pkg.Var.Method()`, get its edge? | "Yes, exported variables". | operator | no | yes | yes |
| C5 | What links a calling file to the field or the variable whose type its call uses, so that a sync updates the call edge? | "A references edge": a call `x.f.m()` also records that the caller reads the field `f`, and a call `v.m()` that it reads the variable `v`. The sync rule of F11 then brings the calling file in. | operator | yes | yes | yes |
| C6 | Does the change cover a field that a superclass declares? | "Where pass 2 walks owners": TypeScript, JavaScript and Java. Go has no superclass. | operator | no | yes | yes |
| C7 | How does a store from before the change get its rebuild? | "Wait for #492": the implementation lands after the indexer revision, which rebuilds each store. The change adds no rebuild flag. | operator | no | no | yes |
| C8 | In which form does the node store the type? | "Type text plus module". Two values: the type as written, and the module key that the qualifier of the type names in the declaring file. Pass 1 has the imports of that file. The second value is empty for a type with no qualifier. | operator | yes | no | yes |
| C9 | Does a field of a Go struct type with no name get a node? | "Yes, both". Yes. The field `versions` of `mu struct { versions *versionSet }` in `DB` gets a field node with the qualified name `DB.mu.versions`, and the field `DB.mu` contains it. The lookup walks from `DB.mu` to it. The pebble case of #485 needs this (F18). | operator | no | yes | yes |
| C10 | Does the lookup find a Go field that an embedded struct promotes? | "Yes, both". Yes. The lookup of a field walks the embedded structs, as the lookup of a method does today. | operator | no | yes | yes |
| C11 | Which initializers give a variable of a module its type when no type is written? | "A later change". A composite literal, the address of one, and `new(T)` in Go, and a `new` expression in TypeScript, JavaScript and Java. A call as the initializer, such as `var pool = NewPool()`, gives no type in this change (F17). | operator | no | yes | yes |
| C12 | How long can a chain `a.b.c.m()` be? | No limit. Each step is one lookup of a field of the type of the step before. | agent | no | no | no |
| C13 | What does a calling file wait on when a lookup fails? | "Yes, wait names". The name that is missing, with its module: the owner type, the field, or the variable. The sync rule of F21 then brings the file in when a changed file adds the name. | operator | no | no | yes |
| C14 | How does the type on a node show in the output? | It does not show. `codegraph node`, `search` and the MCP tools print the same fields as before. A later change can add it. | agent | no | no | no |

## Options

| choice | option | depends on | source |
|---|---|---|---|
| C2 | A type field on the node of a variable and of a field, with the type as written. It keeps the shape of a slice, a map and a pointer. | none | F6 |
| C2 | A `type_of` edge from the field or the variable to its type. No store format changes, and the edge shows in the graph. It loses the shape of the type, so a call on an element stays unresolved. | none | F7 |
| C5 | A references edge from the caller to the field or the variable. It reuses the sync rule, and `codegraph references` shows the read. | none | F11, F12 |
| C5 | A record in the store that only the sync reads. No output changes, and it is one more store format. | none | F11 |
| C8 | The type as written, with the module key of its qualifier. Pass 2 needs no import table of the declaring file. | A1 | F19 |
| C8 | The type as written only. Pass 2 resolves the qualifier through the imports of the calling file, as it does for a return type today. A type of a third package gets no edge. | none | F19 |

## Stored names

| id | name | renamed | moved | copied | merged | made again |
|---|---|---|---|---|---|---|
| N1 | The type as written on a field or variable node, a new field of `schema.Node` | The store holds the field number, not the name. A renamed type in the source changes the declaring file, and the sync writes the node again | The node moves with its file, and the sync writes it again from the source | `codegraph export` and import copy the node as it is | Not applicable: no two nodes merge | A full index writes it again from the source |
| N2 | The module key of the qualifier of that type, a new field of `schema.Node` | A renamed module changes each import of it, so each declaring file changes and the sync writes its nodes again | The same as N1 | The same as N1 | Not applicable: no two nodes merge | A full index writes it again from the source |
| N3 | The deferred type of a field or a variable in a call reference of pass 1, which pass 2 fills. It is not stored: a sync extracts the calling file again and builds it again. | Not stored | Not stored | Not stored | Not stored | Each extraction builds it |
| N4 | The qualified name of a field of a struct with no name, such as `DB.mu.versions`, which is part of its node id | A renamed outer field gives a new id, and the sync writes the node and the edges of its file again | The same as a field node today | The same as N1 | Not applicable | A full index writes it again from the source |

## Prior art

| id | problem | verdict | queries | sources | reason |
|---|---|---|---|---|---|
| P1 | An index with no compiler must type a member of a value from another file. | borrow | `universal ctags "typeref" field typename variable member declared type` | https://docs.ctags.io/en/latest/man/ctags.1.html | ctags writes the type of a variable, a member and a function as written into the field `typeref` of its tag, and a client walks a member chain through these tags. The change takes the pattern and writes its own code. |

## Walkthrough

1. A user has a Go repository where `types.go` declares `type DB struct { set *Set }` and `use.go` holds `func crossField(d *DB) { d.set.Inc(1) }`. With the version before this change, `codegraph callers Inc` does not list `crossField`.
2. The user upgrades and runs `codegraph sync`, or the daemon runs it. The store has a lower indexer revision than the binary, so the sync builds the graph from scratch one time.
3. `codegraph callers Inc` lists `crossField`:

   ```
   Inc has 2 caller(s):
     sameField (function) same.go:5
     crossField (function) use.go:3
   ```

4. `codegraph references set` lists `crossField` as a reader of the field `DB.set`. Before the change it listed no reader for this call.
5. The user changes the field in `types.go` to `set *Other` and runs `codegraph sync`. The sync extracts `types.go` and also `use.go`, because `use.go` has a references edge to the field. `codegraph callers Inc` does not list `crossField` now. With a method `Inc` on `Other`, `codegraph callers Inc` lists it under that method.
6. In pebble, `codegraph callers incrementCompactions` lists `flush1`, `compact1` and `Execute`, which call it as `d.mu.versions.incrementCompactions(...)`. `codegraph search versions` also finds the field `DB.mu.versions`.
7. In a TypeScript repository, `function fieldCall(h: Holder) { h.counter.bump(1) }` gets a call edge to `Counter.bump`, with `Holder` in another file. In a Java repository, `Holder.typed.bump(1)` on a static field gets its edge.

## Risks

| id | risk | outcome | evidence |
|---|---|---|---|
| R1 | A sync leaves a call edge that a full index does not give, after the type of a field or a variable changes in another file | designed-out | C5 and C13. Each lookup that succeeds leaves a references edge to each field and variable of the chain (A2). Each lookup that fails leaves a wait name (A3). The task list has a test that compares a sync with a full index for each of these cases |
| R2 | The new edges are wrong: a lookup picks a field or a variable of another type with the same name | tested | F15: in a sample of 700 function names on pebble, no function loses a caller, and the callers that the two named methods gain are the call sites in the source. The lookup takes a field only from the owner type that it found, and a variable only when one variable of that name exists in the module |
| R3 | The references edges for the sync make the index larger than the prototype shows, because the prototype does not write them | accepted | The operator chose the references edge (C5). The prototype makes about 7,200 lookups that succeed on pebble, so the edges are at most that many, about 12% of its edges. The task list measures the corpora with them before the implementation merges |
| R4 | `codegraph references` on a field lists more rows after the upgrade, and a user reads that as a change of meaning | accepted | The operator chose the references edge with this effect (C5). A call through a field does read the field. The changelog fragment names it |
| R5 | The implementation of this change merges before the indexer revision of #492, and old stores keep the old graph | designed-out | C7. The task list has the indexer revision as its first check, and the generated revision file changes with this change |
| R6 | The receiver forms of TypeScript, JavaScript and Java have no prototype. Their cost and their gain are not measured | accepted | The prototype covers Go only (F15). Pass 2 is common to all languages, and the nodes exist in these three (F10). The task list has a fixture of one file and of two files for each language, and the corpus measurement of each |

## Attack

| check | looked at | found |
|---|---|---|
| premise | C2, C5, C8, C13, N1 to N4, F11, F20, F21, `pruneFileSubgraph` and `newNames` in `internal/indexer/sync.go` | O1 |
| old-data | C7, N1, N2, K3, K5, the proposal of #492 in `openspec/changes/extractor-revision-rebuild` | none |
| evidence | A1 to A4 against F15 and F19 to F21. C1 to C7 against the answers of the operator in the conversation | none |
| cells | The `hard` and `notice` cells of C1 to C14 | O2 |
| undecided | Walkthrough steps 1 to 7, R1 to R6, the seven parts | O3 |
| unasked | The texts of #483 and #485 against C1 to C14 | none |
| prior-art | P1 against the ctags manual page | none |
| contradiction | C3 against C6 and C11. C5 against K2. C9 against F16. C14 against K2 | none |

## Objections

| id | against | claim | answer | evidence | shown |
|---|---|---|---|---|---|
| O1 | C5 | A references edge exists only after a lookup succeeds. A call `x.f.m()` whose field `f` does not exist yet leaves no edge. A later sync that adds `f` in another file does not extract the calling file, and the store then differs from a full index | fixed | C13 now gives each failed lookup a wait name, and F21 shows that a new field node wakes the waiting file. R1 names the test | yes |
| O2 | C8 | The first form of C8 had `hard: no`. The two values are new fields of the stored node, and a store format is hard to undo | fixed | C8 has `hard: yes` and two options, and the report to the operator shows it | yes |
| O3 | C9 | Walkthrough step 6 needs the field `versions` of a struct with no name. A builder who stores the node id of `DB.mu` in a type text gets a provisional id (F16), and the lookup then finds nothing | fixed | C9 now says that the lookup walks from the field node `DB.mu` through its contains edge, with no id in a text. The prototype had this defect and then worked in this form (F15) | yes |

## Not yet specified

- The names and the numbers of the two new fields of `schema.Node`.
- The text form of the deferred type of a field and of a variable in a call reference.
- The receiver forms of TypeScript, JavaScript and Java in detail: a parameter property of a constructor, a static field, a default export.
- The cost on the corpora with the references edges, and for TypeScript and Java.
