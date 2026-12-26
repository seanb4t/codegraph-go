package indexer

import (
	"slices"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// TestOverridePairsByParameterCount indexes a chain of three classes. The
// first and the last declare run with no parameter, and the middle one
// declares run with one. In a language with overloads the method of the
// middle class is an overload: it overrides nothing, and the method of the
// last class overrides the one of the first. In a language without
// overloads a method overrides the method of the same name in the nearest
// supertype, whatever the parameters of the two are.
func TestOverridePairsByParameterCount(t *testing.T) {
	for _, tc := range []struct {
		name           string
		base, mid, sub string
		files          map[string]string
		method         string
		midOverrides   []string
		subOverrides   []string
	}{
		{
			name: "java", base: "p/Base.java", mid: "p/Mid.java", sub: "p/Sub.java", method: "run",
			files: map[string]string{
				"p/Base.java": "package p;\n\npublic class Base {\n    void run() {}\n}\n",
				"p/Mid.java":  "package p;\n\npublic class Mid extends Base {\n    void run(int a) {}\n}\n",
				"p/Sub.java":  "package p;\n\npublic class Sub extends Mid {\n    void run() {}\n}\n",
			},
			subOverrides: []string{"p/Base.java Base.run"},
		},
		{
			name: "csharp", base: "Base.cs", mid: "Mid.cs", sub: "Sub.cs", method: "Run",
			files: map[string]string{
				"Base.cs": "namespace P;\n\npublic class Base\n{\n    public virtual void Run() {}\n}\n",
				"Mid.cs":  "namespace P;\n\npublic class Mid : Base\n{\n    public void Run(int a) {}\n}\n",
				"Sub.cs":  "namespace P;\n\npublic class Sub : Mid\n{\n    public override void Run() {}\n}\n",
			},
			subOverrides: []string{"Base.cs Base.Run"},
		},
		{
			name: "kotlin", base: "Base.kt", mid: "Mid.kt", sub: "Sub.kt", method: "run",
			files: map[string]string{
				"Base.kt": "package p\n\nopen class Base {\n    open fun run() {}\n}\n",
				"Mid.kt":  "package p\n\nopen class Mid : Base() {\n    fun run(a: Int) {}\n}\n",
				"Sub.kt":  "package p\n\nclass Sub : Mid() {\n    override fun run() {}\n}\n",
			},
			subOverrides: []string{"Base.kt Base.run"},
		},
		{
			name: "python", base: "base.py", mid: "mid.py", sub: "sub.py", method: "run",
			files: map[string]string{
				"base.py": "class Base:\n    def run(self):\n        pass\n",
				"mid.py":  "from base import Base\n\n\nclass Mid(Base):\n    def run(self, a):\n        pass\n",
				"sub.py":  "from mid import Mid\n\n\nclass Sub(Mid):\n    def run(self):\n        pass\n",
			},
			midOverrides: []string{"base.py Base.run"},
			subOverrides: []string{"mid.py Mid.run"},
		},
		{
			name: "typescript", base: "base.ts", mid: "mid.ts", sub: "sub.ts", method: "run",
			files: map[string]string{
				"base.ts": "export class Base {\n  run() {}\n}\n",
				"mid.ts":  "import { Base } from \"./base\";\n\nexport class Mid extends Base {\n  run(a?: number) {}\n}\n",
				"sub.ts":  "import { Mid } from \"./mid\";\n\nexport class Sub extends Mid {\n  run() {}\n}\n",
			},
			midOverrides: []string{"base.ts Base.run"},
			subOverrides: []string{"mid.ts Mid.run"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, closeGraph := openIndexed(t, tc.files)
			defer closeGraph()
			for _, m := range []struct {
				path string
				want []string
			}{{tc.mid, tc.midOverrides}, {tc.sub, tc.subOverrides}} {
				got := edgeTargetsOf(t, g, declRef{m.path, goextract.KindMethod, tc.method}, goextract.EdgeKindOverrides)
				if !slices.Equal(got, m.want) {
					t.Errorf("%s in %s overrides %q, want %q", tc.method, m.path, got, m.want)
				}
			}
		})
	}
}
