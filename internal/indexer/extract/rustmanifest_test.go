package extract

import (
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/seanb4t/codegraph-go/internal/testtree"
)

// rustKeys returns the module key of each of paths in the tree that files
// gives, through the registry entry of Rust.
func rustKeys(t *testing.T, files map[string]string, paths []string) map[string]string {
	t.Helper()
	spec, ok := ByID("rust")
	if !ok {
		t.Fatal("no language rust")
	}
	d, err := spec.Descriptor(testtree.Write(t, files))
	if err != nil {
		t.Fatalf("Descriptor: %v", err)
	}
	keys := make(map[string]string, len(paths))
	for _, p := range paths {
		keys[p] = spec.ModuleKey(d, p)
	}
	return keys
}

func TestRustModuleKey(t *testing.T) {
	const pkg = "[package]\nname = \"mylib\"\n"
	for _, tc := range []struct {
		name      string
		manifests map[string]string
		want      map[string]string // file path to module key
	}{
		{"the default layout", map[string]string{"Cargo.toml": pkg}, map[string]string{
			"src/lib.rs":           "mylib",
			"src/main.rs":          "mylib",
			"src/text.rs":          "mylib::text",
			"src/text/mod.rs":      "mylib::text",
			"src/a/b.rs":           "mylib::a::b",
			"src/bin/tool.rs":      "mylib/src/bin::tool",
			"tests/json.rs":        "mylib/tests::json",
			"tests/common/mod.rs":  "mylib/tests::common",
			"benches/speed.rs":     "mylib/benches::speed",
			"examples/demo.rs":     "mylib/examples::demo",
			"build.rs":             "build.rs",
			"scripts/generate.rs":  "scripts/generate.rs",
			"src/nested/lib.rs":    "mylib::nested::lib",
			"src/bin/deep/util.rs": "mylib/src/bin::deep::util",
		}},
		{"a package in a workspace", map[string]string{
			"Cargo.toml":                "[workspace]\nmembers = [\"crates/*\"]\n",
			"crates/printer/Cargo.toml": "[package]\nname = \"grep-printer\"\n",
		}, map[string]string{
			"crates/printer/src/lib.rs":  "grep_printer",
			"crates/printer/src/util.rs": "grep_printer::util",
			"crates/other/src/lib.rs":    "crates/other/src/lib.rs",
			"src/lib.rs":                 "src/lib.rs",
		}},
		{"a package inside a package", map[string]string{
			"Cargo.toml":     pkg,
			"sub/Cargo.toml": "[package]\nname = \"sub\"\n",
		}, map[string]string{
			"src/a.rs":     "mylib::a",
			"sub/src/a.rs": "sub::a",
		}},
		{"a manifest with no package under a package", map[string]string{
			"Cargo.toml":           pkg,
			"src/inner/Cargo.toml": "[dependencies]\n",
		}, map[string]string{"src/inner/a.rs": "mylib::inner::a"}},
		{"a library with a name and a path", map[string]string{
			"Cargo.toml": pkg + "[lib]\nname = \"other\"\npath = \"lib/root.rs\"\n",
		}, map[string]string{
			"lib/root.rs": "other",
			"lib/text.rs": "other::text",
			"src/main.rs": "other",
			"src/lib.rs":  "other::lib",
			"tests/t.rs":  "other/tests::t",
		}},
		{"a binary with a path", map[string]string{
			"Cargo.toml": pkg + "[[bin]]\nname = \"tool\"\npath = \"cli/main.rs\"\n",
		}, map[string]string{
			"cli/main.rs":  "mylib/cli",
			"cli/flags.rs": "mylib/cli::flags",
			"src/lib.rs":   "mylib",
		}},
		{"the path of a test, a bench and an example", map[string]string{
			"Cargo.toml": pkg + "[[test]]\npath = \"tests/suite/main.rs\"\n[[bench]]\npath = \"perf/run.rs\"\n[[example]]\npath = \"demo/one.rs\"\n",
		}, map[string]string{
			"tests/suite/main.rs": "mylib/tests/suite",
			"tests/suite/util.rs": "mylib/tests/suite::util",
			"tests/other.rs":      "mylib/tests::other",
			"perf/run.rs":         "mylib/perf",
			"demo/one.rs":         "mylib/demo",
		}},
		{"a test in the library directory", map[string]string{
			"Cargo.toml": pkg + "[[test]]\npath = \"src/check.rs\"\n",
		}, map[string]string{
			"src/check.rs": "mylib",
			"src/util.rs":  "mylib::util",
		}},
		{"a library at the package directory", map[string]string{
			"Cargo.toml": pkg + "[lib]\npath = \"lib.rs\"\n",
		}, map[string]string{
			"lib.rs":     "mylib",
			"text.rs":    "mylib::text",
			"tests/t.rs": "mylib/tests::t",
		}},
		{"a binary at the package directory", map[string]string{
			"Cargo.toml": pkg + "[[bin]]\npath = \"main.rs\"\n",
		}, map[string]string{
			"main.rs":    "mylib/.",
			"flags.rs":   "mylib/.::flags",
			"tests/t.rs": "mylib/tests::t",
		}},
		{"a target path with a leading dot", map[string]string{
			"Cargo.toml": pkg + "[[bin]]\npath = \"./src/main.rs\"\n",
		}, map[string]string{
			"src/main.rs":  "mylib",
			"src/flags.rs": "mylib::flags",
			"tests/t.rs":   "mylib/tests::t",
		}},
		{"a target path that leaves the package", map[string]string{
			"Cargo.toml": pkg + "[lib]\npath = \"../shared/lib.rs\"\n[[bin]]\npath = \"/abs/main.rs\"\n",
		}, map[string]string{
			"src/lib.rs":  "mylib",
			"src/text.rs": "mylib::text",
		}},
		{"a dotted key", map[string]string{
			"Cargo.toml": "lib.path = \"code/lib.rs\"\npackage.name = \"mylib\"\n",
		}, map[string]string{"code/text.rs": "mylib::text"}},
		{"comments and single quotes", map[string]string{
			"Cargo.toml": "[package] # the printer\nname = 'grep-printer' # the name\n",
		}, map[string]string{"src/util.rs": "grep_printer::util"}},
		{"a string on several lines", map[string]string{
			"Cargo.toml": "[package]\ndescription = \"\"\"\n[lib]\npath = \"no/lib.rs\"\n\"\"\"\nname = \"mylib\"\n",
		}, map[string]string{"src/util.rs": "mylib::util", "no/a.rs": "no/a.rs"}},
		{"an inline table is not read", map[string]string{
			"Cargo.toml": "lib = { path = \"code/lib.rs\" }\n[package]\nname = \"mylib\"\n",
		}, map[string]string{"code/text.rs": "code/text.rs", "src/text.rs": "mylib::text"}},
		{"a package with a name that no crate has", map[string]string{
			"Cargo.toml":     pkg + "[lib]\npath = \"lib.rs\"\n",
			"sub/Cargo.toml": "[package]\nname = \"{{project-name}}\"\n",
			"dot/Cargo.toml": "package.name = \"a::b\"\n",
		}, map[string]string{"a.rs": "mylib::a", "sub/src/a.rs": "sub/src/a.rs", "dot/src/a.rs": "dot/src/a.rs"}},
		{"a manifest that no read opens", map[string]string{
			"Cargo.toml":              pkg + "[lib]\npath = \"lib.rs\"\n",
			"sub/Cargo.toml/file.txt": "",
		}, map[string]string{"a.rs": "mylib::a", "sub/src/a.rs": "sub/src/a.rs"}},
		{"a library name and target paths with a module separator", map[string]string{
			"Cargo.toml": pkg + "[lib]\nname = \"a::b\"\npath = \"c::d/lib.rs\"\n[[bin]]\npath = \"e::f/main.rs\"\n",
		}, map[string]string{"src/a.rs": "mylib::a", "c::d/a.rs": "c::d/a.rs", "e::f/a.rs": "e::f/a.rs"}},
		{"no manifest", nil, map[string]string{"src/lib.rs": "src/lib.rs", "a.rs": "a.rs"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for p, got := range rustKeys(t, tc.manifests, slices.Collect(maps.Keys(tc.want))) {
				if got != tc.want[p] {
					t.Errorf("the key of %s = %q, want %q", p, got, tc.want[p])
				}
			}
		})
	}
}

// TestRustModuleKeyProperty checks that the key of a Rust file comes from
// its path and from the manifests above it alone.
func TestRustModuleKeyProperty(t *testing.T) {
	dirs := []string{"", "crates/one/", "crates/two/", "crates/one/sub/"}
	inPackage := []string{"src/lib.rs", "src/main.rs", "src/a.rs", "src/a/mod.rs", "src/a/b.rs", "src/bin/x.rs", "tests/t.rs", "tests/common/mod.rs", "build.rs", "cli/main.rs", "cli/flags.rs", "lib.rs"}
	rapid.Check(t, func(rt *rapid.T) {
		manifests := map[string]string{}
		lib := map[string]string{} // package directory to library name
		for i, dir := range dirs {
			if !rapid.Bool().Draw(rt, "package in "+dir) {
				continue
			}
			lib[dir] = fmt.Sprintf("pkg_%d", i)
			manifests[dir+"Cargo.toml"] = fmt.Sprintf("[package]\nname = \"pkg-%d\"\n", i) +
				rapid.SampledFrom([]string{"", "[lib]\npath = \"lib.rs\"\n", "[[bin]]\npath = \"cli/main.rs\"\n"}).Draw(rt, "targets of "+dir)
		}
		var paths []string
		for _, dir := range dirs {
			for _, f := range inPackage {
				paths = append(paths, dir+f)
			}
		}
		want := rustKeys(t, manifests, paths)

		more := maps.Clone(manifests)
		for _, p := range rapid.SliceOfDistinct(rapid.SampledFrom(paths), rapid.ID).Draw(rt, "Rust files") {
			more[p] = "fn f() {}\n"
		}
		for p, got := range rustKeys(t, more, rapid.Permutation(paths).Draw(rt, "order")) {
			if got != want[p] {
				rt.Fatalf("the key of %s is %q with other files and another order, and %q without", p, got, want[p])
			}
		}
		for dir, name := range lib {
			for _, f := range []string{"src/lib.rs", "src/a.rs", "src/a/b.rs"} {
				if got := want[dir+f]; got != name && !strings.HasPrefix(got, name+"::") {
					rt.Fatalf("the key of %s is %q, want the crate %q", dir+f, got, name)
				}
			}
		}
	})
}

// TestRustManifestScanProperty checks that the scan returns for any text,
// that no crate key holds the "::" of a module path, and that the scan
// reads back the values of a manifest in each form that it reads.
func TestRustManifestScanProperty(t *testing.T) {
	checkKeys := func(rt *rapid.T, m rustManifest) {
		p := newRustPackage(m)
		if p == nil {
			return
		}
		for dir, key := range p.crates {
			if strings.Contains(key, "::") {
				rt.Fatalf("the crate key of %s is %q", dir, key)
			}
		}
	}
	fragments := []string{"[package]", "[lib]", "[[bin]]", "[", "]", "name", "path", "lib.path", " = ", "\"a::b\"", "\"a::b/main.rs\"", "'x'", "\"\"\"", "'''", "\"", "'", "\\", "#", "{", "}", "\n", "\r\n", "\xef\xbb\xbf", "a-b", "."}
	t.Run("any text", func(t *testing.T) {
		rapid.Check(t, func(rt *rapid.T) {
			text := strings.Join(rapid.SliceOf(rapid.SampledFrom(fragments)).Draw(rt, "fragments"), "") +
				string(rapid.SliceOf(rapid.Byte()).Draw(rt, "bytes"))
			checkKeys(rt, scanRustManifest(text))
		})
	})
	t.Run("known values", func(t *testing.T) {
		name := rapid.StringMatching(`[a-z][a-z0-9_-]{0,8}`)
		file := rapid.StringMatching(`[a-z]{1,4}(/[a-z]{1,4}){0,2}\.rs`)
		rapid.Check(t, func(rt *rapid.T) {
			want := rustManifest{
				packageName: name.Draw(rt, "package"),
				libName:     name.Draw(rt, "library"),
				libPath:     file.Draw(rt, "library path"),
				targetPaths: rapid.SliceOfN(file, 1, 4).Draw(rt, "targets"),
			}
			comment := func() string { return rapid.SampledFrom([]string{"", " # name = \"no\"", "\r"}).Draw(rt, "comment") }
			quote := func(s string) string {
				q := rapid.SampledFrom([]string{`"`, `'`}).Draw(rt, "quote")
				return q + s + q
			}
			var root, sections strings.Builder
			section := func(table string, values ...string) {
				if rapid.Bool().Draw(rt, "dotted "+table) {
					for i := 0; i < len(values); i += 2 {
						fmt.Fprintf(&root, "%s.%s = %s%s\n", table, values[i], quote(values[i+1]), comment())
					}
					return
				}
				fmt.Fprintf(&sections, "[%s]%s\n", table, comment())
				for i := 0; i < len(values); i += 2 {
					fmt.Fprintf(&sections, "%s = %s%s\n", values[i], quote(values[i+1]), comment())
				}
			}
			section("package", "name", want.packageName)
			section("lib", "name", want.libName, "path", want.libPath)
			for _, target := range want.targetPaths {
				kind := rapid.SampledFrom([]string{"bin", "test", "bench", "example"}).Draw(rt, "kind")
				fmt.Fprintf(&sections, "[[%s]]%s\nname = \"x\"\npath = %s%s\n", kind, comment(), quote(target), comment())
			}
			got := scanRustManifest(root.String() + sections.String())
			if got.packageName != want.packageName || got.libName != want.libName || got.libPath != want.libPath || !slices.Equal(got.targetPaths, want.targetPaths) {
				rt.Fatalf("scan of\n%s%s= %+v, want %+v", root.String(), sections.String(), got, want)
			}
			checkKeys(rt, got)
			if p := newRustPackage(got); p == nil || p.crates[path.Dir(want.libPath)] != want.libName {
				rt.Fatalf("package = %+v, want the library %q in %s", p, want.libName, path.Dir(want.libPath))
			}
		})
	})
}
