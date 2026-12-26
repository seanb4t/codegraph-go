package indexer

import (
	"maps"
	"slices"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// TestCallOnOtherReceiverIgnoresSupertypesOfCaller indexes a class that
// inherits a method, and calls of that name in its own methods. A call on
// the calling object reaches the inherited method: a bare call in a
// language with an implicit this, a call on the receiver of the method,
// and a call on super. A call on another receiver, whose type the index
// does not hold, stays unresolved, although a supertype of the calling
// class has a method of that name. So does a bare call in a language
// where a bare name is no method of the enclosing type.
func TestCallOnOtherReceiverIgnoresSupertypesOfCaller(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files map[string]string
		path  string
		kind  string
		// calls maps a method of path to the targets of its calls.
		calls map[string][]string
	}{
		{
			name: "java",
			files: map[string]string{
				"p/Base.java": "package p;\n\npublic class Base {\n    void close() {}\n    void helper() {}\n}\n",
				"p/Sub.java":  "package p;\n\nimport java.io.Reader;\n\npublic class Sub extends Base {\n    void use(Reader r) throws Exception {\n        r.close();\n    }\n\n    void bare() {\n        helper();\n    }\n\n    void viaSuper() {\n        super.close();\n    }\n}\n",
			},
			path: "p/Sub.java", kind: goextract.KindMethod,
			calls: map[string][]string{
				"use":      nil,
				"bare":     {"p/Base.java Base.helper"},
				"viaSuper": {"p/Base.java Base.close"},
			},
		},
		{
			// The two overloads of from return different types, so the
			// type of the receiver of compare is unknown.
			name: "java, the result of an ambiguous call",
			files: map[string]string{
				"p/Fluent.java": "package p;\n\npublic class Fluent<E> {\n    public static <E> Fluent<E> from(Iterable<E> it) { return null; }\n    public static <E> Other from(E[] it) { return null; }\n    public Object compare(Object a) { return null; }\n}\n",
				"p/Other.java":  "package p;\n\npublic class Other {\n    public Object compare(Object a) { return null; }\n}\n",
				"p/Base.java":   "package p;\n\npublic class Base {\n    public Object compare(Object a) { return null; }\n}\n",
				"p/Caller.java": "package p;\n\npublic class Caller extends Base {\n    Object use(Iterable<String> r) {\n        return Fluent.from(r).compare(r);\n    }\n}\n",
			},
			path: "p/Caller.java", kind: goextract.KindMethod,
			calls: map[string][]string{"use": {"p/Fluent.java Fluent.from"}},
		},
		{
			name: "go",
			files: map[string]string{
				"go.mod":  "module example.com/m\n\ngo 1.27\n",
				"base.go": "package m\n\ntype Base struct{}\n\nfunc (Base) Close() error { return nil }\n",
				"sub.go":  "package m\n\nimport \"os\"\n\ntype Sub struct{ Base }\n\nfunc (s Sub) Use(f *os.File) error {\n\treturn f.Close()\n}\n\nfunc (s Sub) ViaRecv() error {\n\treturn s.Close()\n}\n",
			},
			path: "sub.go", kind: goextract.KindMethod,
			calls: map[string][]string{
				"Use":     nil,
				"ViaRecv": {"base.go Base.Close"},
			},
		},
		{
			name: "python",
			files: map[string]string{
				"base.py": "class Base:\n    def __init__(self):\n        pass\n\n    def close(self):\n        pass\n\n    def open(self, path):\n        pass\n",
				"sub.py":  "from base import Base\n\n\nclass Sub(Base):\n    def __init__(self):\n        super().__init__()\n\n    def use(self, reader):\n        reader.close()\n\n    def via_self(self):\n        self.close()\n\n    def builtin(self, path):\n        return open(path)\n",
			},
			path: "sub.py", kind: goextract.KindMethod,
			calls: map[string][]string{
				"use":      nil,
				"builtin":  nil,
				"__init__": {"base.py Base.__init__"},
				"via_self": {"base.py Base.close"},
			},
		},
		{
			name: "typescript",
			files: map[string]string{
				"base.ts": "export class Base {\n  close() {}\n}\n",
				"sub.ts":  "import { Base } from \"./base\";\n\nexport class Sub extends Base {\n  sock: Socket;\n\n  use(reader: Reader) {\n    reader.close();\n  }\n\n  viaField() {\n    this.sock.close();\n  }\n\n  viaSuper() {\n    super.close();\n  }\n}\n",
			},
			path: "sub.ts", kind: goextract.KindMethod,
			calls: map[string][]string{
				"use":      nil,
				"viaField": nil,
				"viaSuper": {"base.ts Base.close"},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, closeGraph := openIndexed(t, tc.files)
			defer closeGraph()
			for _, method := range slices.Sorted(maps.Keys(tc.calls)) {
				got := edgeTargetsOf(t, g, declRef{tc.path, tc.kind, method}, goextract.RefKindCalls)
				if want := tc.calls[method]; !slices.Equal(got, want) {
					t.Errorf("%s calls %q, want %q", method, got, want)
				}
			}
		})
	}
}
