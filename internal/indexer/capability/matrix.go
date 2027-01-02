// Package capability is the D-11 language capability descriptor: the
// machine-readable half of the "language capability matrix" (the other
// half is the human-readable docs/LANGUAGE-CAPABILITY-MATRIX.md, which this
// package's own consistency test — matrix_test.go — keeps mirrored to this
// file exactly, coverage value for coverage value, gap for gap).
//
// D-11 (05-CONTEXT.md): "Ship a language capability matrix — both a
// committed human-readable doc and a machine-readable capability
// descriptor per language (extraction / resolution / dispatch / routing:
// full | partial | none). Priority-4 = full across the board; mainstream-6
// = extraction + best-effort resolution, every gap named. 'Documented-
// partial' (LANG-06) means the gap is written down in the matrix, not
// silently missing."
//
// Every entry below is populated from the ACTUAL coverage each language's
// own plan SUMMARY reported (05-04..05-12), not from aspiration — a "full"
// value is never claimed unless that plan's own SUMMARY (and, for
// priority-4, a corresponding behavioral golden fixture in testdata/golden)
// backs it up. Gaps is deliberately not restricted to non-full axes only:
// an otherwise-"full" axis may still carry a documented heuristic boundary
// (e.g. Java's PascalCase/camelCase call-qualifier disambiguation) — D-11's
// "documented-partial means written down" discipline applies to every
// honestly-discovered limitation, not only ones severe enough to drop a
// coverage value.
package capability

// Coverage is the full|partial|none coverage level for one capability axis.
type Coverage string

const (
	// CoverageFull means this axis is validated end-to-end for this
	// language: priority-4 languages via a corresponding behavioral golden
	// test (testdata/golden), mainstream-tier languages via their own
	// extraction/resolution test suite reaching the full bar for that
	// specific axis (e.g. a mainstream language's Dispatch axis is "full"
	// only when it both emits an interface-shaped node AND resolves the
	// declared-conformance reference within its own documented resolution
	// scope).
	CoverageFull Coverage = "full"
	// CoveragePartial means this axis works within an explicitly bounded,
	// named scope (see Gaps) — extraction/resolution/dispatch/routing is
	// real and tested, but does not cover every case a full-fidelity
	// implementation would.
	CoveragePartial Coverage = "partial"
	// CoverageNone means this axis does not apply or is not implemented
	// for this language — always paired with a named gap explaining why
	// (e.g. "no framework route detector exists for this language" or
	// "this language has no declared-interface construct").
	CoverageNone Coverage = "none"
)

// valid reports whether c is one of the three sanctioned Coverage values.
func (c Coverage) valid() bool {
	switch c {
	case CoverageFull, CoveragePartial, CoverageNone:
		return true
	default:
		return false
	}
}

// CapabilityEntry describes one language's D-11 coverage across the four
// capability axes tracked since Phase 5:
//
//   - Extraction: does this language's extractor turn source into the
//     shared codegraph vocabulary (nodes + intra-file edges)?
//   - Resolution: does cross-file symbol resolution connect a reference
//     (call/embeds) to its target declaration?
//   - Dispatch: does the synthesis of implements edges (RES-02, 05-09)
//     apply to this language, and does it work within its declared scope?
//     The document calls this axis "Implements edges". It says nothing
//     about a call through an interface value, which no query follows to
//     an implementation. A language with no declared-interface construct
//     is "none", not "full" — there is nothing to be full of.
//   - Routing: does a framework-aware route detector (LANG-07, 05-12)
//     exist and fire for this language?
//
// Gaps names every documented limitation this language's own plan SUMMARY
// recorded — see the package doc comment for why this is not restricted to
// non-full axes only.
type CapabilityEntry struct {
	Extraction Coverage
	Resolution Coverage
	Dispatch   Coverage
	Routing    Coverage
	Gaps       []string
}

// The gaps of a call through a field or a variable that more than one
// language shares.
const (
	gapReceiverContainer   = "A slice, an array, a map, a channel, a function, a tuple, a union or an intersection names no owner as a recorded type. `Counter | null` is such a union. So a call through an element of a field of another file, such as `x.items[0].m()`, stays unresolved."
	gapReceiverGeneric     = "A method that depends on the type argument of a generic field type does not resolve through the field."
	gapReceiverLimit       = "A receiver with more fields in its chain than `goextract.MaxReceiverSteps`, or with a longer form than `goextract.MaxReceiverFormLen`, gets no receiver path. Only the types that the calling file knows resolve it. A declaration whose type text is longer than `goextract.MaxRecordedTypeLen` records no type."
	gapReceiverElementRead = "A receiver that is an element or the result of a call records no read of a field that it names. `d.sets[0].Inc(1)` records no read of `sets`."
	gapReceiverAccess      = "A read or a write of a field through a field of another file does not use the recorded type. `d.set.count = 1` is such a write. Only a call uses it."
	gapReceiverSync        = "The sync rules for a recorded type follow a field and a variable, also after a method of the type or of a supertype changes. They do not follow a receiver whose type the calling file writes, such as a parameter."
	gapClassCalls          = "A call in a static block of a class, in the arguments of a decorator, or in an arrow function or a function expression that a class field holds has no caller. A call in a class expression has none either. A method of an object literal in the value of a field gives its calls to the field, and a name that the method declares does not hide an import there."
	gapReceiverShadow      = "A local name with no known type hides a variable of the module, and a method call on it stays unresolved. A parameter, a name of a pattern and a name that a function around the call declares are such names."
	gapReceiverNamedImport = "A named import can give a name that records no type. A call on that name resolves to a callable of its module that has the name of the method."
	gapReceiverTyped       = "A method call through a class field or through a variable that another file declares resolves through the type that the declaration records. That type is the type annotation, or the class of a `new` expression. An object type, an indexed access type, a conditional type and a type query record no type. A type whose qualifier names no import of the file, such as `NodeJS.Timeout`, records none."
	gapParameterProperty   = "A constructor parameter property, such as `constructor(private x: T)`, declares no field."
)

// matrix is the package-level D-11 capability descriptor, keyed by the
// same language ID the LanguageSpec registry (internal/indexer/languages.go)
// uses. Populated from 05-04 (Java), 05-05 (C#), 05-06 (Python), 05-07
// (TypeScript/TSX/JavaScript), 05-09 (dispatch synthesis), 05-10
// (Rust/Ruby/PHP), 05-11 (C/C++/Swift/Kotlin), and 05-12 (framework
// routing)'s own per-language coverage assessments.
var matrix = map[string]CapabilityEntry{
	// --- Go (reference implementation, Phases 1-3) ---
	"go": {
		Extraction: CoverageFull,
		Resolution: CoverageFull,
		Dispatch:   CoverageFull,
		Routing:    CoverageFull,
		Gaps: []string{
			"The value of a composite-literal element is not recorded as a read. A keyed element still records its write to the field.",
			"A method call through a field of a struct or through a package variable resolves through the type that the declaration records. The declaration can be in another file or in another package of the module. A field that an embedded struct declares resolves the same way.",
			"A variable or a constant records its written type, or the type of a composite literal, of the address of one, or of `new(T)`. With another initializer, such as a call, it records no type, and a method call on it stays unresolved.",
			"In a declaration such as `left, right struct{ ... }`, only the first name gives its fields to a call from another file. A struct with no name below the depth `maxNestedFieldDepth` gives none.",
			"A struct with no name that embeds a struct gives no field of the embedded struct to a call. With `mu struct{ Base }`, the call `d.mu.set.Inc(1)` stays unresolved.",
			"A struct that another struct embeds with a tag or with type arguments, such as `Base[int]`, gives no field and no method to a call on the outer struct.",
			"A type that a dot import brings in records the package of the declaring file. So a call from another file through a field of that type stays unresolved.",
			"A call on the result of a call whose return type has a package qualifier resolves only when the calling file imports that package under the same name.",
			"A package name can differ from the last element of its import path, as in `example.com/dep/v2`. Without a name in the import, a type of such a package records no type. A call on a value of that type stays unresolved.",
			"A read or a write of a field of a struct with no name gets no edge in the file that declares the struct. `d.mu.versions = x` is such a write.",
			"The index holds each Go file, whatever its build constraint says. A reference reaches only a declaration in the build of its own file: the default build of the machine that made the index, with the fewest changes that the constraint of the file needs, and with a system and an architecture that Go supports together. So a call in a file with no constraint reaches the copy of that machine, such as `open_darwin.go`, and a call in a file with the tag `integration` reaches the declarations behind that tag too. A reference with no declaration in its build gets no edge. A sync on another system builds the index again.",
			"A type can have one copy for each system and its methods in a file with no constraint. The methods then belong to the copy of the default build. A call on the type in a file of another system finds none of them and gets no edge. The same holds for a method that the type gets from a struct that the build of the caller does not have.",
			"A type whose methods are in files of different systems implements an interface when its methods together have the names. The check reads the build constraint of the file of the type, and not of each method.",
			"The experiments that a Go release turns on, such as `goexperiment.jsonv2`, count as off.",
			"A file whose constraint has more than 10 custom tags sees the default build and its own declarations. Two files whose constraints have more than 10 custom tags together give no `implements` edge, unless the default build has both.",
			"A `//go:build` line that is not valid, a second such line, and a constraint that is too long for the parser of Go count as no line. In a repository with thousands of different constraints, the check that one build can hold a type and an interface stops after a fixed amount of work. After that, only two files of the default build give an `implements` edge.",
			"When a file sees two declarations of one name, such as `main` in two scripts with `//go:build ignore`, a reference reaches one of them. A file sees its own declarations first.",
			"When two systems write one index in a shared folder, each sync that follows a write by the other system builds it again.",
			gapReceiverContainer,
			gapReceiverGeneric,
			gapReceiverShadow,
			gapReceiverAccess,
			gapReceiverElementRead,
			gapReceiverLimit,
			gapReceiverSync,
		},
	},

	// --- Priority-4 (LANG-02..05): full extraction+resolution+dispatch,
	// validated against the Phase-1-locked corpora through hermetic
	// internal/corpora resolution. Every priority language resolves a
	// locked tree and fails loudly (t.Fatalf) on absence — the old
	// source-as-specification self-consistency fallback is retired
	// (02-03, D-10). ---
	"java": {
		Extraction: CoverageFull,
		Resolution: CoverageFull,
		Dispatch:   CoverageFull,
		Routing:    CoverageFull,
		Gaps: []string{
			"A bare name that is not a local, a parameter or a field of the enclosing class resolves as a read through `this` does. Inside an anonymous or local class, the receiver is the enclosing named class. A method of the class with the same name as the field stops this lookup.",
			"Record components and enum constants declare no field. Case `java/records-and-enums` records what the graph emits.",
			"A call through a parameter, a local or a field resolves through the declared type of that name. The field can be one that another file declares, a static field such as `Holder.shared`, or a constant of an interface. A field of a superclass resolves the same way. A static import of a method from another package does not resolve.",
			"A pattern variable of `instanceof` or of `switch` has no type, so a method call on it stays unresolved.",
			"When an anonymous class does not declare a bare name, the index reads the name as a field of the class around it. So a call through a field that the anonymous class inherits can resolve to the wrong field.",
			"The index reads the qualifier of a type as a package. So a call through a field of a type that a class qualifies, such as `Outer.Node`, stays unresolved.",
			"A type that a wildcard import brings in records the package of the declaring file. So a call from another file through a field of that type stays unresolved.",
			"An enum and a record have no node. So a method call on a value of such a type stays unresolved.",
			gapReceiverContainer,
			gapReceiverGeneric,
			gapReceiverAccess,
			gapReceiverElementRead,
			gapReceiverLimit,
			gapReceiverSync,
			"TestCorpusBehavior_Java now resolves the Phase-1-locked guava corpus through hermetic internal/corpora resolution and FAILS LOUDLY on absence (02-03, D-10) — the old source-as-specification self-consistency fallback is retired.",
		},
	},
	"csharp": {
		Extraction: CoverageFull,
		Resolution: CoverageFull,
		Dispatch:   CoverageFull,
		Routing:    CoverageFull,
		Gaps: []string{
			"A bare using-imported cross-namespace call or inheritance reference — C#'s dominant idiom — is an accepted, documented gap: only fully-qualified cross-namespace references and same-namespace references resolve, since no global symbol table is built at parse time.",
			"The extractor reads the members under each branch of an `#if`. Two branches that declare one member are alternatives, and a call to that member is ambiguous.",
			"partial class/struct/record/interface fragments share one node keyed by (qualifiedName, namespace) with a deterministic sentinel FilePath/StartLine, rather than a resolve.go-coordinated first-fragment-by-path tie-break (Pitfall 5, scheme-b variant).",
			"TestCorpusBehavior_CSharp now resolves the Phase-1-locked serilog corpus through hermetic internal/corpora resolution and FAILS LOUDLY on absence (02-03, D-10) — the old source-as-specification self-consistency fallback is retired.",
		},
	},
	"python": {
		Extraction: CoverageFull,
		Resolution: CoverageFull,
		Dispatch:   CoverageNone,
		Routing:    CoverageFull,
		Gaps: []string{
			"Only the class body and the receiver of a method declare a field. An attribute that code sets on another object, or through `setattr`, declares no field. Case `python/decorators-and-dynamic-attributes` records what the graph emits.",
			"A class attribute that holds an instance of a descriptor class declares no field. The index finds a descriptor class only in the same file, so an attribute that holds a descriptor from another file is an ordinary field.",
			"pyextract emits no KindInterface nodes — Python has no declared-interface construct, so base-class RefKindEmbeds refs never promote to an implements edge; interface->implementation dispatch traversal does not apply to Python.",
			"A plain unaliased `import foo.bar` populates no Imports entry (Python's own binding semantics bind only the top-level name); only an aliased plain import or a from-import populates Imports.",
			"Wildcard from-imports (`from x import *`) are not resolved.",
			"At module level the last definition of a name wins, as at run time.",
			"TestCorpusBehavior_Python now resolves the Phase-1-locked requests corpus through hermetic internal/corpora resolution and FAILS LOUDLY on absence (02-03, D-10) — the old self-skip source-as-specification fallback is retired.",
		},
	},
	"typescript": {
		Extraction: CoverageFull,
		Resolution: CoverageFull,
		Dispatch:   CoverageFull,
		Routing:    CoverageFull,
		Gaps: []string{
			"A class field with a computed or quoted name declares no field, and an assignment through `this` alone declares no field.",
			gapReceiverTyped,
			gapParameterProperty,
			gapReceiverContainer,
			gapReceiverGeneric,
			gapReceiverNamedImport,
			gapReceiverShadow,
			gapReceiverAccess,
			gapReceiverElementRead,
			gapReceiverLimit,
			gapReceiverSync,
			gapClassCalls,
			"A renamed default import (`import Renamed from './foo'`) is an accepted gap — a default import only resolves when the local binding text coincides with the target's own declared symbol name.",
			"Directory-style imports (`./utils` resolving to `utils/index.ts`) and node_modules/package.json main/exports-map resolution are not implemented — only relative-specifier and tsconfig paths/baseUrl-aliased specifiers resolve.",
			"TestCorpusBehavior_TSJS reads the JavaScript files of the Phase-1-locked hugo corpus through hermetic internal/corpora resolution and FAILS LOUDLY on absence. That corpus holds no cross-file JavaScript call, so TestSemanticTypeScriptCorpusEdges takes cross-file TypeScript evidence from the pinned zustand corpus.",
		},
	},
	"tsx": {
		Extraction: CoverageFull,
		Resolution: CoverageFull,
		Dispatch:   CoverageFull,
		Routing:    CoverageFull,
		Gaps: []string{
			"A class field with a computed or quoted name declares no field, and an assignment through `this` alone declares no field.",
			gapReceiverTyped,
			gapParameterProperty,
			gapReceiverContainer,
			gapReceiverGeneric,
			gapReceiverNamedImport,
			gapReceiverShadow,
			gapReceiverAccess,
			gapReceiverElementRead,
			gapReceiverLimit,
			gapReceiverSync,
			gapClassCalls,
			"A renamed default import (`import Renamed from './foo'`) is an accepted gap — a default import only resolves when the local binding text coincides with the target's own declared symbol name.",
			"Directory-style imports (`./utils` resolving to `utils/index.ts`) and node_modules/package.json main/exports-map resolution are not implemented — only relative-specifier and tsconfig paths/baseUrl-aliased specifiers resolve.",
			"TestCorpusBehavior_TSJS reads the JavaScript files of the Phase-1-locked hugo corpus through hermetic internal/corpora resolution and FAILS LOUDLY on absence. That corpus holds no cross-file JavaScript call, so TestSemanticTypeScriptCorpusEdges takes cross-file TypeScript evidence from the pinned zustand corpus.",
		},
	},
	"javascript": {
		Extraction: CoverageFull,
		Resolution: CoverageFull,
		Dispatch:   CoverageNone,
		Routing:    CoverageFull,
		Gaps: []string{
			"A class field with a computed or quoted name declares no field, and an assignment through `this` alone declares no field.",
			"A method call through a class field or through a variable of another file resolves through the class of its `new` expression. A field or a variable with another initializer records no type, and a parameter has no type.",
			gapReceiverContainer,
			gapReceiverNamedImport,
			gapReceiverShadow,
			gapReceiverAccess,
			gapReceiverElementRead,
			gapReceiverLimit,
			gapReceiverSync,
			gapClassCalls,
			"JavaScript's own grammar has no interface_declaration node and no implements clause — class heritage is extends-only, so RefKindEmbeds refs never resolve to an interface target and never promote to an implements edge for pure-JavaScript files.",
			"A renamed default import (`import Renamed from './foo'`) is an accepted gap — a default import only resolves when the local binding text coincides with the target's own declared symbol name.",
			"Directory-style imports and node_modules/package.json main/exports-map resolution are not implemented — only relative-specifier and tsconfig paths/baseUrl-aliased specifiers resolve.",
			"TestCorpusBehavior_TSJS reads the JavaScript files of the Phase-1-locked hugo corpus through hermetic internal/corpora resolution and FAILS LOUDLY on absence. That corpus holds no cross-file JavaScript call, so the evidence for a cross-file JavaScript call is the fixture case `javascript/module-functions`.",
		},
	},

	// --- Mainstream-6 (LANG-06): full extraction, best-effort resolution,
	// every gap named (D-04/D-11's "documented-partial" tier). ---
	"rust": {
		Extraction: CoverageFull,
		Resolution: CoveragePartial,
		Dispatch:   CoveragePartial,
		Routing:    CoverageNone,
		Gaps: []string{
			"A call or a type of another file resolves through a `use`, `extern crate` or `mod` declaration of the module that holds it, or through a full path such as `crate::util::helper()`. The names of crates and modules come from each `Cargo.toml` and from the place of the file. A name with no import and no path resolves in its own module only, which is the file or an inline `mod` block. A glob import (`use a::*`) gives the names of its module. A name of the own module comes first, then a named import, then the globs. A name that the globs give two declarations for gets no edge.",
			"Some imports give no edge. A glob gives none when it names an enum (`use Color::*`) or a module of another file that re-exports. A path gives none when its first module comes from a glob of another file, or when it goes through a re-export or a private `use` of another file. A `use` path of the 2015 edition gives none when it starts at the crate root, outside a root file. A `use` in a function body gives none, and neither does a crate outside the repository or one that a dependency line renames with `package = \"...\"`.",
			"A module that a `#[path]` attribute, an `include!` or a macro places has the name of its place on disk. In a module file of a binary, a test, a bench or an example with a directory of its own, such as `src/bin/x/util.rs`, a path that starts with `crate` misses or reaches a module of another binary.",
			"The manifest scan does not read `[lib]` or a target as an inline table, the keys that turn off target discovery (such as `autobins`), or a `Cargo.toml` above the index root. After an edit of a `Cargo.toml` with no edit of a Rust file, `codegraph index --force` is needed to read the new names.",
			"A path to a name that two files of one module path declare can reach either one, such as `run` in `src/lib.rs` and `src/main.rs`, or in two packages with one library name. A `use` path of the 2015 edition, or a crate outside the repository, reaches a crate of the repository that has its name. This holds too when one file re-exports the name and the other declares it. After a glob import in a function body, a name that the glob gives can reach a declaration or an import of the file with that name, and a module name that a glob gives can reach a crate of the repository with that name. When a module or type and a function of two other files are imported with one local name, only the first import counts. A glob also takes the private imports of another module in the same file, which Rust refuses. When one glob gives a function and another gives a type of that name, a call to the name gets no edge.",
			"A path with type arguments (`Vec::<u8>::new()`) or angle brackets (`<T as Trait>::f()`) does not resolve. An `impl` block in another file than its type gives methods with no owner. The fields of a struct of another file have no type, and neither has a field of the result of a call (`p.line` after `let p = Page::new()`), a name that a function declares twice with different types, or the result of a function whose return type is imported, or has a lifetime, or has a path that does not start with `crate`, `self` or `super`. A local that shadows an import hides it in the whole function.",
			"The calls in the arguments of a macro invocation are read when the arguments are in parentheses or brackets and parse as Rust, up to eight invocations deep. A macro at the top level of a file or of an inline `mod` block has the file as the caller of its calls. These arguments give no edge: arguments in braces, arguments that are no Rust expression (such as `json!({ \"a\": f() })` and the `%id` of `tracing`), and the arguments of `cfg`, `stringify`, `quote`, `quote_spanned`, `parse_quote`, `parse_quote_spanned`, `matches`, `assert_matches`, `debug_assert_matches`, `asm`, `global_asm` and `naked_asm`, also the first argument of `matches`, which is an expression. A macro in a `const` or `static` initializer gives none either, and neither does an invocation at the last byte of a file of exactly 4 MiB. A path that only a macro can write (`$crate::name`) and a name that a macro builds from parts give no edge. Any other macro that takes `name(args)` as something that is no call gives a wrong edge. These limits hold inside macro arguments as outside them. An import that gives no edge gives none here. A name of a pattern that is no single name, such as `|(i, item)|` or `|&item|`, has no type, so a method call on it gives no edge. When a local around it has the same name and a type, the call resolves with that type, also for `|mut line|` with no written type. A name that is declared again with another type or with none gives no edge. When the first declaration has no known type, as in `for (i, l) in rows()`, a call before the second one resolves with the type of the second. A name that a pattern binds and that is also a function of the file reaches that function. A method call on a receiver of unknown type, such as `items[0].run()`, and one on the result of a function that returns `Self` give no edge.",
			"A declaration in an inline `mod` block has a node, up to 64 nested blocks. Of the copies of a module that `#[cfg]` selects, a call reaches one. A name behind more than 64 `use` declarations in a row gets no edge, and neither does a path of more than 128 names or a name inside more than 128 `use` lists. `rustextract/scope.go` also limits the memory for the paths and the globs of one file. Past these limits, a name gets no edge, and a module gets no nodes. An item in a function body has no node. Macro-generated items are invisible. The callees generic_function and macro_invocation stay unresolved; trait default-method inheritance is not resolved (no conformance-retry pass for Rust).",
			"No framework route detector exists for Rust — LANG-07 covers only the five priority frameworks (Gin/Spring/ASP.NET/Django-Flask-FastAPI/Express-NestJS).",
		},
	},
	"ruby": {
		Extraction: CoverageFull,
		Resolution: CoveragePartial,
		Dispatch:   CoverageNone,
		Routing:    CoverageNone,
		Gaps: []string{
			"Ruby's moduleKey is per-file (like Python's), so there is no same-module (directory-shared) resolution tier; require binds no local alias, and require_relative populates Imports but only helps when the required file's basename happens to textually match the referenced constant.",
			"A bare, no-parens, no-argument method call (`helper`) is grammatically ambiguous with a local-variable reference in tree-sitter-ruby's own grammar — a verified real grammar limitation, not an oversight (`helper()`, with parens, extracts correctly).",
			"`include`/`extend`/`prepend` mixins are not extracted as edges; dynamic method definition (`define_method`, `method_missing`) is invisible; Ruby has no declared-interface construct in this extractor, so dispatch synthesis never fires.",
			"No framework route detector exists for Ruby (e.g. Rails) — LANG-07 covers only the five priority frameworks.",
		},
	},
	"php": {
		Extraction: CoverageFull,
		Resolution: CoveragePartial,
		Dispatch:   CoveragePartial,
		Routing:    CoverageNone,
		Gaps: []string{
			"Cross-module resolution works only when a use-imported simple name's target moduleKey matches exactly; a fully-qualified inline reference (`extends \\App\\Base`) is recorded by simple name only, not as an alternate lookup key.",
			"Trait inclusion (`use TraitName;` inside a class body) is not extracted as an edge; `object_creation_expression` (`new Widget()`) is not tracked as a calls edge; magic methods (`__call`, `__get`) are invisible.",
			"A namespace-less file falls back to a less-precise composer.json PSR-4/path-derived moduleKey.",
			"No framework route detector exists for PHP (e.g. Laravel/Symfony) — LANG-07 covers only the five priority frameworks.",
		},
	},
	"c": {
		Extraction: CoverageFull,
		Resolution: CoveragePartial,
		Dispatch:   CoverageNone,
		Routing:    CoverageNone,
		Gaps: []string{
			"A quoted `#include` links the file to the header beside it, or else to that path from the repository root. An angle-bracket include and the include directories of build files link nothing. A bare call resolves in its own file, then in the included files, one include depth at a time. A call through a prototype goes to the one definition in another file with the same name and parameter types. A `static` function stays internal to its file. Macros, calls through function pointers, implicit declarations, and structs or globals across headers stay unresolved. A top-level qualifier of a parameter stays in the match key, so `int f(int);` does not match `int f(const int x)`.",
			"A prototype whose definition is in the same file gets no node. Two definitions under the branches of one `#if` are alternatives, and a call to them is ambiguous.",
			"Anonymous structs, preprocessor-macro-generated symbols, and multi-declarator declaration lines (only the first declarator is considered) are not extracted.",
			"C has no interface/dispatch construct — not applicable to a procedural language; no implements synthesis is attempted.",
			"No framework route detector exists for C — LANG-07 covers only the five priority frameworks.",
			"`.h` files default to the C grammar (a documented default disposition for the C/C++ header-extension ambiguity) — a C++-only header using C++-specific syntax will misparse under the C grammar unless renamed .hpp/.hh.",
		},
	},
	"cpp": {
		Extraction: CoverageFull,
		Resolution: CoveragePartial,
		Dispatch:   CoverageNone,
		Routing:    CoverageNone,
		Gaps: []string{
			"Includes and calls across files follow the C rules, and the prototype match also ignores default arguments. The index reads every `.h` header as C. An out-of-line method whose qualifying type lives in a different file resolves through a cross-file RefKindContains reference. Namespace-qualified names do not disambiguate, because the index flattens namespace bodies. So a prototype can match a definition with the same name in another namespace.",
			"Template declarations/instantiations, pure-virtual/bodyless method prototypes, operator overloads, and qualified-identifier base classes (`class A : ns::Base`) are not extracted/resolved.",
			"cextract never emits KindInterface for C++ (no interface/pure-virtual distinction) — base_class_clause embeds edges never promote to an implements edge.",
			"No framework route detector exists for C++ — LANG-07 covers only the five priority frameworks.",
			"`.h` files default to the C grammar (a documented default disposition for the C/C++ header-extension ambiguity); C++ claims only unambiguous extensions (.cpp/.cc/.cxx/.hpp/.hh).",
		},
	},
	"swift": {
		Extraction: CoverageFull,
		Resolution: CoveragePartial,
		Dispatch:   CoveragePartial,
		Routing:    CoverageNone,
		Gaps: []string{
			"No module-scoped symbol index exists at this tier — the SPM Sources/<Target>/... ModuleKey is a discovery-time placeholder only; import never populates Imports, so only same-file resolution succeeds.",
			"Extension member extraction/merge is not implemented (an extension's own member declarations are recognized but never walked); protocol-witness resolution, enum cases/associated values, property declarations, and generic constraints are not extracted.",
			"self-qualified calls are not specially recognized — routed through the generic local-alias path like any other lowercase receiver.",
			"swift is a `[SUS]`-tier community grammar (alex-pinkus/tree-sitter-swift), pinned by exact commit only after a blocking human-verify supply-chain checkpoint (05-08); its function_declaration binds its own \"name\" field twice (once to the real identifier, once to the return-type node) — a verified grammar rough edge this extractor relies on tree-sitter's first-bound-value behavior to work around.",
			"No framework route detector exists for Swift (e.g. Vapor) — LANG-07 covers only the five priority frameworks.",
		},
	},
	"kotlin": {
		Extraction: CoverageFull,
		Resolution: CoveragePartial,
		Dispatch:   CoveragePartial,
		Routing:    CoverageNone,
		Gaps: []string{
			"Cross-module resolution works only when an import-qualified simple name's target package computes a matching key; there is no fully-qualified-inline-reference alternate lookup.",
			"Extension functions, companion objects, and `object` singleton declarations are not extracted; data-class auto-generated members and property declarations are not extracted.",
			"this-qualified calls are not specially recognized — routed through the generic local-alias path like any other lowercase receiver.",
			"kotlin is a `[SUS]`-tier community grammar (tree-sitter-grammars/tree-sitter-kotlin@v1.1.0), pinned by exact semver only after a blocking human-verify supply-chain checkpoint (05-08), replacing an originally-approved fwcd fork that failed to build.",
			"No framework route detector exists for Kotlin (e.g. Ktor, or Spring Boot written in Kotlin — the Spring detector's opt-in Signature is gated on the \"java\" LanguageSpec only) — LANG-07 covers only the five priority frameworks.",
		},
	},
}

// Lookup returns the CapabilityEntry registered for id, if any.
func Lookup(id string) (CapabilityEntry, bool) {
	e, ok := matrix[id]
	return e, ok
}

// All returns a defensive copy of the full capability descriptor, keyed by
// language ID — callers may range over it freely without risk of mutating
// the package-level matrix.
func All() map[string]CapabilityEntry {
	out := make(map[string]CapabilityEntry, len(matrix))
	for id, e := range matrix {
		gaps := make([]string, len(e.Gaps))
		copy(gaps, e.Gaps)
		e.Gaps = gaps
		out[id] = e
	}
	return out
}
