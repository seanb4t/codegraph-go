package indexer

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/seanb4t/codegraph-go/internal/indexer/invariant"
)

// The classes of an inheritTree are C0 to C3, one per file, and the
// readers are R0 and R1.
const (
	inheritClasses = 4
	inheritReaders = 2
)

var (
	// A class of the languages in inheritFieldLangs has the fields of its
	// base classes. In each language, a class has their methods.
	inheritFieldLangs  = []string{"py", "ts", "java"}
	inheritMethodLangs = []string{"py", "ts", "java", "cs", csPartial, "go", goSplit}
	inheritMembers     = []string{"alpha", "beta"}
	// A reader calls a method through a value of a known class, through
	// its own instance as a subclass, or through a value of unknown type
	// in a method of a subclass.
	inheritReceivers = []string{"value", "self", "unknown"}
)

// goSplit is Go with the methods of each type in another file than the type.
const goSplit = "go split"

// csPartial is C# with each class in two parts: one names the base class,
// and the other, in its own file, declares the members.
const csPartial = "cs partial"

// The shapes of a method: no parameter, one parameter, or both as two
// overloads. A full index and a sync must pair an override in the same
// way, whatever the arities of the two methods are. The store keeps the
// overloads of one name under an overload set, so a sync does not read
// them as it reads the other members.
const (
	shapePlain = "()"
	shapeOne   = "(a)"
	shapeBoth  = "() and (a)"
)

// hubPath is the file of the function hub in a Go tree. The file of each
// type and of each reader calls hub, and the file of the methods of a type
// in goSplit does not. An edit of the hub therefore makes a sync reparse a
// type and not its methods.
const hubPath = "hub.go"

// inheritMember is one member that a class declares. Shape is one of the
// shapes above, and shapePlain for a field.
type inheritMember struct {
	Name  string
	Shape string
}

// inheritClass is one class of the model. A class extends only classes of
// a lower number, so the model has no inheritance cycle.
type inheritClass struct {
	Present bool
	Bases   []int
	Members []inheritMember
}

// inheritReader is a file that reads the field Member, or calls the
// method Member, through the class Class. Receiver is one of
// inheritReceivers, and only a call has it.
type inheritReader struct {
	Class    int
	Member   string
	Receiver string
}

// inheritTree is the tree that TestSyncEqualsFreshIndex_Inheritance
// writes to disk. All its files are in one language. Methods tells whether
// the members of its classes are methods or fields. Comments counts the
// comment-only edits of each file.
type inheritTree struct {
	Methods  bool
	Lang     string
	Classes  [inheritClasses]inheritClass
	Readers  [inheritReaders]inheritReader
	Comments map[string]int
}

// drawInheritTree draws a tree in which each class extends the class
// before it, at most one class is absent and one class declares each
// member. A long chain with a gap is the tree in which one edit reaches
// the most unchanged files, and independent draws seldom make one. A
// member that many classes declare hides a missed reader, because a sync
// that adds a name reparses each file that waits for that name.
func drawInheritTree(t *rapid.T, methods bool) *inheritTree {
	langs := inheritFieldLangs
	if methods {
		langs = inheritMethodLangs
	}
	m := &inheritTree{Methods: methods, Lang: rapid.SampledFrom(langs).Draw(t, "lang")}
	// rapid favors the first values, so the classes in the middle of the
	// chain come first. -1 leaves no class absent.
	absent := rapid.SampledFrom([]int{1, 2, 0, 3, -1}).Draw(t, "absent")
	for i := range m.Classes {
		m.Classes[i] = inheritClass{Present: i != absent}
		if i > 0 {
			m.Classes[i].Bases = []int{i - 1}
		}
	}
	for _, member := range inheritMembers {
		owner := &m.Classes[rapid.IntRange(0, inheritClasses-1).Draw(t, "owner")]
		owner.Members = append(owner.Members, inheritMember{member, m.drawShape(t)})
	}
	for i := range m.Readers {
		m.Readers[i] = m.drawReader(t)
	}
	return m
}

// drawBases draws the base classes of class i: at most two in Python and Go
// and at most one in the other languages.
func (m *inheritTree) drawBases(t *rapid.T, i int) []int {
	if i == 0 {
		return nil
	}
	most := 1
	if m.Lang == "py" || m.ext() == "go" {
		most = min(i, 2)
	}
	return rapid.SliceOfNDistinct(rapid.IntRange(0, i-1), 0, most, rapid.ID).Draw(t, "bases")
}

func (m *inheritTree) drawMembers(t *rapid.T) []inheritMember {
	names := rapid.SliceOfNDistinct(rapid.SampledFrom(inheritMembers), 0, len(inheritMembers), rapid.ID).Draw(t, "members")
	members := make([]inheritMember, len(names))
	for i, name := range names {
		members[i] = inheritMember{name, m.drawShape(t)}
	}
	return members
}

// drawShape draws the shape of a method. Only Java and C# have overloads.
func (m *inheritTree) drawShape(t *rapid.T) string {
	if !m.Methods {
		return shapePlain
	}
	shapes := []string{shapePlain, shapeOne}
	switch m.Lang {
	case "java", "cs", csPartial:
		shapes = append(shapes, shapeBoth)
	}
	return rapid.SampledFrom(shapes).Draw(t, "shape")
}

// paramLists returns the parameter list of each declaration that a method
// of the given shape has.
func (m *inheritTree) paramLists(shape string) []string {
	one := map[string]string{"py": ", a", "ts": "a: number", "go": "a int"}[m.ext()]
	if one == "" {
		one = "int a"
	}
	switch shape {
	case shapeOne:
		return []string{one}
	case shapeBoth:
		return []string{"", one}
	}
	return []string{""}
}

func (m *inheritTree) drawReader(t *rapid.T) inheritReader {
	r := inheritReader{
		Class:  inheritClasses - 1 - rapid.IntRange(0, inheritClasses-1).Draw(t, "depth"),
		Member: rapid.SampledFrom(inheritMembers).Draw(t, "member"),
	}
	if m.Methods {
		r.Receiver = rapid.SampledFrom(inheritReceivers).Draw(t, "receiver")
	}
	return r
}

// edit draws one edit of the tree and returns its description.
func (m *inheritTree) edit(t *rapid.T) string {
	i := rapid.IntRange(0, inheritClasses-1).Draw(t, "edited")
	c := &m.Classes[i]
	switch rapid.SampledFrom([]string{"restore", "remove", "bases", "members", "reader", "hub", "comment"}).Draw(t, "op") {
	case "hub":
		// Only a Go tree has a hub. In another language the edit goes to
		// the file of a class or of a reader, as "comment" does.
		if m.ext() == "go" {
			return m.comment(hubPath)
		}
		fallthrough
	case "comment":
		paths := slices.Sorted(maps.Keys(m.files()))
		return m.comment(rapid.SampledFrom(paths).Draw(t, "path"))
	case "restore":
		for j := range m.Classes {
			m.Classes[j].Present = true
		}
		return "restore the absent classes"
	case "remove":
		c.Present = false
		return fmt.Sprintf("remove C%d", i)
	case "bases":
		c.Bases = m.drawBases(t, i)
		return fmt.Sprintf("set the bases of C%d to %v", i, c.Bases)
	case "members":
		c.Members = m.drawMembers(t)
		return fmt.Sprintf("set the members of C%d to %v", i, c.Members)
	}
	r := i % inheritReaders
	m.Readers[r] = m.drawReader(t)
	return fmt.Sprintf("set R%d to %+v", r, m.Readers[r])
}

// comment records one more comment-only edit of path and returns the
// description of the edit.
func (m *inheritTree) comment(path string) string {
	if m.Comments == nil {
		m.Comments = make(map[string]int)
	}
	m.Comments[path]++
	return "append a comment to " + path
}

// files renders the tree as a map from a path to the text of the file.
func (m *inheritTree) files() map[string]string {
	out := make(map[string]string)
	for i, c := range m.Classes {
		if c.Present {
			name := fmt.Sprintf("C%d", i)
			out[m.path(name)] = m.renderClass(name, c)
			switch m.Lang {
			case goSplit:
				out[m.path(name+"_methods")] = "package prop\n" + m.renderGoMethods(name, c)
			case csPartial:
				out[m.path(name+"_members")] = m.renderCSharpClass("partial class "+name, c.Members)
			}
		}
	}
	for i, r := range m.Readers {
		name := fmt.Sprintf("R%d", i)
		out[m.path(name)] = m.renderReader(name, r)
	}
	if m.ext() == "go" {
		out[hubPath] = "package prop\n\nfunc hub() {}\n"
	}
	mark := "//"
	if m.Lang == "py" {
		mark = "#"
	}
	for p, n := range m.Comments {
		if src, ok := out[p]; ok {
			out[p] = src + fmt.Sprintf("\n%s edit %d\n", mark, n)
		}
	}
	return out
}

func (m *inheritTree) path(name string) string {
	if m.Lang == "java" {
		return "p/" + name + ".java"
	}
	return strings.ToLower(name) + "." + m.ext()
}

// ext returns the file extension of the language of the tree.
func (m *inheritTree) ext() string {
	switch m.Lang {
	case goSplit:
		return "go"
	case csPartial:
		return "cs"
	}
	return m.Lang
}

func (m *inheritTree) renderCSharpClass(declaration string, members []inheritMember) string {
	var b strings.Builder
	fmt.Fprintf(&b, "namespace P;\n\npublic %s\n{\n", declaration)
	for _, member := range members {
		for _, params := range m.paramLists(member.Shape) {
			fmt.Fprintf(&b, "    public void %s(%s) {}\n", member.Name, params)
		}
	}
	b.WriteString("}\n")
	return b.String()
}

func (m *inheritTree) renderGoMethods(name string, c inheritClass) string {
	var b strings.Builder
	for _, member := range c.Members {
		for _, params := range m.paramLists(member.Shape) {
			fmt.Fprintf(&b, "\nfunc (%s) %s(%s) {}\n", name, member.Name, params)
		}
	}
	return b.String()
}

func (m *inheritTree) renderClass(name string, c inheritClass) string {
	var b strings.Builder
	bases := make([]string, len(c.Bases))
	for i, base := range c.Bases {
		bases[i] = fmt.Sprintf("C%d", base)
	}
	extends := ""
	if len(bases) > 0 {
		extends = " extends " + bases[0]
	}
	switch m.Lang {
	case "py":
		for _, base := range bases {
			fmt.Fprintf(&b, "from %s import %s\n", strings.ToLower(base), base)
		}
		fmt.Fprintf(&b, "\n\nclass %s(%s):\n    pass\n", name, strings.Join(bases, ", "))
		for _, member := range c.Members {
			if !m.Methods {
				fmt.Fprintf(&b, "    %s = 0\n", member.Name)
				continue
			}
			for _, params := range m.paramLists(member.Shape) {
				fmt.Fprintf(&b, "\n    def %s(self%s):\n        pass\n", member.Name, params)
			}
		}
	case "ts":
		for _, base := range bases {
			fmt.Fprintf(&b, "import { %s } from './%s';\n", base, strings.ToLower(base))
		}
		fmt.Fprintf(&b, "\nexport class %s%s {\n", name, extends)
		for _, member := range c.Members {
			if !m.Methods {
				fmt.Fprintf(&b, "  %s = 0;\n", member.Name)
				continue
			}
			for _, params := range m.paramLists(member.Shape) {
				fmt.Fprintf(&b, "  %s(%s) {}\n", member.Name, params)
			}
		}
		b.WriteString("}\n")
	case "java":
		fmt.Fprintf(&b, "package p;\n\npublic class %s%s {\n", name, extends)
		for _, member := range c.Members {
			if !m.Methods {
				fmt.Fprintf(&b, "    protected int %s;\n", member.Name)
				continue
			}
			for _, params := range m.paramLists(member.Shape) {
				fmt.Fprintf(&b, "    void %s(%s) {}\n", member.Name, params)
			}
		}
		b.WriteString("}\n")
	case "cs", csPartial:
		if len(bases) > 0 {
			extends = " : " + bases[0]
		}
		if m.Lang == csPartial {
			return m.renderCSharpClass("partial class "+name+extends, nil)
		}
		return m.renderCSharpClass("class "+name+extends, c.Members)
	case "go", goSplit:
		fmt.Fprintf(&b, "package prop\n\ntype %s struct {\n", name)
		for _, base := range bases {
			fmt.Fprintf(&b, "\t%s\n", base)
		}
		b.WriteString("}\n")
		fmt.Fprintf(&b, "\nfunc hub%s() { hub() }\n", name)
		if m.Lang == "go" {
			b.WriteString(m.renderGoMethods(name, c))
		}
	}
	return b.String()
}

func (m *inheritTree) renderReader(name string, r inheritReader) string {
	class := fmt.Sprintf("C%d", r.Class)
	if m.Methods {
		return m.renderCaller(name, class, r)
	}
	switch m.Lang {
	case "py":
		return fmt.Sprintf("from %s import %s\n\n\nclass %s(%s):\n    def use(self):\n        return self.%s\n", strings.ToLower(class), class, name, class, r.Member)
	case "ts":
		return fmt.Sprintf("import { %s } from './%s';\n\nexport function use%s(d: %s) {\n  return d.%s;\n}\n", class, strings.ToLower(class), name, class, r.Member)
	}
	return fmt.Sprintf("package p;\n\npublic class %s {\n    int use(%s d) {\n        return d.%s;\n    }\n}\n", name, class, r.Member)
}

// renderCaller renders a reader that calls a method.
func (m *inheritTree) renderCaller(name, class string, r inheritReader) string {
	file := strings.ToLower(class)
	// A reader that calls through a value is no subclass of class.
	param, recv := "", "this"
	switch m.Lang {
	case "py":
		base := class
		recv = "self"
		switch r.Receiver {
		case "value":
			base, param, recv = "", ", d: "+class, "d"
		case "unknown":
			param, recv = ", d", "d"
		}
		return fmt.Sprintf("from %s import %s\n\n\nclass %s(%s):\n    def use(self%s):\n        %s.%s()\n", file, class, name, base, param, recv, r.Member)
	case "go", goSplit:
		embedded := class
		recv = "r"
		switch r.Receiver {
		case "value":
			embedded, param, recv = "", "d "+class, "d"
		case "unknown":
			param, recv = "d any", "d"
		}
		return fmt.Sprintf("package prop\n\ntype %s struct{ %s }\n\nfunc (r %s) use(%s) { %s.%s() }\n\nfunc hub%s() { hub() }\n", name, embedded, name, param, recv, r.Member, name)
	case "ts":
		extends := " extends " + class
		switch r.Receiver {
		case "value":
			extends, param, recv = "", "d: "+class, "d"
		case "unknown":
			param, recv = "d: any", "d"
		}
		return fmt.Sprintf("import { %s } from './%s';\n\nexport class %s%s {\n  use(%s) {\n    %s.%s();\n  }\n}\n", class, file, name, extends, param, recv, r.Member)
	case "cs", csPartial:
		extends := " : " + class
		switch r.Receiver {
		case "value":
			extends, param, recv = "", class+" d", "d"
		case "unknown":
			param, recv = "dynamic d", "d"
		}
		return fmt.Sprintf("namespace P;\n\npublic class %s%s\n{\n    void Use(%s)\n    {\n        %s.%s();\n    }\n}\n", name, extends, param, recv, r.Member)
	}
	extends := " extends " + class
	switch r.Receiver {
	case "value":
		extends, param, recv = "", class+" d", "d"
	case "unknown":
		param, recv = "Object d", "d"
	}
	return fmt.Sprintf("package p;\n\npublic class %s%s {\n    void use(%s) {\n        %s.%s();\n    }\n}\n", name, extends, param, recv, r.Member)
}

// syncTree makes the tree under root hold files, given that it holds
// written, and returns files.
func syncTree(t *rapid.T, root string, files, written map[string]string) map[string]string {
	for p := range written {
		if _, ok := files[p]; !ok {
			if err := os.Remove(filepath.Join(root, p)); err != nil {
				t.Fatalf("remove %s: %v", p, err)
			}
		}
	}
	for p, src := range files {
		if prev, ok := written[p]; !ok || prev != src {
			writeFile(t, filepath.Join(root, p), src)
		}
	}
	return files
}

// TestSyncEqualsFreshIndex_Inheritance is TestSyncEqualsFreshIndex for a
// tree of classes that inherit members from each other, and of files that
// read a field or call a method through a subclass (INDX-03, INDX-04). An
// edit of one class can change what an unchanged reader refers to, over
// any number of unchanged classes between them.
func TestSyncEqualsFreshIndex_Inheritance(t *testing.T) {
	t.Run("fields", func(t *testing.T) { checkInheritSync(t, false) })
	t.Run("methods", func(t *testing.T) { checkInheritSync(t, true) })
}

func checkInheritSync(t *testing.T, methods bool) {
	base := t.TempDir()
	rapid.Check(t, func(t *rapid.T) {
		dir, root, _ := newPropRun(t, base)
		storeDir := filepath.Join(dir, "store")
		m := drawInheritTree(t, methods)
		written := syncTree(t, root, m.files(), nil)
		if _, err := Run(root, storeDir, Options{}); err != nil {
			t.Fatalf("Run: %v", err)
		}
		for i := range rapid.IntRange(1, 4).Draw(t, "steps") {
			desc := m.edit(t)
			t.Logf("step %d: %s", i+1, desc)
			written = syncTree(t, root, m.files(), written)
			if _, err := Sync(root, storeDir, Options{}); err != nil {
				t.Fatalf("Sync after %q: %v", desc, err)
			}
			checkStore(t, storeDir, len(written))
			// A later edit can repair an edge that this sync missed, so
			// each step has its own fresh index.
			freshDir := filepath.Join(dir, fmt.Sprintf("fresh%d", i))
			if _, err := Run(root, freshDir, Options{}); err != nil {
				t.Fatalf("Run (fresh): %v", err)
			}
			requireEqualStores(t, storeDir, freshDir, written)
		}
	})
}

// requireEqualStores fails, and logs the files of the tree, unless the
// synced store at storeDir equals the fresh one at freshDir.
func requireEqualStores(t *rapid.T, storeDir, freshDir string, files map[string]string) {
	synced, closeSynced := openRapidSnapshot(t, storeDir)
	defer closeSynced()
	fresh, closeFresh := openRapidSnapshot(t, freshDir)
	defer closeFresh()
	if err := invariant.Equal(synced, fresh); err != nil {
		for _, p := range slices.Sorted(maps.Keys(files)) {
			t.Logf("%s:\n%s", p, files[p])
		}
		t.Fatalf("the synced store differs from a fresh index (first store: synced):\n%v", err)
	}
}
