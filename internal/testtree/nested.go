package testtree

import (
	"fmt"
	"strings"
)

// sums maps each language of the indexer to a source with one sum at %s.
var sums = map[string]string{
	"c":          "int total = %s;\n",
	"cpp":        "int total = %s;\n",
	"csharp":     "class Sum { int total = %s; }\n",
	"go":         "package p\n\nvar total = %s\n",
	"java":       "class Sum { int total = %s; }\n",
	"javascript": "const total = %s;\n",
	"kotlin":     "val total = %s\n",
	"php":        "<?php\n$total = %s;\n",
	"python":     "total = %s\n",
	"ruby":       "total = %s\n",
	"rust":       "const TOTAL: i32 = %s;\n",
	"swift":      "let total = %s\n",
	"tsx":        "const total = %s;\n",
	"typescript": "const total = %s;\n",
}

// NestedSource returns a source file of language whose syntax tree has a
// little more than levels levels: a sum, which nests one level for each
// operand. It fails t for a language that it does not know.
func NestedSource(t T, language string, levels int) string {
	t.Helper()
	source, ok := sums[language]
	if !ok {
		t.Fatalf("testtree: no nested source for the language %q", language)
	}
	return fmt.Sprintf(source, "1"+strings.Repeat(" + 1", levels))
}
