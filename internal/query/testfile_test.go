package query

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/seanb4t/codegraph-go/internal/indexer/extract"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// TestIsTestPath holds, for each language, the names that its test tools
// read as tests, and names close to them that are no tests.
func TestIsTestPath(t *testing.T) {
	for _, tc := range []struct {
		language string
		tests    []string
		others   []string
	}{
		{
			"go",
			[]string{"pkg/foo_test.go"},
			[]string{"pkg/foo.go", "pkg/test_foo.go", "tests/helper.go", "pkg/FooTest.go"},
		},
		{
			"java",
			[]string{
				"ATest.java", "src/test/java/app/ATests.java", "src/test/java/app/ATestCase.java",
				"src/test/java/app/TestA.java", "tests/app/TestA.java", "src/it/java/app/StoreIT.java", "app/StoreITCase.java",
			},
			[]string{
				"src/test/java/app/Fixtures.java", "src/main/java/app/TestConnectionPool.java", "app/TestConnectionPool.java",
				"src/main/java/app/LoadTest.java", "src/test/java/app/Testable.java", "app/EXIT.java", "app/Contest.java", "app/Latest.java",
			},
		},
		{
			"kotlin",
			[]string{"src/test/kotlin/ATest.kt", "src/commonTest/kotlin/ATests.kt", "src/test/kotlin/TestA.kt"},
			[]string{"src/main/kotlin/LoadTest.kt", "src/commonMain/kotlin/LoadTest.kt", "src/test/kotlin/Fixtures.kt", "FunSpec.kt", "build.gradle.kts"},
		},
		{
			"csharp",
			[]string{"test/App.Tests/ATests.cs", "ATest.cs"},
			[]string{"test/App.Tests/Support/Sink.cs", "src/App/Contest.cs", "TestHost.cs"},
		},
		{
			"python",
			[]string{"test_a.py", "tests/test_a.py", "pkg/a_test.py", "polls/tests.py", "test_a.PY"},
			[]string{"tests/conftest.py", "tests/utils.py", "tests/__init__.py", "testing.py", "testclient.py", "latest.py", "contest.py"},
		},
		{
			"typescript",
			[]string{
				"a.test.ts", "src/a.spec.ts", "test/app.e2e-spec.ts", "src/__tests__/a.ts", "a_test.ts", "a-test.ts",
				"src/a.test.tsx", "src/__tests__/deep/a.tsx",
			},
			[]string{"test/helpers.ts", "test-utils.ts", "test-utils.tsx", "src/commands/test.ts", "src/spec.ts", "latest.ts", "OpenApiSpec.ts"},
		},
		{
			"javascript",
			[]string{
				"a.test.js", "a.spec.jsx", "a.test.mjs", "a.test.cjs", "a-test.js", "a_test.js", "test.js",
				"spec/PlayerSpec.js", "test/app.js", "packages/x/test/app.cjs", "tests/ng/PlayerSpec.mjs",
			},
			[]string{"test/support/server.js", "src/commands/test/run.js", "test-utils.js", "src/commands/test.js", "latest.js", "src/swaggerSpec.js"},
		},
		{
			"rust",
			[]string{"tests/a.rs", "crates/x/tests/a.rs", "tests/suite/main.rs", "src/foo/tests.rs", "src/foo/tests/mod.rs"},
			[]string{"tests/common/mod.rs", "tests/suite/util.rs", "src/lib.rs", "src/testutil.rs", "src/a_test.rs", "src/contests.rs"},
		},
		{
			"ruby",
			[]string{"spec/a_spec.rb", "test/a_test.rb", "test/test_a.rb", "test/unit/test_a.rb"},
			[]string{"spec/spec_helper.rb", "test/test_helper.rb", "lib/test_a.rb", "lib/spec.rb"},
		},
		{
			"php",
			[]string{"tests/ATest.php", "ATest.php", "src/Component/Mailer/Tests/ATest.php", "src/Test/Unit/ATest.php", "src/Cart/ATest.php"},
			[]string{"tests/TestCase.php", "tests/bootstrap.php", "src/Latest.php"},
		},
		{
			"swift",
			[]string{"Tests/AppTests/AppTests.swift"},
			[]string{"Tests/AppTests/Helpers.swift", "Sources/App/Contests.swift"},
		},
		{
			"cpp",
			[]string{"a_test.cc", "src/a_test.cpp", "a_test.cxx", "a_unittest.cc"},
			[]string{"test_util.cc", "a_test.hpp", "contest.cc"},
		},
		{
			"no known convention",
			nil,
			[]string{"tests/test_a.c", "a_test.c", "test_a.h", "a_test.zig", "Makefile", ""},
		},
	} {
		t.Run(tc.language, func(t *testing.T) {
			for _, p := range tc.tests {
				if !isTestPath(p) {
					t.Errorf("isTestPath(%q) = false, want true", p)
				}
			}
			for _, p := range tc.others {
				if isTestPath(p) {
					t.Errorf("isTestPath(%q) = true, want false", p)
				}
			}
		})
	}
}

// TestEveryIndexedExtensionHasATestAnswer checks that a new language
// cannot join the index without a decision about its tests, and that each
// language but Go says which tests codegraph can miss. The walk of
// Affected ends only at a Go test, because a helper of another language
// would hide the tests behind it.
func TestEveryIndexedExtensionHasATestAnswer(t *testing.T) {
	var noLimit, ends []string
	for ext := range extract.RegisteredLanguageExtensions() {
		if _, ok := testConventionByExt[ext]; !ok {
			t.Errorf("testConventionByExt has no entry for %s", ext)
		}
		if testLimit("a"+ext) == "" {
			noLimit = append(noLimit, ext)
		}
		if endsWalk("a" + ext) {
			ends = append(ends, ext)
		}
	}
	if diff := cmp.Diff([]string{".go"}, noLimit); diff != "" {
		t.Errorf("extensions with no limit (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{".go"}, ends); diff != "" {
		t.Errorf("extensions that end the walk (-want +got):\n%s", diff)
	}
}

// locationFiles gives the file of each row.
func locationFiles(locs []Location) []string {
	var out []string
	for _, l := range locs {
		out = append(out, l.FilePath)
	}
	return out
}

// TestAffectedAndExploreKnowTheTestsOfEachLanguage indexes one changed
// file and one test that calls it, for three of the languages.
// TestIsTestPath holds the names of each language.
func TestAffectedAndExploreKnowTheTestsOfEachLanguage(t *testing.T) {
	for _, tc := range []struct {
		language, changed, test string
		notes                   []string
		files                   map[string]string
	}{
		{"java", "A.java", "ATest.java", []string{noteJVM}, map[string]string{
			"A.java":     "package app;\n\npublic class A {\n    public void run() {}\n}\n",
			"ATest.java": "package app;\n\nclass ATest {\n    void testRun() { A a = new A(); a.run(); }\n}\n",
		}},
		{"python", "a.py", "test_a.py", []string{notePython}, map[string]string{
			"a.py":      "def run():\n    pass\n",
			"test_a.py": "from a import run\n\ndef test_run():\n    run()\n",
		}},
		{"typescript", "a.ts", "a.test.ts", []string{noteScript}, map[string]string{
			"a.ts":      "export function run() {}\n",
			"a.test.ts": "import { run } from \"./a\";\nexport function testRun() { run(); }\n",
		}},
	} {
		t.Run(tc.language, func(t *testing.T) {
			e := treeEngine(t, tc.files)
			got, err := e.Affected([]string{tc.changed}, 0)
			if err != nil {
				t.Fatalf("Affected(%s): %v", tc.changed, err)
			}
			if files := slices.Compact(locationFiles(got.AffectedTests)); !slices.Equal(files, []string{tc.test}) {
				t.Errorf("Affected(%s) lists tests of %v, want %s", tc.changed, files, tc.test)
			}
			if diff := cmp.Diff(tc.notes, got.Notes); diff != "" {
				t.Errorf("Affected(%s) notes (-want +got):\n%s", tc.changed, diff)
			}

			out, err := e.Explore("run", 0)
			if err != nil {
				t.Fatalf("Explore(run): %v", err)
			}
			if want := "; tests: `" + tc.test + "`"; !strings.Contains(out, want) {
				t.Errorf("Explore(run) does not hold %q:\n%s", want, out)
			}
			if strings.Contains(out, "- note: ") {
				t.Errorf("Explore(run) holds a note, but its only caller is a test:\n%s", out)
			}
		})
	}
}

// TestAffectedWalksThroughATestHelper checks that a helper does not hide
// the test that calls it: neither one that is no test file, nor one
// whose file name looks like a test. A test file that the walk reaches
// gives no note.
func TestAffectedWalksThroughATestHelper(t *testing.T) {
	e := New(&traverseFakeReader{
		nodes: map[string]*schema.Node{
			"run":    {Id: "run", Kind: "function", Name: "run", FilePath: "a.py"},
			"helper": {Id: "helper", Kind: "function", Name: "make_client", FilePath: "tests/utils.py"},
			"test":   {Id: "test", Kind: "function", Name: "test_run", FilePath: "tests/test_a.py"},
			"named":  {Id: "named", Kind: "method", Name: "start", FilePath: "src/test/java/TestUtils.java"},
			"behind": {Id: "behind", Kind: "method", Name: "runs", FilePath: "src/test/java/ATest.java"},
		},
		edges: []*schema.Edge{
			{Source: "helper", Target: "run", Kind: goextract.RefKindCalls},
			{Source: "test", Target: "helper", Kind: goextract.RefKindCalls},
			{Source: "named", Target: "run", Kind: goextract.RefKindCalls},
			{Source: "behind", Target: "named", Kind: goextract.RefKindCalls},
		},
	})
	got, err := e.Affected([]string{"a.py"}, 0)
	if err != nil {
		t.Fatalf("Affected: %v", err)
	}
	if diff := cmp.Diff([]string{"runs", "start", "test_run"}, rowNames(got.AffectedTests)); diff != "" {
		t.Errorf("tests affected by a.py (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{notePython}, got.Notes); diff != "" {
		t.Errorf("notes (-want +got):\n%s", diff)
	}
}

const (
	noteC      = "codegraph knows no usual file name of a C test, so it lists no test in a C file"
	noteRust   = "codegraph does not list a unit test inside a Rust source file, or a test in a module of an integration test"
	noteJVM    = "codegraph does not list a Java or Kotlin test in a file without a usual test name"
	noteCSharp = "codegraph does not list a C# test in a file without a usual test name"
	noteScript = "codegraph does not see a call in a top-level callback, such as that of it(), so it can miss a test"
	notePython = "codegraph does not see each call on a fixture or another value without a known type, so it can miss a Python test"
	noteRuby   = "codegraph does not see a call in a block outside a method, such as that of it, and not each call into another file, so it can miss a Ruby test"
	notePHP    = "codegraph does not see each call from another namespace, or a call in a top-level callback, so it can miss a PHP test"
)

// TestOutputSaysWhenATestCanStayUnseen checks that neither command
// claims that no test exists where codegraph can miss one, because of
// the name of its file or because the index does not hold its call.
func TestOutputSaysWhenATestCanStayUnseen(t *testing.T) {
	for _, tc := range []struct {
		name, changed, note string
		files               map[string]string
	}{
		{"no known convention", "a.c", noteC, map[string]string{
			"a.c":       "int run(void) { return 1; }\n",
			"check_a.c": "int run(void);\nint main(void) { return run(); }\n",
		}},
		{"unit tests in the source file", "src/lib.rs", noteRust, map[string]string{
			"Cargo.toml": "[package]\nname = \"x\"\nversion = \"0.1.0\"\n",
			"src/lib.rs": "pub fn run() {}\n\npub fn go() { run(); }\n",
		}},
		{"a test with another file name", "A.cs", noteCSharp, map[string]string{
			"A.cs":      "class A { public void run() {} public void Go() { run(); } }\n",
			"AFacts.cs": "class AFacts { public void Runs() { A a = new A(); a.run(); } }\n",
		}},
		{"a call in a top-level callback", "a.ts", noteScript, map[string]string{
			"a.ts":      "export function run() {}\nexport function go() { run(); }\n",
			"a.test.ts": "import { run } from \"./a\";\nit(\"runs\", () => { run(); });\n",
		}},
		{"a call on a fixture", "a.py", notePython, map[string]string{
			"a.py":      "class Client:\n    def run(self):\n        pass\n\ndef go():\n    Client().run()\n",
			"test_a.py": "def test_run(client):\n    client.run()\n",
		}},
		{"a call in a block", "Cart.rb", noteRuby, map[string]string{
			"Cart.rb":      "class Cart\n  def self.run; end\n  def self.go; run(); end\nend\n",
			"cart_spec.rb": "require_relative \"Cart\"\nRSpec.describe Cart do\n  it \"runs\" do\n    Cart.run()\n  end\nend\n",
		}},
		{"a call from another namespace", "src/Cart.php", notePHP, map[string]string{
			"src/Cart.php":       "<?php\nnamespace App;\nclass Cart {\n    public static function run() {}\n    public static function go() { Cart::run(); }\n}\n",
			"tests/CartTest.php": "<?php\nnamespace App\\Tests;\nuse App\\Cart;\nclass CartTest {\n    public function testRun() { Cart::run(); }\n}\n",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := treeEngine(t, tc.files)
			got, err := e.Affected([]string{tc.changed}, 0)
			if err != nil {
				t.Fatalf("Affected(%s): %v", tc.changed, err)
			}
			if diff := cmp.Diff([]string{tc.note}, got.Notes); diff != "" {
				t.Errorf("notes of affected (-want +got):\n%s", diff)
			}

			out, err := e.Explore("run", 0)
			if err != nil {
				t.Fatalf("Explore(run): %v", err)
			}
			if want := "; no test file among the callers\n"; !strings.Contains(out, want) {
				t.Errorf("Explore(run) does not hold %q:\n%s", want, out)
			}
			if n := strings.Count(out, "\n- note: "+tc.note+"\n"); n != 1 {
				t.Errorf("Explore(run) holds the note %d times, want once:\n%s", n, out)
			}
			if strings.Contains(out, "no covering tests found") {
				t.Errorf("Explore(run) claims that there is no test:\n%s", out)
			}
		})
	}
}

// TestBlastNotesGivesEachNoteOnce checks that the note stays at a symbol
// that also has a test, and that two symbols do not repeat it.
func TestBlastNotesGivesEachNoteOnce(t *testing.T) {
	got := BlastNotes([]ExploreBlast{
		{Notes: []string{"b"}, TestFiles: []string{"ATest.java"}},
		{Notes: []string{"a"}},
		{Notes: []string{"a"}},
	})
	if diff := cmp.Diff([]string{"a", "b"}, got); diff != "" {
		t.Errorf("notes (-want +got):\n%s", diff)
	}
}

// TestAffectedNotesTheFilesOfTheWalk checks which files give a note: each
// given file, also one that the index does not hold or that can be a
// helper with the name of a test, and a caller that is no test file.
func TestAffectedNotesTheFilesOfTheWalk(t *testing.T) {
	e := New(&traverseFakeReader{
		nodes: map[string]*schema.Node{
			"run":  {Id: "run", Kind: "function", Name: "run", FilePath: "a.go"},
			"call": {Id: "call", Kind: "function", Name: "call", FilePath: "b.c"},
			"it":   {Id: "it", Kind: "function", Name: "it", FilePath: "tests/a.rs"},
		},
		edges: []*schema.Edge{{Source: "call", Target: "run", Kind: goextract.RefKindCalls}},
	})
	for changed, want := range map[string][]string{
		"a.go":       {noteC},
		"missing.C":  {noteC},
		"tests/a.rs": {noteRust},
		"README.md":  nil,
	} {
		got, err := e.Affected([]string{changed}, 0)
		if err != nil {
			t.Fatalf("Affected(%s): %v", changed, err)
		}
		if diff := cmp.Diff(want, got.Notes); diff != "" {
			t.Errorf("notes of Affected(%s) (-want +got):\n%s", changed, diff)
		}
	}
}

// TestAffectedNotesOnlyTheWalkedFiles checks that a file that the walk
// does not reach gives no note, so a change of Go code stays without one.
func TestAffectedNotesOnlyTheWalkedFiles(t *testing.T) {
	e := New(&traverseFakeReader{nodes: map[string]*schema.Node{
		"run":   {Id: "run", Kind: "function", Name: "Run", FilePath: "a.go"},
		"other": {Id: "other", Kind: "function", Name: "other", FilePath: "b.c"},
	}})
	got, err := e.Affected([]string{"a.go"}, 0)
	if err != nil {
		t.Fatalf("Affected: %v", err)
	}
	data, err := MarshalAffectedJSON(got)
	if err != nil {
		t.Fatalf("MarshalAffectedJSON: %v", err)
	}
	if want := `{"files":["a.go"],"affectedTests":[]}`; string(data) != want {
		t.Errorf("affected --json of a Go file = %s, want %s", data, want)
	}
}
