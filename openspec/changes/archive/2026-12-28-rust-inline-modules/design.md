# Design: inline Rust modules and glob imports

## Context

See `proposal.md` for the reason. The indexer works in two passes. Pass 1 (`rustextract`) sees one file, its path and its module key, such as `mylib::util`. Pass 2 (`resolve`) finds a declaration by module key and bare name in a frozen view of all symbols. Today each file has one module key, and one name table (`nameTable` in `names.go`) holds the names of its top level.

These parts matter here:

- The id of a node is a hash of its kind, qualified name, file and signature. Equal declarations get a number by their order in the source.
- `symbols.Pick` groups equal declarations of a file by the same parts, and takes the first copy.
- Overload sets group the functions of a file by bare name.
- A name that does not resolve becomes a wait of its file: a module key and a name. A sync that adds a declaration of that name parses the file again.
- `File.declared_module_key` holds the package or namespace of a Java, Kotlin, C# or PHP file. No language stores a package, a namespace or a module in a qualified name.

A prototype of this design ran on 2026-12-28. It was not committed. It holds the indexer and the sync of this design, and it does not hold the output of D9. The numbers are in `proposal.md` and `explore.md`.

## Goals / Non-Goals

**Goals:**

- A miss is better than a guess. A name that the extractor cannot place gets no edge.
- A sync gives the store that a new index gives.
- Each id of today stays.

**Non-Goals:**

- A name resolver for all of Rust. Macros are not expanded, and crates outside the repository are not read.
- The field `module` in another language (#608).

## Decisions

### D1: The module is a stored field and a part of the id

`Node` in `internal/schema/graph.proto` gets the field `string module = 25`. It holds the path of the package, namespace or module that the file declares around the declaration. The definition fits each language, and in this change only the Rust extractor sets the field.

For Rust, the path is the names of the inline `mod` blocks from the outer to the inner one, joined with `::`. A raw name loses its `r#`, as in the module key of a file. The qualified name stays `T.go` or `make`.

The id is made from the module, `::` and the qualified name when the module is not empty, and from the qualified name alone when it is. So each id of today stays, and two functions with one name in two modules keep their ids when they change places. One function in `internal/indexer/nodeid` makes this text. The extractor, `symbols.Pick` and the overload sets (D2) call it, and no other code joins a module and a name. `Pick` also groups by it. Without that, `make` of two modules counts as two copies of one declaration.

A `contains` edge goes from the file, or from the type for a method. A module gets no node.

Alternatives:

- The module in the qualified name, `tests::Line.width`. No other language does this. `search` compares its term with the qualified name, so `search test` in ripgrep prints 622 rows instead of 133, and `explore` ranks by it. The graph is otherwise the same: both forms gave equal ids and edges in the prototype.
- The full path with the crate. A change of `Cargo.toml` then changes each node, and a sync does not read each file again for it.
- No field, and the order in the source tells copies apart. An edit then changes the ids of other declarations, and pass 2 cannot tell the modules apart.

### D2: The module key of a declaration

`symbols.ModuleKeyOf` gives the module key of a node: the key of its file, and for a Rust node with a module also `::` and the module. The builder, the view over the store (`storeview.go`), the resolver and the sync use it in each place that takes the key of the file for a declaration today. In the resolver that is `fillDeferred`, in both of its returns: the return type of a function, or of the members of a set, is read in the module of that function. Without it, `make().go()` in an inline module reaches the `T.go` of the file around it. So `crate::util::inner::f` finds `f` in `util.rs` with the lookup that finds a declaration in a module file. The declarations of all other languages keep the key of their file.

The functions of one module form an overload set, not the functions of one file. The group, the id of the set and `SetFor` use the module. One helper in `hierarchy.go` makes the id of a set, with the function of D1 for the name, and `setOf` and `SetFor` both call it. The set node of functions holds their module. The set of the methods of a type stays one set, also when its `impl` blocks are in two modules, and its node holds the module of the type.

### D3: One scope for each module of a file

The new file `internal/indexer/mainstream/rustextract/scope.go` replaces the one name table of a file with a tree of scopes: one for the file and one for each inline module. A scope holds its types, its values, its child modules, its `use` leaves and its parent. The types, the `impl` blocks, the functions and the macros are read for each scope in turn, with the code that reads them today.

A lookup of a name in a scope takes the first of these that gives it:

1. An import, a type or a module that the function body declares, as today.
2. A declaration of the scope, in the namespace of the use: a type, or a function.
3. A child module, inline or in a file.
4. For a value, a local or a function of the body. It gives no edge. As today, it hides an import and does not hide a function of the scope (#592).
5. A named import, or an `extern crate`.
6. A glob import (D4).

A path starts at the root of the crate for `crate`, at the scope for `self`, and at the parent for `super`. It then goes through the scopes of the file as far as they reach. The rest is a path to another file, as today. A `use` that leads back to itself counts as absent, so a lookup ends.

The extractor reads inline modules up to a depth of 64 and skips a deeper block. `Parent` of tree-sitter walks down from the root, and the shared code calls it for each ancestor of a declaration, so the time grows with about the third power of the depth. In the prototype, which has no limit, 200 modules take 0.7 s, 400 take 5 s, and 800 do not end in 30 s. Java, C# and TypeScript have the same growth today (#609).

Other limits keep the time and the memory in proportion to the size of a file, because a repository can hold a file that somebody wrote to exhaust an indexer. The lookup of a path calls itself for each name, and Go ends the process when a stack is full. So a path has at most 128 names, one name follows at most 64 `use` declarations in a row, and the names inside more than 128 `use` lists are not read. A number of names does not limit the memory, because one name can be as long as the file, and each node and each reference repeats the path of its module. So all paths of one file together have a budget of 16 times the largest file. A module whose declarations need more than the rest of it is skipped like one below the depth limit, and a name that needs more gets no edge. The lookups of one file have a budget for the number of globs and one for the number of `use` leaves that they read. The result of a lookup inside another one that ended early, at a cycle or at a limit, is not kept. A kept result counts its `use` declarations again when another lookup reads it. So a name gives the same result whatever the code before it names. The constants are in `scope.go`.

A name that an inline module does not know gets an alias that matches no declaration. So it never reaches a declaration of the file around the module. At the top level of a file, an unknown name stays a bare name, as today.

A declaration of an inline module of the same file travels to pass 2 as `self::` and its module path. Pass 2 looks for it in the file only, by module and name. A module key would also match a file that has the same key, such as `src/main.rs` beside `src/lib.rs`.

### D4: What a glob import gives

Pass 1 follows the globs of a scope, one module after the other, and visits each module once.

- A glob of a module of the same file: pass 1 knows its names. It takes a declaration that the importing scope can see, or a name that the module imports. When the module gives nothing, its own globs come next. A declaration with no `pub` counts only when the importing scope is inside the module that declares it.
- A glob of a module in another file: pass 1 cannot know its names. It writes the name into the new map `FileResult.GlobNames`. The entry has each path that can give the name, a mark for a path that needs a public declaration, and the path to take when no glob gives the name. The reference gets an alias with a marker that no Rust path can hold.

Pass 2 asks for each path of such an entry. One declaration that several paths give counts once. The copies of a declaration in one module count once too, and the first copy stands for them, as for a path. With one declaration, the reference gets it. With two, it gets no edge. With none, it takes the last path, which is what happens to the name with no glob.

A glob of another file asks for a public declaration. `pub(crate)`, `pub(super)` and `pub(self)` count as public. A glob of a module around the importing file does not ask, because a child module sees private names.

The file waits on each path of the entry, also on one that gave a declaration (D7). This holds for the calls, for the types and for the trait of an `impl` block, which `internal/indexer/resolve/types.go` resolves. The marker has the form of `UnknownAlias`, and it never goes into a node, an edge or a wait. The prototype let it into the wait of a trait. So `bindGlobs` in `internal/indexer/resolve/globs.go` puts the chosen path in place of each marker before `Types` and `Calls` read a reference, and the rest of the resolver sees plain paths only.

Only a name in code waits for pass 2. The first name of a longer path, and each name in a `use` declaration, can come from a glob of a module of the same file and else keeps its path as written. For such a first name, the lookup reads only globs whose own path needs no other glob. A lookup that read all of them would go from the path of one glob to that of the next.

Alternatives:

- Pass 2 follows all globs. It then needs the `use` declarations of every file in the store, which are not there.
- Pass 1 writes one reference for each path. The two edges of a clash then stay, which is a guess.

### D5: A type of an inline module

The type of a receiver, a field, a parameter or an `impl` block goes through the same lookup, in the type namespace. The struct fields and the ids of the types are kept for each scope, so two structs with one name in two modules stay apart. An `impl` block in one module for a type of another module of the file gives its methods to that type. The method holds the module that its `impl` block is in. A type parameter of a function, an `impl` block or a struct hides a type of its name.

### D6: A macro at the top level of an inline module

`collectRootMacros` runs for each scope. The caller is the file, as at the top level of a file, and the names are read in the scope of the macro.

### D7: The sync

A sync parses a waiting file again when a name that it waits on can have another answer. Today that is a new declaration, or one that other files can now see. Three rules change for Rust:

- The module key of a new declaration comes from D2.
- A change of the visibility in either direction counts. A declaration that loses its `pub` can end a clash.
- A declaration that goes away wakes each Rust file that waits on its name, in any module, private or not. It can end a clash too, and the file has no edge to it that shows the need.

The third rule compares the name only and not the module. The key of a deleted file is not known in a sync, because discovery no longer finds the file. A file that is parsed again for nothing gives the same result, so the cost is time only.

A prototype step test went through all 600 steps between 25 states of two glob modules, with callers outside and inside one of them. After each step it compared the store with a new index. With the rules, no step differs. Without the third rule, 12 differ. Two weaker forms failed: one compared the module too, and one ignored private declarations. The random sync test passes with and without the rule, so it does not prove the rule.

A new method can be in an `impl` block of another module than its type, and the caller waits on the module of the type. No rule of its own is needed. `methodDependents` finds the callers through the type, because the type and each `impl` block that gives it methods are in one file, and it uses the module keys of D2. A second step test took 660 steps between 30 states of a type and its `impl` blocks, with callers that reach the type through a glob, a named import, a path, a field and a return value. No step differs from a new index. Without `methodDependents`, 138 differ.

### D8: The order of the work in one lookup

Modules can glob each other in a circle. One lookup visits each module once, and the target of a `use` leaf is found once and kept. An indexer that walked each path instead ran for more than 15 minutes on such a crate (P3 of `explore.md`). In the prototype, 60 modules of one file that glob each other, and 60 such files, each index in less than 0.1 s.

### D9: The module in the output

A new function in `internal/query`, `KindLabel(kind, module)`, gives `function` or `function in tests`. Each place that prints the kind of a declaration in parentheses, or in the column Kind, calls it: the plain rows in `internal/cli`, the styled rows in `internal/cli/present`, the table in `render_results.go`, and the list of the other definitions in `render_markdown.go`. `Location` gets the field `Module` with the JSON key `module`, which is left out when it is empty. `nodeLocation` in `internal/query/traverse.go` sets it, and `search` calls `nodeLocation` instead of its own literal. The node JSON of `search --full --json` gets the same key.

`node` prints `**Module:** tests` after the location line, in both forms of a definition. The styled form does the same. `node <name> --file` shows one definition. A definition outside every inline module comes first there, because a test function often has the name of the function that it tests. The module is the last key of the order of rows and definitions, so two modules on one line have a fixed order.

The start of a row, the name, stays a name that the next command accepts. The brackets at the end of a row already hold the signature of an overload, so the module does not go there.

`explore` shows no module. Its headings name symbols as `name(kind)` under their file, and it prints the source with line numbers.

The references `internal/mcp/resources/search.md`, `callers.md`, `callees.md`, `impact.md` and `node.md` and the skill explain the form in one sentence each.

### D10: The matrix and the rebuild

The Rust entry of `internal/indexer/capability/matrix.go` loses the limits that this change removes, and gets those of `Not covered`. `docs/LANGUAGE-CAPABILITY-MATRIX.md` mirrors it. `task indexer:revision` writes the next revision.

## Risks / Trade-offs

- [A script that matches `(function)` misses a row with a module] → The JSON output keeps `kind` as it is. The changelog fragment names the new form.
- [A name with one declaration gets a second one in a test module, and `node` or `callers` then reports both] → 19 names in ripgrep. The rows name the module, and `--file` and `--line` select as today.
- [A name from a macro, or from a crate outside the repository, hides a glob name] → The index cannot see it, and the edge can be wrong. The answer key showed no such edge in ripgrep or serde_json.
- [A sync parses more files after a common name goes away] → Only Rust files that wait on that name are parsed again.
- [#611 changed which tests `affected` lists, at the same time] → This change touches only how `affected` prints a row. `TestKindLabelRows` runs both together.

## Migration Plan

The indexer revision is new, so the first sync rebuilds each store one time. The field is additive, and an old store has no node that needs it. A revert changes the indexer sources again and gets a revision of its own, so stores rebuild once more.

## Requirement map

| Requirement | Decision |
|---|---|
| A declaration in an inline Rust module has a node | D1, D3 |
| A node holds the module that its file declares around it | D1 |
| A Rust path reaches a declaration in an inline module | D2, D3 |
| Code in an inline Rust module reads names in that module | D3, D5 |
| A glob import gives the names of its module | D4, D8 |
| A declaration and a named import come before a glob name | D3, D4 |
| A name that glob imports give for two declarations gets no edge | D4 |
| A call in a macro at the top level of an inline module has the file as its caller | D6 |
| A sync resolves inline modules and glob names as a full index does | D7 |
| A node id depends only on the declaration (D-02) | D1 |
| Overloads of one name have a set node | D2 |
| A Rust import that the indexer does not follow gives no edge | D3, D4 |
| A bare Rust name resolves in its file and through its imports only | D3 |
| A row names the module of its declaration | D9 |
| Node names the module of a definition | D9 |
| A name with one definition keeps its output | D9 |

## Reuse

- The names of a file: `nameTable`, `useLeaves`, `rootPaths` and `modulePath` in `internal/indexer/mainstream/rustextract/names.go`. The scopes take the place of `nameTable`, and no second table stays.
- The scopes and the globs: `internal/indexer/mainstream/rustextract/scope.go` (new).
- The names of a body, which come before a scope: `bodyNames` in `internal/indexer/mainstream/rustextract/names.go`.
- The macros of a scope: `collectRootMacros` in `internal/indexer/mainstream/rustextract/macroargs.go`.
- The id of a declaration: `DeclID` and `Allocator` in `internal/indexer/nodeid/allocator.go`.
- The lookup by module key: `CandidatesIn` in `internal/indexer/symbols/view.go`, with the builder in `internal/indexer/symbols/builder.go` and the view over the store in `internal/indexer/storeview.go`.
- The declarations of the same file: `sameFile` in `internal/indexer/resolve/resolver.go`. The lookup by module and name filters its list.
- The sets: `internal/indexer/symbols/hierarchy.go`. The choice among repeats: `Pick` in `internal/indexer/symbols/candidate.go`.
- The way of a new field of a file result to pass 2: `internal/indexer/spill`, which encodes all of `FileResult`.
- The waits and the files that a sync parses again: `newNames` and `filesWaitingOn` in `internal/indexer/sync.go`.
- The location of a declaration in the output: `nodeLocation` in `internal/query/traverse.go`. The loop in `internal/query/search.go` calls it and loses its own copy.
- The alias that matches nothing, and the form of the marker: `UnknownAlias` in `internal/indexer/goextract/typeenv.go`.
- The rows: `RowSuffix` and `renderLocationTable` in `internal/query/render_results.go`, `writeLocationLine` in `internal/cli/present/results.go`, `fieldFacts` in `internal/query/render_markdown.go`.
- The tests of edges: `runRustCases` and `inLib` in `internal/indexer/rustimports_test.go`. The tests of a sync: `runSyncCases` in `internal/indexer/sync_cinclude_test.go`, which compares with a new index.
- The random edits: `propRustDecls` and `propRustPaths` in `internal/indexer/sync_property_test.go`.
- The fuzz target of the extractor: `internal/indexer/mainstream/rustextract/macroargs_test.go`, and the weekly run in `.github/workflows/fuzz.yml`.
- The matrix entry and its mirror: `internal/indexer/capability/matrix.go`, `docs/LANGUAGE-CAPABILITY-MATRIX.md`.

## Invariants

- I1: The module of each node is the chain of the inline `mod` blocks around it in the source, and no two nodes of a file have one id. Enforced: `internal/indexer/mainstream/rustextract/scope.go`. Test: `FuzzRustModules`.
- I2: The extractor ends and does not fail on any bytes, also with `use` declarations and globs that lead back to themselves, and with modules nested past the limit. Enforced: `internal/indexer/mainstream/rustextract/scope.go`. Test: `FuzzRustModules`, `TestRustModuleDepth`, `TestRustPathNames`, `TestRustImportHops`, `TestRustPathText`, `TestRustNameLimits`.
- I3: A sync leaves the same store as a new index after any declaration of a glob module appears, goes away or changes its visibility. Enforced: `internal/indexer/sync.go`. Test: `TestRustGlobSyncSteps`.
- I4: A name of an inline module that the module does not know never resolves to a declaration around it, and a return type is read in the module of its function. Enforced: `internal/indexer/mainstream/rustextract/scope.go`, `internal/indexer/resolve/resolver.go`. Test: `TestRustInlineModuleNames`.
- I5: The marker of a glob name is in no node, edge or wait of a store. Enforced: `internal/indexer/resolve/globs.go`. Test: `TestRustGlobSyncSteps`.
- I6: A row of a declaration with no module has the bytes of today. Enforced: `internal/query/render_results.go`. Test: `TestKindLabelRows`.

## Not covered

- A declaration more than 64 inline modules deep, or in a module that the budget of D3 does not hold. It gets no node.
- A name that needs more than the limits of D3 allow. It gets no edge.
- The `#[cfg]` copies of a module. A call reaches one copy (#604).
- A module or type and a function of two other files that are imported with one local name. Only the first import counts, as today.
- A function and a type with one name that two globs give. A call to the name gets no edge, although Rust keeps functions and types apart.
- An import of a module beside the importing one in the same file. A glob takes it as if it were public. Rust refuses it when it is private, so code that compiles gets the name from another place. If that place is a second glob, the call gets no edge.
- A glob of an enum, such as `use Color::*`. Variants have no node.
- A path whose first module comes from a glob of another file. It gets no edge, or it reaches a crate of the repository that has this name, as today.
- A path through a re-export of another file, and a glob of a module of another file that re-exports (#513), a glob in a function body, and an item in a function body.
- A module that a `#[path]` attribute or a macro places, as today.
- The method of an `impl` block in another file than its type. It has no owner, as today.
- The result of a function whose return type is imported (#598), also through a glob.
- An edit of a `Cargo.toml` with no edit of a Rust file (#518).
