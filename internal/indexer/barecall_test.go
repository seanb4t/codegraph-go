package indexer

import (
	"testing"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// TestBareCallSkipsMethods checks that a bare call targets the function
// of its name and never a method of that name, in each language where a
// method call needs a written receiver.
func TestBareCallSkipsMethods(t *testing.T) {
	cases := []struct {
		name       string
		files      map[string]string
		callerFile string
		targetFile string
	}{
		{
			name: "go function in another file of the package",
			files: map[string]string{
				"go.mod": "module example.com/m\n\ngo 1.26\n",
				"a.go":   "package m\n\ntype S struct{}\n\nfunc (s S) helper() int { return helper() }\n",
				"b.go":   "package m\n\nfunc helper() int { return 1 }\n",
			},
			callerFile: "a.go",
			targetFile: "b.go",
		},
		{
			name: "python function before the class",
			files: map[string]string{
				"m.py": "def helper():\n    return 1\n\n\nclass S:\n    def helper(self):\n        return helper()\n",
			},
			callerFile: "m.py",
			targetFile: "m.py",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := indexTree(t, tc.files)
			method := g.node(t, tc.callerFile, goextract.KindMethod, "helper", "")
			function := g.node(t, tc.targetFile, goextract.KindFunction, "helper", "")
			g.requireOnlyCall(t, method, function)
		})
	}
}

// TestBareCallWithNoFunctionHasNoEdge checks that a bare call gets no
// edge when the only declaration of its name is a method, and that a
// call with a receiver still reaches that method.
func TestBareCallWithNoFunctionHasNoEdge(t *testing.T) {
	cases := []struct {
		name  string
		file  string
		files map[string]string
	}{
		{
			name: "rust",
			file: "src/lib.rs",
			files: map[string]string{
				"Cargo.toml": "[package]\nname = \"m\"\nversion = \"0.1.0\"\n",
				"src/lib.rs": "pub struct S;\n\nimpl S {\n    pub fn helper(&self) -> usize {\n        helper()\n    }\n\n    pub fn run(&self) -> usize {\n        self.helper()\n    }\n}\n",
			},
		},
		{
			name: "typescript",
			file: "m.ts",
			files: map[string]string{
				"m.ts": "export class S {\n  helper(): number {\n    return helper();\n  }\n\n  run(): number {\n    return this.helper();\n  }\n}\n",
			},
		},
		{
			name: "php",
			file: "m.php",
			files: map[string]string{
				"m.php": "<?php\n\nclass S {\n    function helper() {\n        return helper();\n    }\n\n    function run() {\n        return $this->helper();\n    }\n}\n",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := indexTree(t, tc.files)
			helper := g.node(t, tc.file, goextract.KindMethod, "helper", "")
			g.requireOnlyCall(t, g.node(t, tc.file, goextract.KindMethod, "run", ""), helper)
			for id := range g.callTargets(helper) {
				t.Errorf("helper calls %s, want no call edge", g.describe(id))
			}
		})
	}
}

// TestBareCallKeepsImplicitReceiver checks that a bare call still
// targets a method of the caller's class in a language where the call
// takes the receiver of its caller.
func TestBareCallKeepsImplicitReceiver(t *testing.T) {
	const file = "A.java"
	g := indexTree(t, map[string]string{file: `class A {
    int helper() {
        return 1;
    }

    int run() {
        return helper();
    }
}
`})
	g.requireOnlyCall(t, g.node(t, file, goextract.KindMethod, "run", ""), g.node(t, file, goextract.KindMethod, "helper", ""))
}
