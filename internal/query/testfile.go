package query

import (
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// testConvention says which files of one language are test files. It
// follows the names that the test tools of the language select by
// default, and leaves out a name that also belongs to helpers or to
// production code. A test is a leaf in the walk of Affected, so a helper
// that counts as a test hides the tests that call it.
type testConvention struct {
	isTest func(path string) bool
	// limit says which tests a file name cannot show. It is empty when
	// the file names are enough.
	limit string
}

// jvmProductionRoot is the source root that Maven and Gradle compile
// into the product, with the main source sets of Kotlin Multiplatform.
var jvmProductionRoot = regexp.MustCompile(`(^|/)src/([A-Za-z0-9]+M|m)ain/`)

// jvmTests applies the default names of the Maven plugins Surefire
// (Test*, *Test, *Tests, *TestCase) and Failsafe (*IT, *ITCase) to one
// file extension. Two of the names are narrower here. Test* counts only
// in a test directory and before a capital letter, because it also names
// production classes, such as TestConnectionPool. Failsafe's IT* is left
// out, because it also names interfaces, such as ITask.
func jvmTests(ext string) func(string) bool {
	names := matches(`(Test|Tests|TestCase|[a-z0-9]IT|ITCase)\.` + ext + `$|(^|/)tests?/(.*/)?Test[A-Z0-9_][^/]*\.` + ext + `$`)
	return func(p string) bool { return names(p) && !jvmProductionRoot.MatchString(p) }
}

// scriptTests holds the names that JavaScript and TypeScript share:
// __tests__, .test and .spec of Jest and Vitest, -test and _test of
// Node.js, and the -spec of Jasmine and of the e2e tests of NestJS.
// Node.js also takes test-*, which is left out because test-utils is a
// common name of a helper. Jest and Node.js also take a file with the
// bare name test, which counts only at the root, because it also names
// the test command of a CLI.
var scriptTests = matches(`(^|/)__tests__/|[^/][._-](test|spec)\.[cm]?[jt]sx?$|^test\.[cm]?[jt]sx?$`)

// javaScriptTests adds the names of tools that read only JavaScript by
// default: *Spec of Jasmine, and each file directly in the test
// directory of a package, which is the default of Mocha.
var javaScriptTests = func() func(string) bool {
	jasmine := matches(`Spec\.m?js$`)
	mocha := matches(`(^|/)test/[^/]+\.[cm]?js$`)
	return func(p string) bool {
		return scriptTests(p) || jasmine(p) || mocha(p) && !strings.Contains("/"+p, "/src/")
	}
}()

// testConventionByExt is the one definition of a test file. An indexed
// extension that is not here has no known convention, and testLimit says
// so. C is such a language: no test tool for it is common enough to give
// a name.
var testConventionByExt = conventions(map[string]testConvention{
	".go":   {isTest: goextract.IsGoTestFile},
	".java": {isTest: jvmTests("java")},
	// Surefire reads its patterns as class names, so they hold for Kotlin.
	".kt .kts": {isTest: jvmTests("kt")},
	// The names of the guidelines and the samples of ASP.NET Core. The
	// .NET test tools select no file by its name.
	".cs": {isTest: matches(`Tests?\.cs$`)},
	// The default of pytest, and tests.py, which Django creates. The
	// test*.py of unittest also takes testing.py and testclient.py.
	".py":                {isTest: matches(`(^|/)(test_[^/]*|[^/]*_test|tests)\.py$`)},
	".ts .tsx":           {isTest: scriptTests},
	".js .jsx .mjs .cjs": {isTest: javaScriptTests},
	// Cargo builds tests/*.rs and tests/*/main.rs as tests, and leaves
	// tests/common/mod.rs to helpers. The Rust book puts unit tests in a
	// module named tests, which can have its own file.
	".rs": {
		isTest: matches(`(^|/)tests/([^/]+/main|[^/]+)\.rs$|(^|/)tests\.rs$`),
		limit:  "codegraph does not list a unit test inside a Rust source file",
	},
	// The defaults of RSpec and Minitest. test_helper.rb holds the
	// configuration of the tests in Rails.
	".rb": {isTest: func(p string) bool { return rubyTests(p) && path.Base(p) != "test_helper.rb" }},
	// The default of PHPUnit.
	".php": {isTest: matches(`Test\.php$`)},
	// The name that `swift package init` gives.
	".swift": {isTest: matches(`Tests\.swift$`)},
	// The Google C++ Style Guide, which GoogleTest follows.
	".cc .cpp .cxx .hh .hpp": {isTest: matches(`[^/]_(unit)?test\.(cc|cpp|cxx)$`)},
})

var rubyTests = matches(`_(spec|test)\.rb$|(^|/)test/(.*/)?test_[^/]*\.rb$`)

// matches gives the predicate of one pattern.
func matches(pattern string) func(string) bool {
	return regexp.MustCompile(pattern).MatchString
}

// conventions gives each extension of a key its own entry.
func conventions(byExts map[string]testConvention) map[string]testConvention {
	byExt := make(map[string]testConvention)
	for exts, c := range byExts {
		for ext := range strings.FieldsSeq(exts) {
			byExt[ext] = c
		}
	}
	return byExt
}

// isTestPath reports whether the file at p, a path with forward slashes,
// is a test file by the convention of its language. It reads no symbol
// name: a production helper can be named TestConnectionPool.
func isTestPath(p string) bool {
	c, ok := testConventionByExt[path.Ext(p)]
	return ok && c.isTest(p)
}

// testLimit says why the file at p can hold a test that isTestPath does
// not show. It is empty when the name of the file is enough.
func testLimit(p string) string {
	ext := path.Ext(p)
	if ext == "" {
		return ""
	}
	c, ok := testConventionByExt[ext]
	if !ok {
		return "codegraph knows no test file convention for " + ext + " files, so it lists no test in them"
	}
	return c.limit
}

// limitNotes sorts the limits of a set of files and drops the empty one.
// It is nil when no file has a limit.
func limitNotes(limits map[string]bool) []string {
	delete(limits, "")
	return slices.Sorted(maps.Keys(limits))
}
