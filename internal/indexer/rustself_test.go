package indexer

import (
	"testing"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// TestRustSelfPathCallResolves checks that, inside an impl block, a call
// through `Self::` targets the same associated function as a call through
// the name of the type.
func TestRustSelfPathCallResolves(t *testing.T) {
	const file = "src/lib.rs"
	g := indexTree(t, map[string]string{file: `pub struct Line {
    end: usize,
}

impl Line {
    pub fn new(end: usize) -> Line {
        Line { end }
    }

    pub fn via_self_type() -> Line {
        Self::new(1)
    }

    pub fn via_type_name() -> Line {
        Line::new(1)
    }
}
`})
	target := g.node(t, file, goextract.KindMethod, "new", "")
	for _, caller := range []string{"via_type_name", "via_self_type"} {
		g.requireOnlyCallNamed(t, g.node(t, file, goextract.KindMethod, caller, ""), target)
	}
}
