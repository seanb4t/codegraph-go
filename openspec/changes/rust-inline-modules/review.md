---
verdict: changes-requested
phase: implementation
reviewed_at: 2026-12-28T23:45:03+00:00
head: 19f263428b81ac657baa15718b6d47ee731a928f
round: 3
next_id: 23
lenses:
  spec-lint: not-applicable
  plan-approach: not-applicable
  plan-fit: not-applicable
  plan-edges: not-applicable
  verify: ok
  second-opinion: not-applicable
---
# Review

## Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|
| R-17 | verify | blocker | in-change | The test that the functions of two inline modules share no overload set passes also when the set is grouped by file and name alone. Both `make` functions have the signature key `()`, and overloadGroup refuses a group with a repeated key in Rust. So the module in setName and setID can go away and no test fails. No other test has two functions of one name and different parameters in two modules of one file. | internal/indexer/rustmodules_test.go:236 — "mod first { fn make() {} fn go() { make(); } }" | Add a case where the two functions differ in their parameters, such as `mod first { fn make() {} fn go() { make(); } }` and `mod second { fn make(n: u8) {} fn go() { make(1); } }`. Expect no overload_set node and one call edge from each `go` to the `make` of its module. Check that it fails when setName returns n.Name for a function. |  |  | false-test |
| R-20 | verify | blocker | in-change | the requirement 'A name that glob imports give for two declarations gets no edge' is PARTIAL: The code holds for the whole requirement. The gap is a test: the scenario `Two conditional copies of one function` says that the edge goes to the first `helper`, and its only test compares the label `src/util.rs:helper`, which both copies have. If `lastDefinition` in resolver.go took the last copy for Rust, the edge would go to the second copy. That case would still pass, and so would TestPickKeepsModulesApart, which calls Pick alone. No other Rust test tells two equal copies apart. A check of the start line of the target closes the gap (ver-1). | review > requirement — "A name that glob imports give for two declarations gets no edge" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-21 | verify | blocker | in-change | the requirement 'Overloads of one name have a set node' is PARTIAL: The code does all that the requirement states. No test proves `Functions of two modules of one Rust file SHALL NOT share a set`: the only test uses two functions with the same signature key, and overloadGroup makes no set for these in Rust, with or without the module in the group (ver-1). A case with different parameters in the two modules closes this. | review > requirement — "Overloads of one name have a set node" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-22 | verify | blocker | in-change | the requirement 'Node names the module of a definition' is PARTIAL: The code does all that the requirement states: nodeFacts and writeModule put the module line directly after the location, the list of the other definitions uses KindLabel, and resolveNodeForDetail takes the definition outside every inline module first. The gap is one test. For the scenario `One file with a name inside and outside a module`, TestNodeFileOutsideModules only checks that the output contains the location of the outer definition, so it also passes when `node make --file src/lib.rs` prints both definitions. See ver-1. | review > requirement — "Node names the module of a definition" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-18 | verify | should-fix | in-change | The case for two conditional copies checks only that `run` has one edge to a `helper` of src/util.rs. The scenario says the first `helper`. Both copies have the label `src/util.rs:helper`, so the case passes when the edge goes to the second copy. | internal/indexer/rustmodules_test.go:419 — "}), map[string][]string{run: {helper}}}," | Give this scenario a check of the target node: index the tree, find the target of the one call edge of `run`, and require its StartLine to be 2, the line of the first copy. |  |  | false-test |
| R-19 | verify | should-fix | in-change | TestNodeFileOutsideModules checks only that the output of `node <name> --file` contains the location of the outer definition. The scenario says that the output is that definition. If buildNodeDetail loses its exact-file path, the command prints both definitions under a `2 definitions named` heading, and the text still holds the wanted location line, so the test passes. No other test of `node` gives a file that holds two definitions of the name. | internal/cli/kindlabel_test.go:115 — "err != nil \|\| !strings.Contains(out, want)" | In TestNodeFileOutsideModules, require that the output is the one definition: compare the start of the output with `**f<i>** (function)`, a blank line and the location line, or also fail when it holds `definitions named` or `**Module:**`. |  |  | false-test |

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | 040c77bf61dc2e6f49f43744f16083616eeebb56 | fa1bff13c116c75da13bb13f3cd309c7bd92936251a9f238b1df833450263476 | ef9a61ef58dd | changes-requested | 16 | 0 | 0 | 0 |  |
| 2 | plan | check | 8e142010c68c00341dcaa52bdb8b41d264f038ba | 87d15bee0b1823b6c7ac7a48ac887a3c182e97dd2f045ce555b709715bee5047 | fca375d6c63f | approve | 0 | 0 | 0 | 0 |  |
| 3 | implementation | pass | 19f263428b81ac657baa15718b6d47ee731a928f | 132e8887ee33dd74babff39e0a1f319d701e78af4e4fb99957544c92a69aa1d8 | f6552d1b623f | changes-requested | 6 | 0 | 0 | 16 |  |

## Judge

judge: 6 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| A declaration in an inline Rust module has a node | MET | internal/indexer/mainstream/rustextract/rustextract.go:143 — "func (ex *extractor) inEachScope(collect func(module *tree_sitter.Node)) {"; internal/indexer/mainstream/rustextract/scope.go:219 — "if decl.Kind() != "mod_item" \|\| body == nil \|\| depth == maxModuleDepth \|\|"; internal/indexer/rustmodules_test.go:76 — "if diff := gocmp.Diff(tc.want, ownedNodes(indexTree(t, inOneFile(tc.src)))); diff != "" {"; internal/indexer/mainstream/rustextract/scope_test.go:44 — "if !slices.Equal(got, want) {"; internal/cli/kindlabel_test.go:79 — "if got, want := run(t, "search", "tests"), "tests/t.rs (file) tests/t.rs:1\\n"; got != want {" |  | 3 |
| A node holds the module that its file declares around it | MET | internal/indexer/mainstream/rustextract/rustextract.go:439 — "Module:        ex.scope.path,"; internal/indexer/mainstream/rustextract/scope.go:225 — "node: body, parent: s, path: joinRustPath(s.path, module),"; internal/indexer/rustmodules_test.go:69 — "{"function", "raw", "try", file},"; internal/indexer/rustmodules_test.go:141 — "map[string][]string{run: {"src/lib.rs:try::raw"}}}," |  | 3 |
| A Rust path reaches a declaration in an inline module | MET | internal/indexer/mainstream/rustextract/scope.go:511 — "return place{kind: modulePlace, scope: s.children[name]}"; internal/indexer/symbols/candidate.go:67 — "return fileKey + "::" + n.GetModule()"; internal/indexer/resolve/resolver.go:625 — "if own, ok := strings.CutPrefix(mod, goextract.OwnModule); ok && aliasIsPath(r.Language) {"; internal/indexer/rustmodules_test.go:125 — "map[string][]string{run: {"src/lib.rs:a::b::f"}, "src/lib.rs:full": {"src/lib.rs:a::b::f"}}},"; internal/indexer/rustmodules_test.go:163 — "map[string][]string{"src/lib.rs:inner::Sq": {"src/lib.rs:Area"}}}," |  | 3 |
| Code in an inline Rust module reads names in that module | MET | internal/indexer/mainstream/rustextract/scope.go:806 — "func (ex *extractor) noCrate(p place) place {"; internal/indexer/resolve/resolver.go:199 — "module = symbols.ModuleKeyOf(rs.view.ModuleOf(n.FilePath), n)"; internal/indexer/rustmodules_test.go:189 — "map[string][]string{b: {"src/lib.rs:inner::T.go"}, "src/lib.rs:inner::c": {"src/lib.rs:T.go"}}},"; internal/indexer/rustmodules_test.go:195 — "map[string][]string{b: {"src/lib.rs:inner::T.go", "src/lib.rs:inner::make"}}}," |  | 3 |
| A glob import gives the names of its module | MET | internal/indexer/mainstream/rustextract/scope.go:698 — "func (s *scope) readGlobs(name string, ns namespace, ownOnly bool) (own []place, modules []string, ok bool) {"; internal/indexer/resolve/globs.go:52 — "return p.Public && !c.Node.IsExported"; internal/indexer/rustmodules_test.go:304 — "}), map[string][]string{run: {"src/util.rs:open"}}},"; internal/indexer/rustmodules_test.go:312 — "map[string][]string{"src/lib.rs:a::fa": {"src/lib.rs:b::fb"}, "src/lib.rs:b::fb": {"src/lib.rs:a::fa"}}}," |  | 3 |
| A declaration and a named import come before a glob name | MET | internal/indexer/mainstream/rustextract/scope.go:411 — "if first.kind == noPlace {"; internal/indexer/mainstream/rustextract/scope.go:302 — "func (s *scope) declareForeign(body *tree_sitter.Node, src []byte) {"; internal/indexer/mainstream/rustextract/rustextract.go:559 — "if !ex.body.hasValue(name) \|\| ex.scope.values[name] {"; internal/indexer/rustmodules_test.go:355 — "}), map[string][]string{run: {other}}},"; internal/indexer/rustmodules_test.go:408 — "}), map[string][]string{"src/lib.rs:ok": {"src/regs.rs:R.go"}}}," |  | 3 |
| A name that glob imports give for two declarations gets no edge | PARTIAL | internal/indexer/resolve/globs.go:57 — "switch id := symbols.Pick(cands); found {"; internal/indexer/resolve/resolver.go:1228 — "return callOutcome{target: symbols.Pick(remaining)}"; internal/indexer/rustmodules_test.go:368 — "}), map[string][]string{run: {"src/other.rs:one"}}},"; internal/indexer/rustmodules_test.go:419 — "}), map[string][]string{run: {helper}}}," | The code holds for the whole requirement. The gap is a test: the scenario `Two conditional copies of one function` says that the edge goes to the first `helper`, and its only test compares the label `src/util.rs:helper`, which both copies have. If `lastDefinition` in resolver.go took the last copy for Rust, the edge would go to the second copy. That case would still pass, and so would TestPickKeepsModulesApart, which calls Pick alone. No other Rust test tells two equal copies apart. A check of the start line of the target closes the gap (ver-1). | 3 |
| A call in a macro at the top level of an inline module has the file as its caller | MET | internal/indexer/mainstream/rustextract/rustextract.go:96 — "ex.inEachScope(ex.collectRootMacros)"; internal/indexer/mainstream/rustextract/macroargs.go:138 — "ex.readMacro(ex.fileID, item)"; internal/indexer/rustmodules_test.go:257 — "map[string][]string{"src/lib.rs:src/lib.rs": {"src/lib.rs:inner::f"}}},"; internal/indexer/rustmodules_test.go:259 — "map[string][]string{"src/lib.rs:plain": {"src/lib.rs:f"}}}," |  | 3 |
| A sync resolves inline modules and glob names as a full index does | MET | internal/indexer/sync.go:1332 — "if n.Language == "rust" && symbols.BareNameCandidate(n.Kind) && n.Kind != goextract.KindMethod {"; internal/indexer/sync.go:1369 — "if exposed \|\| r.Language == "rust" && stored.IsExported != en.Node.IsExported {"; internal/indexer/resolve/globs.go:29 — "waits = append(waits, &schema.UnresolvedName{ModuleKey: module, Name: item})"; internal/indexer/rustmodules_sync_test.go:33 — "one of two glob declarations goes away"; internal/indexer/rustmodules_sync_test.go:171 — "if !bytes.Equal(storetest.ExportNormalized(t, storeDir, true), fresh[to]) {"; internal/indexer/sync_cinclude_test.go:51 — "requireSyncEqualsRun(t, root, storeDir)" |  | 3 |
| A node id depends only on the declaration (D-02) | MET | internal/indexer/mainstream/rustextract/rustextract.go:409 — "id := ex.alloc.Declare(goextract.KindFunction, nodeid.ScopedName(ex.scope.path, name), ex.sigKey(decl), decl.StartByte()"; internal/indexer/nodeid/allocator.go:55 — "if module == "" {"; internal/indexer/rustmodules_test.go:97 — "if after[key] != id {"; internal/indexer/rustmodules_test.go:114 — "two modules change places"; internal/indexer/resolution_test.go:439 — "if after.Id != before.Id {"; internal/indexer/nodeid/allocator_test.go:96 — "if again[s] != ids[s] {"; internal/indexer/determinism_test.go:66 — "if !bytes.Equal(first, second) {" |  | 3 |
| Overloads of one name have a set node | PARTIAL | internal/indexer/symbols/hierarchy.go:249 — "return nodeid.ScopedName(n.Module, n.Name)"; internal/indexer/symbols/hierarchy.go:162 — "if keys[c.Key] && !duplicatesAreAlternatives(c.Node.Language) {"; internal/indexer/rustmodules_test.go:245 — "if n.Kind == goextract.KindOverloadSet {"; internal/indexer/resolution_test.go:118 — "case len(members) >= 2 && (direct != 0 \|\| viaSet != len(members) \|\| set == nil):" | The code does all that the requirement states. No test proves `Functions of two modules of one Rust file SHALL NOT share a set`: the only test uses two functions with the same signature key, and overloadGroup makes no set for these in Rust, with or without the module in the group (ver-1). A case with different parameters in the two modules closes this. | 3 |
| A Rust import that the indexer does not follow gives no edge | MET | internal/indexer/mainstream/rustextract/scope.go:606 — "if inUse \|\| len(rest) > 0 {"; internal/indexer/mainstream/rustextract/scope.go:491 — "if count > maxPathNames \|\| !s.fits(size) {"; internal/indexer/mainstream/rustextract/rustextract.go:602 — "if len(names) == 0 \|\| ex.body.hasItem(names[0]) {"; internal/indexer/resolve/resolver.go:982 — "if len(cands) == 0 {"; internal/indexer/rustimports_test.go:398 — "a path through a re-export"; internal/indexer/rustmodules_test.go:443 — "a module that a glob of another file gives"; internal/indexer/mainstream/rustextract/names_test.go:206 — "mod b { } fn f() { b::target(); }"; internal/indexer/mainstream/rustextract/scope_test.go:294 — "a path of many names" |  | 3 |
| A bare Rust name resolves in its file and through its imports only | MET | internal/indexer/mainstream/rustextract/scope.go:811 — "case p.unknown():"; internal/indexer/resolve/resolver.go:521 — "if !want(en.Node.Kind) \|\| en.Node.Module != "" {"; internal/indexer/resolve/resolver.go:1120 — "return waitOn(r.ImportPath, ref.Name)"; internal/indexer/rustmodules_test.go:214 — "a function around an inline module"; internal/indexer/rustmodules_test.go:204 — "a library root and a binary root of one package" |  | 3 |
| A row names the module of its declaration | MET | internal/query/render_results.go:108 — "return kind + " in " + module"; internal/cli/search.go:41 — "query.KindLabel(l.Kind, l.Module), l.FilePath, l.StartLine)"; internal/query/render_results.go:83 — "KindLabel(l.Kind, l.Module), l.FilePath, l.StartLine)"; internal/query/search.go:23 — "Module string `json:"module,omitempty"`"; internal/query/traverse.go:495 — "Module:    n.Module,"; internal/cli/kindlabel_test.go:51 — "if got := run(t, args...); got != tc.plain {"; internal/cli/kindlabel_test.go:58 — "if got := run(t, append(args, "--json")...); got != tc.json {"; internal/cli/kindlabel_test.go:88 — "deep (function in inner) tests/t.rs:1"; internal/mcp/modules_test.go:22 — "\| `backslash` \| function in tests \| `src/lib.rs:2` \|" |  | 3 |
| Node names the module of a definition | PARTIAL | internal/query/render_markdown.go:139 — "lines = append(lines, "**Module:** "+d.Node.Module)"; internal/query/render_markdown.go:321 — "KindLabel(n.Kind, n.Module), n.FilePath, n.StartLine)"; internal/cli/present/node.go:89 — "if n.Module != "" {"; internal/query/node.go:357 — "if (a.Module == "") != (b.Module == "") {"; internal/query/render_module_test.go:28 — "if got := RenderNode(&DefinitionDetail{Node: def(1, module)}); got != want {"; internal/query/render_module_test.go:53 — "if got := render(t, def(1, ""), def(2, "a")); got != want {"; internal/cli/kindlabel_test.go:115 — "err != nil \|\| !strings.Contains(out, want)" | The code does all that the requirement states: nodeFacts and writeModule put the module line directly after the location, the list of the other definitions uses KindLabel, and resolveNodeForDetail takes the definition outside every inline module first. The gap is one test. For the scenario `One file with a name inside and outside a module`, TestNodeFileOutsideModules only checks that the output contains the location of the outer definition, so it also passes when `node make --file src/lib.rs` prints both definitions. See ver-1. | 3 |
| The order of the results does not depend on node ids | MET | internal/query/traverse.go:547 — "return a.Module < b.Module"; internal/query/overloads.go:166 — "return a.Module < b.Module"; internal/cli/kindlabel_test.go:139 — "if got.String() != "abcdefgh" {"; internal/query/definitions_test.go:249 — "cmp.Diff([]string{"a.go:1", "b.go:1"}, mainRows)"; internal/query/definitions_test.go:431 — "cmp.Diff([]string{"function", goextract.KindMethod}, kinds)" |  | 3 |
| A name with one definition keeps its output | MET | internal/query/render_results.go:105 — "if module == "" {"; internal/query/overloads.go:119 — "if spansDefinitions(kept, setOfMember) {"; internal/query/search.go:23 — "Module string `json:"module,omitempty"`"; internal/query/definitions_test.go:584 — "cmp.Diff([]string{"filePath", "kind", "name", "startLine"}, row)"; internal/cli/query_cli_test.go:600 — "one != want {"; internal/cli/kindlabel_test.go:58 — "if got := run(t, append(args, "--json")...); got != tc.json {" |  | 3 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| A test function | internal/indexer/rustmodules_test.go: TestRustInlineModuleNodes/a test function; internal/cli/kindlabel_test.go: TestKindLabelRows/search backslash | covered | pass | 3 |
| A method in a nested module | internal/indexer/rustmodules_test.go: TestRustInlineModuleNodes/a method in a nested module | covered | pass | 3 |
| Modules below the limit | internal/indexer/mainstream/rustextract/scope_test.go: TestRustModuleDepth | covered | pass | 3 |
| A module has no node | internal/cli/kindlabel_test.go: TestKindLabelRows/a module is no symbol; internal/indexer/rustmodules_test.go: TestRustInlineModuleNodes | covered | pass | 3 |
| A search for the name of a module | internal/cli/kindlabel_test.go: TestKindLabelRows/a module is no symbol | covered | pass | 3 |
| One function name in two modules | internal/indexer/rustmodules_test.go: TestRustInlineModuleNodes/one function name in two modules | covered | pass | 3 |
| A nested module | internal/indexer/rustmodules_test.go: TestRustInlineModuleNodes/a method in a nested module | covered | pass | 3 |
| A raw module name | internal/indexer/rustmodules_test.go: TestRustInlineModuleNodes/a raw module name and TestRustInlineModulePaths/a raw module name | covered | pass | 3 |
| A call into a module of the file | internal/indexer/rustmodules_test.go: TestRustInlineModulePaths/a call into a module of the file | covered | pass | 3 |
| A path from another file | internal/indexer/rustmodules_test.go: TestRustInlineModulePaths/a path from another file | covered | pass | 3 |
| An import from another file | internal/indexer/rustmodules_test.go: TestRustInlineModulePaths/an import from another file | covered | pass | 3 |
| A trait of the file around the module | internal/indexer/rustmodules_test.go: TestRustInlineModulePaths/a trait of the file around the module | covered | pass | 3 |
| An inline module with the name of a crate | internal/indexer/rustmodules_test.go: TestRustInlineModulePaths/an inline module with the name of a crate | covered | pass | 3 |
| A call in the module | internal/indexer/rustmodules_test.go: TestRustInlineModuleNames/a call in the module | covered | pass | 3 |
| A call to the module around | internal/indexer/rustmodules_test.go: TestRustInlineModuleNames/a call to the module around | covered | pass | 3 |
| An import of the module | internal/indexer/rustmodules_test.go: TestRustInlineModuleNames/an import of the module | covered | pass | 3 |
| Two types with one name | internal/indexer/rustmodules_test.go: TestRustInlineModuleNames/two types with one name | covered | pass | 3 |
| A method call on the result of a function | internal/indexer/rustmodules_test.go: TestRustInlineModuleNames/a method call on the result of a function | covered | pass | 3 |
| A function of the module with the name of a local | internal/indexer/rustmodules_test.go: TestRustInlineModuleNames/a function of the module with the name of a local | covered | pass | 3 |
| An impl block for a type of the module around | internal/indexer/rustmodules_test.go: TestRustInlineModuleNames/an impl block for a type of the module around | covered | pass | 3 |
| A glob of a module file | internal/indexer/rustmodules_test.go: TestRustGlobImports/a glob of a module file | covered | pass | 3 |
| A test module | internal/indexer/rustmodules_test.go: TestRustGlobImports/a test module | covered | pass | 3 |
| A type | internal/indexer/rustmodules_test.go: TestRustGlobImports/a type | covered | pass | 3 |
| An import of the module around | internal/indexer/rustmodules_test.go: TestRustGlobImports/an import of the module around | covered | pass | 3 |
| A private function of another module | internal/indexer/rustmodules_test.go: TestRustGlobImports/a private function of another module | covered | pass | 3 |
| A private function of the module around, in another file | internal/indexer/rustmodules_test.go: TestRustGlobImports/a private function of the module around, in another file | covered | pass | 3 |
| An impl block for a type that a glob gives | internal/indexer/rustmodules_test.go: TestRustGlobImports/an impl block for a type that a glob gives | covered | pass | 3 |
| Two modules that glob each other | internal/indexer/rustmodules_test.go: TestRustGlobImports/two modules that glob each other | covered | pass | 3 |
| A declaration of the file | internal/indexer/rustmodules_test.go: TestRustGlobOrder/a declaration of the file | covered | pass | 3 |
| A named import | internal/indexer/rustmodules_test.go: TestRustGlobOrder/a named import | covered | pass | 3 |
| A function of an extern block | internal/indexer/rustmodules_test.go: TestRustGlobOrder/a function of an extern block | covered | pass | 3 |
| A type parameter | internal/indexer/rustmodules_test.go: TestRustGlobOrder/a type parameter | covered | pass | 3 |
| A named import from outside the repository | internal/indexer/rustmodules_test.go: TestRustGlobOrder/a named import from outside the repository | covered | pass | 3 |
| A local of the function | internal/indexer/rustmodules_test.go: TestRustGlobOrder/a local of the function | covered | pass | 3 |
| Two globs with one name | internal/indexer/rustmodules_test.go: TestRustGlobOrder/two globs with one name | covered | pass | 3 |
| A private declaration does not count | internal/indexer/rustmodules_test.go: TestRustGlobOrder/a private declaration does not count | covered | pass | 3 |
| Two conditional copies of one function | internal/indexer/rustmodules_test.go: TestRustGlobOrder/two conditional copies of one function | partial | pass | 3 |
| One declaration through two globs | internal/indexer/rustmodules_test.go: TestRustGlobOrder/one declaration through two globs | covered | pass | 3 |
| A function of the module | internal/indexer/rustmodules_test.go: TestRustInlineModuleMacros/a function of the module | covered | pass | 3 |
| A function around the module | internal/indexer/rustmodules_test.go: TestRustInlineModuleMacros/a function around the module | covered | pass | 3 |
| A glob name comes later | internal/indexer/rustmodules_sync_test.go: TestRustModuleSyncEquivalence/a glob name comes later | covered | pass | 3 |
| A second glob gives the name | internal/indexer/rustmodules_sync_test.go: TestRustModuleSyncEquivalence/a second glob gives the name | covered | pass | 3 |
| One of two glob declarations goes away | internal/indexer/rustmodules_sync_test.go: TestRustModuleSyncEquivalence/one of two glob declarations goes away | covered | pass | 3 |
| A glob file is deleted | internal/indexer/rustmodules_sync_test.go: TestRustModuleSyncEquivalence/a glob file is deleted | covered | pass | 3 |
| A declaration loses its pub | internal/indexer/rustmodules_sync_test.go: TestRustModuleSyncEquivalence/a declaration loses its pub | covered | pass | 3 |
| A private declaration of the module around goes away | internal/indexer/rustmodules_sync_test.go: TestRustModuleSyncEquivalence/a private declaration of the module around goes away | covered | pass | 3 |
| A method arrives in another module than its type | internal/indexer/rustmodules_sync_test.go: TestRustModuleSyncEquivalence/a method arrives in another module than its type | covered | pass | 3 |
| A second glob gives a trait | internal/indexer/rustmodules_sync_test.go: TestRustModuleSyncEquivalence/a second glob gives a trait | covered | pass | 3 |
| An inline module gets another name | internal/indexer/rustmodules_sync_test.go: TestRustModuleSyncEquivalence/an inline module gets another name | covered | pass | 3 |
| An edit above a declaration | internal/indexer/resolution_test.go: TestDeclarationIdSurvivesEditsAbove | covered | pass | 3 |
| An overload is added above another | internal/indexer/nodeid/allocator_test.go: TestFinalizeKeysBySignature | covered | pass | 3 |
| Two full indexes of one tree | internal/indexer/determinism_test.go: TestDeterministicRebuild | covered | pass | 3 |
| A declaration in an inline module above another | internal/indexer/rustmodules_test.go: TestRustInlineModuleNodes/a declaration in an inline module above another | covered | pass | 3 |
| Two modules change places | internal/indexer/rustmodules_test.go: TestRustInlineModuleNodes/two modules change places | covered | pass | 3 |
| A set under a class | internal/indexer/resolution_test.go: TestOverloadSetExistsOnlyForTwoOrMore | covered | pass | 3 |
| A set across the parts of a partial type | internal/indexer/resolution_test.go: TestOverloadSetExistsOnlyForTwoOrMore/partial type | covered | pass | 3 |
| One declaration has no set | internal/indexer/resolution_test.go: TestOverloadSetExistsOnlyForTwoOrMore | covered | pass | 3 |
| One function name in two inline modules | internal/indexer/rustmodules_test.go: TestRustInlineModuleNames/one function name in two inline modules | partial | pass | 3 |
| A glob import | internal/indexer/rustmodules_test.go: TestRustGlobOrder/a glob import from outside the repository | covered | pass | 3 |
| A path through a re-export | internal/indexer/rustimports_test.go: TestRustImportsNotFollowed/a path through a re-export | covered | pass | 3 |
| A re-export of an inline module of the same file | internal/indexer/rustmodules_test.go: TestRustGlobOrder/a re-export of a module of the file | covered | pass | 3 |
| A path of too many names | internal/indexer/mainstream/rustextract/scope_test.go: TestRustNameLimits/a path of many names | covered | pass | 3 |
| A crate outside the repository | internal/indexer/rustimports_test.go: TestRustImportsNotFollowed/a crate outside the repository | covered | pass | 3 |
| A use declaration in a function body | internal/indexer/rustimports_test.go: TestRustImportsNotFollowed/a use declaration in a function body | covered | pass | 3 |
| A body import with the name of a function of the file | internal/indexer/rustimports_test.go: TestRustImportsNotFollowed/a body import with the name of a function of the file | covered | pass | 3 |
| A body import with the name of a crate | internal/indexer/rustimports_test.go: TestRustImportsNotFollowed/a body import with the name of a crate | covered | pass | 3 |
| An inline module with the name of a crate | internal/indexer/mainstream/rustextract/names_test.go: TestRustReferencePaths/an inline module | partial | pass | 3 |
| A return type from outside the repository | internal/indexer/rustimports_test.go: TestRustImportsNotFollowed/a return type from outside the repository | covered | pass | 3 |
| A module in a function body | internal/indexer/rustmodules_test.go: TestRustInlineModuleNodes/a module in a function body | covered | pass | 3 |
| A module that a glob of another file gives | internal/indexer/rustmodules_test.go: TestRustGlobOrder/a module that a glob of another file gives | covered | pass | 3 |
| A glob of a module that re-exports | internal/indexer/rustmodules_test.go: TestRustGlobOrder/a glob of a module that re-exports | covered | pass | 3 |
| A library root and a binary root of one package | internal/indexer/rustmodules_test.go: TestRustInlineModuleNames/a library root and a binary root of one package | covered | pass | 3 |
| A type of the file and a derive macro with its name | internal/indexer/rustmodules_test.go: TestRustInlineModuleNames/a type of the file and a derive macro with its name | covered | pass | 3 |
| The same call with an import | internal/indexer/rustmodules_test.go: TestRustInlineModuleNames/the same call with an import | covered | pass | 3 |
| A function around an inline module | internal/indexer/rustmodules_test.go: TestRustInlineModuleNames/a function around an inline module | covered | pass | 3 |
| A caller in a module | internal/cli/kindlabel_test.go: TestKindLabelRows/callers escape | covered | pass | 3 |
| Two functions with one name | internal/cli/kindlabel_test.go: TestKindLabelRows/search backslash | covered | pass | 3 |
| The JSON output | internal/cli/kindlabel_test.go: TestKindLabelRows/callers escape | covered | pass | 3 |
| The full JSON output of search | internal/cli/kindlabel_test.go: TestKindLabelRows/search --full | covered | pass | 3 |
| A table of an MCP tool | internal/mcp/modules_test.go: TestToolTablesNameTheModule | covered | pass | 3 |
| A repository with no module | internal/cli/plain_golden_test.go: callers | covered | pass | 3 |
| A definition in a module | internal/query/render_module_test.go: TestRenderNodeModule/one definition | covered | pass | 3 |
| Two definitions of one name | internal/query/render_module_test.go: TestRenderNodeModule/two definitions | covered | pass | 3 |
| One file with a name inside and outside a module | internal/cli/kindlabel_test.go: TestNodeFileOutsideModules | partial | pass | 3 |
| One caller of two definitions | internal/query/definitions_test.go: TestOneCallerOfTwoDefinitionsIsOrderedByDefinition | covered | pass | 3 |
| Tied results of one definition | internal/query/definitions_test.go: TestTiedResultsOfOneDefinition | covered | pass | 3 |
| Tied results of two modules | internal/cli/kindlabel_test.go: TestRowsInModuleOrder | covered | pass | 3 |
| One definition in JSON | internal/query/definitions_test.go: TestJSONOfANameWithOneDefinitionHasNoNewKeys | covered | pass | 3 |
| One definition in text | internal/cli/query_cli_test.go: TestCallersTextListsTheDefinitions | covered | pass | 3 |
| One definition and a caller in a module | internal/cli/kindlabel_test.go: TestKindLabelRows/callers escape | covered | pass | 3 |

### Not run

None.

## Verification runs

- exit 0: `mise exec -- go test -count=1 -run TestPickKeepsModulesApart ./internal/indexer/symbols/` (round 3)
- exit 0: `mise exec -- go test -count=1 ./internal/indexer/symbols/ ./internal/indexer/resolve/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "Overload|Sync" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModuleNodes|TestEveryDeclarationHasOneNode|TestLinkUnitsMatchGolden" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run TestRustNames ./internal/indexer/mainstream/rustextract/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRust" ./internal/indexer/ ./internal/indexer/mainstream/rustextract/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run TestRustInlineModuleNames ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run TestRustInlineModuleMacros ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustModuleDepth|TestRustPathNames|TestRustImportHops|TestRustPathText|TestRustNameLimits" ./internal/indexer/mainstream/rustextract/` (round 3)
- exit 0: `env FUZZ_PKG=./internal/indexer/mainstream/rustextract FUZZ_TARGET=FuzzRustModules FUZZ_TIME=30s mise exec -- task test:fuzz` (round 3)
- exit 0: `mise exec -- go test -count=1 -run TestRustGlobImports ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustGlobOrder|TestRustImportsNotFollowed" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run TestRustModuleSyncEquivalence ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run TestRustGlobSyncSteps ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run TestSyncEqualsFreshIndex ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run TestKindLabelRows ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run TestToolTablesNameTheModule ./internal/mcp/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRenderNode" ./internal/query/ ./internal/cli/...` (round 3)
- exit 0: `mise exec -- go test -count=1 ./internal/mcp/ ./test/wireoracle/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run TestMatrix ./internal/indexer/capability/` (round 3)
- exit 0: `mise exec -- task test:golden` (round 3)
- exit 0: `mise exec -- task indexer:revision:drift` (round 3)
- exit 0: `git status --short .changes/unreleased` (round 3)
- exit 0: `mise exec -- task corpora:drift` (round 3)
- exit 0: `test "$(gh run list --workflow ci.yml --commit "$(git rev-parse HEAD)" --status success --json databaseId --jq length)" -ge 1` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModuleNodes/a test function$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestKindLabelRows/search backslash$" ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModuleNodes/a method in a nested module$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustModuleDepth$" ./internal/indexer/mainstream/rustextract/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestKindLabelRows/a module is no symbol$" ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModuleNodes$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModuleNodes/one function name in two modules$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModuleNodes/a raw module name$" ./internal/indexer/  # TestRustInlineModuleNodes/a raw module name and TestRustInlineModulePaths/a raw module name` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModulePaths/a raw module name$" ./internal/indexer/  # TestRustInlineModuleNodes/a raw module name and TestRustInlineModulePaths/a raw module name` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModulePaths/a call into a module of the file$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModulePaths/a path from another file$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModulePaths/an import from another file$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModulePaths/a trait of the file around the module$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModulePaths/an inline module with the name of a crate$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModuleNames/a call in the module$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModuleNames/a call to the module around$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModuleNames/an import of the module$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModuleNames/two types with one name$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModuleNames/a method call on the result of a function$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModuleNames/a function of the module with the name of a local$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModuleNames/an impl block for a type of the module around$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustGlobImports/a glob of a module file$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustGlobImports/a test module$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustGlobImports/a type$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustGlobImports/an import of the module around$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustGlobImports/a private function of another module$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustGlobImports/a private function of the module around, in another file$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustGlobImports/an impl block for a type that a glob gives$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustGlobImports/two modules that glob each other$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustGlobOrder/a declaration of the file$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustGlobOrder/a named import$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustGlobOrder/a function of an extern block$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustGlobOrder/a type parameter$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustGlobOrder/a named import from outside the repository$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustGlobOrder/a local of the function$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustGlobOrder/two globs with one name$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustGlobOrder/a private declaration does not count$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustGlobOrder/two conditional copies of one function$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustGlobOrder/one declaration through two globs$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModuleMacros/a function of the module$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModuleMacros/a function around the module$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustModuleSyncEquivalence/a glob name comes later$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustModuleSyncEquivalence/a second glob gives the name$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustModuleSyncEquivalence/one of two glob declarations goes away$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustModuleSyncEquivalence/a glob file is deleted$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustModuleSyncEquivalence/a declaration loses its pub$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustModuleSyncEquivalence/a private declaration of the module around goes away$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustModuleSyncEquivalence/a method arrives in another module than its type$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustModuleSyncEquivalence/a second glob gives a trait$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustModuleSyncEquivalence/an inline module gets another name$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestDeclarationIdSurvivesEditsAbove$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestFinalizeKeysBySignature$" ./internal/indexer/nodeid/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestDeterministicRebuild$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModuleNodes/a declaration in an inline module above another$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModuleNodes/two modules change places$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestOverloadSetExistsOnlyForTwoOrMore$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestOverloadSetExistsOnlyForTwoOrMore/partial type$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModuleNames/one function name in two inline modules$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustGlobOrder/a glob import from outside the repository$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustImportsNotFollowed/a path through a re-export$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustGlobOrder/a re-export of a module of the file$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustNameLimits/a path of many names$" ./internal/indexer/mainstream/rustextract/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustImportsNotFollowed/a crate outside the repository$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustImportsNotFollowed/a use declaration in a function body$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustImportsNotFollowed/a body import with the name of a function of the file$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustImportsNotFollowed/a body import with the name of a crate$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustReferencePaths/an inline module$" ./internal/indexer/mainstream/rustextract/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustImportsNotFollowed/a return type from outside the repository$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModuleNodes/a module in a function body$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustGlobOrder/a module that a glob of another file gives$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustGlobOrder/a glob of a module that re-exports$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModuleNames/a library root and a binary root of one package$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModuleNames/a type of the file and a derive macro with its name$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModuleNames/the same call with an import$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRustInlineModuleNames/a function around an inline module$" ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestKindLabelRows/callers escape$" ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestKindLabelRows/search --full$" ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestToolTablesNameTheModule$" ./internal/mcp/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestPlainGolden/callers$" ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRenderNodeModule/one definition$" ./internal/query/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRenderNodeModule/two definitions$" ./internal/query/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestNodeFileOutsideModules$" ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestOneCallerOfTwoDefinitionsIsOrderedByDefinition$" ./internal/query/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestTiedResultsOfOneDefinition$" ./internal/query/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestRowsInModuleOrder$" ./internal/cli/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestJSONOfANameWithOneDefinitionHasNoNewKeys$" ./internal/query/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run "TestCallersTextListsTheDefinitions$" ./internal/cli/` (round 3)

## Dropped

None.

## Lens notes

- verify: The read checks of tasks.md hold: .github/workflows/fuzz.yml, internal/mcp/resources/callers.md, .claude/skills/codegraph/SKILL.md and docs/LANGUAGE-CAPABILITY-MATRIX.md, which names each limit of the section Not covered.
- verify: unlisted-edge: a union, a type alias and a default method of a trait in an inline module get no node. They get none at the top level of a file either, so the requirement is read as the same rule for both places.
- verify: Task 3.2 asks each case that expects no edge to expect an edge from another function too. The case `a function of an extern block` of TestRustGlobOrder expects no edge at all. It still fails when the names of extern blocks are not read, so it is no false test.
- verify: Task 4.1 and design D7 say that the scenario `A method arrives in another module than its type` fails without the fourth sync rule. By a read of the code, methodDependents in internal/indexer/sync_methods.go also wakes the caller there: the type gains the method `go`, and the caller waits on `go` in the module of the type. The test still fails when no code wakes the caller, so this is no finding. The author can check whether the fourth rule is still needed.
- verify: The scenario `An inline module with the name of a crate` of the import requirement has no test with its own tree. The case of that name in TestRustImportsNotFollowed declares `trim` in the inline module and expects an edge. A case with `mod printer { pub fn other() {} }` and no edge from `run` would run the scenario as written.
- verify: TestNodeFileOutsideModules and TestRowsInModuleOrder are in no targeted command of verification-runs.txt. The evidence that they pass is the last line of that file, a successful ci.yml run on the head, whose go job runs task test:unit.
- verify: The read checks of tasks.md are left to batch 1.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: Code in an inline Rust module reads names in that module"],"The rules for the receiver, the types and the macro arguments SHALL be those of code at the top level of a file."] | resolved | resolved in round 3 from fixed b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  |  | No decision or task changes how pass 2 reads the return type of a function in an inline module. The resolver looks that type up under the key of the file, but D2 stores the type under the key of the module. So `mod inner { struct T; impl T { fn go(&self) {} } fn mk() -> T { T } fn b() { mk().go(); } }` loses the edge to `go`, and when the file also declares a `T` with a `go`, the edge goes to that wrong method. `super::T` as a return type is read one module too high. The same code at the top level of a file resolves today. |
| R-2 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: A sync resolves inline modules and glob names as a full index does"],"a sync SHALL leave the same nodes, edges and unresolved names for inline modules and glob imports as a full index of the same tree"] | resolved | resolved in round 3 from fixed b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  | severity? should-fix 0.63 | A sync misses a call to a method that arrives in an `impl` block of another module than its type. A caller in another file waits on the method under the module of the type. The new method has the module of its `impl` block (D5), and newNames uses that key (D7, D2), so no waiting file is parsed again. A full index finds the call through the members of the type. Example: `src/util.rs` holds `pub struct T;`, `src/lib.rs` holds `fn run(t: &crate::util::T) { t.go(); }`, then `src/util.rs` gets `mod ext { impl super::T { pub fn go(&self) {} } }`. The wait is (mylib::util, go) and the new name is (mylib::util::ext, go). |
| R-3 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D3: One scope for each module of a file"],"1. A name that the function body gives, as today."] | resolved | resolved in round 3 from fixed b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  |  | D3 puts each name that the function body gives before a declaration of the scope and says that this is so today. At head, a name that a pattern binds or a nested function gives does not hide a function of the file: it hides imports only. Built as the list says, a local hides a function of the file, which is the rule of #592 that the proposal keeps out because it takes 25 right pairs away in ripgrep. |
| R-4 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["tasks.md","2. Inline modules"],"No other existing case changes."] | resolved | resolved in round 3 from fixed b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  |  | Task 2.2 says that no other existing case changes, but a fixture of `internal/indexer` holds an inline module with a struct and a function. After task 2.1, `TestEveryDeclarationHasOneNode` reports both nodes as nodes with no declaration, because its Rust table counts top-level items only, and `TestLinkUnitsMatchGolden` differs from `censusfixture.golden`. No task names either test. |
| R-5 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["tasks.md","2. Inline modules"],"with the scopes of design D3 and take `nameTable` away."] | resolved | resolved in round 3 from fixed b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  | severity? blocker 0.83 | Task 2.1 takes `nameTable` away and task 2.2 says that no other existing case changes, but `TestRustNames` calls `newNameTable` and compares its slots in 31 cases. The test package does not compile after task 2.1, and two of the cases expect that an inline module blocks a name. |
| R-6 | 1 | 3 | should-fix | in-change | unmet-requirement | ["path","internal/indexer/resolve/resolver.go",199] | resolved | resolved in round 3 from fixed b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  |  | No task gives the resolver the module of a callee in an inline module. The type of a call result is looked up in the module of the callee, which fillDeferred reads from the file. D2 and task 1.2 name the builder, the store view and the sync only, and I4 names only scope.go. So with a `T` around the module and a `T` in `inner`, `make().go()` in `inner`, where `make` returns the `T` of `inner`, reaches the outer `T.go`. With no outer `T` the call gets no edge. This is not #598, because the type is not imported. |
| R-7 | 1 | 3 | should-fix | in-change | unmet-requirement | ["path","internal/indexer/resolve/types.go",98] | resolved | resolved in round 3 from fixed b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  |  | No sync test has a clash of two globs for a type or a trait. Each sync scenario and each state of TestRustGlobSyncSteps uses a function. A trait takes another path: Types writes a wait only when the reference has no target, while D4 needs a wait on each path also when one gave a declaration. So a sync can keep an old `implements` edge after a second glob gives the trait, and every planned step test passes. Task 4.3 cannot stand in, because the design says that the random test does not prove the rules. |
| R-8 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["design.md","Invariants"],"I5: The marker of a glob name is in no node, edge or wait of a store."] | resolved | resolved in round 3 from fixed b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  |  | The test of I5 checks less than I5 says. I5 says that the marker of a glob name is in no node, edge or wait. The task checks the waits only, and the comparison with a new index cannot find a marker that both stores hold. The trees of the test have only bare calls of functions, so no type with the marker reaches a receiver type. |
| R-9 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Scenario: A raw module name"],"the function `raw` holds the module `try`, and `codegraph callers raw` lists `run`"] | resolved | resolved in round 3 from fixed b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  |  | No task proves the call of the scenario `A raw module name`. Task 2.1 covers the requirement and compares nodes only. The test of task 2.2 has one case for each scenario of another requirement, so no planned case has the edge from `run` to `r#try::raw()`. An extractor that stores `try` and looks for `r#try` passes. |
| R-10 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Scenario: A search for the name of a module"],"the output does not list `width_is_one`"] | resolved | resolved in round 3 from fixed b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  |  | No task runs `codegraph search tests`. The THEN step of the scenario is about the output of the search. The covering task 2.1 compares stored names, and TestKindLabelRows compares rows of declarations that the term finds. A search that also compares its term with the new field `module` passes each planned test, and this is the behaviour that the design rejects. |
| R-11 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["specs/graph-index/spec.md","Scenario: An impl block for a type of the module around"],"`mod tests { use super::*; impl Line { fn extra(&self) { self.width(); } } fn t(l: &Line) { l.extra(); } }`"] | resolved | resolved in round 3 from fixed b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  |  | The test of task 2.3 cannot pass when task 2.3 ends. Its scenario `An impl block for a type of the module around` gets the type `Line` from `use super::*`, and the glob lookup of D4 arrives in task 3.1. So the verification of task 2.3 fails with the work of the task correct. |
| R-12 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["specs/graph-queries/spec.md","Requirement: A row names the module of its declaration"],"each text row that shows its kind in `search`, `callers`, `callees`, `impact` and `affected` SHALL show the kind, the word `in` and the module"] | resolved | resolved in round 3 from fixed b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  |  | No test shows an `affected` row with a module, although the requirement names `affected`. The task says that its rows have no module, because the command lists only Go test files. The plain and the styled row of `affected` have their own format code, so both can miss KindLabel with each planned test green. The gap then shows when #590 lets the command list Rust tests. |
| R-13 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"I2: The extractor ends and does not fail on any bytes"] | resolved | resolved in round 3 from fixed b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  | scope? deviates-design 0.64 | No test takes I2 to the largest depth of modules, and the plan sets no limit. Each node stores its whole module path, so the size grows with the square of the depth. A file of 4 MiB, which the parser accepts, can nest `mod a{fn f(){}` about 280,000 times. The stored paths alone are then more than 100 GB. The seeds of FuzzRustModules and the case with 60 modules are small. |
| R-14 | 1 | 3 | should-fix | in-change | drift | ["artifact",["design.md","D1: The module is a stored field and a part of the id"],"One function in `internal/indexer/nodeid` makes this text, and the extractor and `symbols.Pick` both call it."] | resolved | resolved in round 3 from fixed b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  |  | D1 gives one function for the module-qualified id text, but only the extractor and Pick call it. D2 also puts the module into the overload set id, which setOf and SetFor each compute on their own, with no shared form named. |
| R-15 | 1 | 3 | should-fix | in-change | drift | ["artifact",["design.md","D9: The module in the output"],"`Location` gets the field `Module` with the JSON key `module`, which is left out when it is empty."] | resolved | resolved in round 3 from fixed b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  |  | Search builds its own Location literal beside the nodeLocation projection of callers, callees, impact and affected. D9 adds Module to Location without naming either, so the field must be set in two copies and one can miss it. |
| R-16 | 1 | 3 | suggestion | in-change |  | ["artifact",["specs/graph-index/spec.md","Requirement: A name that glob imports give for two declarations gets no edge"],"IF the glob imports of a module give two declarations for one name, THEN a reference to that name SHALL get no edge."] | resolved | resolved in round 3 from fixed b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  | severity? should-fix 0.74 | The plan does not say what a glob gives for two `#[cfg]` copies of one function in one module. The requirement says that two declarations for one name give no edge. `explore.md` O3 says that copies of one path are one declaration. `Not covered` lists only the copies of a module. An implementer that counts candidates gives no edge for a common form in Rust. |
| R-17 | 3 | 3 | blocker | in-change | false-test | ["path","internal/indexer/rustmodules_test.go",236] | fixed | 552da6cfc7d105e926ecdc8883ee39cab6eb6ef5 | 3 |  |  | The test that the functions of two inline modules share no overload set passes also when the set is grouped by file and name alone. Both `make` functions have the signature key `()`, and overloadGroup refuses a group with a repeated key in Rust. So the module in setName and setID can go away and no test fails. No other test has two functions of one name and different parameters in two modules of one file. |
| R-18 | 3 | 3 | should-fix | in-change | false-test | ["path","internal/indexer/rustmodules_test.go",419] | fixed | 552da6cfc7d105e926ecdc8883ee39cab6eb6ef5 | 3 |  |  | The case for two conditional copies checks only that `run` has one edge to a `helper` of src/util.rs. The scenario says the first `helper`. Both copies have the label `src/util.rs:helper`, so the case passes when the edge goes to the second copy. |
| R-19 | 3 | 3 | should-fix | in-change | false-test | ["path","internal/cli/kindlabel_test.go",115] | fixed | 552da6cfc7d105e926ecdc8883ee39cab6eb6ef5 | 3 |  |  | TestNodeFileOutsideModules checks only that the output of `node <name> --file` contains the location of the outer definition. The scenario says that the output is that definition. If buildNodeDetail loses its exact-file path, the command prints both definitions under a `2 definitions named` heading, and the text still holds the wanted location line, so the test passes. No other test of `node` gives a file that holds two definitions of the name. |
| R-20 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A name that glob imports give for two declarations gets no edge"] | fixed | 552da6cfc7d105e926ecdc8883ee39cab6eb6ef5 | 3 |  |  | the requirement 'A name that glob imports give for two declarations gets no edge' is PARTIAL: The code holds for the whole requirement. The gap is a test: the scenario `Two conditional copies of one function` says that the edge goes to the first `helper`, and its only test compares the label `src/util.rs:helper`, which both copies have. If `lastDefinition` in resolver.go took the last copy for Rust, the edge would go to the second copy. That case would still pass, and so would TestPickKeepsModulesApart, which calls Pick alone. No other Rust test tells two equal copies apart. A check of the start line of the target closes the gap (ver-1). |
| R-21 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"Overloads of one name have a set node"] | fixed | 552da6cfc7d105e926ecdc8883ee39cab6eb6ef5 | 3 |  |  | the requirement 'Overloads of one name have a set node' is PARTIAL: The code does all that the requirement states. No test proves `Functions of two modules of one Rust file SHALL NOT share a set`: the only test uses two functions with the same signature key, and overloadGroup makes no set for these in Rust, with or without the module in the group (ver-1). A case with different parameters in the two modules closes this. |
| R-22 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"Node names the module of a definition"] | fixed | 552da6cfc7d105e926ecdc8883ee39cab6eb6ef5 | 3 |  |  | the requirement 'Node names the module of a definition' is PARTIAL: The code does all that the requirement states: nodeFacts and writeModule put the module line directly after the location, the list of the other definitions uses KindLabel, and resolveNodeForDetail takes the definition outside every inline module first. The gap is one test. For the scenario `One file with a name inside and outside a module`, TestNodeFileOutsideModules only checks that the output contains the location of the outer definition, so it also passes when `node make --file src/lib.rs` prints both definitions. See ver-1. |

## Reviewed files

| path | content | patch |
|---|---|---|
| .changes/unreleased/Features-20261228-134155.017866000.yaml | 1812fec06304676b6c1f73da68c8893526465580 | sha256:fe2845c7326ede046054ae67e398f24727cebe90fee58ee36e77d1253376b76c |
| .claude/skills/codegraph/SKILL.md | 3683aebc5ef4b4b32ebaf02c400e2501a37ce3ae | sha256:836cf442a7105a94edc537b6e7d600f5c7598f3748274fed0bc84f438e677521 |
| .github/workflows/fuzz.yml | 795e1596052b145485d5a4d3be48c317364d514c | sha256:1ed09c087c0143541dc6291755562e1e15499d59b5b547e1081c8218e80cde44 |
| Taskfile.yml | 0ddecdb00b9456f42d3700180a23cde95e2ee07b | sha256:5e5a4e6b30d39804d183f012f1457d9760209c4aa3e76cac2e004f4980808f50 |
| docs/LANGUAGE-CAPABILITY-MATRIX.md | 3a1f7ce5a00ffbb21730e0a1358db8a6f3769131 | sha256:cd82949161571f22051f58a3736cf9e81223d9713b3cda285eac1870cfee4324 |
| internal/cli/affected.go | 48c06b57c134d4ca25e41e4ddebe7a1e399bc748 | sha256:2cf3df0f2b6ebe96254faf2896cfcf492663ca6964fcf67b69023ab6b4d2d40a |
| internal/cli/callees.go | 4752423b3b4cd12c99b4c040b35ed9e9f0268932 | sha256:25a21bb51a7d63f6ca0b1ed1c9921d93f161a7d0d96bf993bbab71dbe510668c |
| internal/cli/callers.go | ca1893e646e208ed03bf3aff59c4103060f66ef4 | sha256:25a21bb51a7d63f6ca0b1ed1c9921d93f161a7d0d96bf993bbab71dbe510668c |
| internal/cli/impact.go | 1bf2eacf0822153320190e3766d590a715826ac2 | sha256:25a21bb51a7d63f6ca0b1ed1c9921d93f161a7d0d96bf993bbab71dbe510668c |
| internal/cli/kindlabel_test.go | 576705b924b3544f7e76857b89b06289604f0f38 | sha256:6b583f375c9fcdd3e6fa468868bb6217d481d69e039c16919f61ffaa1d621906 |
| internal/cli/present/node.go | 96755f19bf77b3f172cbcc0a5d2094692edbb990 | sha256:a8fbd033e84beb32451d10d05f60da569b811c8957451a6c53711046792ba90d |
| internal/cli/present/node_test.go | 2be70c525e8acb853305c64affa0d0d506e155a3 | sha256:bb4015d72b343d47f002fc6a68fa23bcdc83dc858880884e762d3c092b9dbbbf |
| internal/cli/present/results.go | 234bf54aad685216750a161b7fe06dabb694cb40 | sha256:041b051f35924b825794642ad9492e44c33f9c149765f78f6a1aee25fba6286c |
| internal/cli/search.go | 8a5c9a2998529f48cb1a5210493d423d6cf1db0d | sha256:3e56b4ab4dd3e11a90af758b155e4a2674458adea5004a17aa355c87596817ce |
| internal/indexer/capability/matrix.go | 7714cae1ceecc17338f435e8775db54c3d1fb57c | sha256:bd76248f78fc5d9c46b4b83d3c5810575c3ce853e15eb2eb0f2180149e4efa7d |
| internal/indexer/declarations_test.go | 01d589d768dd3df514b9b7b07a2974bdc352fed3 | sha256:6481339da6f13384a05a52e6304b59de6e2543a68b521cfd82753b7893b9c599 |
| internal/indexer/goextract/typeenv.go | c8e2f57c3245ea875798158c82687503a1788022 | sha256:ef47ee272ac6aee4d1c521ca4d9594c90fb3395a92a7fef469745c501cc0ff13 |
| internal/indexer/goextract/types.go | 5eeaf4169b2b1214c8810aa428594c3a074f84ab | sha256:bfa148eda82546bbeee89033b7e070ae68804596d0213b4e4647dc3101e930f5 |
| internal/indexer/mainstream/rustextract/macroargs.go | 86f3b4d85b0b0dca244bca83dd23521b2eef8890 | sha256:43258729dc07fa3212794ab09bebe1e616fe9d6c52886289bcb91b6fcdaae2ca |
| internal/indexer/mainstream/rustextract/names.go | c68915ef216cd46e8ea6f8557087007736c0c68c | sha256:a5c783d5d2f92758bfe2ea8b24f43ec2ea0e641d40c76ee20339fd1b82471aac |
| internal/indexer/mainstream/rustextract/names_test.go | aab07c974f403ef2f29e65f0eea8129e6650d710 | sha256:84d00bbfe9556a36eabf327ad3b79d9133234129403a6f155e035cf71ec9dd78 |
| internal/indexer/mainstream/rustextract/order_test.go | d0d851f419a6d55dbc332b71677f3aeeda790315 | sha256:623c17ff944e1d25e6cd616a51422b097840771fac3a202a3664257e07007c4a |
| internal/indexer/mainstream/rustextract/rustextract.go | 6b6503a0221fc902b5518bdb706a83fec29ff6ec | sha256:97e46947f41230d5627077d968dfb28aa3601eed796bdf7c06f8e312f1d844af |
| internal/indexer/mainstream/rustextract/scope.go | 2addb304e397e2f183e71746692a3159ba750960 | sha256:19e5b67f41721844d094284ad824cdee4ac222fc538fbde74149b219b1855f79 |
| internal/indexer/mainstream/rustextract/scope_test.go | 757d1ae9ca213180fe5d3e19780534d95e1ab1f9 | sha256:afc4ab66def0eaa001a23de575f89be42144258216c0ca9b5e060e3e662050a7 |
| internal/indexer/mainstream/rustextract/typeenv.go | b2143a105966fbaf061d952d005ba3a33eb99615 | sha256:3f5226fa2cedae93e6a477f437f6b37330c38698227eaaa5167e846622fdf687 |
| internal/indexer/mainstream/rustextract/types.go | 43d33f17ad2965d8e60da126abbe8327c040dda3 | sha256:136bb6562c62524024ef01340704f8c0e29fb9adaed0e5d86cbed1fb456c8618 |
| internal/indexer/nodeid/allocator.go | 06d8300c58a602d9842e5a5e59971c5fa911ca80 | sha256:511c434bd5939eaa7352672e436b15066081b4fa011573b02e54ce6106f5f526 |
| internal/indexer/resolve/calls.go | fbddb231a5a189c6361a5d9002e34d211d43e620 | sha256:b224664fb2a090f5a109cfae248a9003632fc7e9aa641c4a2330286eef46dccf |
| internal/indexer/resolve/globs.go | 4398d66f1180d8af1a5faaedca4076846dba0944 | sha256:2008dbc82573e4f8785296ff39f0a616dae4e68a759ea57a81b319a52744d59c |
| internal/indexer/resolve/globs_test.go | 17cceaf532533546450e309a60a2c441c5958a7b | sha256:c6deebfda956209b617b997dafcdec1bb7a03bc0658a9fa55e6a668520501df8 |
| internal/indexer/resolve/resolver.go | efc49c728019ac1c50d187be47e1076dab4b31af | sha256:19e6eadd6e493c5081ad3cc60fb6a0ecdaf4f6b877c859afdaa1c3c8fd4cf7af |
| internal/indexer/resolve/types.go | a12791e35a6cb22cdac6abf04cca0094e7b2eb01 | sha256:9e4fa336beb692d91dbc888f890f2c5cf73c7dc95d7b9ab1fdd4a9aac7a50a9d |
| internal/indexer/rustimports_test.go | e21c35f7d993af767ee006fcdc120818714f666e | sha256:ad82dee473877ae6a33d6570b5ef3b734b4ba7a0b9b785c028e942419525f4ea |
| internal/indexer/rustmodules_sync_test.go | e1fc20fe27e90edcc939dd9244f07413174da568 | sha256:50dda3d5ce41f5afa58627a41add1a9be0e95e974edc7734b7bf84dba6df4a4c |
| internal/indexer/rustmodules_test.go | 71e93950c972e05d1d802eb55041e2753592097f | sha256:8511af1a423c658dede23988b93008cae9930614b23893060ce73fb7265de48a |
| internal/indexer/spill_roundtrip_test.go | 9b7aacfa649dd094607b77b43dc9f151aacf692f | sha256:a011fcd21ce709843f035a5a868aa41f9f38a659a4a52dbd0b3fce866562509e |
| internal/indexer/storeview.go | 6a0395010e9d0d573fa01b0e797698b1c871df69 | sha256:7d437878a1cd41251ff2375af0f405beda6eb260c1b2b764b632ac86f77cf85a |
| internal/indexer/symbols/builder.go | 78fcb510eae6f46872b002fc6a578bcb54405896 | sha256:cfcaa309b7f647074ccde632d3b98f5706a6022d49e80b996ca9e778581bf605 |
| internal/indexer/symbols/candidate.go | 6b8d6f124cd824090f3007a26d21d7c0bcfd6edc | sha256:61188ecea7dbecce8f9ea4e1082d57666116a148227e6148daf1451d485e6452 |
| internal/indexer/symbols/candidate_test.go | 4a9ee1cf516ca1d8d5864de77c658736fd9a185b | sha256:692263131b259744fed092835b6fd15427a9a54bd9d1e7b29917e725ca881d14 |
| internal/indexer/symbols/hierarchy.go | ef7bdb6c818eec41e4c6e45559d38fa6f4e0f712 | sha256:5087a1de37ba6c12139bb18b948f5d509d7cbf5dbf4b546fbdf3f6f8cadb769a |
| internal/indexer/sync.go | 8b174329a5c3eb633d16731bc9329b1222eca144 | sha256:01353c4928f54751cf80526440ac70025f835bb5cf07f3999d72747c7b3da3ad |
| internal/indexer/sync_methods.go | eb723096914f0bf3f645172b14547948a2af9d02 | sha256:ee3e78c33198ff47e5df696059a19994469b4578c6f6d0b49abe1c0210b69027 |
| internal/indexer/sync_owners.go | a68956d7797de5f13481581bf3b2a9cfd966d622 | sha256:b698d55998c59127edddd6d60d9463938806cea3400f67797fb4111d0a8b5185 |
| internal/indexer/sync_property_test.go | 6cea4a4ca43cc3591d16552263dc095a4686df48 | sha256:4750e9a7505ebb5eb5dfd15387dcaddf9a9efb3a5f7464c034bf309dd7559e48 |
| internal/indexer/sync_storeindex.go | 25b27d61df1ad4f950874fee971d26d4de2442d8 | sha256:71f30c7c52d01703c22eb603bb02885e990bd0a92b8ebd5fd62e147ab4f77ec2 |
| internal/indexer/testdata/link/censusfixture.golden | 4c7490d3c53bc50385f6b3e5ae7c5aed2f329ebc | sha256:589f555399c17fe92c46ae613f5dd0ad1c9d2a27c38fe868202eaf839a814c6d |
| internal/mcp/modules_test.go | aae132d5168ecb40b77dac7a5f3490169bf25d20 | sha256:c2f9a2ccac1ebd747cf2ff285b4fb7c963a5ece1bc946fbe3210cdc249d1ca7d |
| internal/mcp/resources/callees.md | fef37a35a86691d1906b7135e2e09798f23aadc4 | sha256:429453f6f6aa0e9eb98015297eca390bd6ad8d727216543e75589e23fd34549e |
| internal/mcp/resources/callers.md | ce837b6e2882ab416dd376f640b629e0c4dbe017 | sha256:5fc099f866c7777855741dbedf8a104fe6a61a7544a2f58ae78c659c7455c582 |
| internal/mcp/resources/impact.md | 76d22f5b6929ffdef5bb6a513b4ed930214f3adf | sha256:5fc099f866c7777855741dbedf8a104fe6a61a7544a2f58ae78c659c7455c582 |
| internal/mcp/resources/node.md | 4ce6b0f2b48dd788a686c8bb2265f30390f43d25 | sha256:c1dbbd07d163e7117186d5161f1c5dad65a38ebd9edbafdc031242fdc6c16d4d |
| internal/mcp/resources/search.md | 9f52f0e2290484255bdf31e572aebd119999e38b | sha256:429453f6f6aa0e9eb98015297eca390bd6ad8d727216543e75589e23fd34549e |
| internal/query/node.go | 207f8038004f89be5efbcad5e49bcd8aec9f0e8f | sha256:e81484de695d6ae87c365bdb461b5062ea5f17e1f11092e9f2c77288279a8e3b |
| internal/query/overloads.go | 28a81ff9cd31f210902acf457cec8dd0bc1b972d | sha256:a6d4e5979be8e97922bb96c40e6f82146eb437c08427baf09494640aa9ef2ea6 |
| internal/query/render_markdown.go | 27b0e633afaa2be9379e611b720a448a5779af3c | sha256:126afdd5a6bfa61ddb25f44b3dd8f8c1c1da13c235d49e502d8582f40214ca6f |
| internal/query/render_module_test.go | 7c9d91b3fd36ab9b37dec86eac5cf1dc53f744fc | sha256:58f77cdb24933ebdbc4d8c506862125922218527aeb16e6908cb0c524b9ebe0f |
| internal/query/render_results.go | 62de0ab2f779092a90e0b17207a072b5563eb1b4 | sha256:d2c9274c5a728803ba201e635eadcc56297373594195013ec6bbf851ba92431e |
| internal/query/search.go | efa872d6d54e0972d5463aac38010d6bd51c3697 | sha256:e4633af124ba860bd38bcb72ce1b950b2d5fff19a9ff2719fefc9b55fcaf9f69 |
| internal/query/traverse.go | 451a56934c947d18bbe0daed00bd9adf39cd6061 | sha256:ad27cc396e70066a07c5edc2d26fb1028c11b3986a796e19eb0e3abcbed6d46e |
| internal/schema/extractor_revision_gen.go | b330ed909bbc5562ac48178ed9aea24f7b4b0e56 | sha256:c83cc4f88d57a9b43c3ecb7cf58cd3f9ff02cbdd3c462cb10b6eb6dfca5af32f |
| internal/schema/graph.pb.go | 486b2c78f429621371a5593aa6f7da75f8e292a3 | sha256:9f770916612ae96ef6ca7e6a713360ca9f8644cd37c158e112ec15b9e0f35287 |
| internal/schema/graph.proto | 371848130bbcd652b688d9d4c2f10b7fcbf7f1bd | sha256:bd2b1fdde1739e9c0af164c29f09f28aebe4c48de92ffe0e35dbea3cd8faa2ed |
| openspec/changes/rust-inline-modules/.openspec.yaml | ccca5e6281080865cc3b4aea38a19add9ac3b393 |  |
| openspec/changes/rust-inline-modules/clarify.md | fa88502bb7d418a96c27b2ae7a585c20ea2fa115 |  |
| openspec/changes/rust-inline-modules/design.md | 7a9a3fca9a309f5761d9a40f56c1a304f370d005 |  |
| openspec/changes/rust-inline-modules/explore.md | 362f576902a614f90fdff7701b57d77ef95f0723 |  |
| openspec/changes/rust-inline-modules/proposal.md | 7104b9a8121cac40c07d49923f896a3ae3167f06 |  |
| openspec/changes/rust-inline-modules/specs/graph-index/spec.md | 1169fb27bf5caf70305941b44a45415c5a2f80c3 |  |
| openspec/changes/rust-inline-modules/specs/graph-queries/spec.md | a1d5c1efb693862eaafd6b14f92c6d69bc1c502e |  |
| openspec/changes/rust-inline-modules/tasks.md | sha256:d5aea174ab99e83c1ad5b86765ff55d1ad6be5ba00ffc9e75bda9ab7c5016318 |  |
| openspec/review.json | absent |  |
| testdata/wireoracle/transcripts/resources-read-callees.golden | 5ca09c99c8f53e24d8795628c26291875456e241 | sha256:9395546035cf866606c233458c721fce43b50ae54dd736dd56900bce94269b8c |
| testdata/wireoracle/transcripts/resources-read-callers.golden | 2a35e4a194872ab40027bc63c1022aaf66119eba | sha256:b01fb164be27ff0933401e02127b0f84a21ad4b890ee78a72290ef7beba49d8c |
| testdata/wireoracle/transcripts/resources-read-impact.golden | 4d1add53a72fe28cec269105fe1c87a7c41a8e8b | sha256:884c99b672647a45a00bf6b5fbd64c278cf6dde0f84aa3c5ebf11b6a2652d8b8 |
| testdata/wireoracle/transcripts/resources-read-node.golden | 767e4d78b44f546851e9a24d9a96442a0fa0ebeb | sha256:5bd5a7302c557082466351262535a8d094cd34edffd8890042f10181e1ae4a1b |
| testdata/wireoracle/transcripts/resources-read-search.golden | 532c8361442ef2e8b4c83ea9bab7244cf84624c1 | sha256:e6e126e20c9ec5cf468e85541079cc263f29c8649c57f717d8ec098ac80c3f92 |

## Plan review (2026-12-28)

Verdict approve at head 8e142010c68c00341dcaa52bdb8b41d264f038ba.

### Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

### Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.
