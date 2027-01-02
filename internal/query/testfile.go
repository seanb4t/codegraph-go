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
// default or, where the tools accept every name, a published guideline.
// It leaves out a name that mostly belongs to helpers or to production
// code.
type testConvention struct {
	isTest func(path string) bool
	// leaf says that Affected ends its walk at a test file. Only Go has
	// it: no other package can import a _test.go file, so a test behind a
	// helper there is in the same directory, and go test runs both. In
	// each other language the walk goes on, because the tests behind a
	// helper such as TestUtils.java can be anywhere.
	leaf bool
	// limit says why codegraph can miss a test: isTest does not take the
	// name of its file, or the index does not hold its call. The help of
	// affected names the limits of Go.
	limit string
}

// jvmProductionRoot is the source root that Maven and Gradle compile
// into the product, with the main source sets of Kotlin Multiplatform.
var jvmProductionRoot = regexp.MustCompile(`(^|/)src/([A-Za-z0-9]+M|m)ain/`)

// jvmTests applies the default names of the Maven plugins Surefire
// (Test*, *Test, *Tests, *TestCase) and Failsafe (*IT, *ITCase) to one
// file extension. Two of the names are narrower here. Test* counts only
// in a test directory and before a capital letter, a digit or _, because
// it also names production classes, such as TestConnectionPool. *IT needs
// a lowercase letter or a digit before it, because EXIT.java also ends
// so. Failsafe's IT* is left out, because it also names interfaces, such
// as ITask.
func jvmTests(ext string) testConvention {
	names := matches(`(Test|Tests|TestCase|[a-z0-9]IT|ITCase)\.` + ext + `$|(^|/)tests?/(.*/)?Test[A-Z0-9_][^/]*\.` + ext + `$`)
	return testConvention{
		isTest: func(p string) bool { return names(p) && !jvmProductionRoot.MatchString(p) },
		limit:  otherNameLimit("Java or Kotlin"),
	}
}

// otherNameLimit is the limit of a language whose test tools accept a
// file with any name.
func otherNameLimit(language string) string {
	return "codegraph does not list a " + language + " test in a file without a usual test name"
}

// scriptLimit is the limit of JavaScript and TypeScript: a test that only
// names a class or a function makes no call of it, and a module that an
// import of a directory or of a package names is not found.
const scriptLimit = "codegraph follows calls only, and not each call through an import of a directory or of a package name, so it can miss a test"

// scriptTests holds the names that JavaScript and TypeScript share:
// __tests__ of Jest, .test and .spec of Jest and Vitest, -test and _test of
// Node.js, and the -spec and _spec of Jasmine and of the e2e tests of
// NestJS. Node.js also takes test-*, which is left out because test-utils
// is a common name of a helper. Jest and Node.js also take a file with
// the bare name test, which counts only at the root, because it also
// names the test command of a CLI. The bare name spec of Jest is left out.
var scriptTests = matches(`(^|/)__tests__/|[^/][._-](test|spec)\.[cm]?[jt]sx?$|^test\.[cm]?[jt]sx?$`)

// javaScriptTests adds the names of tools that read only JavaScript by
// default: *Spec of Jasmine in a directory of tests, because swaggerSpec.js
// is production code, and each file directly in the test directory of a
// package, which is the default of Mocha. Below src, a directory test can
// hold the test command of a CLI.
var javaScriptTests = func() func(string) bool {
	jasmine := matches(`(^|/)(spec|tests?)/(.*/)?[^/]*Spec\.m?js$`)
	mocha := matches(`(^|/)test/[^/]+\.[cm]?js$`)
	return func(p string) bool {
		return scriptTests(p) || jasmine(p) || mocha(p) && !strings.Contains("/"+p, "/src/")
	}
}()

// testConventionByExt is the one definition of a test file. Each indexed
// extension has an entry. An entry whose pattern never takes the
// extension, such as .hpp, is there for its limit.
var testConventionByExt = conventions(map[string]testConvention{
	".go":   {isTest: goextract.IsGoTestFile, leaf: true},
	".java": jvmTests("java"),
	// Surefire reads its patterns as class names, so they hold for Kotlin.
	".kt .kts": jvmTests("kt"),
	// The names of the guidelines and the samples of ASP.NET Core. The
	// .NET test tools select no file by its name.
	".cs": {isTest: matches(`Tests?\.cs$`), limit: otherNameLimit("C#")},
	// The default of pytest, and tests.py, which Django creates. The
	// test*.py of unittest also takes testing.py and testclient.py.
	".py": {
		isTest: matches(`(^|/)(test_[^/]*|[^/]*_test|tests)\.py$`),
		limit:  "codegraph does not see each call on a fixture or another value without a known type, so it can miss a Python test",
	},
	".ts .tsx":           {isTest: scriptTests, limit: scriptLimit},
	".js .jsx .mjs .cjs": {isTest: javaScriptTests, limit: scriptLimit},
	// Cargo builds tests/*.rs and tests/*/main.rs as tests, and leaves
	// tests/common/mod.rs to helpers. The Rust book puts unit tests in a
	// module named tests, which can have its own file.
	".rs": {
		isTest: matches(`(^|/)tests/([^/]+/main|[^/]+)\.rs$|(^|/)tests\.rs$`),
		limit:  "codegraph does not list a unit test inside a Rust source file, or a test in a module of an integration test",
	},
	// The defaults of RSpec and Minitest. test_helper.rb holds the
	// configuration of the tests in Rails.
	".rb": {
		isTest: func(p string) bool { return rubyTests(p) && path.Base(p) != "test_helper.rb" },
		limit:  "codegraph does not see a call in a block outside a method, such as that of it, and not each call into another file, so it can miss a Ruby test",
	},
	// The default of PHPUnit.
	".php": {
		isTest: matches(`Test\.php$`),
		limit:  "codegraph does not see each call from another namespace, or a call in a top-level callback, so it can miss a PHP test",
	},
	// The name that `swift package init` gives.
	".swift": {isTest: matches(`Tests\.swift$`), limit: otherNameLimit("Swift")},
	// The Google C++ Style Guide, which GoogleTest follows.
	".cc .cpp .cxx .hh .hpp": {isTest: matches(`[^/]_(unit)?test\.(cc|cpp|cxx)$`), limit: otherNameLimit("C++")},
	// No test tool for C is common enough to give a name.
	".c .h": {
		isTest: func(string) bool { return false },
		limit:  "codegraph knows no usual file name of a C test, so it lists no test in a C file",
	},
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

// conventionOf gives the convention of the file at p, and p with its
// extension in lower case, because the index also takes A.JAVA. A file
// that codegraph does not index has no convention.
func conventionOf(p string) (c testConvention, norm string, ok bool) {
	ext := path.Ext(p)
	lower := strings.ToLower(ext)
	c, ok = testConventionByExt[lower]
	return c, strings.TrimSuffix(p, ext) + lower, ok
}

// isTestPath reports whether the file at p, a path with forward slashes,
// is a test file by the convention of its language. It reads no symbol
// name: a production helper can be named TestConnectionPool.
func isTestPath(p string) bool {
	c, norm, ok := conventionOf(p)
	return ok && c.isTest(norm)
}

// endsWalk reports whether the walk of Affected ends at the test file p.
func endsWalk(p string) bool {
	c, _, _ := conventionOf(p)
	return c.leaf
}

// testLimit says which tests codegraph cannot show for the language of
// the file at p. It is empty when there is no such limit, and for a file
// that codegraph does not index.
func testLimit(p string) string {
	c, _, _ := conventionOf(p)
	return c.limit
}

// limitNotes sorts the limits of a set of files and drops the empty one.
// It is nil when no file has a limit.
func limitNotes(limits map[string]bool) []string {
	delete(limits, "")
	return slices.Sorted(maps.Keys(limits))
}
