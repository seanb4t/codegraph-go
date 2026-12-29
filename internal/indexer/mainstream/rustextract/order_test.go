package rustextract

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// TestRustNameOrder checks that the references of a function do not depend
// on the functions before it. The imports can lead back to themselves.
func TestRustNameOrder(t *testing.T) {
	p := newTestParser(t)
	// paths returns text with the paths of a glob name in place of its alias.
	paths := func(result goextract.FileResult, text string) string {
		before, alias, after, ok := goextract.CutGlobAlias(text)
		if !ok {
			return text
		}
		return fmt.Sprint(before, result.GlobNames[alias], after)
	}
	// targets returns the references of each function.
	targets := func(t *rapid.T, src string) map[string][]string {
		result, err := Extract(p, "mylib", "src/lib.rs", []byte(src))
		if err != nil || result.Err != nil {
			t.Fatalf("Extract: %v, %v", err, result.Err)
		}
		names, got := map[string]string{}, map[string][]string{}
		for _, en := range result.Nodes {
			names[en.Node.Id] = en.Node.Module + "::" + en.Node.Name
		}
		for _, ref := range result.Unresolved {
			if ref.Kind == goextract.RefKindCalls {
				from := names[ref.FromID]
				got[from] = append(got[from], fmt.Sprintf("%s in %s, receiver %s", ref.Name, paths(result, ref.PkgAlias), paths(result, ref.ReceiverType)))
			}
		}
		return got
	}
	rapid.Check(t, func(t *rapid.T) {
		name := rapid.SampledFrom([]string{"a", "b", "c", "d"})
		path := rapid.Custom(func(t *rapid.T) string {
			start := rapid.SampledFrom([]string{"", "", "self::", "super::", "crate::", "crate::m0::", "crate::m1::", "crate::other::"}).Draw(t, "start")
			return start + strings.Join(rapid.SliceOfN(name, 1, 2).Draw(t, "names"), "::")
		})
		item := rapid.Custom(func(t *rapid.T) string {
			switch rapid.IntRange(0, 4).Draw(t, "item") {
			case 0:
				return "pub fn " + name.Draw(t, "function") + "() {}\n"
			case 1:
				return "pub mod " + name.Draw(t, "module") + " { pub use super::*; pub use " + path.Draw(t, "inner") + "; }\n"
			case 2:
				return "pub use " + path.Draw(t, "glob") + "::*;\n"
			default:
				return "pub use " + path.Draw(t, "import") + " as " + name.Draw(t, "local") + ";\n"
			}
		})
		var forward, backward strings.Builder
		for _, module := range []string{"m0", "m1"} {
			items := strings.Join(rapid.SliceOfN(item, 1, 5).Draw(t, module), "")
			calls := rapid.SliceOfN(path, 2, 5).Draw(t, "calls")
			for i, call := range calls {
				calls[i] = fmt.Sprintf("fn t%d() { %s(); }\n", i, call)
			}
			fmt.Fprintf(&forward, "mod %s {\n%s%s}\n", module, items, strings.Join(calls, ""))
			slices.Reverse(calls)
			fmt.Fprintf(&backward, "mod %s {\n%s%s}\n", module, items, strings.Join(calls, ""))
		}
		one, other := targets(t, forward.String()), targets(t, backward.String())
		if len(one) == 0 {
			t.Fatalf("no call in\n%s", &forward)
		}
		for from, refs := range one {
			if !slices.Equal(refs, other[from]) {
				t.Fatalf("%s has the calls %q, and %q with the functions the other way round:\n%s", from, refs, other[from], &forward)
			}
		}
	})
}
