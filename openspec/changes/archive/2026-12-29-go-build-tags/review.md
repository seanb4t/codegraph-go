---
verdict: approve
phase: implementation
reviewed_at: 2026-12-29T20:48:32+00:00
head: e6ff441b63becd6a1a8399e7b1bf466f91ea48ae
round: 4
next_id: 44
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

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | 764a6a3228eeb22c3ec68f815962c3d0bc328002 | d9db046f3e210af60db79c2c9e90c6f9da70f84986f91ebe0e64a41641fb58c9 | 4fd1020c4612 | changes-requested | 16 | 0 | 0 | 0 |  |
| 2 | plan | check | e3b7c8dbc2903628de1c8e5208aab4e56b8cffcc | 0007e47db6adb17771ddc8fa6c2b5d0b32f26b8bd6caf09877b9599ba68f8344 | d789498eefe4 | approve | 0 | 0 | 0 | 0 |  |
| 3 | implementation | pass | a10b1f65d32c00217ae01e974552db2694346174 | 38dcf09590968dba2dbe4e1007bf3cae052314f92335f289050e4d809e0d9a7d | 7f911ec29a6f | changes-requested | 6 | 0 | 0 | 16 |  |
| 4 | implementation | pass | e6ff441b63becd6a1a8399e7b1bf466f91ea48ae | 169e91872241a86ec26e3200c4571ce5ab72653eb65efab49cd408a60f1b9ea7 | 64bffd0c8839 | approve | 0 | 0 | 0 | 6 |  |

## Judge

judge: 0 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| A file record holds the build constraint of a Go file | MET | internal/indexer/extract.go:178 — "r.BuildConstraint = gobuild.Constraint(path.Base(f.RelPath), src, r.Imports["C"] == "C")"; internal/indexer/gobuild/gobuild.go:95 — "func Constraint(name string, src []byte, cgo bool) string {"; internal/indexer/resolve/types.go:282 — "BuildConstraint: r.BuildConstraint,"; internal/indexer/gobuild/gobuild_test.go:67 — "if got := gobuild.Constraint(tc.file, []byte(tc.src), tc.cgo); got != tc.want {"; internal/indexer/gobuild_test.go:492 — "if got, indexed := builds[path]; !indexed \|\| got != tc.builds[path] {" |  | 4 |
| A Go reference reaches only a declaration in the build of its file | MET | internal/indexer/symbols/view.go:41 — "return v.build == nil \|\| v.file == file \|\| v.build.Sees(v.d.constraintOf[file])"; internal/indexer/resolve/calls.go:51 — "view = view.In(r.RelPath)"; internal/indexer/resolve/types.go:68 — "view = view.In(r.RelPath)"; internal/indexer/symbols/builder.go:272 — "owner, ok := View{d: d}.In(decl.RelPath).TypeIn(decl.ImportPath, m.TypeName)"; internal/indexer/resolve/bindings.go:127 — "case w.test && !test, !view.Sees(w.file):"; internal/indexer/routes_detect.go:208 — "if (!ok \|\| h.id < id) && build.Sees(h.constraint) {"; internal/indexer/gobuild_test.go:501 — "if diff := gocmp.Diff(want, edgeLines(g, kinds...)); diff != "" {"; internal/cli/build_constraint_test.go:99 — "TestLogin (function) test/a_test.go:5 [integration]" |  | 4 |
| The default build of an index is the system of its machine | MET | internal/indexer/gobuild/gobuild.go:224 — "func Host() Platform { return Platform{OS: runtime.GOOS, Arch: runtime.GOARCH} }"; internal/indexer/pipeline.go:46 — "return cmp.Or(o.platform, gobuild.Host())"; internal/indexer/gobuild_test.go:543 — "if diff := gocmp.Diff(want, edgeLines(g, goextract.RefKindCalls)); diff != "" {"; internal/indexer/gobuild_test.go:565 — "want := []string{"calls main.go:run -> new.go:clone"}"; internal/indexer/gobuild_test.go:594 — "if a, b := storetest.ExportNormalized(t, plain, true), storetest.ExportNormalized(t, withEnv, true); !bytes.Equal(a, b) " |  | 4 |
| A store of another system is rebuilt | MET | internal/indexer/resolve.go:79 — "meta.Platform = platform.String()"; internal/indexer/sync.go:78 — "!schema.IsForPlatform(meta, platform.String())"; internal/query/status.go:349 — "otherSystem = !schema.IsForPlatform(meta, gobuild.Host().String())"; internal/indexer/sync_gobuild_test.go:213 — "sync("the move to another system", darwin, "darwin/amd64", len(files))"; internal/indexer/sync_gobuild_test.go:225 — "sync("an edit of one file", darwin, "darwin/amd64", 1)"; internal/query/status_revision_test.go:147 — "if got.Index.ReindexRecommended != tc.want {" |  | 4 |
| A Go type implements only an interface of a common build | MET | internal/indexer/resolve/units.go:714 — "return !view.HasCommonBuild(e.Source, e.Target)"; internal/indexer/gobuild/gobuild.go:395 — "func (b *Builds) Common(x, y string) bool {"; internal/indexer/gobuild_test.go:624 — ""implements never.go:Wrap -> i.go:Opener","; internal/indexer/gobuild_test.go:626 — "if diff := gocmp.Diff(want, edgeLines(g, goextract.EdgeKindImplements)); diff != "" {" |  | 4 |
| A Go method overrides only a method in the build of its file | MET | internal/indexer/resolve/units.go:631 — "if !seen.SeesNode(candidateID) {"; internal/indexer/gobuild_test.go:646 — ""overrides never.go:O.Stop -> never.go:N.Stop","; internal/indexer/gobuild_test.go:648 — "if diff := gocmp.Diff(want, edgeLines(g, goextract.EdgeKindOverrides)); diff != "" {" |  | 4 |
| A sync follows a change of a build constraint | MET | internal/indexer/sync.go:517 — "changes, err := changesConstraint(r0, results)"; internal/indexer/sync.go:526 — "return Stats{}, errStoreNeedsRebuild"; internal/indexer/sync.go:1290 — "if stored.GetBuildConstraint() != r.BuildConstraint {"; internal/indexer/sync_gobuild_test.go:54 — "check: edges(callEdges, "calls main.go:run -> lib.go:Open"),"; internal/indexer/sync_gobuild_test.go:124 — "if stats := tc.run(t); stats.FilesReparsed != tc.reparsed {"; internal/indexer/sync_test.go:490 — "if !bytes.Equal(synced, fresh) {" |  | 4 |
| Repeats that are not overloads follow their language | MET | internal/indexer/symbols/hierarchy.go:151 — "if len(cands) < 2 \|\| cands[0].Node.Language == "go" \|\| LastWins(cands[0].Node.Language) {"; internal/indexer/resolve/resolver.go:1208 — "callables = lastPerFile(callables)"; internal/indexer/resolve/resolver.go:1223 — "if set := rs.h.SetFor(remaining); set != nil {"; internal/indexer/gobuild_test.go:210 — "want:   []string{"calls main.go:run -> a.go:Open", "calls pure.go:runPure -> b.go:Open"},"; internal/indexer/gobuild_test.go:408 — ""contains conn.go:Conn -> put_darwin.go:Conn.Put", "contains conn.go:Conn -> put_linux.go:Conn.Put","; internal/indexer/gobuild_test.go:505 — "if n.Kind == goextract.KindOverloadSet {"; internal/indexer/resolution_test.go:290 — "g.requireOnlyCall(t, g.node(t, c.file, goextract.KindFunction, "g", ""), last)"; internal/indexer/overload_test.go:193 — "if ambiguous, ok := targets[set.Id]; !ok \|\| !ambiguous {"; internal/indexer/mainstream/swiftextract/labels_test.go:31 — "if len(got) != 2 \|\| got["move(to:)"] == "" \|\| got["move(by:)"] == "" \|\| got["move(to:)"] == got["move(by:)"] {" |  | 4 |
| The list of definitions shows the build constraint of a file | MET | internal/query/overloads.go:124 — "if l.Build, err = e.buildConstraint(n.FilePath); err != nil {"; internal/query/render_results.go:182 — "labels[i] = d.Definition + BuildSuffix(d)"; internal/query/search.go:45 — "Build string `json:"build,omitempty"`"; internal/cli/build_constraint_test.go:125 — "if got := run(tc.args...); got != tc.want {"; internal/mcp/build_constraint_test.go:19 — "open_cgo.go:3 [cgo], open_nocgo.go:3 [!cgo]" |  | 4 |
| Node shows the build constraint of a file | MET | internal/query/render_markdown.go:139 — "lines = append(lines, fmt.Sprintf("**Build:** `%s`", d.Build))"; internal/query/render_markdown.go:315 — "location, err := m.ListedLocation(n)"; internal/query/detail.go:147 — "return fmt.Sprintf("%s:%d%s", loc.FilePath, loc.StartLine, BuildSuffix(loc)), nil"; internal/cli/present/node.go:205 — "location, err := m.ListedLocation(n)"; internal/query/render_build_test.go:33 — "if got := node(t, "TestLogin"); !strings.HasPrefix(got, want) {"; internal/query/render_build_test.go:60 — "if got := node(t, "Read"); !strings.Contains(got, want) {"; internal/cli/build_constraint_test.go:152 — "if want := " (function) — read_linux.go:3 [linux]\\n"; !strings.Contains(stripInstallSGR(out), want) {"; internal/mcp/build_constraint_test.go:15 — ""**Location:** open_cgo.go:3\\n**Build:** `cgo`\\n"," |  | 4 |
| Affected shows the build constraint of a test | MET | internal/query/traverse.go:966 — "if test.Build, err = e.buildConstraint(dep.FilePath); err != nil {"; internal/cli/affected.go:184 — "fmt.Fprintf(out, "  %s\\n", locationRow(l)+query.BuildSuffix(l))"; internal/cli/present/results.go:163 — "l.FilePath, l.StartLine, query.BuildSuffix(l))"; internal/cli/build_constraint_test.go:99 — "TestLogin (function) test/a_test.go:5 [integration]"; internal/cli/build_constraint_test.go:106 — ""filePath":"test/a_test.go","startLine":5,"build":"integration"}]}"; internal/cli/build_constraint_test.go:112 — ""login_test.go\\ntest/a_test.go\\n"" |  | 4 |
| Affected says when the index skipped test files | MET | internal/query/skipped.go:69 — "if x.GetReason() != schema.ExclusionReason_EXCLUSION_REASON_IGNORED_NAME && isTestPath(x.GetPath()) {"; internal/query/traverse.go:991 — "notes = slices.Insert(notes, 0, note)"; internal/cli/affected_skipped_test.go:102 — "if got := run(tc.args...); got != tc.want {"; internal/cli/affected_skipped_test.go:66 — "records: []*schema.ExcludedFile{{Path: "_old_test.go", Reason: ignoredName}},"; internal/cli/build_constraint_test.go:98 — "want: "2 affected test(s):\\n  TestUnit (function) login_test.go:9\\n" +" |  | 4 |
| A walk takes in each Go file whatever its build constraint | MET | internal/indexer/discover/discoverexclusion.go:184 — "verdict := filter.FileVerdict(p)"; internal/indexer/discover/discoverexclusion.go:236 — "pending = append(pending, pendingFile{"; internal/query/status.go:139 — "if _, ok := discover.SourceSpec(d.Name()); !ok \|\| filter.SkipFile(p) {"; internal/indexer/gobuild_test.go:155 — "builds: map[string]string{"login_test.go": "integration"},"; internal/cli/build_constraint_test.go:99 — "TestLogin (function) test/a_test.go:5 [integration]"; internal/indexer/gobuild_test.go:550 — "if diff := gocmp.Diff(first, ids); diff != "" {"; internal/indexer/gobuild_test.go:162 — "want:   []string{"calls gen.go:main -> gen.go:write"},"; internal/cli/ignored_name_test.go:129 — "if out := run("status", "-p", dir); !strings.Contains(out, advice) {"; internal/cli/ignored_name_test.go:136 — "if out := run("search", "Lib", "-p", dir); !strings.Contains(out, "lib.go:5") {" |  | 4 |
| A malformed build constraint does not stop the index | MET | internal/indexer/gobuild/gobuild.go:188 — "if len(goBuild) > 1 \|\| err != nil {"; internal/indexer/extract.go:178 — "r.BuildConstraint = gobuild.Constraint(path.Base(f.RelPath), src, r.Imports["C"] == "C")"; internal/indexer/gobuild_test.go:170 — "want: []string{"calls a.go:A -> b.go:B"},"; internal/indexer/gobuild_test.go:492 — "if got, indexed := builds[path]; !indexed \|\| got != tc.builds[path] {"; internal/indexer/gobuild/gobuild_test.go:39 — "{name: "a malformed line beside an old line", file: "a.go""; internal/indexer/gobuild/gobuild_test.go:40 — "{name: "two lines", file: "a.go"" |  | 4 |
| A Go file that the go command ignores by name stays out | MET | internal/indexer/discover/dirfilter.go:96 — "case goIgnoresName(filepath.Base(path)):"; internal/indexer/discover/discoverexclusion.go:212 — "schema.ExclusionReason_EXCLUSION_REASON_IGNORED_NAME, d.Name(), info.Size()))"; internal/schema/exclusion.go:31 — "ExclusionReason_EXCLUSION_REASON_IGNORED_NAME:"; internal/query/skipped.go:69 — "if x.GetReason() != schema.ExclusionReason_EXCLUSION_REASON_IGNORED_NAME && isTestPath(x.GetPath()) {"; internal/cli/ignored_name_test.go:56 — "Skipped:   2 source files (ignored name 2); list: codegraph status --skipped"; internal/cli/ignored_name_test.go:67 — "if got := run(t, "affected", "a.go", "-p", dir); got != want {"; internal/cli/ignored_name_test.go:80 — "if got, want := files(t, dir), "_draft.py (python)\\na.go (go)\\na_test.go (go)\\n"; got != want {"; internal/cli/ignored_name_test.go:96 — "if out := run(t, "status", "-p", dir); strings.Contains(out, advice) {"; internal/indexer/discover/discoverexclusion_test.go:63 — "if got := byPath[name]; !proto.Equal(got, want) {" |  | 4 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| A line and a name | internal/indexer/gobuild_test.go: TestGoBuildVisibility/the constraints of the file records | covered | pass | 4 |
| The old form | internal/indexer/gobuild_test.go: TestGoBuildVisibility/the constraints of the file records | covered | pass | 4 |
| Both forms | internal/indexer/gobuild_test.go: TestGoBuildVisibility/the constraints of the file records | covered | pass | 4 |
| cgo | internal/indexer/gobuild_test.go: TestGoBuildVisibility/the constraints of the file records | covered | pass | 4 |
| A line that is no constraint | internal/indexer/gobuild_test.go: TestGoBuildVisibility/the constraints of the file records | covered | pass | 4 |
| A system in the middle of a name | internal/indexer/gobuild_test.go: TestGoBuildVisibility/the constraints of the file records | covered | pass | 4 |
| An architecture in a name | internal/indexer/gobuild_test.go: TestGoBuildVisibility/the constraints of the file records | covered | pass | 4 |
| Two copies and a caller with no constraint | internal/indexer/gobuild_test.go: TestGoBuildVisibility/two copies and a caller with no constraint | covered | pass | 4 |
| A caller in the other build | internal/indexer/gobuild_test.go: TestGoBuildVisibility/a caller in the other build | covered | pass | 4 |
| Copies for a custom tag | internal/indexer/gobuild_test.go: TestGoBuildVisibility/copies for a custom tag | covered | pass | 4 |
| A mixed constraint | internal/indexer/gobuild_test.go: TestGoBuildVisibility/a mixed constraint | covered | pass | 4 |
| A system with one architecture | internal/indexer/gobuild_test.go: TestGoBuildVisibility/a system with one architecture | covered | pass | 4 |
| No declaration in the build | internal/indexer/gobuild_test.go: TestGoBuildVisibility/no declaration in the build | covered | pass | 4 |
| A tagged file calls a file with no constraint | internal/indexer/gobuild_test.go: TestGoBuildVisibility/a tagged file calls a file with no constraint | covered | pass | 4 |
| The owner of a method | internal/indexer/gobuild_test.go: TestGoBuildVisibility/the owner of a method | covered | pass | 4 |
| A constraint that no build satisfies | internal/indexer/gobuild_test.go: TestGoBuildVisibility/a constraint that no build satisfies | covered | pass | 4 |
| A method with one copy for each system | internal/indexer/gobuild_test.go: TestGoBuildVisibility/a method with one copy for each system | covered | pass | 4 |
| A type with one copy for each system | internal/indexer/gobuild_test.go: TestGoBuildVisibility/a type with one copy for each system | covered | pass | 4 |
| An embedded struct with one copy for each system | internal/indexer/gobuild_test.go: TestGoBuildVisibility/an embedded struct with one copy for each system | covered | pass | 4 |
| A function variable that each system sets | internal/indexer/gobuild_test.go: TestGoBuildVisibility/a function variable that each system sets | covered | pass | 4 |
| An unknown value in a file of another system | internal/indexer/gobuild_test.go: TestGoBuildVisibility/an unknown value in a file of another system | covered | pass | 4 |
| The handler of a route | internal/indexer/gobuild_test.go: TestGoBuildVisibility/the handler of a route | covered | pass | 4 |
| The copy of the machine | internal/indexer/gobuild_test.go: TestGoDefaultBuild/each system has the same nodes and its own copy | covered | pass | 4 |
| Variables of the go command | internal/indexer/gobuild_test.go: TestGoDefaultBuild/the variables of the go command | covered | pass | 4 |
| A release tag | internal/indexer/gobuild_test.go: TestGoDefaultBuild/a release tag | covered | pass | 4 |
| One folder and two systems | internal/indexer/sync_gobuild_test.go: TestSyncRebuildsForAnotherSystem | covered | pass | 4 |
| The next sync | internal/indexer/sync_gobuild_test.go: TestSyncRebuildsForAnotherSystem | covered | pass | 4 |
| Two systems | internal/indexer/gobuild_test.go: TestGoImplementsCommonBuild | covered | pass | 4 |
| An embedded interface in a file that no build has | internal/indexer/gobuild_test.go: TestGoImplementsCommonBuild | covered | pass | 4 |
| The embedded type has a method for each system | internal/indexer/gobuild_test.go: TestGoOverridesInBuild | covered | pass | 4 |
| Two methods in a file that no build has | internal/indexer/gobuild_test.go: TestGoOverridesInBuild | covered | pass | 4 |
| A copy comes into view | internal/indexer/sync_gobuild_test.go: TestGoBuildSyncEquivalence/A copy comes into view | covered | pass | 4 |
| A copy goes out of view | internal/indexer/sync_gobuild_test.go: TestGoBuildSyncEquivalence/A copy goes out of view | covered | pass | 4 |
| Two copies change places | internal/indexer/sync_gobuild_test.go: TestGoBuildSyncEquivalence/Two copies change places | covered | pass | 4 |
| The constraint of an interface | internal/indexer/sync_gobuild_test.go: TestGoBuildSyncEquivalence/The constraint of an interface | covered | pass | 4 |
| A type behind a function | internal/indexer/sync_gobuild_test.go: TestGoBuildSyncEquivalence/A type behind a function | covered | pass | 4 |
| A method in a third file | internal/indexer/sync_gobuild_test.go: TestGoBuildSyncEquivalence/A method in a third file | covered | pass | 4 |
| A Python redefinition | internal/indexer/resolution_test.go: TestLastDefinitionWinsAtModuleLevel/python | covered | pass | 4 |
| Alternatives under `#if` | internal/indexer/overload_test.go: TestOverloadsResolveAsTheLanguageDoes/alternatives under #if | covered | pass | 4 |
| Swift labels | internal/indexer/mainstream/swiftextract/labels_test.go: TestLabelsDistinguishFunctions | covered | pass | 4 |
| Copies under Go build constraints | internal/indexer/gobuild_test.go: TestGoBuildVisibility/a caller in the other build | covered | pass | 4 |
| Copies of a Go method with different parameters | internal/indexer/gobuild_test.go: TestGoBuildVisibility/copies of a method with different parameters | covered | pass | 4 |
| Two copies | internal/cli/build_constraint_test.go: TestBuildConstraintRows/two copies | covered | pass | 4 |
| JSON | internal/cli/build_constraint_test.go: TestBuildConstraintRows/JSON | covered | pass | 4 |
| Files with no constraint | internal/cli/build_constraint_test.go: TestBuildConstraintRows/files with no constraint in JSON | covered | pass | 4 |
| A definition in a tagged file | internal/query/render_build_test.go: TestRenderNodeBuild/a definition in a tagged file | covered | pass | 4 |
| A definition in a file with no constraint | internal/query/render_build_test.go: TestRenderNodeBuild/a definition in a file with no constraint | covered | pass | 4 |
| A definition in the list of the others | internal/cli/build_constraint_test.go: TestNodeListShowsTheBuild | covered | pass | 4 |
| A test behind a tag | internal/cli/build_constraint_test.go: TestBuildConstraintRows/a test behind a tag | covered | pass | 4 |
| JSON and quiet | internal/cli/build_constraint_test.go: TestBuildConstraintRows/affected in JSON | covered | pass | 4 |
| A test with no constraint | internal/cli/build_constraint_test.go: TestBuildConstraintRows/affected in JSON | covered | pass | 4 |
| Skipped test files | internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/skipped test files | covered | pass | 4 |
| One skipped test file of another language | internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/one skipped test file of another language | covered | pass | 4 |
| No affected test | internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/no affected test | covered | pass | 4 |
| A skipped file that is no test | internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/a skipped file that is no test | covered | pass | 4 |
| The note in JSON | internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/the note in JSON | covered | pass | 4 |
| Two notes | internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/two notes | covered | pass | 4 |
| Quiet | internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/quiet | covered | pass | 4 |
| A test file with an ignored name | internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/a test file with an ignored name | covered | pass | 4 |
| A test file with a build constraint | internal/cli/build_constraint_test.go: TestBuildConstraintRows/a test behind a tag | covered | pass | 4 |
| A custom tag | internal/indexer/gobuild_test.go: TestGoBuildVisibility/a custom tag; internal/cli/build_constraint_test.go: TestBuildConstraintRows/a test behind a tag | covered | pass | 4 |
| Another system | internal/indexer/gobuild_test.go: TestGoDefaultBuild/each system has the same nodes and its own copy | covered | pass | 4 |
| A tool file | internal/indexer/gobuild_test.go: TestGoBuildVisibility/a tool file | covered | pass | 4 |
| The constraint changes after a sync | internal/cli/ignored_name_test.go: TestStatusAfterConstraintEdit | covered | pass | 4 |
| A constraint with a missing operand | internal/indexer/gobuild_test.go: TestGoBuildVisibility/a constraint with a missing operand | covered | pass | 4 |
| A name with an underscore | internal/cli/ignored_name_test.go: TestStatusCountsIgnoredNames/a name with an underscore | covered | pass | 4 |
| A name with a dot, and another language | internal/cli/ignored_name_test.go: TestStatusCountsIgnoredNames/a name with a dot, and another language | covered | pass | 4 |
| An edit of an ignored name | internal/cli/ignored_name_test.go: TestStatusCountsIgnoredNames/an edit of an ignored name | covered | pass | 4 |

### Not run

None.

## Verification runs

- exit 0: `mise exec -- go test -count=1 -run TestConstraintOfFile ./internal/indexer/gobuild/` (round 4)
- exit 0: `mise exec -- go test -count=1 ./internal/indexer/gobuild/` (round 4)
- exit 0: `mise exec -- task proto:drift web:test web:drift` (round 4)
- exit 0: `mise exec -- go test -count=1 ./internal/schema/ ./internal/uiserver/` (round 4)
- exit 0: `mise exec -- go test -count=1 -run TestGoBuildVisibility ./internal/indexer/` (round 4)
- exit 0: `mise exec -- go test -count=1 ./internal/indexer/... ./internal/query/ ./internal/uiserver/` (round 4)
- exit 0: `mise exec -- go test -count=1 -run TestGoDefaultBuild ./internal/indexer/` (round 4)
- exit 0: `mise exec -- go test -count=1 -run "TestGoImplementsCommonBuild|TestGoOverridesInBuild" ./internal/indexer/` (round 4)
- exit 0: `mise exec -- go test -count=1 -run TestStatusCountsIgnoredNames ./internal/cli/` (round 4)
- exit 0: `mise exec -- go test -count=1 ./internal/indexer/discover/ ./internal/watch/` (round 4)
- exit 0: `mise exec -- go test -count=1 -run TestGoBuildSyncEquivalence ./internal/indexer/` (round 4)
- exit 0: `mise exec -- go test -count=1 -run TestSyncEqualsFreshIndex ./internal/indexer/` (round 4)
- exit 0: `mise exec -- go test -count=1 -run "AnotherSystem" ./internal/indexer/ ./internal/query/ ./internal/wtindex/` (round 4)
- exit 0: `mise exec -- go test -count=1 -run TestStatusAfterConstraintEdit ./internal/cli/` (round 4)
- exit 0: `mise exec -- go test -count=1 -run TestBuildConstraintRows ./internal/cli/` (round 4)
- exit 0: `mise exec -- go test -count=1 -run "TestRenderNode|TestToolsNameTheBuild" ./internal/query/ ./internal/cli/... ./internal/mcp/` (round 4)
- exit 0: `mise exec -- go test -count=1 -run "TestAffectedNotesSkippedTests|TestBuildConstraintRows" ./internal/cli/` (round 4)
- exit 0: `mise exec -- go test -count=1 -run TestMatrix ./internal/indexer/capability/` (round 4)
- exit 0: `mise exec -- task test:golden` (round 4)
- exit 0: `mise exec -- task corpora:measure` (round 4)
- exit 0: `mise exec -- task corpora:drift` (round 4)
- exit 0: `mise exec -- task indexer:revision` (round 4)
- exit 0: `mise exec -- task indexer:revision:drift` (round 4)
- exit 0: `mise exec -- task test lint` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildVisibility$/^the_constraints_of_the_file_records_on_(linux|darwin)$' ./internal/indexer/ # internal/indexer/gobuild_test.go: TestGoBuildVisibility/the constraints of the file records` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildVisibility$/^two_copies_and_a_caller_with_no_constraint_on_(linux|darwin)$' ./internal/indexer/ # internal/indexer/gobuild_test.go: TestGoBuildVisibility/two copies and a caller with no constraint` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildVisibility$/^a_caller_in_the_other_build_on_(linux|darwin)$' ./internal/indexer/ # internal/indexer/gobuild_test.go: TestGoBuildVisibility/a caller in the other build` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildVisibility$/^copies_for_a_custom_tag_on_(linux|darwin)$' ./internal/indexer/ # internal/indexer/gobuild_test.go: TestGoBuildVisibility/copies for a custom tag` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildVisibility$/^a_mixed_constraint_on_(linux|darwin)$' ./internal/indexer/ # internal/indexer/gobuild_test.go: TestGoBuildVisibility/a mixed constraint` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildVisibility$/^a_system_with_one_architecture_on_(linux|darwin)$' ./internal/indexer/ # internal/indexer/gobuild_test.go: TestGoBuildVisibility/a system with one architecture` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildVisibility$/^no_declaration_in_the_build_on_(linux|darwin)$' ./internal/indexer/ # internal/indexer/gobuild_test.go: TestGoBuildVisibility/no declaration in the build` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildVisibility$/^a_tagged_file_calls_a_file_with_no_constraint_on_(linux|darwin)$' ./internal/indexer/ # internal/indexer/gobuild_test.go: TestGoBuildVisibility/a tagged file calls a file with no constraint` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildVisibility$/^the_owner_of_a_method_on_(linux|darwin)$' ./internal/indexer/ # internal/indexer/gobuild_test.go: TestGoBuildVisibility/the owner of a method` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildVisibility$/^a_constraint_that_no_build_satisfies_on_(linux|darwin)$' ./internal/indexer/ # internal/indexer/gobuild_test.go: TestGoBuildVisibility/a constraint that no build satisfies` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildVisibility$/^a_method_with_one_copy_for_each_system_on_(linux|darwin)$' ./internal/indexer/ # internal/indexer/gobuild_test.go: TestGoBuildVisibility/a method with one copy for each system` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildVisibility$/^a_type_with_one_copy_for_each_system_on_(linux|darwin)$' ./internal/indexer/ # internal/indexer/gobuild_test.go: TestGoBuildVisibility/a type with one copy for each system` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildVisibility$/^an_embedded_struct_with_one_copy_for_each_system_on_(linux|darwin)$' ./internal/indexer/ # internal/indexer/gobuild_test.go: TestGoBuildVisibility/an embedded struct with one copy for each system` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildVisibility$/^a_function_variable_that_each_system_sets_on_(linux|darwin)$' ./internal/indexer/ # internal/indexer/gobuild_test.go: TestGoBuildVisibility/a function variable that each system sets` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildVisibility$/^an_unknown_value_in_a_file_of_another_system_on_(linux|darwin)$' ./internal/indexer/ # internal/indexer/gobuild_test.go: TestGoBuildVisibility/an unknown value in a file of another system` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildVisibility$/^the_handler_of_a_route_on_(linux|darwin)$' ./internal/indexer/ # internal/indexer/gobuild_test.go: TestGoBuildVisibility/the handler of a route` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoDefaultBuild$/^each_system_has_the_same_nodes_and_its_own_copy$' ./internal/indexer/ # internal/indexer/gobuild_test.go: TestGoDefaultBuild/each system has the same nodes and its own copy` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoDefaultBuild$/^the_variables_of_the_go_command$' ./internal/indexer/ # internal/indexer/gobuild_test.go: TestGoDefaultBuild/the variables of the go command` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoDefaultBuild$/^a_release_tag$' ./internal/indexer/ # internal/indexer/gobuild_test.go: TestGoDefaultBuild/a release tag` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestSyncRebuildsForAnotherSystem$' ./internal/indexer/ # internal/indexer/sync_gobuild_test.go: TestSyncRebuildsForAnotherSystem` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoImplementsCommonBuild$' ./internal/indexer/ # internal/indexer/gobuild_test.go: TestGoImplementsCommonBuild` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoOverridesInBuild$' ./internal/indexer/ # internal/indexer/gobuild_test.go: TestGoOverridesInBuild` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildSyncEquivalence$/^A_copy_comes_into_view$' ./internal/indexer/ # internal/indexer/sync_gobuild_test.go: TestGoBuildSyncEquivalence/A copy comes into view` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildSyncEquivalence$/^A_copy_goes_out_of_view$' ./internal/indexer/ # internal/indexer/sync_gobuild_test.go: TestGoBuildSyncEquivalence/A copy goes out of view` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildSyncEquivalence$/^Two_copies_change_places$' ./internal/indexer/ # internal/indexer/sync_gobuild_test.go: TestGoBuildSyncEquivalence/Two copies change places` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildSyncEquivalence$/^The_constraint_of_an_interface$' ./internal/indexer/ # internal/indexer/sync_gobuild_test.go: TestGoBuildSyncEquivalence/The constraint of an interface` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildSyncEquivalence$/^A_type_behind_a_function$' ./internal/indexer/ # internal/indexer/sync_gobuild_test.go: TestGoBuildSyncEquivalence/A type behind a function` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildSyncEquivalence$/^A_method_in_a_third_file$' ./internal/indexer/ # internal/indexer/sync_gobuild_test.go: TestGoBuildSyncEquivalence/A method in a third file` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestLastDefinitionWinsAtModuleLevel$/^python$' ./internal/indexer/ # internal/indexer/resolution_test.go: TestLastDefinitionWinsAtModuleLevel/python` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestOverloadsResolveAsTheLanguageDoes$/^alternatives_under_\#if$' ./internal/indexer/ # internal/indexer/overload_test.go: TestOverloadsResolveAsTheLanguageDoes/alternatives under #if` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestLabelsDistinguishFunctions$' ./internal/indexer/mainstream/swiftextract/ # internal/indexer/mainstream/swiftextract/labels_test.go: TestLabelsDistinguishFunctions` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildVisibility$/^copies_of_a_method_with_different_parameters_on_(linux|darwin)$' ./internal/indexer/ # internal/indexer/gobuild_test.go: TestGoBuildVisibility/copies of a method with different parameters` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestBuildConstraintRows$/^two_copies$' ./internal/cli/ # internal/cli/build_constraint_test.go: TestBuildConstraintRows/two copies` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestBuildConstraintRows$/^JSON$' ./internal/cli/ # internal/cli/build_constraint_test.go: TestBuildConstraintRows/JSON` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestBuildConstraintRows$/^files_with_no_constraint_in_JSON$' ./internal/cli/ # internal/cli/build_constraint_test.go: TestBuildConstraintRows/files with no constraint in JSON` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestRenderNodeBuild$/^a_definition_in_a_tagged_file$' ./internal/query/ # internal/query/render_build_test.go: TestRenderNodeBuild/a definition in a tagged file` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestRenderNodeBuild$/^a_definition_in_a_file_with_no_constraint$' ./internal/query/ # internal/query/render_build_test.go: TestRenderNodeBuild/a definition in a file with no constraint` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestNodeListShowsTheBuild$' ./internal/cli/ # internal/cli/build_constraint_test.go: TestNodeListShowsTheBuild` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestBuildConstraintRows$/^a_test_behind_a_tag$' ./internal/cli/ # internal/cli/build_constraint_test.go: TestBuildConstraintRows/a test behind a tag` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestBuildConstraintRows$/^affected_in_JSON$' ./internal/cli/ # internal/cli/build_constraint_test.go: TestBuildConstraintRows/affected in JSON` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestAffectedNotesSkippedTests$/^skipped_test_files$' ./internal/cli/ # internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/skipped test files` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestAffectedNotesSkippedTests$/^one_skipped_test_file_of_another_language$' ./internal/cli/ # internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/one skipped test file of another language` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestAffectedNotesSkippedTests$/^no_affected_test$' ./internal/cli/ # internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/no affected test` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestAffectedNotesSkippedTests$/^a_skipped_file_that_is_no_test$' ./internal/cli/ # internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/a skipped file that is no test` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestAffectedNotesSkippedTests$/^the_note_in_JSON$' ./internal/cli/ # internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/the note in JSON` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestAffectedNotesSkippedTests$/^two_notes$' ./internal/cli/ # internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/two notes` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestAffectedNotesSkippedTests$/^quiet$' ./internal/cli/ # internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/quiet` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestAffectedNotesSkippedTests$/^a_test_file_with_an_ignored_name$' ./internal/cli/ # internal/cli/affected_skipped_test.go: TestAffectedNotesSkippedTests/a test file with an ignored name` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildVisibility$/^a_custom_tag_on_(linux|darwin)$' ./internal/indexer/ # internal/indexer/gobuild_test.go: TestGoBuildVisibility/a custom tag` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildVisibility$/^a_tool_file_on_(linux|darwin)$' ./internal/indexer/ # internal/indexer/gobuild_test.go: TestGoBuildVisibility/a tool file` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestStatusAfterConstraintEdit$' ./internal/cli/ # internal/cli/ignored_name_test.go: TestStatusAfterConstraintEdit` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestGoBuildVisibility$/^a_constraint_with_a_missing_operand_on_(linux|darwin)$' ./internal/indexer/ # internal/indexer/gobuild_test.go: TestGoBuildVisibility/a constraint with a missing operand` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestStatusCountsIgnoredNames$/^a_name_with_an_underscore$' ./internal/cli/ # internal/cli/ignored_name_test.go: TestStatusCountsIgnoredNames/a name with an underscore` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestStatusCountsIgnoredNames$/^a_name_with_a_dot,_and_another_language$' ./internal/cli/ # internal/cli/ignored_name_test.go: TestStatusCountsIgnoredNames/a name with a dot, and another language` (round 4)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestStatusCountsIgnoredNames$/^an_edit_of_an_ignored_name$' ./internal/cli/ # internal/cli/ignored_name_test.go: TestStatusCountsIgnoredNames/an edit of an ignored name` (round 4)

## Dropped

None.

## Lens notes

- verify: All four read checks of tasks.md hold. docs/LANGUAGE-CAPABILITY-MATRIX.md leaves out the limit on a constraint in a file of another language, which has no effect on the index because no language of the index has one.
- verify: The platform check in seedUsable (internal/wtindex/wtindex.go) repeats what NeedsFullIndex decides, so TestSeedFromAnotherSystemIsNotUsed cannot tell the two apart. The behavior is right either way.
- verify: TestHelperIndex (internal/indexer/gobuild_test.go) skips without its environment variable. It is the body of the child process of TestGoDefaultBuild, so it is no disabled test.
- verify: The sentence 'Declarations under different conditional-compilation blocks SHALL be alternatives' stands unchanged from the main spec. By a read of the code, it does not hold for Swift `#if` or Rust `#[cfg]`: duplicatesAreAlternatives (internal/indexer/symbols/hierarchy.go:212) lists only C, C++, C# and PHP, and ConditionalBlockKey (internal/indexer/goextract/conditional.go:17) knows only the preproc blocks and function_exists. It lowers no grade: this change does not touch that behavior, the proposal keeps the rules of other languages out of scope, and the main spec itself asks for one call edge to the first copy under `#[cfg]` (scenario 'Two conditional copies of one function').
- verify: The case 'copies of a method with different parameters' is the one that guards the Go check in overloadGroup: both methods have the owner Conn of conn.go and different signature keys, so a set would form without the check. Free functions group by file, so copies of Open in two files never reached that check.
- verify: This batch read no read check of tasks.md, and no row of prior.json belongs to its requirement.
- verify: unlisted-edge: a store of an older codegraph that has not been rebuilt still holds the reason build tag. IsSourceExclusion (internal/schema/exclusion.go:29) takes it, so affected counts those test files in its note although they were not skipped for their size. The note is true for that store and goes away with the first sync. The scenarios are read here as being about an index of this version, so no grade is lowered.
- verify: I5 names internal/query/search.go as its place. That file enforces it for JSON, with omitempty. The text forms enforce it in BuildSuffix (internal/query/render_results.go:148), nodeFacts (internal/query/render_markdown.go:138) and writeFacts (internal/cli/present/node.go:90). The behavior holds in all of them.
- verify: The defect of R-19 and R-43 is gone: both forms of node take the location in the list of the other definitions from ListedLocation, which adds the constraint.
- verify: This batch read the code and the tests of its four requirements and of design D7. The read checks belong to batch 1, and the indexer, the sync and the walk belong to the other batches.
- verify: unlisted-edge: a Go file with an ignored name that a git ignore rule also excludes, such as _draft.go under a *.go pattern, gets the reason gitignored. The standing requirement 'An ignored path is recorded as excluded' asks for that reason, so this lowers no grade.
- verify: The cases of TestStatusCountsIgnoredNames show which declarations the index holds through the list of indexed files, not through the declarations themselves. A walk that wrongly skips or takes in one of the files still fails them.
- verify: This batch read decisions D1 and D5 against the code. The code of D2, D3, D4, D6 and D7 belongs to the requirements of the other batches.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: A sync follows a change of a build constraint"],"WHEN only the build constraint of a file changes, a sync SHALL give the nodes, the edges and the file records of a new index of the tree."] | resolved | resolved in round 3 from fixed 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  | severity? should-fix 0.72 | The rules of D6 miss a caller that depends on a type with no edge to it. Files a (cgo) and b (!cgo) each declare T, embedding BaseA and BaseB, which both have Foo. mk.go has func mk() T, and main.go calls mk().Foo(). After a swap of the two constraints, main.go has edges to mk and BaseA.Foo only, not to T, so no rule parses it again and it keeps its edge to BaseA.Foo. A new index gives BaseB.Foo. The owner and class passes see equal facts, because the constraint is no fact there. |
| R-2 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: A Go reference reaches only a declaration in the build of its file"],"A call, a type reference, a read, a write or a method owner in a Go file SHALL reach only a declaration whose constraint holds in the build of that file."] | resolved | resolved in round 3 from fixed 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  |  | D3 narrows the lookups of the view, but goSelector takes an embedded struct from the hierarchy with no such check. db.go with no constraint has type DB struct { Base }, and base_linux.go and base_windows.go each declare Base. On Linux, DB embeds the Linux copy, so d.Base.Inc() in use_windows.go records a read of the Linux Base. That read crosses builds, and I3 does not hold. |
| R-3 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"The first sync with the new version rebuilds each store one time."] | resolved | resolved in round 3 from fixed 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  | severity? suggestion 0.65 | No requirement of the delta specs and no read check carries the item about the one rebuild. This is a gap in the artifacts and not in the built behaviour: the standing requirement 'A store from an older indexer is rebuilt once' of the main graph-index spec already gives it, and task 5.4 raises the revision. |
| R-4 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D3: A reference sees the build of its file"],"Two more places read declarations without the resolver and get the same check"] | resolved | resolved in round 3 from fixed 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  |  | pap-3: D3 says that two more places read declarations without the resolver. synthesizeOverrides is another one: it pairs methods over the whole graph, and D4 covers implements edges only. When Conn has Close in close_linux.go and in close_windows.go, and a struct that embeds Conn declares Close, the overrides edge goes to the copy with the lowest id. That can be the copy of another system, and an edge of today then moves to it.; pap-4: D3 says that two more places read declarations without the resolver. The hierarchy is another one, and it makes overload sets of Go copies. Two methods of one type in files with opposite constraints have one owner. When their parameter types differ, overloadGroup takes them as overloads, stores an overload_set node, and replaces the contains edges from the type to its methods. The one scenario tests functions of two files, which have different owners, so it does not see this. |
| R-5 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D3: A reference sees the build of its file"],"the values that `bindings.go` follows from a function variable to a function"] | resolved | resolved in round 3 from fixed 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  |  | pap-5: D3 describes bindings.go as following values, and checks those only. At head it also judges each write. A write in a file of another build with an unknown value, such as open = makeOpen() in init of a Windows file, or with a second visible function, still counts. A call open() in a file with no constraint then loses its derived call edge of today, although its build has the target.; ped-4: The check in bindings.go has no case that fails without it. Each planned scenario with a function variable puts the variable and its value into one tagged file. A variable with no constraint that two tagged files write then has two values, and its call of today goes away. |
| R-6 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",[".openspec.yaml","goal"],"The stale check and the watchers use the same rules as the walk."] | resolved | resolved in round 3 from fixed 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  |  | The goal asks to keep the stale check and the watchers in step with the walk. D5 gives the walk a rule for names with _ or . and leaves the other two without it. An edit of _draft.go then makes status report a stale index and starts a sync, for a file that no sync takes in. D5 gives a reason for constraints only, not for the name rule. |
| R-7 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/graph-index/spec.md","Requirement: A Go reference reaches only a declaration in the build of its file"],"a method owner in a Go file SHALL reach only a declaration whose constraint holds in the build of that file"] | resolved | resolved in round 3 from fixed 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  | severity? blocker 0.62 | ped-1: The calls edge of a Go route goes to the handler with the lowest id over all files. No task gives this lookup the build check, so a gin route in main.go can reach the copy of its handler for another system.; ped-3: goSelector finds an embedded struct through the hierarchy and View.Name, which D3 does not narrow, and the call then gets a read edge to it. A linux file that calls c.base.close() can read the struct base of base_darwin.go. |
| R-8 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/source-discovery/spec.md","Scenario: The constraint changes after a sync"],"`codegraph status` reports that a sync is recommended, and the sync keeps the file in the index"] | resolved | resolved in round 3 from fixed 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  |  | The THEN of `The constraint changes after a sync` is about the output of status, and its covering task compares only edges of the graph in internal/indexer. No task names a step that reads the sync advice for a file that got a constraint. |
| R-9 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Goals / Non-Goals"],"An edge of today goes away only when the build of its file does not have the target."] | resolved | resolved in round 3 from fixed 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  |  | synthesizeOverrides takes the first method of a supertype with the same signature key, in id order. When close_linux.go and close_windows.go each declare Close of Base, the overrides edge of a type that embeds Base can move to the copy of another system. D4 checks only implements. |
| R-10 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["design.md","D3: A reference sees the build of its file"],"`CandidatesIn`, `TypeIn`, `Members` and `GoFieldsNamed` hold only declarations whose constraint is true in the build of the file"] | resolved | resolved in round 3 from fixed 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  |  | D3 narrows four lookups, but no scenario calls a method with a copy in another build, writes a field through a receiver of unknown type, or refers to a type with two copies. TestGoBuildVisibility stays green when Members and GoFieldsNamed are not narrowed. |
| R-11 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["tasks.md","2. The full index"],"The case of the environment sets the three variables with `t.Setenv`."] | resolved | resolved in round 3 from fixed 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  |  | The environment case sets the three variables with t.Setenv. go/build reads GOOS and CGO_ENABLED once, when the process starts, and GOOS cannot change runtime.GOOS. The case passes also when the code uses build.Default, which is the fault that D2 excludes. |
| R-12 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D6: The sync"],"A store with another value is rebuilt, by the path that rebuilds a store of a lower revision."] | resolved | resolved in round 3 from fixed 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  |  | Three commits write Meta from an empty record. No test syncs again after an incremental commit or after one that refreshes only modification times. If one of them loses platform, each later sync rebuilds the store, and the equality tests still pass. |
| R-13 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["specs/graph-index/spec.md","Requirement: A sync follows a change of a build constraint"],"a sync SHALL give the nodes, the edges and the file records of a new index of the tree"] | resolved | resolved in round 3 from fixed 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  |  | No sync test swaps the constraints of two copies of a type whose method is in a third file. The scenarios have none, and the property model writes each method into the file of its type. The contains edge of the method can then stay on the old copy with all tests green. |
| R-14 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["specs/graph-index/spec.md","Requirement: A file record holds the build constraint of a Go file"],"together with the system and the architecture in the file name"] | resolved | resolved in round 3 from fixed 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  |  | The requirement joins the system and the architecture of the file name, but no scenario and no case of task 1.1 has an architecture in a name. A reader of names that drops the architecture passes TestConstraintOfFile. |
| R-15 | 1 | 3 | should-fix | deviates-design | drift | ["artifact",["design.md","D1: The constraint is an extracted fact of the file"],"It joins the `//go:build` line, or else the `// +build` lines, with `cgo` for `import \\"C\\"`"] | resolved | resolved in round 3 from fixed 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  | scope? in-change 0.70 | D1 has the new gobuild package find `import "C"` in the source bytes, but pass 1 already lists the imports of each Go file, so the change adds a second Go import reader. |
| R-16 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D1: The constraint is an extracted fact of the file"],"The lines count only above the package clause, by the rules of the go command."] | resolved | resolved in round 3 from fixed 9db95912487f489cc730b35bb36d230232e66a1a | 1 |  | severity? suggestion 0.61 | The design names a library only to parse and evaluate constraint lines. Finding the comments above the package clause (BOM, block comments, blank lines) is left to hand-written code, and no alternative such as go/parser is named. |
| R-17 | 3 | 4 | blocker | in-change | unmet-requirement | ["path","internal/indexer/resolve/types.go",134] | resolved | resolved in round 4 from fixed c98e01b78af168f824790115976c7f8e545b84b2 | 3 |  | severity? should-fix 0.62 | A struct that embeds an interface gets a declared implements edge with no check for a common build. With `//go:build linux && windows` on never.go and `type W struct{ Closer }` in it, W gets an implements edge to Closer of a.go, but no build has never.go. |
| R-18 | 3 | 4 | blocker | in-change | unmet-requirement | ["path","internal/indexer/resolve/units.go",631] | resolved | resolved in round 4 from fixed c98e01b78af168f824790115976c7f8e545b84b2 | 3 |  | severity? should-fix 0.75 | In a file with `//go:build linux && windows` that declares Conn.Close, `W struct{ Conn }` and W.Close, W.Close overrides Conn.Close, although that constraint is false in the build of the file. The code follows D3, and the requirement lacks the exception for a declaration of the file itself. |
| R-19 | 3 | 4 | blocker | in-change | unmet-requirement | ["path","internal/query/render_markdown.go",324] | resolved | resolved in round 4 from fixed fc0021b244959b997064ff19b50c01e3b678fa17 | 3 |  | severity? should-fix 0.90 | node drops the build constraint of each definition that it prints in the list 'Other definitions'. That list takes every definition after the 16th, and every one past the budget of 12,000 bytes. So with a long Open in open_cgo.go and another in open_nocgo.go, the second one appears as '- `Open` (function) — open_nocgo.go:3', with a location and no sign of !cgo. node.md tells the reader that a file with no Build line is in each build, so the output misleads. The styled form has the same gap. |
| R-41 | 3 | 4 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A Go type implements only an interface of a common build"] | resolved | resolved in round 4 from fixed c98e01b78af168f824790115976c7f8e545b84b2 | 3 |  |  | the requirement 'A Go type implements only an interface of a common build' is PARTIAL: The scenario holds and has a test. The sentence "An `implements` edge SHALL connect a Go type and an interface only if some build has the files of both." does not hold for an embedded interface. Input: never.go with `//go:build linux && windows` and `type W struct{ Closer }`, and a.go with the interface Closer. No build has never.go, but its file gets the default build and sees a.go, so Types emits W -> Closer (types.go:134). Only the synthesized edges pass HasCommonBuild. `## Not covered` does not list this input, and the spec has a scenario for such a constraint. See ver-1. |
| R-42 | 3 | 4 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A Go method overrides only a method in the build of its file"] | resolved | resolved in round 4 from fixed c98e01b78af168f824790115976c7f8e545b84b2 | 3 |  |  | the requirement 'A Go method overrides only a method in the build of its file' is PARTIAL: The scenario holds and has a test. The sentence "SHALL go only to a method whose constraint holds in the build of the file of the first method" does not hold inside a file that no build has. Input: never.go with `//go:build linux && windows` that declares Conn.Close, `W struct{ Conn }` and W.Close. The file gets the default build, where its constraint is false, but it sees itself (view.go:41), so W.Close overrides Conn.Close. That is what D3 wants, so the sentence and not the code is wrong: it lacks the exception for the file itself. `## Not covered` does not list this input. See ver-2. |
| R-43 | 3 | 4 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"Node shows the build constraint of a file"] | resolved | resolved in round 4 from fixed fc0021b244959b997064ff19b50c01e3b678fa17 | 3 |  |  | the requirement 'Node shows the build constraint of a file' is PARTIAL: The sentence '`node` SHALL print the build constraint of the file of a definition in a line `Build` below its location' does not hold for a definition in the list 'Other definitions'. Input: a function of more than 12,000 bytes in open_cgo.go and one of the same name in open_nocgo.go. node prints the second one as '- `Open` (function) — open_nocgo.go:3', with no constraint. The same happens to each definition after the 16th. Both scenarios hold and have tests. See ver-1. |

## Reviewed files

| path | content | patch |
|---|---|---|
| .changes/unreleased/Features-20261229-114459.685338000.yaml | 005e1dd46136020b824ade5b0d07412e677e3a7c | sha256:d7fee65334ff0e25454bd8861b8d45b1543004ce9ec342d93150e295f79b49d5 |
| .changes/unreleased/Fixes-20261229-114459.939679000.yaml | 35c8d58b1a0b101a9537d40146bf96c01023d31d | sha256:1775bf268894f0f670717650ea52322e351671b58bdc04fee1096e5180193e5f |
| .claude/skills/codegraph/SKILL.md | 6a6d0fc80a7fc63f971d4733780d2f64421fdeb2 | sha256:33942295be0470170bd1b88a2e9b19b8dce9e428c22ca9ca6a8edab42eddf4c9 |
| .github/workflows/fuzz.yml | cdfa1012997081b80961387171cbf6bbafe9ad2f | sha256:70a69e6e0217944771da5a0ccbe3976440aa23e79a333363d78bd092ea7266ea |
| corpora/observations.json | b3cdee0c3b26d13a5691b19c0ff995d7accb58e2 | sha256:33faceaad72a1036eaf3a528dfae79170aaf0dde7a7d6601b29c05a980e2361f |
| docs/CLI-REFERENCE.md | cfc64a65e65b4b71f639b3e6265a69038d0baf81 | sha256:6f761a33cc40c29f05db9513b5a59aeaf3be445ee167a98ee60af69868f8784e |
| docs/CORPUS-MEASUREMENT.md | 87f9d647e9645454f2a39e77ad85511933e9d3aa | sha256:6649719200310f9245b4612f39597defb29193a254a023ee7d0185a164a76d1e |
| docs/LANGUAGE-CAPABILITY-MATRIX.md | b34c888620de31f7a1c07ab6f70ba1e4b425cd2d | sha256:06263ef2ea0c32c036e5c85d1c5ceb6df5e8eb3622deae3a8baa905bf6b64451 |
| internal/cli/affected.go | b926b3578fe1b16e43ff22201159f379bb777749 | sha256:9e814d7bcbdb6874f511ad09c865516fc01fef431e3b10c0a405333941a41c7b |
| internal/cli/affected_skipped_test.go | bdb35c2400f4f35ec4fc611580fca2cbbb327210 | sha256:a843f2ea29fc2fb382404f48919533411e4ed5b36f9ea4e2f5cf1838ccae8098 |
| internal/cli/build_constraint_test.go | 910bc1df2b332c7f2e218333a98a2c285b989a86 | sha256:784faedf7ef40cdc64ebac2ccae6880c56d33ea22d97907e4382d2bf5e5451eb |
| internal/cli/cli_test.go | 2516d50d7ceb6f3bcf7500af35d9bdcc46547e8b | sha256:18cc85302c8c726fcd3ebf34dcbfe91160144bbf3f2aa903a5e6473d237de796 |
| internal/cli/ignored_name_test.go | 97b5effdcb2d4d4f42e99ce7c9150db80c943e6b | sha256:5c52ef6d3912a5e1767ecad51b1773447ec8bcf5c3cb7d503a9b8859989ef5cf |
| internal/cli/index_test.go | 11cc94b04bedaeb7be69e05912b41f37a1aa09e0 | sha256:a438ef42f4629582aac33dae60801ac06bf64b7bea6e968d0f57a68b2b0caedb |
| internal/cli/plain_golden_test.go | c9e262912d5f210c1448d673ff9b0de54112ac7a | sha256:91717a2e6517b2ef337f75808b4b22b1a2021de4fa13a4d9af24558a6271f5ca |
| internal/cli/present/node.go | 87a1ca93be2e69a2369ccd85b82de86d418ecfb3 | sha256:845054c6663ef5bc1180609d981a991a6d77fb187dd82aff3d2a69755ab34ad0 |
| internal/cli/present/node_test.go | dc0eb30693214cb67b0dcf8c989ce70300bda260 | sha256:7156acf0a9004f486277d4095f012095e5daf107aa3b84103645f6e4e602b570 |
| internal/cli/present/results.go | 8f6a2062f2f957015c8b480575ba23f8e2bc20ad | sha256:0542045265eeefc9fc0d1fbfbec4c6d98fd453664a8592a6f70773b73cc40ceb |
| internal/cli/present/sanitize_render_test.go | 5baa27eaec1628b7a67fe0ea8a34abb7a70bfec3 | sha256:2584cbdb728c60c1bb9f6dbcf55142b2b637b2c182a6b02657c90a40aa384caf |
| internal/cli/query_cli_test.go | 93d9179b3e7667647e1d63717a93aa8f5deb3fef | sha256:468e9e68238ed3ff7059635e3d194df1cd52aa161d2012eea4f605a10c7fd7f7 |
| internal/cli/serve.go | 6ddd08f0724036debb3bfd5f6e6df7f052ab1926 | sha256:5bf68be49f905ff8c80a6623631e80fb0f5dfdad12444c8fb84fb8a7a47c9cef |
| internal/cli/status_skipped_test.go | f1dfb416880c0b3e08c3dad0743c2f6fc775a2d8 | sha256:cd6551e8dd8926f56de01ce3c8cd1ce0b16d10f0e323bf72ba2d610871a73260 |
| internal/cli/testdata/plain/files-flat.golden | 39045caa9944ee6948f9f1bcde71a78eb874a3c1 | sha256:dcd211a6c2307daee15114f2439af663e59f12650e5d26284cbf12b07a9e835f |
| internal/cli/testdata/plain/files-tree.golden | 52ce91fadd11706962019243772c7f4f280de11f | sha256:dcd211a6c2307daee15114f2439af663e59f12650e5d26284cbf12b07a9e835f |
| internal/cli/testdata/plain/index-force.golden | 4e1792962483e53f47e1d4efd6bc1aa99b4cf7b9 | sha256:628e2f48f1b2c2d4ccbaf65cff94e8f719966fd58002c8775666fb53b8df1b72 |
| internal/cli/testdata/plain/init.golden | d0bd922ab0d1e4d0d50f8ed7599263bbe31d271f | sha256:628e2f48f1b2c2d4ccbaf65cff94e8f719966fd58002c8775666fb53b8df1b72 |
| internal/cli/testdata/plain/status.golden | 62b5291a4a75f0ec25314278bf6bda4f699eb5a5 | sha256:9356e331e06a9ecd5774db34013e8b7289d89bd8f42c8f8b1832d18b323d3f19 |
| internal/cli/testdata/plain/sync.golden | ef99fd9ff5b519069bfeb3c8cdd19d24856448a4 | sha256:628e2f48f1b2c2d4ccbaf65cff94e8f719966fd58002c8775666fb53b8df1b72 |
| internal/gencorpus/gen.go | eafa2eb19fa7545108ca7d5d439076eadf49990f | sha256:63b7d3c7723feb4ebd64b16500d30d56ef615b3bbd228610dfe184c802900b2a |
| internal/graphstore/storetest/storetest.go | ba672553a41b234a8c5cd7f3d0a96390b4a49238 | sha256:7ed9b4e5fa64559787a914fd6aa501f2de292b3a8a2b141253f93144fec5703c |
| internal/indexer/bindings_test.go | a86a813d70f7c8f7e50b4c9fb23dc0de99a669ad | sha256:aedc529a2d90809cea6434b2225386b77f5f4bdbd015897a40ea00c3ecbfab3e |
| internal/indexer/capability/matrix.go | 71d7a713a47fde2621781d99684837a6a661cc41 | sha256:6ff597d12c05eeab9809ac6587542372212dbd246b7c64f4ef1e8e271f4d1ea9 |
| internal/indexer/coverage_fixture_test.go | aa34e6f5c1aa5395bc05aac150ffd524c139d81f | sha256:c5e9d4b9f65d8c78bbe55573fe8a4311934cf10d1c836870cd1534676cc0bdfd |
| internal/indexer/discover/dirfilter.go | d9dbc8615182a5e3643430632bafd70a7bcbf830 | sha256:de865d51dddd0e6656551b17d02c76abd57b42852f3feebbe9fb8b76173cefea |
| internal/indexer/discover/dirfilter_test.go | a3321127a045b4890894bcb0a0076f9a744462db | sha256:9be73d7de04c505f0cdd98962e61b77b1be1198e4d75cf344128c02ef3bf5c30 |
| internal/indexer/discover/discover_test.go | 7475ed760f6a919fe717b7f82674d5a1890e84b5 | sha256:865b63b66c54bad613844dbfa6c7aa4a382d7ae71db0d8db4fa6965081dc7f15 |
| internal/indexer/discover/discoverexclusion.go | cd88f22b2d33e421e056463c5fce036e68b33482 | sha256:8e1ccc9e621e447878a276ffd04d6501e27bf822d37f5700a16db5ac686ce928 |
| internal/indexer/discover/discoverexclusion_test.go | d2c39d06ef71dede630abb876e81ca6fe0c9936d | sha256:86941c17c9348326d00c783eda5a2e27afcace1cd1b137f230ac2a6e75e7acc4 |
| internal/indexer/extract.go | 7bc0dabe048621deceb75fb6dd61d850f0b96740 | sha256:0f4ab9d1490c0e7a99959d1eaabdcbd5e6b72736ba3c7666d2d2cbdc81c136a0 |
| internal/indexer/fullindex.go | 09ab2618185de2fc27cac1ec85e0ea691d7547e3 | sha256:44183c5dbb32351328ce26f3b85a41d971479370b51b177eaa7c9d18c50802d0 |
| internal/indexer/gobuild/gobuild.go | b951276f0b13b2ebe143110a76644d66d9832846 | sha256:121238ce217137494ced5864606d54c9d46a2a408b258cb84d10e66c404334e5 |
| internal/indexer/gobuild/gobuild_test.go | de3141c74d1a13db89abdcca1c3a41b5304bb86e | sha256:9d3f4fe9615f1ac279293b5be009813d954016cf6172343a58d883b629790a99 |
| internal/indexer/gobuild_test.go | f3015b0245199e2bdd416d97af9a459d96958f0c | sha256:63cd8b4efb671f15b70001613e9b573e0ed42a1ca7da094fe0c7dcdb73e66d2f |
| internal/indexer/goextract/types.go | ed5c8ff9ce6d5f1c298ad930963155eca1c08109 | sha256:b0985335696c9a64f5a2b4b37e6da41c6219aab5b5fc0b031b3cefa98cd4d093 |
| internal/indexer/helpers_test.go | 28eceecd3e8f0488a8039bd586a550054a2a0c82 | sha256:094fcb637ef96aebb376f122f67c9ea0f17504975dabe7fa09dfcc8e2affb5ad |
| internal/indexer/link_golden_test.go | 14dd23dc62f16303a81a06045d0814700b84ba69 | sha256:51fa27bb14741e16044bbe4719847de71c759e9f372cade6ce8bfdd9a1a48b16 |
| internal/indexer/pipeline.go | 266f2b9c6f1da3324a73e21f7bdff69269e5ddc0 | sha256:d07a247458c633282783ace3cdfd8b76410884cb5095d825a15e8b010d288199 |
| internal/indexer/resolve.go | a4683f4c442ebffa4600c6b88c1408201b45622a | sha256:dfb95bfe1969ff847e8005698dbcd987991b87d7e3f8c15de8e9bf31972a6e3b |
| internal/indexer/resolve/bindings.go | 6eef42292d2305b368c6851e99e965b83ab684de | sha256:92816a13b51a75ac9f83a79f4c1ede84527ec511fa1c11e1fc1ef71a93b521a6 |
| internal/indexer/resolve/calls.go | b0e87e8cdaacf9d4671e40fe0893e96b31e7deb3 | sha256:2e9e44b3e04811665f2a2482223e9c8776092f683fedc3748ec293ceb6141bc9 |
| internal/indexer/resolve/receiver.go | c1ce59dd125c2abe618d2981f60527a18321598f | sha256:e98ea6701f39d1ca3b8a90e546d4d4b9143d0636b9db5066cd47c1742413e4c0 |
| internal/indexer/resolve/resolver.go | a6e379aabfa58f44a1b6daff5504703589b2b937 | sha256:e377d6b7d563bdeab55dedeca9ddcb347578def2dc6adca0acf7745f4dc470dc |
| internal/indexer/resolve/types.go | 1b234d889193b5e42bf6550f13cb7f2e0b7423b4 | sha256:2a4acb00388d8b6a1ae02486497837d3822bb20b3c357fa99ea0387560bd6564 |
| internal/indexer/resolve/units.go | 31468af82453f9549d5a686ca60c626ff86ae340 | sha256:69168722686b834e252ecdb0d5c9613c0eb6c7c1a892161733618575734e9ab2 |
| internal/indexer/routes_detect.go | 1afaca4202422f46369b3c8c539d5b58ffb51614 | sha256:8d89cde544fae1562cd18b9383a22e1d7658110e9303f5bff6e5e591e143ba74 |
| internal/indexer/storeview.go | 839519373d8775d29b8b0110ab9ef51a76524578 | sha256:ed281d6e3e82f95bcd689b380d731d695deeeae5635493ad7953969ab920a133 |
| internal/indexer/symbols/builder.go | dd5bb9d8c9694871252012b36852dd1ececc98c1 | sha256:4e0b9f92f1b4857084e8bf8b483a69dfc9217b39842b3e969b3eda1772ea2ffa |
| internal/indexer/symbols/declarations.go | 110726f224fe3a81126cac1eb83c88e75b20bba3 | sha256:b136fa82a850bf746aafed2c7345633da4632b12cdc135b500df2a2d1e5aa8de |
| internal/indexer/symbols/hierarchy.go | af48deae60242f868bfcd6432e3b3e909141e69e | sha256:59a9695caa4b8c3bebeac95faa3dcdcca20eecf07348daa59f5c6cfd83d7c8e0 |
| internal/indexer/symbols/view.go | a322b23931d3eff68cbb3f7529942515250f8ead | sha256:8388ebb289e9a7ed23054bbb6a0dcd7efbfc8082f5569d1ad4136a9861598e5b |
| internal/indexer/sync.go | 53b5bcc128a8917ade21ba56f21fca221054b581 | sha256:8471884e6e6c8c06d7f61af8a24ec3f160071969dc12f73295a69369274c0a90 |
| internal/indexer/sync_cinclude_test.go | fabbaf7ba5f9b495641eda8d8083dd147275db02 | sha256:0926924cae2778b9f3316dcecee8b93d07749f17327ecce17d1c869a677109d3 |
| internal/indexer/sync_coverage_test.go | a0a47167dc9b61ee50786b5c42427d534871cb63 | sha256:579c1d80bb393c4aae25d81f905adbcdbbdfd659926f881c20083fa320c1d2ad |
| internal/indexer/sync_gobuild_test.go | a31f0eabfc6e82ab47a1debb385efa853d8471df | sha256:b76377885cb8e620f559f69b4026728cd473d3462204f4e4d29b6073e7fce8a5 |
| internal/indexer/sync_overload_test.go | 77242bc284f2875e9c156148f6c19a73b233f929 | sha256:8bc8e28b3531bb2aa5439e31629ca13e06fde26d678144cb1b2845a5daac1bbb |
| internal/indexer/sync_property_test.go | 5e94299103369a984a3d87c336048a29f078b52a | sha256:53dc926a723c32e889eef99f9b7c81e6c4c7d7e14e6b9c61f86676905c87957d |
| internal/indexer/testdata/coverage/_tagged.go | ac83f84a49cab6964bc6708c1c0e6ce4b92cb6fb | sha256:b80b0807f928e0ad715fe09bbe9738308f6edf777c0fa34700bfc064f1bdabb1 |
| internal/indexer/testdata/coverage/tagged.go | absent | sha256:bb83c6f9afcfcb92aadc2520c99c0d159283ccdbf127d9ae4d0620a155125b6e |
| internal/indexer/testdata/gofixture/skip_linux.go | aa178c40605f9fe807cfb01161829d95f69274e3 | sha256:de52dd68fc6881a36a74b53a3ae4723dce1d25bbede4db19e5a42e8ccd3a4902 |
| internal/indexer/testdata/link/gofixture.golden | 93a0f46823598e887390ff1a3b6dd947ac0bbe9c | sha256:1b0abdd027b7ec2086a28a9a679356f925074285abe01641db64d15ba2cfb11b |
| internal/indexer/testdata/link/repeatfixture.golden | cdf2a2638da2facd54b9555e82eb9a1e18d05b6c | sha256:82cb6c1fa1dcab45b3d22f7b0182aa03275185d7c70bd6df6b20a7f295fe2cc9 |
| internal/indexer/writer_lock_test.go | 35aefcaafe5e23fb1e7118fb51779e5255d9188d | sha256:afb4eaa99ead64f686bdc3cee63bbf9bd9657ec5b27e70d27dfdb5792c7c3d21 |
| internal/mcp/build_constraint_test.go | d9f1fefbdd224835899fccf9da3d78b989820a61 | sha256:57ba96ed51f33043431ff7c6f3bec543cf60c1e76b782a7443fedb5095c1c45e |
| internal/mcp/resources/callers.md | 5b0134d3217c738e48d4d799cf95f63def2e8de4 | sha256:0ca006e5f555609022f581432f5561caf29939e0526b579b9e297c909e6feaaf |
| internal/mcp/resources/node.md | 44c54e2453b87f7902111c1edf5f7436b8e9eb71 | sha256:9c38ab5ebcfac11516914b9876f4abbd0ac0e066dda92efdfbb3925952a7fde2 |
| internal/mcp/resources/status.md | e27350cbfc40d6d26080d8e97fbb734a9c680f28 | sha256:4df26e3d58c132e6de743c66a535115bfdc392b111c16ed69d9b6741b01146fa |
| internal/query/coverage_test.go | 8bf90927e648d9a00c59431f2cc233f6bd898611 | sha256:51a690eb5b164af2ed300bc1daa9c665a41f916cd79d85f6683142fe45bb8302 |
| internal/query/detail.go | a2917b49b31025057bdab69f51abf12082583e24 | sha256:9c78829682f13128f8ccfa89c891cdff00de85899b88f3e85076d3b579461a30 |
| internal/query/files_status_test.go | 4911f672edadb43f9957655900782fb45e0de154 | sha256:853016ad2cc1ba7ac12f37c1e0e158af71a14381d53c2e122159d1857e11dc4b |
| internal/query/node.go | 79195953d18a6aad81b06ab18ba89685a506004d | sha256:276c6a72418fea531af1c0ea22342a6cef58c36fb6577b5dd46a491a248b570d |
| internal/query/overloads.go | de40ca5de40af5e11d2d1981b1185ca15162f25a | sha256:c86b48dc075897f0695eadf6bd3632c6c7306477ece8cbb1d17d4461f8230ab9 |
| internal/query/render_build_test.go | 7c218e36b4fd79ace805c9caf6be30c768642aa5 | sha256:8fbb99e4eb24c79508f70fe1f3a2e174a9aa058f851e186659e49e9c819997bb |
| internal/query/render_markdown.go | b8eea2f913d5ea9ebc9c23ab55a045c24f98d3ff | sha256:3eb7c9c81c1b729f5b2df80783a6c903ab2fe742abb40fefcf1799a50803f7b6 |
| internal/query/render_markdown_test.go | 447319f3dee503e3f98997be75eaf5e26323a999 | sha256:c34c497ece884144022d095fa290119e805ec05098f7846544975e31f7cd2d41 |
| internal/query/render_module_test.go | 7ae538ba828bb3c1aeb707fc49d5fa542b14e00b | sha256:e4be559bcccde7a624f99545deb2b407b10a6367ba4d94364851288dde5565de |
| internal/query/render_results.go | 352689900c0c89de0be9b75ebbd9be7ea835f092 | sha256:6073b49dc23f2324195c9a2d9943c9728d645e3ef825ac9b30a48d305655c4fb |
| internal/query/render_status.go | 9f12b9932e48e038577a57808955d9794d576e15 | sha256:0a0a7b16503e911036c6706dd88a3dd01d7a8d2e602c979c1d9da1a550c89fe0 |
| internal/query/search.go | 3d7086bacf189ab9397f1b0c8e0b5f552461b489 | sha256:306011badc6dd03cf04bbc4b705639df935e4a8fad1951d5231477285d1722b7 |
| internal/query/skipped.go | 377c4bf620954ec7d42abeb47b2f30e2463bc7ce | sha256:ed84f3e40a901bc651b96e8f883c48f4aec31168dde10519a7f1fd4fbda4638f |
| internal/query/status.go | bbb1874da56708229210c77f306e9236f7a2d209 | sha256:33b40c5c510dbea5dd91d1e7d774d0e68cad4b28e36e531016844c45a7ecddf7 |
| internal/query/status_revision_test.go | 8b870378d278cd3053c98cb4c53a0543ca227e69 | sha256:d3d9a732b9ffd42bba16660234ea10b0713bfbb88b15c33b007e55445093906d |
| internal/query/status_staleness_test.go | 713759ddbd9ae0cc1e858cc079ee27c7bf65ccdd | sha256:8af971dbf3e4c6abe9c76896d47f188a4ece85271e8ddde5d43c4d9b5bcd043d |
| internal/query/traverse.go | 579d07f4f061aea44170e3ecea842423206cb0ab | sha256:17b2bf04c3acf09be393acc3740835646b3c45b46171449b66ff25ee14aefebb |
| internal/query/traverse_test.go | bde3ae7b940d9c61521dadaf03febc11fa17b61b | sha256:740603ad4b59a66fbc86c578e43bf387fb921ce94112f996a507d16115a2fdf1 |
| internal/schema/exclusion.go | 6dbfbbe6d759f998719f50eb41e96131556218b2 | sha256:7ea0b9dc930b1ed2d6c3cc53845ec99af50d3b071cebef01b2b3a6c7bdfdd0ef |
| internal/schema/exclusion_test.go | 0319064e434fc1ad8fe83d569636277bd6283de5 | sha256:925650453ec2b9e292d09db1715a0f3c9ad02cc6e1a095aa9d91ef7033f2f5f5 |
| internal/schema/extractor_revision_gen.go | 82d5421408398f953dd746a5cf219e0b7f7a24e6 | sha256:e3a1d92185efb197b4e6f51722a019318a4b72e06684aa5793eba6458d117f2d |
| internal/schema/graph.pb.go | 5be65ec574df3c4bfe855ad9e0a3ead41a05dae2 | sha256:21201c98eee7244110ee89fe1343c9f3e0fafc05c575b55fffe8692764efbb8f |
| internal/schema/graph.proto | 04c4efa3f38940714550511cf957f1793f985578 | sha256:2c858284f9a3bae657c8327fc9256b4b16f5f98df10bfafcd06ea44245a92794 |
| internal/schema/meta.go | 19b369ce682f393cb974bbb34e70e67b24309900 | sha256:f65cb42663bbcaffeb6dc22b33061e459fd5767a091e8be978ba189b37054431 |
| internal/uiproto/uiv1/ui.pb.go | 54d1642f5c4c9389cb9b3126e155802a5e665a98 | sha256:eba2eedd1126c15a038c526174b0b8e36ae0783b80e294bd5f61a3da575a34eb |
| internal/uiproto/uiv1/ui.proto | 5da4eafe4b3235caa581db17a6518f8c182c0090 | sha256:a973dfa5c287fe9eaca90e6f7ee2f27ba7db7eb7497a59b742cfe76859a12ec0 |
| internal/uiserver/coverage_test.go | 854400f83fbb523356c6dbd40042aefce0633672 | sha256:1f1144a6b70e45ae7628688afc794f1d1d5d44c9adb41c6a3b57491135cb1933 |
| internal/watch/watcher_fsnotify.go | 76554a36e4cdf093ca091732eadf6de71949f2b9 | sha256:d0e965c2d89e0ed3f8c0ab28d9b7e1dac5b996308d138fce8de13d5be6d9a061 |
| internal/wtindex/prepare_test.go | b37f188cef228a76ca2ffb7da4ca911266a2826d | sha256:266ef6f6e7609f8fa73889a4d0647af1fd635bab776cf67c8ab5d02a65d2c060 |
| internal/wtindex/revision_test.go | 766c798c8d3a16a944a0d90bbf12ff7e7142d965 | sha256:eb17ff9aae8aa56bca0d85fe10c8ee497d73c958fd1e7d98e3ab5cc5ed7b5714 |
| internal/wtindex/wtindex.go | 5cfe45e601338411451a18afeeeef0f7f8f2c924 | sha256:2397d4f59b1abefd9b984e791adef071a482a6405f03a4eb0d3ef9f3a4ac365d |
| openspec/changes/go-build-tags/.openspec.yaml | 7c2ca6fd41a82deb5ea08b039e3b54adaabaeb37 |  |
| openspec/changes/go-build-tags/clarify.md | e070525bc110fcba56f5f8117d0b0aa5c46074d8 |  |
| openspec/changes/go-build-tags/design.md | 37af42c8ffebeaefadf721aea4e4630f1995dee6 |  |
| openspec/changes/go-build-tags/explore.md | 4a6bb7f927db483e4028765cdac14f80af341f61 |  |
| openspec/changes/go-build-tags/proposal.md | db3c2622a92be50eaea522a0924b572205befadb |  |
| openspec/changes/go-build-tags/specs/graph-index/spec.md | 817fac3b0d59983c8b0281b785e7c603e2b165a1 |  |
| openspec/changes/go-build-tags/specs/graph-queries/spec.md | ae3c9801fa3251b5bee4b05744bd4125b3cfd34d |  |
| openspec/changes/go-build-tags/specs/source-discovery/spec.md | 0e0f83cd17186f408f8dc3c1e5775bbffebc3086 |  |
| openspec/changes/go-build-tags/tasks.md | sha256:f3e0d2015a755a05387cf93691914c49705dddc06af9221d5568331c06c5159e |  |
| openspec/review.json | absent |  |
| testdata/semantic/development/go/source-boundaries/case.json | 04a95f873cf0ce50364dc8d47a9b02dae2472f8c | sha256:df9df6c99feadccca38210f6ca4d2005a2f15d36198417d62f6d27f532f01535 |
| testdata/wireoracle/transcripts/resources-read-callers.golden | 4fe69037b86db6a41d5a7fe32485a324ebb40aad | sha256:a400507ca8786596a2d73b218ed543c97d9e8b1f0a8f9ea948669a2be8569722 |
| testdata/wireoracle/transcripts/resources-read-node.golden | c18c181bed7a86cad5ce2e16fbf24c4822abb890 | sha256:d61f738dc38dd867a7b2071219d0f0af905fc7991d7388f28f1d642813311834 |
| testdata/wireoracle/transcripts/resources-read-status.golden | f00a2bdee3cec8bc468c31c33eaf8a03ac8cd724 | sha256:b30669d4687c8de47a488d0c7075ba7d9d99ae7b38afb2b0a4c7ad9e3f004e0f |
| web/build/.build-manifest | c023236a93769e8bd52ff1fedb988aa21943a1d3 | sha256:efee6f976f1efcd1cffafa1fb93dd7d1dbb53061f1e6220ad4dc47da721a05db |
| web/build/_app/immutable/chunks/B5pI2fHS.js | 18d7a6aa2bb8ed67b4db847c12f873363bbf060f | sha256:bf00966e596ab9586b1e40bf7a491d59b779631ceb14a7d752103b9bb3a2036c |
| web/build/_app/immutable/chunks/C0rUqDz-.js | d9eb8eaad6ef3b121b700bf733293b479128b16c | sha256:2309fb41e64eb33e35f9ca24c1dc28f2ed07e7edd5cad075768750e51bb390fd |
| web/build/_app/immutable/chunks/CSFdVcvQ.js | 0a393587785ee0e95ebef1af2d9a2323d975d088 | sha256:ddfef0566286b3c975b53b86d52e71910a32ca396871ed026261fafeea9cf21e |
| web/build/_app/immutable/chunks/CVvyVAR8.js | absent | sha256:a3ba031a89a4c87bc8169110dc9652e20c989783aad751c633812fce6a9fca21 |
| web/build/_app/immutable/chunks/CbX13Gr4.js | absent | sha256:95cb514cb9bd7ef9a7648826feb8e1ce6bbf24234dd0b9d1f10ebb1a044cfd28 |
| web/build/_app/immutable/chunks/Cz11ZVTP.js | absent | sha256:7662900c37ab7b9c78329da677449ccb7c215bc44c3aa1f218912c0cbfbbb641 |
| web/build/_app/immutable/chunks/DVXPBVbT.js | absent | sha256:bedc5d0171056937e452e5f059d3a04f769b45b12ee42bf212519d31f5aa212f |
| web/build/_app/immutable/chunks/DYgSI7Nh.js | 081ac74a2aca034a1b9ae2218d69a7c20bc521bb | sha256:d942230fd274adb4c97c8e7751c58d5b2b992e516e8f0ab92cdc591bcbf57153 |
| web/build/_app/immutable/chunks/DjcNn0lg.js | absent | sha256:3ca568c305e160d2b60a8ddf0ce3aab1fb3748ae137212d356076363ec973e29 |
| web/build/_app/immutable/chunks/DyZlqWHu.js | 6fd0390823fb4cc486473c001b43debc7b5a8f0f | sha256:89a8d565da95c000e6e02cfb4e9f98c3e41b71e8d861d024d6d74ea8d397e20f |
| web/build/_app/immutable/entry/app.DXQETuPJ.js | absent | sha256:5a437c293789baa7315f67b381ef251fb0dfe18531ee8d1e0a62bc1bb21d5c29 |
| web/build/_app/immutable/entry/app.Sh6MSGOg.js | d09ba2bd34fffd64265d96b570ffdca6181cf3ed | sha256:f55e51f40151129bb3aba80b0785439ad9a4e96ef351ca51b5a8ccdc1789bef4 |
| web/build/_app/immutable/nodes/0.B92UoN5t.js | 3904e5ddf1b205f519647e5aa1d589e6044e3395 | sha256:2250b7687f91da530b6461708a636f6952fb4328923be409f919d58e1fc7e31e |
| web/build/_app/immutable/nodes/0.CO9eABgf.js | absent | sha256:1aac37034d5257bde3acf5412ce4e619617c807d86cbe560b1896f684dbfba64 |
| web/build/_app/immutable/nodes/2.C-c_cbao.js | absent | sha256:d2772b6b838fee4f892e3e42400b512db27e480ef4522e3cce13e59ca6921109 |
| web/build/_app/immutable/nodes/2.D29JREg4.js | 8a150a8db0e3e3077953c0e7ff57a3be153da184 | sha256:2ace5d2c4bfc037c3bd140a2e7436144174bbef19805a41c357c4aebf77d2618 |
| web/build/_app/immutable/nodes/3.5i9EkqOr.js | 2bc1d7fa9ecc88b1f9d9b592b497b6dee3f10e80 | sha256:f232e032c1593fe407e2747adc2215cbb8350335c430c4c1280d1a52e10b0f7d |
| web/build/_app/immutable/nodes/3.BJuJL1Ia.js | absent | sha256:3a066320ac4ad1d94714b9972d490ba0ee39cd6d4196ba21f4647eba411ba0c1 |
| web/build/_app/immutable/nodes/4.Czn6qXKS.js | 6e4fdd66aa1597aef91000595318dc095ca71b78 | sha256:ee4b54ef6354572067dc999ec8d32e85cbe27571616890b7ada2c6127fe307fe |
| web/build/_app/immutable/nodes/4.DooRwu46.js | absent | sha256:797590d48facb2bab94a63b66e65511dc6f116405c098a9d2f73831defc7fdaf |
| web/build/_app/immutable/nodes/5.B2qOWDuR.js | absent | sha256:62692d1e27633c1c76a49cf71badc01cafd10bbe0ee70044aa682100548f4474 |
| web/build/_app/immutable/nodes/5.CsEks06r.js | a74fc1fd13da8ddf63d62a9d079458bcdf403a45 | sha256:d64307e4fc86c9b91544714ea5f782aa2d1b30c670752f0ff80f3210c53d5711 |
| web/build/_app/immutable/nodes/6.DvbkE7pV.js | d554f54f0b43bdc66719cf65b9310a3a7f2857e9 | sha256:e0a14355b6ad41c2a4a19c9af4ad9ef7b3dd8320bff1388a163fb12c280c3616 |
| web/build/_app/immutable/nodes/6.gKsL0vCL.js | absent | sha256:97fcbc66a8c4eec870d49594b4b69c3617baabf3cab4b717e87b8bf4df2f9693 |
| web/build/_app/version.json | f81c95155f33921738c4c86e8c9a679c9b57f9d9 | sha256:99fc432f7c63f71ec76b3065567a299ae64441a43c4c5086d672be2bdd4b6077 |
| web/build/index.html | 5cf80d0089451a666840bb59d3dd372eaf6b0cca | sha256:0667ac687bed46484459fc4b1e80b57daf35200419365c97e6f4d895c4f902fe |
| web/src/lib/gen/ui_pb.ts | 45f5d060bb77f25c424eb6b2159f054261c84206 | sha256:a1f2856496762003740e1228817bf07ba44df2d7593d225aa54c686c49fc301c |
| web/src/lib/health-view.ts | 0735ca7fc2898044562a05863ec357cf4063476b | sha256:66cf9adffae3b153fc38fa387dc34b322dcaeeb7fa4e01906eb6961a27b1ca9e |
| web/tests/health-view.test.ts | 3671e95bad64860dcd00175af42c0e266f6707d4 | sha256:92fdd199f67612aac2fda3a499636d7ca6793fd084ef51861f043b5d09fe25a7 |

## Plan review (2026-12-28)

Verdict approve at head e3b7c8dbc2903628de1c8e5208aab4e56b8cffcc.

### Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

### Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.
