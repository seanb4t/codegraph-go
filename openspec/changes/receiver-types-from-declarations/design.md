# Design: receiver types from declarations

## Context

Pass 1 extracts one file at a time. It gives each call a receiver type from what that file shows: the type of a parameter, of a local, and of a field of a struct or a class that the same file declares. For a call whose type comes from another call, pass 1 writes a deferred type, and pass 2 fills it from the node of the callee (`fillDeferred` in `internal/indexer/resolve/resolver.go`).

A field or a variable has no such path. The Go extractor keeps field types in a table of one file (`extractor.fields`). The TypeScript and the Java extractors type a member access only for `this` (`exprType` in `tsextract/typeenv.go` and `javaextract/typeenv.go`). A variable of a module is in no type environment. Go, TypeScript, JavaScript and Java already write a node for each field and each variable (`emitStructFields` and `emitConstVarSpec`, `emitField` and `emitDataNode` of `tsextract/data.go`, `emitField` of `javaextract/data.go`). The node holds no type.

A prototype of the Go part ran on cockroachdb/pebble v2.1.6. `explore.md` holds its numbers as F15, F17 and F22.

## Goals / Non-Goals

**Goals:**

- A call through a field of a typed value, through a variable of a module, or through a chain of these gets its edge in Go, TypeScript, JavaScript and Java, also across files.
- A sync gives the same edges as a full index.
- No call edge of today changes its target.

**Non-Goals:**

- The five other extractors (#496), and a variable whose initializer is a call (#507).
- A new field in any output.
- A type checker. The lookup reads names and the recorded types only.

## Decisions

### D1: Two new fields of `schema.Node`

`Node` gets `declared_type = 23` and `declared_type_module = 24`, both strings. Field, variable and constant nodes of Go, TypeScript, JavaScript and Java set them. The other kinds and the other languages leave them empty.

`declared_type` is the type as written, with the pointer, slice and map marks. So a later change can type an element of a field. One exception: for a type that the declaring file imports under another local name, pass 1 writes the name that the module exports, as the TypeScript `receiver` does today for an import.

`declared_type_module` is the module key that the imports of the declaring file give for the head type: for the package qualifier in Go (`manifest` in `*manifest.Set`), and for the type name in a language that imports a type by name. The head type of `[]*T`, `map[K]*T` and `*T` is `T`. With no such import, the field is empty, and the type resolves in the module of the declaring file.

Alternative: the type text only, resolved through the imports of the calling file. A field of a type from a third package then gets no edge for a caller that lacks the import (F19).

### D2: Where pass 1 reads the type

| Language | Node | Written type | Initializer |
|---|---|---|---|
| Go | field (`emitStructFields`) | the `type` child of the field declaration | none |
| Go | variable and constant (`emitConstVarSpec`) | the `type` child of the spec | a composite literal, the address of one, `new(T)`, with one value for each name |
| TypeScript, JavaScript | field (`emitField`) | the type annotation, through `annotationType` | a `new` expression |
| TypeScript, JavaScript | variable and constant (`emitDataNode`) | the type annotation of the declarator | a `new` expression |
| Java | field (`emitField`) | the `type` child of the declaration | none: a Java field always has a written type |

The initializer goes through the `exprType` of the extractor with an empty environment. Each result that is a deferred type gives no type. So a call as the initializer records nothing.

A destructuring declarator and a Go spec with more names than values record no type from the initializer.

### D3: Fields of a Go struct with no name

`emitStructFields` calls itself for a field whose type is a `struct_type`, or a pointer to one. The owner of the inner fields is the node of the outer field, and the qualified name is `<outer qualified name>.<name>`. The outer field records no `declared_type`.

The lookup of D5 takes a field node with no type and with contained fields as the owner of the next step. It reads the contains edge. No node id goes into a text field, because `Finalize` rewrites ids only in the id fields (F16).

The table `extractor.fields` and its keys for a struct with no name stay. They serve the same-file path, which needs no pass 2.

### D4: Two new deferred receiver forms

`goextract/typeenv.go` gets two constructors beside `DeferredType`:

- `DeferredMember(owner, name)`: the type of the field `name` of the type `owner`. `owner` is a type as written, or a deferred type of any form.
- `DeferredVar(alias, name)`: the type of the variable `name` of the module that `alias` names in the file. An empty alias means the module of the file.

Both are texts with a prefix that no type can have, as `@call` is today. They are in a call reference between pass 1 and pass 2 only. The store never holds one. The exact text is for the implementation.

Pass 1 writes them in these places:

| Language | Expression | Today | New |
|---|---|---|---|
| Go | `x.f` with `x` typed, and no entry for `f` in the fields table of this file | unknown | `DeferredMember(type of x, f)` |
| Go | `pkg.V` with `pkg` an import alias | unknown | `DeferredVar(pkg, V)` |
| Go | `v.f` with `v` in no environment and no import | unknown | `DeferredMember(DeferredVar("", v), f)` |
| TypeScript, JavaScript | `x.f` with `x` not `this` | unknown alias | `DeferredMember(type of x, f)`. An object that is a name in no environment gives `DeferredVar` first |
| TypeScript, JavaScript, Java | `this.f` with no typed field `f` in the class body | unknown alias | `DeferredMember(the enclosing type, f)` |
| Java | `x.f` and `Holder.f` with the object not `this` | unknown alias | `DeferredMember(type of x, f)`, or `DeferredMember(Holder, f)` for a name in no environment |

A path that has a type today keeps it. A field that the fields table of the file types never becomes a deferred form.

A bare receiver name in no environment stays as it is: pass 1 gives the name as a candidate type (`classifyReceiver`). D5 adds the fallback in pass 2.

### D5: The fill in pass 2

`resolveCall` fills a deferred receiver before it looks for the method. One function replaces the direct call of `fillDeferred` there. It returns the type text, the module where the type resolves first, and the ids of the field and variable nodes that it read.

- A `@call` form goes to `fillDeferred` as today.
- A variable form looks for a variable or a constant: in the file by lexical scope (`sameFile`), then in the module of the file, or in the module of the alias. Exactly one candidate gives its `declared_type`. No candidate, or more than one, gives no type.
- A member form fills its owner first. It finds the owner type with `findType`, with the module of the step before. It takes the field of that name from the members of the owner. With no such member, Go walks the embedded structs with `WalkSupertypes`, and TypeScript, JavaScript and Java use `ownMembers`, which walks the superclasses and leaves out a private field. A field node with no type and with contained fields is the owner of the next step (D3).

The fallback for a bare receiver: `findType` runs first, as today. When it finds no type and the receiver has no qualifier, pass 2 looks for a variable of that name as a variable form does. In Java, it then looks for a field of the enclosing type and of its superclasses. A type always wins, so each call that resolves today resolves to the same target.

A chain has no length limit. Each step is one lookup in the member index.

Pass 2 resolves each file with its own resolver, in parallel. The fill reads only the symbol view, which holds the nodes of every file. It does not read the call targets of another file (F17).

### D6: Each node that the fill reads gives a references edge

For each field and variable node that the fill of D5 read, pass 2 writes one references edge from the caller to the node. It writes the edge also for a call whose method lookup then fails. The edge belongs to the file of the caller, as its call edges do. Two calls of one caller through one field give one edge.

The sync needs the edge with a failed method lookup. Take a call `d.set.Inc(1)` with a field `set *Set`, where `Set` has no method `Inc`. The file with the field then changes the type to `*Other`, which has `Inc`. No name is new, so only the edge to the field brings the calling file into the sync.

The extractors do not change their collection of reads. They still skip the callee of a call. A read of a field in the callee comes from pass 2 only, where the field is known.

### D7: A failed fill waits on the missing name

A step that finds no node gives the call a wait name with a module, through the existing `waitOn`:

| Missing | Wait name | Module |
|---|---|---|
| the variable | the name of the variable | the module of the file, or of the alias |
| the owner type of a member | the name of the type | the module where `findType` looked last |
| the field | the name of the field | the module of the owner type |

A changed file that declares a node of that name in that module under a new id wakes the waiting file in a sync (`newNames`, F21). A field node counts there. The file is then extracted again, and the next missing name of the chain becomes its wait name.

A field node with a recorded type whose type is not in the index is no failed fill. The method lookup then waits on the method name, as each call does today.

### D8: Go structs get owner facts

`ownerFacts` in `internal/indexer/sync_owners.go` counts a file only for the languages of `InheritsMembers`. This change also counts Go: the struct types of a file, the structs that they embed as their supertypes, and the fields. `ownerDependents` then brings in each reader of a field of an affected type. A Go file that removes an embedded struct changes its owner facts, and the callers that read a promoted field through it are extracted again.

`InheritsMembers` itself stays as it is, because it also decides how a data reference resolves. The new condition is a second function beside it.

### D9: The rebuild uses the indexer revision

The implementation changes files under `internal/indexer`, so `task indexer:revision` raises the revision, and the first sync of each store after the upgrade rebuilds it. The change adds no flag to `Meta`. The implementation starts after the implementation of #492 is on `main`. The first task checks that.

### D10: No output changes its shape

No renderer and no MCP tool prints the two new fields. `codegraph export` writes whole nodes, so an export holds the fields, and an import of an older export gives nodes with no type until the next full index. The new nodes of D3 and the new edges of D6 add rows to `search`, `references`, `callers`, `callees` and `impact`. The capability matrix and the corpus record change with them.

## Risks / Trade-offs

- [A sync and a full index differ for one of the new forms] → D6, D7 and D8 use the three existing rules of the sync. `TestSyncEqualsFreshIndex` gets the new forms in its generator, and `TestReceiverDeclarationSyncEquivalence` has one case for each sync scenario of the spec.
- [The index grows] → The prototype adds about 3% nodes and about 5% size on pebble without the references edges. The edges of D6 are at most one for each fill that succeeds, about 12% of pebble's edges at the upper bound. Task 6.2 measures the corpora with them before the merge.
- [A wrong edge from a name that two things share] → The fill takes a field only from the owner type that it found, and a variable only with one candidate. A type wins over a variable.
- [More files in a Go sync] → D8 brings in the readers of the fields of a struct whose owner facts change. A file is extracted again only for a real change of the struct, of its embeds or of its fields.
- [TypeScript and Java have no prototype] → Pass 2 is common, and the nodes exist. Each language has a fixture of one file and of two files in the tests of task group 4.

## Migration Plan

1. The implementation of #492 merges first.
2. This change merges with a raised indexer revision.
3. The first sync of each store after the upgrade rebuilds the store. No user step.

A rollback is a revert of the pull request. The revert raises the revision again, and each store is rebuilt one more time. An older binary ignores the two new fields of a node.

## Requirement map

| Requirement | Decisions | Tests |
|---|---|---|
| A call through a field or a variable of another declaration resolves through its recorded type | D4, D5 | `TestGoReceiverThroughDeclarations`, `TestTSReceiverThroughDeclarations`, `TestJavaReceiverThroughDeclarations`, `TestFillReceiver` |
| A field that a supertype supplies counts for a receiver | D5 | `TestGoReceiverThroughDeclarations`, `TestJavaReceiverThroughDeclarations`, `TestFillReceiver` |
| A field or a variable records its type as data | D1, D2 | `TestDeclaredTypeOnDataNodes` |
| A variable with no written type records the type of its initializer | D2 | `TestDeclaredTypeOnDataNodes` |
| A field of a Go struct with no name has a node | D3 | `TestGoNestedFieldNodes` |
| A call through a field or a variable records a read of it | D6 | `TestReceiverReadsOfDeclarations` |
| A sync keeps the calls through a field or a variable equal to a fresh index | D6, D7, D8 | `TestReceiverDeclarationSyncEquivalence`, `TestSyncEqualsFreshIndex` |

## Reuse

- The deferred type of a call and its fill: `DeferredType` in `internal/indexer/goextract/typeenv.go`, `fillDeferred` in `internal/indexer/resolve/resolver.go`. The two new forms follow it.
- `findType`, `sameFile`, `ownMembers` and `WalkSupertypes` for each lookup step. No new index.
- The member index from contains edges (`AddMember` in `internal/indexer/symbols/builder.go`) for the nested fields of D3.
- `waitOn`, `newNames` and `filesWaitingOn` for D7, and `ownerDependents` for D8.
- The dependent rule for references edges in `Sync` for D6.
- `exprType` of each extractor for the initializer of D2.
- The fixture style of `internal/indexer/gogeneric_test.go` and the sync cases of `internal/indexer/datasync_inherit_test.go`.

## Invariants

- I1: A sync leaves the same nodes and edges as a fresh index of the same tree. Enforced: `internal/indexer/resolve/resolver.go`, `internal/indexer/sync_owners.go`. Test: `TestReceiverDeclarationSyncEquivalence`.
- I2: Each call that resolves without this change resolves to the same target with it. Enforced: `internal/indexer/resolve/resolver.go`. Test: `TestFillReceiver`.
- I3: The recorded type of a node is a type as written or empty. It is never a node id and never a deferred form. Enforced: `internal/indexer/goextract/goextract.go`, `internal/indexer/tsextract/data.go`, `internal/indexer/javaextract/data.go`. Test: `TestDeclaredTypeOnDataNodes`.
- I4: The recorded type of a node is not part of its id. Enforced: `internal/indexer/nodeid/allocator.go`. Test: `TestDeclaredTypeOnDataNodes`.
- I5: A fill of a member form or of a variable form reads only nodes of the symbol view. It never reads a result of the resolver of another file. Enforced: `internal/indexer/resolve/resolver.go`. Test: `TestFillReceiver`.

## Not covered

- A constructor parameter property of TypeScript, such as `constructor(private x: T)`. It has no node today.
- An element of a field that another file declares, such as `x.items[0].m()`.
- A field of an interface constant declaration in Java.
- A generic field type whose method depends on the type argument.
- A variable that a function body shadows with a local of no known type: the local wins, and the call stays unresolved, as today.
