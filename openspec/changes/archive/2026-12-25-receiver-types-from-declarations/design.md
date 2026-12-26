# Design: receiver types from declarations

## Context

Pass 1 extracts one file at a time. It gives each call a receiver type from what that file shows: the type of a parameter, of a local, and of a field of a struct or a class that the same file declares. For a call whose type comes from another call, pass 1 writes a deferred type, and pass 2 fills it from the node of the callee (`fillDeferred` in `internal/indexer/resolve/resolver.go`).

A field or a variable has no such path. The Go extractor keeps field types in a table of one file (`extractor.fields`). The TypeScript and the Java extractors type a member access only for `this` (`exprType` in `tsextract/typeenv.go` and `javaextract/typeenv.go`). A variable of a module is in no type environment. Go, TypeScript, JavaScript and Java already write a node for each field and each variable (`emitStructFields` and `emitConstVarSpec`, `emitField` and `emitDataNode` of `tsextract/data.go`, `emitField` of `javaextract/data.go`). The node holds no type.

A prototype of the Go part ran on cockroachdb/pebble v2.1.6. `explore.md` holds its numbers as F15, F17 and F22.

## Goals / Non-Goals

**Goals:**

- A call through a field of a typed value, through a variable of a module, or through a chain of these gets its edge in Go, TypeScript, JavaScript and Java, also across files.
- A sync gives the same edges as a full index.
- No call edge of today changes its target, with the exceptions of invariant I2.

**Non-Goals:**

- The five other extractors (#496), and a variable whose initializer is a call (#507).
- A new field in any output.
- A type checker. The lookup reads names and the recorded types only.

## Decisions

### D1: Two new fields of `schema.Node`

`Node` gets `declared_type = 23` and `declared_type_module = 24`, both strings. Field, variable and constant nodes of Go, TypeScript, JavaScript and Java set them. The other kinds and the other languages leave them empty.

`declared_type` is the type as written, with the pointer, slice and map marks. So a later change can type an element of a field. One exception: for a type that the declaring file imports under another local name, pass 1 writes the name that the module exports, as the TypeScript `receiver` does today for an import.

`declared_type_module` is the module key where the head type resolves. The head type of `[]*T`, `map[K]*T` and `*T` is `T`. For a head type with a package qualifier in Go (`manifest` in `*manifest.Set`), it is the module that the import names. The same holds for a head type that the declaring file imports by name in the other languages. For each other head type, it is the module key of the declaring file, the `ImportPath` of its file result. So a node with a `declared_type` always has a `declared_type_module`, and pass 2 needs no fact about the declaring file.

Pass 2 looks for the head type in that module and in no other (D5). A built-in type such as `int`, and a type of a library such as `sync.Mutex`, are not in the index under that module. They give no type.

Alternatives:

- The type text only, resolved through the imports of the calling file. A field of a type from a third package then gets no edge for a caller that lacks the import (F19).
- An empty module for a type with no import, resolved in the module of the declaring file. Pass 2 then needs the module of another file, which the symbol view does not give. A lookup that goes on to the module of the calling file gives a wrong edge for `mu sync.Mutex` beside a local type `Mutex`.

### D2: Where pass 1 reads the type

| Language | Node | Written type | Initializer |
|---|---|---|---|
| Go | field (`emitStructFields`) | the `type` child of the field declaration | none |
| Go | variable and constant (`emitConstVarSpec`) | the `type` child of the spec | a composite literal, the address of one, `new(T)`, with one value for each name |
| TypeScript, JavaScript | field (`emitField`) | the type annotation, through `annotationType` | a `new` expression |
| TypeScript, JavaScript | variable and constant (`emitDataNode`) | the type annotation of the declarator | a `new` expression |
| Java | field and constant of an interface (`emitField`) | the `type` child of the declaration | none: a Java field always has a written type |

Pass 1 tests the syntax kind of the initializer before it asks for a type. Only these kinds count:

- Go: a `composite_literal`, a `unary_expression` with `&` on a composite literal, and a call of the built-in `new` with one type argument.
- TypeScript and JavaScript: a `new_expression`.

Each other kind records no type: a literal, a call, a type assertion, an `as` expression and a name.

For a kind that counts, the type comes from the `exprType` of the extractor with an empty environment. `exprType` drops the pointer, so pass 1 adds it: `&Set{}` and `new(Set)` record `*Set`, and `Set{}` records `Set`.

TypeScript reads the type of a declarator in `fieldsOf` and in `bodyEnv` today, and this change adds `emitField` and `emitDataNode`. One helper reads the annotation first and the initializer second, and each of the four calls it. Its parameter says which initializers count: each expression for an environment, and only the kinds above for a node.

A destructuring declarator and a Go spec with more names than values record no type from the initializer.

Some declarations record no type and no module, because the text can name the wrong type or has no bound:

- A type text longer than `MaxRecordedTypeLen`. One declaration can give one type to many names, and each node holds a copy of the text.
- A type whose qualifier names no import of the declaring file. In Go that is a package whose name differs from the last element of its import path. In TypeScript it is a namespace such as `NodeJS`.
- A TypeScript type with no head type whose text can read as a type name: an object type, an indexed access type, a conditional type and a type query. A union, an intersection, an array and a tuple keep their text, and D5 gives them no owner.

The head type of a Go slice, array, map, channel or pointer is its element type, and the qualifier of that type decides the module. In Java, the qualifier of a type is read as its package, so a type that a class qualifies records a module that holds no type. The head type of a TypeScript `readonly T[]` is `T`.

In Go and Java, the recorded module is the module of the import that binds the qualifier or the name, also when the index does not hold that module. In TypeScript and JavaScript, only an import that resolves to a module of the repository gives a module. So a name from a package outside the repository records the module of the declaring file, and a qualifier from such a package records no type. A type from a Java wildcard import or from a Go dot import records the module of the declaring file. A lookup there finds no such type, so the call stays unresolved.

A `readonly` array or tuple in TypeScript counts as the array or the tuple that it wraps.

Pass 1 reads the one argument of a Go `new` as a type and does not check it. `new(start)` with a constant `start` records `*start`, and no type has that name. `new(map[string]int)` records `*map[string]int`, which names no owner (D5).

### D3: Fields of a Go struct with no name

`emitStructFields` calls itself for a field whose type is a `struct_type`, or a pointer to one. The test for that type is `namelessStructType`, which the fix of #476 adds for `structFieldsOf`. Both walks use it. The owner of the inner fields is the node of the outer field, and the qualified name is `<outer qualified name>.<name>`. The outer field records no `declared_type`.

Two limits keep the nodes of a file in proportion to its size. When one declaration gives a struct with no name to several names, as in `left, right struct{ ... }`, the first name owns the inner fields, and each other name owns none. So each struct is walked one time. The walk also stops at the depth `maxNestedFieldDepth`, because a qualified name grows with each level.

The lookup of D5 takes a field node with no type and with contained fields as the owner of the next step. It reads the contains edge. No node id goes into a text field, because `Finalize` rewrites ids only in the id fields (F16).

The table `extractor.fields` and its keys for a struct with no name, which #476 adds, stay. They give the type of a receiver in the file of the struct, with no pass 2.

### D4: Two new deferred receiver forms

`goextract/typeenv.go` gets two constructors beside `DeferredType`:

- `DeferredMember(owner, name)`: the type of the field `name` of the type `owner`. `owner` is a type as written, or a deferred type of any form.
- `DeferredVar(alias, name)`: the type that the name `name` gives in the module that `alias` names in the file. An empty alias means the module of the file. D5 reads the name as a type first and as a variable second.

Both are texts with a prefix that no type can have, as `@call` is today. They are in a call reference between pass 1 and pass 2 only. The store never holds one. The exact text is for the implementation. `isDeferred` knows both prefixes.

Pass 1 writes them as the type of a receiver in these places:

| Language | Expression | Today | New |
|---|---|---|---|
| Go | `x.f` with `x` typed, and no entry for `f` in the fields table of this file | unknown | `DeferredMember(type of x, f)` |
| Go | `pkg.V` with `pkg` an import alias | unknown | `DeferredVar(pkg, V)` |
| Go | `v.f` with `v` in no environment and no import | unknown | `DeferredMember(DeferredVar("", v), f)` |
| TypeScript, JavaScript, Java | `x.f` with `x` typed and not `this` | unknown alias | `DeferredMember(type of x, f)` |
| TypeScript, JavaScript, Java | `X.f` with `X` a name in no environment | unknown alias | `DeferredMember(DeferredVar(alias of X, X), f)`. The alias is the import that binds `X`, or empty |
| TypeScript, JavaScript, Java | `this.f` with no typed field `f` in the class body | unknown alias | `DeferredMember(the enclosing type, f)` |

A path that has a type today keeps it. A field that the fields table of the file types never becomes a deferred form as the type of a receiver.

A receiver has two limits, `MaxReceiverSteps` for the fields of its chain and `MaxReceiverFormLen` for the bytes of a form. Past a limit, pass 1 gives the receiver of today and no path. So the forms of a file stay in proportion to its size.

A bare receiver name in no environment stays as it is: pass 1 gives the name as a candidate type (`classifyReceiver`). D5 adds the fallback in pass 2.

Only the receiver of a call gets the new forms:

- `callArgs` writes an argument of a new form as unknown, as today. So no call changes its overload (I2).
- `receiver` gives the result of today to `captureSelector`, `captureMemberAccess` and `captureFieldAccess`. So a read or a write of a field through such a receiver gives the edges of today, and `isUnknownReceiverWrite` still sees an unknown receiver there.

Each call reference also gets the receiver path of D6.

The fallback of D5 and the row for `v.f` read a name in no environment as a name of the module. So each local name must be in the environment of its body. Today some are not. This change records them:

| Language | Local name | Recorded type |
|---|---|---|
| Go | a named result | its written type, as for a parameter |
| Go | the name of a type switch, a name that a `select` case receives, a local constant | none |
| TypeScript, JavaScript | each name of a destructuring pattern in a declarator, in a parameter, in a `for` loop and in a `catch` clause | none |
| Java | a pattern variable of `instanceof` and of `switch`, also in a nested record pattern | none |
| Java | a parameter of a method of a class inside the body, and a field of that class | its written type |
| TypeScript, JavaScript | a parameter of a generator function | none |
| Go | a type parameter of the function, and a type argument of the receiver type of a method | none |
| TypeScript, JavaScript | an enum that a block declares, and a name of a `using` declaration | none |

A local name with no type gives an unknown receiver, as a local with no known type does today. So it never reaches the fallback.

In TypeScript and JavaScript, the environment of a body does not hold each name that a scope around the call declares. A function inside a function has its own environment, and a `const` can follow its use in the block. So pass 1 builds one table of the names that the scopes inside the module declare, with the span of each scope. It builds the table in one walk down the tree. A bare receiver name that the table holds at the position of the call is a local name with no type. The table holds no name of the module itself.

A Java pattern declares its names in one walk from the `instanceof` expression or from the `switch` label. So a nested record pattern costs time in proportion to its size.

Pass 1 reads through parentheses around a receiver, and in TypeScript through a non-null assertion.

A Java pattern variable of `instanceof` in the condition of an `if` statement is in scope in the rest of the condition and in the body, and not in the `else` branch. Under a `!` in the condition, it is in scope in the rest of the condition and in the `else` branch, and not in the body. Java then keeps it in scope after the statement only when the body cannot complete. The indexer reads that from the last statement of the body: with a `return`, a `throw`, a `break`, a `continue` or a `yield` there, the variable is in scope from the end of the body to the end of the scope around the `if` statement. In the condition of a loop, the variable is in scope in the rest of the loop. Under a `!` there, it is in scope in the rest of the condition, and after a loop with no `break`. So one variable can have more than one scope. Outside a condition, the variable has the scope of the statement, the declaration or the lambda that holds the expression. A parameter of a Java lambda has the scope of the lambda.

The receiver word `this` has the type of the class of the method. Inside a class that the body declares, also one with no name, `this` has no known type in Java. In TypeScript and JavaScript, the same holds inside a class of the body and inside each function of the body that is no arrow function, such as a method of an object. A reference through such a `this` has an unknown receiver. The initializer of a TypeScript or JavaScript field gets the same environment as a body, so the rule holds there too. A field through `this` that is a value, such as the argument `this.c`, takes its type from the fields of the class and from no parameter of a class inside the method.

A type that the calling file writes inside a type of the same name is that type. With two types of one name in a file, such as two Java member classes, the receiver takes the type that contains the caller.

### D5: The fill in pass 2

`resolveCall` fills a deferred receiver before it looks for the method. One function replaces the direct call of `fillDeferred` there. It returns the type text, the module where that type resolves, and the ids of the field and variable nodes that it read.

- A `@call` form goes to `fillDeferred` as today.
- A variable form looks for a type of that name first, with `findType` as a bare receiver does today. In the module of an alias, it looks for the name that the module exports. A type that it finds is the result, so `Holder.typed` reads `typed` as a member of the class `Holder`. With no type, it looks for a variable or a constant by the rule of `resolveRef` for a read of the name: in the file by lexical scope (`sameFile`), then among the candidates of the module of the file, or of the alias. With more than one candidate it takes the choice of `resolveRef`: `lastDefinition`, then `symbols.Pick`. The node that it chooses gives its `declared_type` and its `declared_type_module`.
- A member form fills its owner first. It takes the field of that name from the members of the owner type. With no such member, it walks the supertypes: the embedded structs in Go, and the superclasses in TypeScript, JavaScript and Java, without a private field. A field node with no type and with contained fields is the owner of the next step (D3).
- In Go, a member step can name a struct that the owner embeds, as in `d.Base.set`. An embedded struct has no field node. The step follows the embedded structs one depth at a time, as Go does, and the least deep name decides: the fields of the structs at one depth come before the structs that they embed. A struct of that name is then the type of the step.

The walk of the supertypes is the walk of `membersOf` with another filter. One helper holds the walk and takes the filter, callable members or fields, and both callers use it.

Where a type resolves depends on its source:

- A type that the calling file writes, such as the type of a parameter, resolves with `findType`, as today.
- A type that comes from a field or a variable node resolves with `typeIn` in the `declared_type_module` of that node, and in no other module. The steps of `findType` that go on to the imports and to the module of the calling file do not run for it. This holds for the owner of the next member step and for the lookup of the method. A module does not give each of its types to another file: a TypeScript class with no `export` is one. When the file of the node is of that module and declares a type of that name outside a function, that type is the result, before `typeIn` runs. The declaration of the node sees that type first. So two member classes of one name in two files of a Java package stay apart.
- A type text that is a slice, an array, a map, a channel, a function, a tuple, a union or an intersection names no owner. A value of such a type has none of the members of a type in its text. So `d.list.Inc(1)` with a field `list []*Set` gets no edge to `Set.Inc`.

The fallback for a bare receiver: `findType` runs first, as today. When it finds no type, pass 2 looks for a variable of that name as a variable form does. A variable that the receiver path read wins over a callable with the name of the method in the module of a named import. For a receiver that an import binds, that is a variable of the exported name in the imported module. In Java, it then looks for a field of the enclosing type and of its superclasses. A type always wins, so each call that resolves in its file today resolves to the same target.

One group of calls gets another target. Today, a call that does not resolve in its file goes to the retry of the global pass, which looks for the name of the method on the supertypes of the type that owns the caller. The retry does not read the receiver. So `counter.bump(n)` in `class Sub extends Base`, with a field `counter` of the type `Other` that `Base` declares, gets an edge to `Base.bump` when `Base` has a method of that name. With this change the receiver has a type, the call resolves in its file to `Other.bump`, and it does not reach the retry. The same holds for a Go struct that embeds a struct with a method of that name, and for a static field such as `Natural.INSTANCE.min(x)`. When the method has overloads that the argument types do not decide, the call reaches the overload set, as a call on a local of that type does today. A call whose receiver still has no type goes to the retry as today.

A chain has the limits of D4. Each step is one lookup in the member index.

Pass 2 resolves each file with its own resolver, in parallel. The fill reads only the symbol view, which holds the nodes of every file. It does not read the call targets of another file (F17).

The lookup of a variable takes no method: a method needs a receiver, so the name of a value is never one. The type arguments of a recorded type do not decide whether the type names one owner. So `Box<string | null>` names `Box`.

In Go, TypeScript and JavaScript, the qualifier of a type decides in `findType`. A qualifier that an import names gives the only module of the type. A qualifier that no import names gives no type: the extractor has no module for a TypeScript namespace, and D2 records no type for such a qualifier. In Java, a qualifier can be a class around the type or a package. A type in reach of the file wins, as in the language: when the first part of the qualifier names a type that the file declares or imports, or a type of its package, the lookup stays as it is. Each other qualifier is a package, and it gives the only module.

An import that binds the simple name of a type decides in the same way in Java, TypeScript and JavaScript: when its module does not hold the type, the name gives no type. The module of the calling file does not answer for it. The Java import of a class inside a class or an enum names no package. Its package is the longest start of the import that the index holds, and the part after it names the outer type. The nested class is the type of that package whose file has the name of the outer type. With no such type, the name gives no type. A file waits for a missing type in the module where a later file can declare it: the package of the outer type when the index holds that type, and else the module of the import. A Java qualifier of one part that names no package of the index can be a class that no file declares yet, so the file waits in its own module.

The type that a call returns has its qualifier from the file of the callee. `findType` reads that qualifier through the imports of the calling file, because the resolver does not hold the imports of another file. A Go file of an external test package can also name the package of its directory. With no such import, the result gives no type. A Java return type whose qualifier names no type in reach of the calling file names a package, and it resolves only there.

For `this.f`, pass 1 reads the type of `f` from the fields of the class. The lookup starts above the scope that declares `this` (`TypeEnv.LookupAbove`), so a parameter or a local with the name of the field does not answer for it. In TypeScript and JavaScript, a bare name never reads a field of the class: the fields are in an environment that only the lookup through `this` reads (`NewMemberEnv`). A `new` expression through a qualifier keeps the qualifier as the type of the value, and the node records the name alone with the module of the qualifier.

A step that names an embedded Go struct has no field node. The fill reads the node of that struct in its place, and the call gets a references edge to it (D6).

### D6: The receiver path gives the references edges

Each call reference gets a second text beside the type of its receiver: the receiver path. It is the receiver expression as member forms and variable forms. Pass 1 writes it also where a table of the file gives the type: the fields table in Go, and the fields of the class for `this.f` in TypeScript, JavaScript and Java. A receiver with no field and no variable in it has an empty path. A bare receiver name that the body does not declare has the path of a variable form, because it can name a variable of the module. That path is the fallback of D5: pass 2 fills it when the name is no type.

Pass 2 fills the path of each call with the function of D5, also for a call whose receiver type pass 1 knows. The type of such a call still comes from pass 1 (I2). For each field and variable node that the fill read, pass 2 writes one references edge from the caller to the node. The edge carries the access role read, `MetaAccess` with `AccessRead`, as the edges of `throughBindings` and of `dataRefMetadata` do. `CollapseEdges` then merges it with a write of the same field by the same caller, and two calls of one caller through one field give one edge. The edge belongs to the file of the caller, as its call edges do.

So one writer gives the edge for a call in the file of the field and for a call in another file.

A fill of the path that stops at a missing name gives the file the wait name of D7, also when the call resolves in another way. Pass 2 writes the edge also for a call whose method lookup then fails. The sync needs it. Take a call `d.set.Inc(1)` with a field `set *Set`, where `Set` has no method `Inc`. The file with the field then changes the type to `*Other`, which has `Inc`. No name is new, so only the edge to the field brings the calling file into the sync.

A sync follows the edge in two ways:

- When the file of the field or of the variable changes, each node id of that file is gone for the sync, and each file with a references edge to one is extracted again.
- When a file adds or removes another declaration of the name in the module, the candidate set of the name changes. `filesResolvingToChangedSets` then brings in each file with an edge into that set. This covers a package variable that two files declare.

The extractors do not change their collection of reads. They still skip the callee of a call. A read of a field in the callee comes from pass 2 only, where the field is known.

### D7: A failed fill waits on the missing name

A step that finds no node gives the call a wait name with a module, through the existing `waitOn`:

| Missing | Wait name | Module |
|---|---|---|
| the variable | the name of the variable | the module of the file, or of the alias |
| the owner type of a member, written in the calling file | the name of the type | the module where `findType` looked last |
| the type that a field or a variable node records | the name of the type | the `declared_type_module` of the node |
| the field | the name of the field | the module of the owner type |

A changed file that declares a node of that name in that module under a new id wakes the waiting file in a sync (`newNames`, F21). A field node and a type node count there. The file is then extracted again, and the next missing name of the chain becomes its wait name.

A type that a node records and that the index holds, with no method of the name, is no failed fill. The method lookup then waits on the method name in the module of the type, as each call does today.

### D8: The owner facts cover Go and follow the recorded types

The owner facts of a file are its types, their supertypes and their fields. Three places build or read them only for the languages of `InheritsMembers`: `ownerFacts` and `storedOwnerFacts` in `internal/indexer/sync_owners.go`, and the `types` map of the store index in `internal/indexer/sync_storeindex.go`. This change adds Go to all three: the struct types of a file, the structs that they embed as their supertypes, and their fields. The condition is a second function beside `InheritsMembers`. `InheritsMembers` itself stays as it is, because it also decides how a data reference resolves.

`ownerDependents` takes each path whose owner facts differ. Its affected types are the types and the supertypes of that path before and after the change, and their stored ancestors. Today it brings in two sets of files: the files with a references edge to a field of an affected type, and the files that wait on the name of a field of the changed path. This change adds two sets:

- The files that wait on the name of a stored field of an affected type. Take a struct that gains an embedded struct, where another file declares that struct and its fields and does not change. The caller waits on the name of the field, and no node with that name is new.
- The files with a references edge to a stored field or variable whose `declared_type` names an affected type, or a stored subtype of one. Take a call `d.set.Inc(1)` with `set *Set`, where `Inc` comes from a struct `Base` that `Set` embeds. `Set` then drops `Base`. The caller has edges to `DB.set` and to `Base.Inc` only, and neither file changes. The recorded type of `DB.set` names `Set`, so the caller is extracted again.

A method is an owner fact too, by its id and with the name of its type. A method that comes or goes does not change the affected types of the two sets of today and of the first new set. It adds its type to the second new set only. So a call through a field whose recorded type is that type, or a stored subtype of it, resolves again. Take `d.set.inc(1)` with `set: Set1`, where `Set1` extends `Base` of another file and `Base` gains `inc`.

The store index gets two maps for the second set: from the head type name of a recorded type to the ids of the data nodes that record it, and from a type to its stored subtypes. A match is by name, so it can bring in a file that does not need it. That costs one more extraction and changes no edge.

More rules keep a sync equal to a fresh index. The owner pass runs for each wave too, because a file of a wave can gain a supertype that it waited on. The name of each affected type also selects the files that wait on that name, because a step of a Go receiver can name an embedded struct, also one that a struct between them embeds. A file that reads an affected type as an embedded struct is a dependent. The owner facts of a TypeScript or JavaScript file hold which of its types carry no export, because only an exported type of another module answers for a recorded type. The owner facts hold the supertypes of each type of the file, each with the module where pass 2 resolves an embeds ref: the module that the alias of the ref imports, and the module of the file with no alias. A supertype that no known type of that module can be is left out of both sides, because the store has no edge for it.

The method pass of the sync (`methodDependents`) compares the supertypes of a class by module and name. It selects the callers of a method when a class above the receiver gains or loses the method or a supertype. The owner pass adds what a recorded type needs on top of it.

### D9: The rebuild uses the indexer revision

The implementation changes files under `internal/indexer`, so `task indexer:revision` raises the revision, and the first sync of each store after the upgrade rebuilds it. The change adds no flag to `Meta`. The implementation starts after the implementation of #492 is on `main`. The first task checks that.

### D10: No output changes its shape

No renderer and no MCP tool prints the two new fields. The new nodes of D3 and the new edges of D6 add rows to `search`, `node`, `callers`, `callees` and `impact`. The capability matrix and the corpus record change with them.

## Risks / Trade-offs

- [A sync and a full index differ for one of the new forms] → D6, D7 and D8 use the existing rules of the sync and add two sets to `ownerDependents`. `TestSyncEqualsFreshIndex` gets the new forms in its generator, and `TestReceiverDeclarationSyncEquivalence` has one case for each sync scenario of the spec.
- [The index grows] → The prototype adds about 3% nodes and about 5% size on pebble without the references edges. D6 adds at most one edge for each pair of a caller and a field or variable in one of its receivers. That includes a call in the file of the field, which the prototype does not count. Task 6.2 measures the corpora with the edges before the merge.
- [A full index takes longer] → Pass 2 fills the receiver path of each call with a field or a variable in its receiver. Each step is one lookup in the member index. Task 6.2 compares the time of a full index of each corpus.
- [A wrong edge from a name that two things share] → The fill takes a field only from the owner type that it found, and it looks for a recorded type only in the recorded module (D5). A local name hides a variable of the module (D4). A type wins over a variable. A variable with more than one declaration follows the choice that a read of the name makes today.
- [More files in a sync] → D8 brings in the readers of the fields of a type whose owner facts change, and the readers of a field or variable that records such a type. The match is by name, so a sync can extract a file again with no need. The edges stay correct.
- [The fix of #476 is not on `main`] → D3 and D4 build on its walk. Task 1.1 stops the implementation without it.
- [TypeScript and Java have no prototype] → Pass 2 is common, and the nodes exist. Each language has a fixture of one file and of two files in the tests of task group 4.

## Migration Plan

1. The fix of #476 and the implementation of #492 merge first.
2. This change merges with a raised indexer revision.
3. The first sync of each store after the upgrade rebuilds the store. No user step.

A rollback is a revert of the pull request. The revert raises the revision again, and each store is rebuilt one more time. An older binary ignores the two new fields of a node.

## Requirement map

| Requirement | Decisions | Tests |
|---|---|---|
| A call through a field or a variable of another declaration resolves through its recorded type | D4, D5 | `TestGoReceiverThroughDeclarations`, `TestTSReceiverThroughDeclarations`, `TestTSReceiverOfWrittenForms`, `TestJavaReceiverThroughDeclarations`, `TestFillReceiver` |
| A variable of another module counts through its import | D4, D5 | `TestGoReceiverThroughDeclarations`, `TestTSReceiverThroughDeclarations` |
| A long receiver gets no receiver path | D4 | `TestReceiverFormsStayInProportion` |
| A recorded type resolves only where its node says | D1, D5 | `TestFillReceiver`, `TestGoReceiverThroughDeclarations`, `TestJavaReceiverThroughDeclarations`, `TestTSReceiverOfWrittenForms` |
| A field that a supertype supplies counts for a receiver | D5 | `TestGoReceiverThroughDeclarations`, `TestJavaReceiverThroughDeclarations`, `TestFillReceiver` |
| A local name hides a variable of the module | D4 | `TestGoReceiverThroughDeclarations`, `TestTSReceiverThroughDeclarations`, `TestJavaReceiverThroughDeclarations` |
| A field or a variable records its type as data | D1, D2 | `TestDeclaredTypeOnDataNodes` |
| A variable with no written type records the type of its initializer | D2 | `TestDeclaredTypeOnDataNodes` |
| A written type that can mislead records nothing | D2 | `TestTypesThatRecordNothing`, `TestDeclaredTypeOnDataNodes`, `TestGoReceiverThroughDeclarations` |
| A field of a Go struct with no name has a node | D3 | `TestGoNestedFieldNodes`, `TestNestedFieldNodesStayInProportion` |
| A call through a field or a variable records a read of it | D6 | `TestReceiverReadsOfDeclarations` |
| A sync keeps the calls through a field or a variable equal to a fresh index | D6, D7, D8 | `TestReceiverDeclarationSyncEquivalence`, `TestSyncEqualsFreshIndex` |

## Reuse

- The deferred type of a call and its fill: `DeferredType` in `internal/indexer/goextract/typeenv.go`, `fillDeferred` in `internal/indexer/resolve/resolver.go`. The two new forms follow it.
- The fix of #476: `namelessStructType` and the walk of `structFieldsOf` into a struct with no name, in `internal/indexer/goextract/gotypeenv.go`. D3 uses the same test for `emitStructFields`.
- `findType` for a type that the calling file writes, and `typeIn` for a type that a node records. No new index in pass 2.
- The rule of `resolveRef` for a variable: `sameFile`, the candidates of the module, `lastDefinition` and `symbols.Pick`.
- The walk of the supertypes in `membersOf`, as one helper with a filter. `WalkSupertypes` and `ownMembers` stay behind it.
- The member index from contains edges (`AddMember` in `internal/indexer/symbols/builder.go`) for the nested fields of D3.
- `CollapseEdges` in `internal/indexer/resolve/collapse.go` merges the read of D6 with a write of the same field.
- `waitOn`, `newNames` and `filesWaitingOn` for D7. `ownerDependents`, the store index and `filesResolvingToChangedSets` for D6 and D8.
- The dependent rule for references edges in `Sync` for D6.
- `exprType` of each extractor for the initializer of D2, and `annotationType` for an annotation.
- The fixture style of `internal/indexer/gogeneric_test.go` and the sync cases of `internal/indexer/datasync_inherit_test.go`.

## Invariants

- I1: A sync leaves the same nodes and edges as a fresh index of the same tree. Enforced: `internal/indexer/resolve/resolver.go`, `internal/indexer/sync_owners.go`, `internal/indexer/sync_storeindex.go`. Test: `TestReceiverDeclarationSyncEquivalence`.
- I2: Each call that resolves without this change resolves to the same target with it. There are two exceptions. The first is a call on a local name that D4 adds to an environment. The second is a call that resolved only through the retry on the supertypes of the caller's type, and whose receiver now has a recorded type (D5). Enforced: `internal/indexer/resolve/resolver.go`. Test: `TestFillReceiver`.
- I3: The recorded type of a node is a type as written or empty. It is never a node id and never a deferred form. Enforced: `internal/indexer/goextract/declared.go`, `internal/indexer/tsextract/declared.go`, `internal/indexer/javaextract/declared.go`. Test: `TestDeclaredTypeOnDataNodes`.
- I4: The recorded type of a node is not part of its id. Enforced: `internal/indexer/nodeid/allocator.go`. Test: `TestDeclaredTypeOnDataNodes`.
- I5: A fill of a member form or of a variable form reads only nodes of the symbol view. It never reads a result of the resolver of another file. Enforced: `internal/indexer/resolve/receiver.go`. Test: `TestFillReceiver`.
- I6: A node with a recorded type has a recorded module. Enforced: `internal/indexer/goextract/declared.go`, `internal/indexer/tsextract/declared.go`, `internal/indexer/javaextract/declared.go`. Test: `TestDeclaredTypeOnDataNodes`.
- I7: Only the receiver of a call carries one of the two new forms. The type of an argument and the receiver of a data reference are the same as without this change. Enforced: `internal/indexer/goextract/gotypeenv.go`, `internal/indexer/tsextract/typeenv.go`, `internal/indexer/javaextract/typeenv.go`. Test: `TestDeferredFormsStayOnReceivers`.

## Not covered

- A constructor parameter property of TypeScript, such as `constructor(private x: T)`. It has no node today.
- An element of a field that another file declares, such as `x.items[0].m()`.
- A generic field type whose method depends on the type argument.
- A variable that a function body shadows with a local of no known type: the local wins, and the call stays unresolved, as today.
- A receiver whose type the calling file writes, such as a parameter. This change adds no sync rule for it.
- A read or a write of a field through a field of another file, such as `d.set.count = 1`. Its edges stay as they are today.
- A call from another file through the second name of a declaration such as `left, right struct{ ... }`, and through a field deeper than `maxNestedFieldDepth` (D3). The fields table of the declaring file still gives the type in that file.
- A call whose receiver is past a limit of D4. It resolves as today.
- A field or a variable whose recorded type is a union, such as `Counter | null` in TypeScript. The type names no owner (D5).
- A name that a named import binds and that records no type, where the module of the import also declares a callable with the name of the method. The call resolves to that callable, as today.
- A bare name in a Java anonymous class that the class inherits. Pass 1 reads it as a field of the class around it.
- A read or a write of a field of a Go struct with no name in the file that declares the struct. It gets no edge to the new field node.
- A field that a struct embedded in a Go struct with no name promotes, such as `set` in `mu struct{ Base }`. An embeds edge from a field node is no part of this change.
- A read of a field by a receiver that is an element or the result of a call, such as `d.sets[0].Inc(1)`. The call resolves as today, and it records no read of `sets`.
- A Java type that a class qualifies, such as `Outer.Node`. Pass 1 reads the qualifier as a package (D2), so a call from another file through such a field stays unresolved. In the declaring class, the type resolves as the last name alone does, as today.
- A Java static field named through a class that another class qualifies, such as `Config.Defaults.typed`. The call stays unresolved.
- A class that a Java file imports from inside a type whose file has another name than the type. The name gives no type.
- A Java pattern variable under a negation in the condition of a loop whose body holds a `break` of an inner loop or of a `switch`. The indexer ends the scope of the variable at the loop.
- A field that a Go struct promotes when the declaration embeds it with a tag or with type arguments, such as ``Base `json:"base"` `` or `Base[int]`. Such a declaration gives no embeds edge today.
- A call from another file through a field whose type comes from a Java wildcard import or a Go dot import. The node records the module of the declaring file (D2).
- A TypeScript type that a namespace of the file qualifies, such as `NS.Counter` with `namespace NS`. The qualifier names no import, so the type resolves to nothing (D5).
- A call on the result of a call whose return type has a qualifier that the calling file does not import. The result gives no type (D5).
- A Java enum and a Java record. The index holds no node for them, so a field of such a type gives no owner.
- A Java static field through a class that the file imports from inside another class, such as `Inner.typed` with `import q.Outer.Inner`. The call stays unresolved.
- A field of a value whose type the calling TypeScript or JavaScript file imports under another name, such as `h: H` with `import { Holder as H }`. The call stays unresolved.
- A variable that a TypeScript or JavaScript file imports by a default import. The call stays unresolved.
- A variable of a Go package whose name is not the last element of its import path, such as the root package of a module at `/v2`, when the import has no alias. The file gives the import the last element as its name, so the call stays unresolved, as each other call into such a package does today.
- A field of a Java superclass that the subclass writes with its package, such as `extends q.Base`, or that the file imports from inside another class. The field does not count.
- A call whose receiver gets no type from the fill, in a method whose type has a supertype with a method of that name. The retry of the global pass gives the call an edge to that method, as today (D5).
- A Go receiver with a dereference or an address in it, such as `(*d).set.Inc(1)`. It gets no receiver path.
- A Java receiver through `super`, such as `super.counter.bump(1)`. It gets no receiver path.
- A bare name in a Java member class that names a field of the class around it. The call resolves as today.
- A struct with no name that is the type of a Go variable. Its fields get no node.
- A call through `this` inside a class that a Java method body declares, and inside a class or a function that is no arrow function of a TypeScript or JavaScript body. Such a `this` has no known type (D4), so the call stays unresolved.
- A Java pattern variable whose scope depends on more than the last statement of the body of its `if` statement, such as a body that ends with an `if` statement whose two branches return. The indexer ends the scope at the `if` statement, so a field of that name can answer for the variable after it.
- A Java pattern variable beside `||` or `&&` in a condition, and in a conditional expression. The indexer reads no operator, so the variable has the scope that the paragraph of D4 gives.
- A Java class that a file takes from a wildcard import. A static field through it stays unresolved, and a field of such a superclass does not count, because the class gets no extends edge.
- A TypeScript or JavaScript superclass that the file imports through a re-export of another module. The class gets no extends edge, so its fields do not count.
- A TypeScript or JavaScript variable that its module exports under another name, such as `export { typed as shared }`. The call stays unresolved.
- A TypeScript variable beside an interface or a type alias of its name. The name gives the type, and the call stays unresolved, as today.
- A field of the class that makes the call. Pass 1 gives its type from the text of the file, as today, so `this.stacks.push(1)` with `stacks: Stack[]` gets an edge to `Stack.push`.
- A value whose type is an alias of another type, such as `type Alias = DB` in Go. The alias holds no field, so the call stays unresolved.
- A Java static field that a file imports with `import static`. The call stays unresolved.
- A receiver that wraps a chain in a cast, a type assertion or an `await`. The field under it gets no read.
- A sync after one of two member classes of one name in a Java file changes its superclass. The owner facts of the file key a type by its simple name, so the file with the call can keep its edges.
- A sync that adds a method to a struct that a receiver names as an embedded struct, when the retry of the global pass resolved the call before. The file with the call keeps the edge of the retry.
- A sync that adds the outer class of a nested class that a Java file imports, and a sync that changes only the package of a Java file. The file with the call can keep its edges.
