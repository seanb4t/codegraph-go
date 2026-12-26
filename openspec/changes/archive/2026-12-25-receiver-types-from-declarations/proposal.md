# Proposal: resolve a call through a field or a variable that another file declares

Issue: #483, #485

## Why

`codegraph callers` and `codegraph impact` miss a method call whose receiver is a field of a typed value or a variable of a module. An agent that trusts the output then changes a method without its callers. In Go, the extractor reads the type of a field only from a struct of the same file. A package that declares a struct in one file and its methods in others gets no edge for these calls. In cockroachdb/pebble, `type DB struct` is in `db.go`, 34 of its methods are in `compaction.go`, and `d.mu.versions.incrementCompactions(...)` there has no edge. A call on a package variable, such as `markedForCompactionAnnotator.InvalidateLevelAnnotation(...)`, has none in any file. In TypeScript, JavaScript and Java, a call `x.field.m()` on a parameter `x` has no edge, also with all code in one file.

A prototype of the Go part on pebble adds 784 call edges, about 5% of its call edges. The index grows by about 5%, and a full index takes about the same time.

## What Changes

- The node of a field and of a variable records its type: the type as written, and the module where that type resolves.
- A method call resolves through that type for three new receiver forms: a field of a typed value, a variable of a module or a static field of a class, and a chain of these, such as `d.mu.versions.incrementCompactions()`. The file that declares the field or the variable can be another file than the file with the call. This holds for Go, TypeScript, JavaScript and Java.
- In Go, a call on an exported variable of another package, `pkg.Var.Method()`, resolves in the same way.
- A variable with no written type takes the type of one of these initializers: a composite literal, the address of one, `new(T)` or a `new` expression.
- In Go, a field of a struct type with no name gets a node. `codegraph search` then finds it, under a qualified name such as `DB.mu.versions`. The lookup also finds a field that an embedded struct promotes.
- In TypeScript, JavaScript and Java, the lookup finds a field that a superclass declares.
- A call whose receiver names a field or a variable also records that its caller reads that field or variable, in the file of the declaration and in each other file. `codegraph node` on a field or a variable then lists these callers, which it does not list today.
- A local name of a function body hides a variable of the module for the receiver of a call. The spec lists the kinds of local names. In Go, a call on a named result resolves through its written type.
- A sync gives the same call edges as a full index after the type of a field or a variable changes in another file, and after a file adds a field or a variable that a call waits on.
- The first sync after the upgrade rebuilds each store one time, through the indexer revision of #492.

Out of scope:

- C#, Kotlin, Swift, PHP and Rust. Their extractors write no node for a field or a variable today. Issue #496 covers them.
- A variable whose initializer is a call, such as `var pool = NewPool()`. Issue #507 covers it.
- A call through an element of a field that another file declares, such as `x.items[0].m()`. The fix of #476 covers the form where one file holds both.
- A new field in the output of `codegraph node`, of `codegraph search` or of an MCP tool. The type of a node does not show in any output.
- A type of the standard library or of a dependency that the index does not hold. A call through a field of such a type stays unresolved.
- The receiver forms that `Not covered` of the design lists. Examples are a type or a default import under another name, a class that a Java file imports from inside another class, and a Go package whose name is not the last element of its import path.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `graph-index`: new requirements for the new receiver forms, the fields that a supertype supplies, the module where a recorded type resolves, the local names that hide a variable, the type that a field or variable node records, the type from an initializer, the node of a field of a Go struct with no name, the read that a call through a field records, and the equality of a sync and a full index for these calls. The requirement `A call through a variable resolves through its declared type` stays as it is.

## Impact

- `internal/schema`: `Node` gets two fields, the type as written and the module where it resolves. The change is additive.
- `internal/indexer/goextract`, `internal/indexer/tsextract`, `internal/indexer/javaextract`: the type on field and variable nodes, the nodes of nested Go fields, the receiver forms that pass 2 fills, and the reads of the fields and variables of a receiver.
- `internal/indexer/resolve`: the lookup of the type of a field or a variable, and the wait names of a lookup that fails.
- `internal/indexer`: the owner facts of a sync also cover Go structs, and a sync follows the recorded type of a field or a variable to the files that read it. The other sync rules stay.
- `internal/schema/extractor_revision_gen.go`: the indexer revision grows, so each store is rebuilt one time. The implementation depends on the implementation of #492 and on the fix of #476.
- `docs/LANGUAGE-CAPABILITY-MATRIX.md`, `corpora/observations.json`: the new receiver forms and the new counts.
- No new dependency.
