package indexer

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	gocmp "github.com/google/go-cmp/cmp"

	"github.com/seanb4t/codegraph-go/internal/indexer/gobuild"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/schema"
	"github.com/seanb4t/codegraph-go/internal/testtree"
)

// goMod is the module file of each tree in this file. Route detection needs
// the requirement of gin.
const goMod = "module example.com/m\n\ngo 1.26\n\nrequire github.com/gin-gonic/gin v1.12.0\n"

// goBuildCase is a Go module, the build constraints that its file records
// hold, and its edges. OS stands for the system of the default build in the
// edges.
type goBuildCase struct {
	name  string
	files map[string]string
	// builds holds the constraint of each file that has one.
	builds map[string]string
	want   []string
}

// platformOf returns the platform that the tests of this file give a system.
func platformOf(system string) gobuild.Platform {
	return gobuild.Platform{OS: system, Arch: "amd64"}
}

// indexGoTree indexes files and a go.mod with system as the default system,
// and returns the graph and the build constraint of each file.
func indexGoTree(t *testing.T, files map[string]string, system string) (*overloadGraph, map[string]string) {
	t.Helper()
	files = maps.Clone(files)
	files["go.mod"] = goMod
	root, storeDir := testtree.Write(t, files), t.TempDir()
	if _, err := Run(root, storeDir, Options{platform: platformOf(system)}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	requireInvariants(t, storeDir)
	return readGraph(t, storeDir), buildsOf(t, storeDir)
}

// buildsOf returns the build constraint of each file record of the store.
func buildsOf(t *testing.T, storeDir string) map[string]string {
	t.Helper()
	r, closeAll := openSnapshot(t, storeDir)
	defer closeAll()
	it, err := r.IterateFiles()
	if err != nil {
		t.Fatalf("IterateFiles: %v", err)
	}
	defer it.Close()
	out := map[string]string{}
	for it.Next() {
		out[it.File().GetPath()] = it.File().GetBuildConstraint()
	}
	if err := it.Err(); err != nil {
		t.Fatalf("IterateFiles: %v", err)
	}
	return out
}

// edgeLines returns "kind file:source -> file:target" of each edge of g whose
// kind is in kinds, sorted. It leaves out the edges of a file node.
func edgeLines(g *overloadGraph, kinds ...string) []string {
	byID := g.byID()
	label := func(n *schema.Node) string {
		if n == nil {
			return "no node"
		}
		return n.FilePath + ":" + strings.TrimPrefix(n.QualifiedName, n.FilePath+"::")
	}
	out := []string{}
	for _, e := range g.edges {
		if src := byID[e.Source]; slices.Contains(kinds, e.Kind) && src != nil && src.Kind != goextract.KindFile {
			out = append(out, fmt.Sprintf("%s %s -> %s", e.Kind, label(src), label(byID[e.Target])))
		}
	}
	slices.Sort(out)
	return out
}

// requireVisibleTargets checks invariant I3: each edge of a reference stays
// in the build of its file.
func requireVisibleTargets(t *testing.T, g *overloadGraph, builds map[string]string, system string) {
	t.Helper()
	all, byID, checked := gobuild.NewBuilds(platformOf(system)), g.byID(), 0
	for _, e := range g.edges {
		from, to := byID[e.Source], byID[e.Target]
		if from == nil || to == nil || e.Kind == goextract.EdgeKindImplements || e.Kind == goextract.RefKindImports {
			continue
		}
		if e.Kind == goextract.RefKindContains {
			// The file of a member names the owner.
			from, to = to, from
		}
		checked++
		if from.FilePath != to.FilePath && !all.Sees(builds[from.FilePath], builds[to.FilePath]) {
			t.Errorf("%s edge from %s [%s] to %s [%s], which is in no build of the first file",
				e.Kind, from.FilePath, builds[from.FilePath], to.FilePath, builds[to.FilePath])
		}
	}
	if checked == 0 {
		t.Error("the graph has no edge to check")
	}
}

// TestGoBuildVisibility checks which copy of a declaration a Go reference
// reaches. Each case runs with two default systems, so a rule that ignores
// the build and takes the lowest id is wrong in one of them.
func TestGoBuildVisibility(t *testing.T) {
	kinds := []string{
		goextract.RefKindCalls, goextract.RefKindReferences, goextract.RefKindContains, goextract.RefKindInstantiates,
		goextract.RefKindTypeOf, goextract.RefKindReturns, goextract.EdgeKindExtends, goextract.RefKindEmbeds,
	}
	const openMain = "package m\n\nfunc run() { Open() }\n"
	cgoPair := map[string]string{
		"a.go":    "//go:build cgo\n\npackage m\n\nfunc Open() {}\n",
		"b.go":    "//go:build !cgo\n\npackage m\n\nfunc Open() {}\n",
		"main.go": openMain,
	}
	hooks := func(linuxValue string) map[string]string {
		return map[string]string{
			"hook.go":        "package m\n\nvar Hook func()\n",
			"hook_linux.go":  "package m\n\nfunc openLinux() {}\n\nfunc pick() func() { return nil }\n\nfunc init() { Hook = " + linuxValue + " }\n",
			"hook_darwin.go": "package m\n\nfunc openDarwin() {}\n\nfunc init() { Hook = openDarwin }\n",
			"main.go":        "package m\n\nfunc run() { Hook() }\n",
		}
	}
	cases := []goBuildCase{
		{
			name:   "a custom tag",
			files:  map[string]string{"login_test.go": "//go:build integration\n\npackage m\n\nfunc helper() {}\n\nfunc TestLogin() { helper() }\n"},
			builds: map[string]string{"login_test.go": "integration"},
			want:   []string{"calls login_test.go:TestLogin -> login_test.go:helper"},
		},
		{
			name:   "a tool file",
			files:  map[string]string{"gen.go": "//go:build ignore\n\npackage main\n\nfunc write() {}\n\nfunc main() { write() }\n"},
			builds: map[string]string{"gen.go": "ignore"},
			want:   []string{"calls gen.go:main -> gen.go:write"},
		},
		{
			name: "a constraint with a missing operand",
			files: map[string]string{
				"b.go": "//go:build linux &&\n\npackage m\n\nfunc B() {}\n",
				"a.go": "package m\n\nfunc A() { B() }\n",
			},
			want: []string{"calls a.go:A -> b.go:B"},
		},
		{
			name: "the constraints of the file records",
			files: map[string]string{
				"disk_linux.go":      "//go:build !race\n\npackage m\n",
				"old.go":             "// +build linux darwin\n// +build !race\n\npackage m\n",
				"both.go":            "//go:build integration\n// +build linux\n\npackage m\n",
				"c.go":               "package m\n\nimport \"C\"\n",
				"clist.go":           "package m\n\nimport ( \"C\" )\n",
				"below.go":           "package m\n\n//go:build linux\n\nfunc a() { b() }\n\nfunc b() {}\n",
				"block.go":           "/*\n//go:build linux\n*/\n\npackage m\n",
				"linux.go":           "package m\n",
				"linux_helper.go":    "package m\n",
				"disk_linux_test.go": "package m\n",
				"x_arm64.go":         "//go:build linux || darwin\n\npackage m\n",
				"x_linux_arm64.go":   "package m\n",
			},
			builds: map[string]string{
				"disk_linux.go": "!race && linux", "old.go": "(linux || darwin) && !race", "both.go": "integration",
				"c.go": "cgo", "clist.go": "cgo", "disk_linux_test.go": "linux",
				"x_arm64.go": "(linux || darwin) && arm64", "x_linux_arm64.go": "linux && arm64",
			},
			want: []string{"calls below.go:a -> below.go:b"},
		},
		{
			name:   "two copies and a caller with no constraint",
			files:  cgoPair,
			builds: map[string]string{"a.go": "cgo", "b.go": "!cgo"},
			want:   []string{"calls main.go:run -> a.go:Open"},
		},
		{
			name: "a caller in the other build",
			files: map[string]string{
				"a.go": cgoPair["a.go"], "b.go": cgoPair["b.go"], "main.go": openMain,
				"pure.go": "//go:build !cgo\n\npackage m\n\nfunc runPure() { Open() }\n",
			},
			builds: map[string]string{"a.go": "cgo", "b.go": "!cgo", "pure.go": "!cgo"},
			want:   []string{"calls main.go:run -> a.go:Open", "calls pure.go:runPure -> b.go:Open"},
		},
		{
			name: "copies for a custom tag",
			files: map[string]string{
				"fake.go":   "//go:build integration\n\npackage m\n\nfunc Dial() {}\n",
				"real.go":   "//go:build !integration\n\npackage m\n\nfunc Dial() {}\n",
				"i_test.go": "//go:build integration\n\npackage m\n\nfunc TestFake() { Dial() }\n",
				"u_test.go": "package m\n\nfunc TestReal() { Dial() }\n",
			},
			builds: map[string]string{"fake.go": "integration", "real.go": "!integration", "i_test.go": "integration"},
			want:   []string{"calls i_test.go:TestFake -> fake.go:Dial", "calls u_test.go:TestReal -> real.go:Dial"},
		},
		{
			name: "a mixed constraint",
			files: map[string]string{
				"stat_linux.go": "package m\n\nfunc Stat() {}\n", "stat_darwin.go": "package m\n\nfunc Stat() {}\n",
				"stat_windows.go": "package m\n\nfunc Stat() {}\n",
				"s_test.go":       "//go:build integration && !windows\n\npackage m\n\nfunc TestStat() { Stat() }\n",
			},
			builds: map[string]string{
				"stat_linux.go": "linux", "stat_darwin.go": "darwin", "stat_windows.go": "windows",
				"s_test.go": "integration && !windows",
			},
			want: []string{"calls s_test.go:TestStat -> stat_OS.go:Stat"},
		},
		{
			name: "no declaration in the build",
			files: map[string]string{
				"helper_test.go": "//go:build integration\n\npackage m\n\nfunc seed() {}\n\nfunc TestSeed() { seed() }\n",
				"unit_test.go":   "package m\n\nfunc TestUnit() { seed() }\n",
			},
			builds: map[string]string{"helper_test.go": "integration"},
			want:   []string{"calls helper_test.go:TestSeed -> helper_test.go:seed"},
		},
		{
			name: "a tagged file calls a file with no constraint",
			files: map[string]string{
				"auth/login.go": "package auth\n\nfunc Login() {}\n",
				"login_test.go": "//go:build integration\n\npackage m\n\nimport \"example.com/m/auth\"\n\nfunc TestLogin() { auth.Login() }\n",
			},
			builds: map[string]string{"login_test.go": "integration"},
			want:   []string{"calls login_test.go:TestLogin -> auth/login.go:Login"},
		},
		{
			name: "the owner of a method",
			files: map[string]string{
				"conn_linux.go":   "package m\n\ntype Conn struct{}\n\nfunc (c *Conn) Close() {}\n",
				"conn_windows.go": "package m\n\ntype Conn struct{}\n\nfunc (c *Conn) Close() {}\n",
				"flush_linux.go":  "package m\n\nfunc (c *Conn) Flush() {}\n",
				"wait_windows.go": "package m\n\nfunc (c *Conn) Wait() {}\n",
			},
			builds: map[string]string{
				"conn_linux.go": "linux", "conn_windows.go": "windows", "flush_linux.go": "linux", "wait_windows.go": "windows",
			},
			want: []string{
				"contains conn_linux.go:Conn -> conn_linux.go:Conn.Close", "contains conn_linux.go:Conn -> flush_linux.go:Conn.Flush",
				"contains conn_windows.go:Conn -> conn_windows.go:Conn.Close", "contains conn_windows.go:Conn -> wait_windows.go:Conn.Wait",
			},
		},
		{
			name: "a constraint that no build satisfies",
			files: map[string]string{
				"open.go": "package m\n\nfunc Open() {}\n",
				"never.go": "//go:build linux && windows\n\npackage m\n\ntype Own struct{}\n\nfunc (o Own) Do() {}\n\nfunc own() {}\n\n" +
					"func run(o Own) {\n\tOpen()\n\town()\n\to.Do()\n}\n",
				"never2.go": "//go:build linux && windows\n\npackage m\n\nfunc other() { own() }\n",
			},
			builds: map[string]string{"never.go": "linux && windows", "never2.go": "linux && windows"},
			want: []string{
				"calls never.go:run -> never.go:Own.Do", "calls never.go:run -> never.go:own", "calls never.go:run -> open.go:Open",
				"contains never.go:Own -> never.go:Own.Do",
			},
		},
		{
			name: "a method with one copy for each system",
			files: map[string]string{
				"conn.go":         "package m\n\ntype Conn struct{}\n",
				"close_linux.go":  "package m\n\nfunc (c Conn) Close() {}\n",
				"close_darwin.go": "package m\n\nfunc (c Conn) Close() {}\n",
				"main.go":         "package m\n\nfunc run(c Conn) { c.Close() }\n",
			},
			builds: map[string]string{"close_linux.go": "linux", "close_darwin.go": "darwin"},
			want: []string{
				"calls main.go:run -> close_OS.go:Conn.Close",
				"contains conn.go:Conn -> close_darwin.go:Conn.Close", "contains conn.go:Conn -> close_linux.go:Conn.Close",
			},
		},
		{
			name: "a type with one copy for each system",
			files: map[string]string{
				"opts_linux.go":  "package m\n\ntype Opts struct{ Size int }\n",
				"opts_darwin.go": "package m\n\ntype Opts struct{ Size int }\n",
				"main.go":        "package m\n\nfunc run(o Opts) {\n\to = Opts{}\n\to.Size = 1\n}\n\nfunc mk() Opts { return def }\n\nvar def Opts\n",
			},
			builds: map[string]string{"opts_linux.go": "linux", "opts_darwin.go": "darwin"},
			want: []string{
				"contains opts_darwin.go:Opts -> opts_darwin.go:Opts.Size", "contains opts_linux.go:Opts -> opts_linux.go:Opts.Size",
				"instantiates main.go:run -> opts_OS.go:Opts", "references main.go:run -> opts_OS.go:Opts.Size",
				"references main.go:mk -> main.go:def", "returns main.go:mk -> opts_OS.go:Opts", "type_of main.go:def -> opts_OS.go:Opts",
			},
		},
		{
			name: "a function variable whose value only the default build has",
			files: map[string]string{
				"dial.go":      "package m\n\nvar Dial = open\n",
				"real.go":      "//go:build !integration\n\npackage m\n\nfunc open() {}\n",
				"fake.go":      "//go:build integration\n\npackage m\n\nfunc open() {}\n",
				"main.go":      "package m\n\nfunc run() { Dial() }\n",
				"dial_test.go": "//go:build integration\n\npackage m\n\nfunc TestDial() { Dial() }\n",
			},
			builds: map[string]string{"real.go": "!integration", "fake.go": "integration", "dial_test.go": "integration"},
			want: []string{
				"calls main.go:run -> real.go:open", "references dial.go:Dial -> real.go:open",
				"references dial_test.go:TestDial -> dial.go:Dial", "references main.go:run -> dial.go:Dial",
			},
		},
		{
			name: "the handler of a route",
			files: map[string]string{
				"handle_linux.go": "package m\n\nfunc Handle() {}\n", "handle_darwin.go": "package m\n\nfunc Handle() {}\n",
				"handle_windows.go": "package m\n\nfunc Handle() {}\n",
				"main.go":           "package m\n\nfunc setup() *gin.Engine { return gin.Default() }\n\nfunc main() {\n\tr := setup()\n\tr.GET(\"/a\", Handle)\n}\n",
			},
			builds: map[string]string{"handle_linux.go": "linux", "handle_darwin.go": "darwin", "handle_windows.go": "windows"},
			want: []string{
				"calls main.go:main -> main.go:setup", "calls main.go:route:GET /a -> handle_OS.go:Handle",
				"references main.go:main -> handle_OS.go:Handle",
			},
		},
		{
			name: "copies of a method with different parameters",
			files: map[string]string{
				"conn.go":       "package m\n\ntype Conn struct{}\n",
				"put_linux.go":  "package m\n\nfunc (Conn) Put(x int64) {}\n",
				"put_darwin.go": "package m\n\nfunc (Conn) Put(x int) {}\n",
			},
			builds: map[string]string{"put_linux.go": "linux", "put_darwin.go": "darwin"},
			want: []string{
				"contains conn.go:Conn -> put_darwin.go:Conn.Put", "contains conn.go:Conn -> put_linux.go:Conn.Put",
			},
		},
	}
	for _, tc := range cases {
		for _, system := range []string{"linux", "darwin"} {
			t.Run(tc.name+" on "+system, func(t *testing.T) {
				t.Parallel()
				g, builds := indexGoTree(t, tc.files, system)
				checkGoBuildCase(t, tc, g, builds, system, kinds)
			})
		}
	}

	// The expected edges of these trees differ in more than one name
	// between the two systems.
	embedded := goBuildCase{
		name: "an embedded struct with one copy for each system",
		files: map[string]string{
			"db.go":          "package m\n\ntype DB struct{ Base }\n",
			"base_linux.go":  "package m\n\ntype Base struct{}\n\nfunc (b Base) Inc() {}\n",
			"base_darwin.go": "package m\n\ntype Base struct{}\n\nfunc (b Base) Inc() {}\n",
			"use_linux.go":   "package m\n\nfunc use(d DB) { d.Base.Inc() }\n",
			"main.go":        "package m\n\nfunc run(d DB) { d.Base.Inc() }\n",
		},
		builds: map[string]string{"base_linux.go": "linux", "base_darwin.go": "darwin", "use_linux.go": "linux"},
	}
	embeddedWant := []string{
		"calls main.go:run -> base_OS.go:Base.Inc",
		"contains base_darwin.go:Base -> base_darwin.go:Base.Inc", "contains base_linux.go:Base -> base_linux.go:Base.Inc",
		"extends db.go:DB -> base_OS.go:Base", "references main.go:run -> base_OS.go:Base",
	}
	onLinux := []string{"calls use_linux.go:use -> base_linux.go:Base.Inc", "references use_linux.go:use -> base_linux.go:Base"}
	hookWant := []string{"references hook_darwin.go:init -> hook.go:Hook", "references hook_linux.go:init -> hook.go:Hook", "references main.go:run -> hook.go:Hook"}
	known := goBuildCase{
		name: "a function variable that each system sets", files: hooks("openLinux"),
		builds: map[string]string{"hook_linux.go": "linux", "hook_darwin.go": "darwin"},
	}
	unknown := goBuildCase{name: "an unknown value in a file of another system", files: hooks("pick()"), builds: known.builds}
	readsDarwin := "references hook_darwin.go:init -> hook_darwin.go:openDarwin"
	readsLinux := "references hook_linux.go:init -> hook_linux.go:openLinux"
	picks := "calls hook_linux.go:init -> hook_linux.go:pick"
	for _, tc := range []struct {
		goBuildCase
		system string
		want   []string
	}{
		{embedded, "linux", slices.Concat(embeddedWant, onLinux)},
		{embedded, "darwin", embeddedWant},
		{known, "linux", append(slices.Clone(hookWant), readsDarwin, readsLinux, "calls main.go:run -> hook_linux.go:openLinux")},
		{known, "darwin", append(slices.Clone(hookWant), readsDarwin, readsLinux, "calls main.go:run -> hook_darwin.go:openDarwin")},
		{unknown, "linux", append(slices.Clone(hookWant), readsDarwin, picks)},
		{unknown, "darwin", append(slices.Clone(hookWant), readsDarwin, picks, "calls main.go:run -> hook_darwin.go:openDarwin")},
	} {
		t.Run(tc.name+" on "+tc.system, func(t *testing.T) {
			t.Parallel()
			tc.goBuildCase.want = tc.want
			g, builds := indexGoTree(t, tc.files, tc.system)
			checkGoBuildCase(t, tc.goBuildCase, g, builds, tc.system, kinds)
		})
	}
}

// checkGoBuildCase compares the constraints and the edges of g with tc.
func checkGoBuildCase(t *testing.T, tc goBuildCase, g *overloadGraph, builds map[string]string, system string, kinds []string) {
	t.Helper()
	for path := range tc.files {
		if got, indexed := builds[path]; !indexed || got != tc.builds[path] {
			t.Errorf("%s is in the index: %v, with the constraint %q, want %q", path, indexed, got, tc.builds[path])
		}
	}
	want := make([]string, len(tc.want))
	for i, line := range tc.want {
		want[i] = strings.ReplaceAll(line, "OS", system)
	}
	slices.Sort(want)
	if diff := gocmp.Diff(want, edgeLines(g, kinds...)); diff != "" {
		t.Errorf("edges (-want +got):\n%s", diff)
	}
	for _, n := range g.nodes {
		if n.Kind == goextract.KindOverloadSet {
			t.Errorf("the index has an overload set for %s", n.QualifiedName)
		}
	}
	requireVisibleTargets(t, g, builds, system)
}
