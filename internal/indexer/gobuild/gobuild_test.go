package gobuild_test

import (
	"fmt"
	"go/build/constraint"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/indexer/gobuild"
)

// TestConstraintOfFile gives the constraint text of a file from its name,
// its bytes and whether it imports C. The text is the same on each machine,
// because no case names a machine.
func TestConstraintOfFile(t *testing.T) {
	for _, tc := range []struct {
		name string
		file string
		src  string
		cgo  bool
		want string
	}{
		{name: "no constraint", file: "a.go", src: "package p\n"},
		{name: "a line and a name", file: "disk_linux.go", src: "//go:build !race\n\npackage p\n", want: "!race && linux"},
		{name: "the old form", file: "a.go", src: "// +build linux darwin\n// +build !race\n\npackage p\n", want: "(linux || darwin) && !race"},
		{name: "both forms", file: "a.go", src: "//go:build integration\n// +build linux\n\npackage p\n", want: "integration"},
		{name: "cgo", file: "a.go", src: "package p\n\nimport \"C\"\n", cgo: true, want: "cgo"},
		{name: "a line, cgo and a name", file: "a_linux.go", src: "//go:build a || b\n\npackage p\n", cgo: true, want: "(a || b) && cgo && linux"},
		{name: "a line that the name repeats", file: "a_linux_arm64.go", src: "//go:build linux && arm64\n\npackage p\n", want: "linux && arm64"},
		{name: "a line below the package clause", file: "a.go", src: "package p\n\n//go:build linux\n"},
		{name: "a line in a comment block", file: "a.go", src: "/*\n//go:build linux\n*/\n\npackage p\n"},
		{name: "a line after a comment block", file: "a.go", src: "/* A license. */\n\n//go:build linux\n\npackage p\n", want: "linux"},
		{name: "an old line after a comment block", file: "a.go", src: "/* A license. */\n\n// +build linux\n\npackage p\n"},
		{name: "a line in the comment of the package", file: "a.go", src: "//go:build linux\npackage p\n", want: "linux"},
		{name: "a malformed line", file: "a.go", src: "//go:build linux &&\n\npackage p\n"},
		{name: "a malformed line in a file with a name", file: "a_linux.go", src: "//go:build linux &&\n\npackage p\n", want: "linux"},
		{name: "a malformed line beside an old line", file: "a.go", src: "//go:build linux &&\n// +build linux\n\npackage p\n"},
		{name: "two lines", file: "a.go", src: "//go:build linux\n\n//go:build darwin\n\npackage p\n"},
		{name: "too many old lines", file: "a_linux.go", src: strings.Repeat("// +build a\n", 1001) + "\npackage p\n", want: "linux"},
		{name: "a line and a name above the limit of the parser", file: "a_linux.go", src: "//go:build " + strings.Repeat("a || ", 999) + "b\n\npackage p\n", want: "linux"},
		{name: "an old line with no blank line after it", file: "a.go", src: "// +build linux\npackage p\n"},
		{name: "a byte order mark", file: "a.go", src: "\ufeff//go:build linux\n\npackage p\n", want: "linux"},
		{name: "an error after the package clause", file: "a.go", src: "//go:build linux\n\npackage p\n#\n", want: "linux"},
		{name: "an open comment block after the package clause", file: "a.go", src: "//go:build linux\n\npackage p\n/*\n", want: "linux"},
		{name: "a conflict marker above the package clause", file: "a.go", src: "//go:build linux\n\n<<<<<<< HEAD\npackage p\n", want: "linux"},
		{name: "a line below a conflict marker", file: "a.go", src: "<<<<<<< HEAD\n//go:build linux\n\npackage p\n"},
		{name: "a package clause with no name", file: "a.go", src: "//go:build linux\n\npackage\n", want: "linux"},
		{name: "a comment that is no UTF-8", file: "a.go", src: "//go:build linux\n\n// \xe9\npackage p\n", want: "linux"},
		{name: "an old line above a line directive", file: "a.go", src: "// +build linux\n\n//line gen.y:1\npackage p\n", want: "linux"},
		{name: "a broken body", file: "a.go", src: "//go:build linux\n\npackage p\n\nfunc (\n", want: "linux"},

		{name: "a system alone", file: "linux.go", src: "package p\n"},
		{name: "a system in the middle", file: "linux_helper.go", src: "package p\n"},
		{name: "a system before _test", file: "disk_linux_test.go", src: "package p\n", want: "linux"},
		{name: "an architecture with a line", file: "x_arm64.go", src: "//go:build linux || darwin\n\npackage p\n", want: "(linux || darwin) && arm64"},
		{name: "a system that the line only allows", file: "x_linux.go", src: "//go:build linux || darwin\n\npackage p\n", want: "(linux || darwin) && linux"},
		{name: "an architecture", file: "x_arm64.go", src: "package p\n", want: "arm64"},
		{name: "a system and an architecture", file: "x_linux_arm64.go", src: "package p\n", want: "linux && arm64"},
		{name: "a system and an architecture before _test", file: "x_linux_arm64_test.go", src: "package p\n", want: "linux && arm64"},
		{name: "an architecture before a system", file: "x_arm64_linux.go", src: "package p\n", want: "linux"},
		{name: "an architecture alone", file: "arm64.go", src: "package p\n"},
		{name: "unix is no system of a name", file: "x_unix.go", src: "package p\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := gobuild.Constraint(tc.file, []byte(tc.src), tc.cgo); got != tc.want {
				t.Errorf("Constraint(%q) = %q, want %q", tc.file, got, tc.want)
			}
		})
	}
}

// customTags returns the constraint that n custom tags with the prefix
// joins with &&.
func customTags(prefix string, n int) string {
	tags := make([]string, n)
	for i := range tags {
		tags[i] = prefix + string(rune('a'+i))
	}
	return strings.Join(tags, " && ")
}

// TestBuildOfConstraint gives the whole build of a file from the default
// platform and the constraint.
func TestBuildOfConstraint(t *testing.T) {
	linux := gobuild.Platform{OS: "linux", Arch: "amd64"}
	darwin := gobuild.Platform{OS: "darwin", Arch: "arm64"}
	windows := gobuild.Platform{OS: "windows", Arch: "amd64"}
	on := func(os, arch string, switched ...string) gobuild.Build {
		return gobuild.Build{Platform: gobuild.Platform{OS: os, Arch: arch}, Compiler: "gc", Switched: switched}
	}
	for _, tc := range []struct {
		name       string
		platform   gobuild.Platform
		constraint string
		want       gobuild.Build
	}{
		{"none", darwin, "", on("darwin", "arm64")},
		{"a custom tag", linux, "integration", on("linux", "amd64", "integration")},
		{"an opposite custom tag", linux, "!integration", on("linux", "amd64")},
		{"cgo", linux, "cgo", on("linux", "amd64")},
		{"an opposite cgo", linux, "!cgo", on("linux", "amd64", "cgo")},
		{"a mixed constraint on darwin", darwin, "integration && !windows", on("darwin", "arm64", "integration")},
		{"a mixed constraint on windows", windows, "integration && !windows", on("linux", "amd64", "integration")},
		{"another system", darwin, "windows", on("windows", "arm64")},
		{"not this system", linux, "!linux", on("darwin", "amd64")},
		{"another system and architecture", darwin, "linux && s390x", on("linux", "s390x")},
		{"unix on windows", windows, "unix", on("linux", "amd64")},
		{"unix on darwin", darwin, "unix", on("darwin", "arm64")},
		{"android is a linux", darwin, "android && linux", on("android", "arm64")},
		{"a linux that is no android", linux, "linux && !android", on("linux", "amd64")},
		{"a release tag", linux, "go1.21", on("linux", "amd64")},
		{"an opposite release tag", linux, "!go1.21", on("linux", "amd64", "go1.21")},
		{"a tag that only starts as a release tag", linux, "go1.x", on("linux", "amd64", "go1.x")},
		{"an experiment", linux, "goexperiment.x", on("linux", "amd64", "goexperiment.x")},
		{"another compiler", linux, "gccgo", gobuild.Build{Platform: linux, Compiler: "gccgo"}},
		{"the default platform wins a tie", linux, "windows || slow", on("linux", "amd64", "slow")},
		{"the first tag wins a tie", linux, "slow || fast", on("linux", "amd64", "fast")},
		{"no build", linux, "linux && windows", on("linux", "amd64")},
		{"a system with one architecture", darwin, "js", on("js", "wasm")},
		{"an architecture without this system", darwin, "wasm", on("js", "wasm")},
		{"an architecture of one system", darwin, "s390x", on("linux", "s390x")},
		{"a system without this architecture", darwin, "aix", on("aix", "ppc64")},
		{"a pair that Go does not have", darwin, "windows && s390x", on("windows", "s390x")},
		{"a system that Go does not have", darwin, "nacl", on("nacl", "arm64")},
		{"a default platform that Go does not have", gobuild.Platform{OS: "linux", Arch: "sparc64"}, "unix && slow", on("linux", "sparc64", "slow")},
		{"10 custom tags", linux, customTags("t", 10), on("linux", "amd64", strings.Split(customTags("t", 10), " && ")...)},
		{"11 custom tags", linux, customTags("t", 11), on("linux", "amd64")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := gobuild.NewBuilds(tc.platform).Of(tc.constraint); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Of(%q) on %v = %#v, want %#v", tc.constraint, tc.platform, got, tc.want)
			}
		})
	}
}

// TestBuildsOfTwoFiles gives, for two constraints, whether a declaration
// behind the second one is in the build of a file with the first one, and
// whether some build has both files.
func TestBuildsOfTwoFiles(t *testing.T) {
	for _, tc := range []struct {
		from, decl   string
		sees, common bool
	}{
		{"", "", true, true},
		{"", "linux", true, true},
		{"", "windows", false, true},
		{"", "integration", false, true},
		{"", "!integration", true, true},
		{"integration", "", true, true},
		{"integration", "integration && linux", true, true},
		{"integration", "!integration", false, false},
		{"windows", "linux", false, false},
		{"windows", "!linux", true, true},
		{"linux && windows", "", true, false},
		{"linux && windows", "linux", true, false},
		{"linux && windows", "linux && windows", false, false},
		{customTags("a", 6), customTags("b", 6), false, false},
		{customTags("a", 5), customTags("b", 5), false, true},
		{customTags("!a", 6), customTags("!b", 6), true, true},
		{customTags("!a", 11), "", true, true},
		{"windows && s390x", "s390x && !linux", true, true},
	} {
		b := gobuild.NewBuilds(gobuild.Platform{OS: "linux", Arch: "amd64"})
		// The second call takes the kept answer.
		for range 2 {
			if got := b.In(tc.from).Sees(tc.decl); got != tc.sees {
				t.Errorf("Sees(%q, %q) = %v, want %v", tc.from, tc.decl, got, tc.sees)
			}
			if got := b.Common(tc.from, tc.decl); got != tc.common {
				t.Errorf("Common(%q, %q) = %v, want %v", tc.from, tc.decl, got, tc.common)
			}
		}
	}
}

// changesFrom counts the changes from the default build of platform to b.
func changesFrom(platform gobuild.Platform, b gobuild.Build) int {
	n := len(b.Switched)
	for _, changed := range []bool{b.OS != platform.OS, b.Arch != platform.Arch, b.Compiler != "gc"} {
		if changed {
			n++
		}
	}
	return n
}

// FuzzBuildOfConstraint checks invariant I2: the build of a file satisfies
// its constraint, unless no build does or the search limit is passed. The
// fuzzer picks another build. When that one satisfies the constraint too,
// the build of the file does, with no more changes.
func FuzzBuildOfConstraint(f *testing.F) {
	platforms := []gobuild.Platform{
		{OS: "linux", Arch: "amd64"}, {OS: "linux", Arch: "s390x"}, {OS: "darwin", Arch: "arm64"}, {OS: "windows", Arch: "amd64"},
		{OS: "android", Arch: "arm64"}, {OS: "plan9", Arch: "386"}, {OS: "js", Arch: "wasm"},
		// Go does not have the last one, so it can need fewer changes.
		{OS: "linux", Arch: "wasm"},
	}
	seeds := []struct {
		text string
		pick uint32
	}{
		{"integration", 1},
		{"integration && !windows", 1},
		{"!cgo || (windows && slow)", 2<<16 | 2},
		{"(linux || darwin) && arm64 && !race", 1 << 20},
		{"gccgo && unix", 1 << 24},
		{"linux && windows", 0},
		{"slow && !slow", 1},
		{"\r0&&01&&9&&00&&10&&A&&1&&7&&2&&8&&0", 1},
	}
	platform := gobuild.Platform{OS: "darwin", Arch: "arm64"}
	moved, unsatisfied := 0, 0
	for _, seed := range seeds {
		f.Add(seed.text, seed.pick)
		x, err := constraint.Parse("//go:build " + seed.text)
		if err != nil {
			f.Fatal(err)
		}
		got := gobuild.NewBuilds(platform).Of(seed.text)
		if changesFrom(platform, got) > 0 {
			moved++
		}
		if !x.Eval(got.Has) {
			unsatisfied++
		}
	}
	if moved == 0 || unsatisfied == 0 {
		f.Fatalf("%d seeds have a build that is not the default one and %d have no build, want some of each", moved, unsatisfied)
	}
	f.Fuzz(func(t *testing.T, text string, pick uint32) {
		x, err := constraint.Parse("//go:build " + text)
		if err != nil {
			t.Skip("no constraint")
		}
		// Eval asks for each tag. A custom tag is one that a build can switch.
		var custom []string
		x.Eval(func(tag string) bool {
			if (gobuild.Build{}).Has(tag) != (gobuild.Build{Switched: []string{tag}}).Has(tag) {
				custom = append(custom, tag)
			}
			return false
		})
		slices.Sort(custom)
		custom = slices.Compact(custom)

		got := gobuild.NewBuilds(platform).Of(text)
		if len(custom) > 10 {
			if changesFrom(platform, got) > 0 {
				t.Errorf("%q has %d custom tags and the build %#v, want the default one", text, len(custom), got)
			}
			return
		}
		other := gobuild.Build{
			Platform: platforms[pick>>16%uint32(len(platforms))],
			Compiler: []string{"gc", "gccgo"}[pick>>24%2],
		}
		for i, tag := range custom {
			if pick>>i&1 == 1 {
				other.Switched = append(other.Switched, tag)
			}
		}
		satisfied := x.Eval(got.Has)
		if !satisfied && changesFrom(platform, got) > 0 {
			t.Errorf("the build %#v of %q neither satisfies it nor is the default one", got, text)
		}
		real := other.Platform != platforms[len(platforms)-1]
		if x.Eval(other.Has) && (!satisfied || real && changesFrom(platform, got) > changesFrom(platform, other)) {
			t.Errorf("the build %#v satisfies %q, and %#v does not or has more changes", other, text, got)
		}
	})
}

// TestCommonOfLongConstraintsIsBounded checks that the pairs of many long
// constraints do not multiply the time of the search. A pair that the
// search does not reach has no common build.
func TestCommonOfLongConstraintsIsBounded(t *testing.T) {
	long := func(prefix string, i int) string {
		never := "(linux && windows && amd64 && arm64 && gc && gccgo && " + customTags(prefix, 4) + ")"
		return never + strings.Repeat(" || "+never, 7) + fmt.Sprintf(" || (zos && x%d)", i)
	}
	b := gobuild.NewBuilds(gobuild.Platform{OS: "linux", Arch: "amd64"})
	if !b.Common(long("a", 0), long("b", 0)) {
		t.Error("Common of two constraints that a build of zos satisfies = false")
	}
	for i := range 60 {
		for j := range 60 {
			if !b.Common(long("a", i), long("b", j)) {
				return
			}
		}
	}
	t.Error("the search went through each pair")
}
