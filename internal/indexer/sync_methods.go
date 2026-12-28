package indexer

import (
	"maps"
	"slices"
	"strings"

	"github.com/seanb4t/codegraph-go/internal/bfs"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/indexer/symbols"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// methodDependents returns the files outside inBatch whose method calls
// can resolve differently after the reparse of paths, in path order. A
// call goes to the nearest class that declares the method, from the class
// of the receiver up through its supertypes, in every language. So the
// call can change when a class of that chain gains or loses the method or
// a supertype. results hold the new extraction results of paths, and
// those of every earlier wave of the sync.
//
// The changed classes are the ones whose methods or supertypes differ
// between the store and results. The changed names are the names of the
// methods that differ, and of each method that a class reaches through a
// supertype that it gains or loses. A change that leaves both sets empty,
// such as an edit of a method body, has no dependent. The dependents are:
//
//   - A file that calls, or uses as a value, a method with a changed name
//     of a changed class or of one of its ancestors. A stored subclass
//     with several supertypes counts with its ancestors too, because one
//     branch can hide a method of the other.
//   - A file with an unresolved changed name that waits in the module of
//     a changed class or of one of its stored subclasses. A method used
//     as a value waits in the module of its own file, so in the languages
//     that have such a use every module counts.
//   - A file with a member of a stored subclass. A call on a receiver of
//     unknown type goes to a supertype of the class that holds the call,
//     and when it does not resolve, the store keeps no name for it.
func methodDependents(idx *storeIndex, results []goextract.FileResult, paths []string, inBatch map[string]bool) ([]string, error) {
	if err := idx.load(); err != nil {
		return nil, err
	}
	after := newClassTable(idx, results)
	touched := make(map[string]bool)
	for _, p := range paths {
		for _, in := range [][]string{idx.classesIn[p], after.in[p]} {
			for _, id := range in {
				touched[id] = true
			}
		}
	}

	names := make(map[string]bool)
	modules := make(map[string]bool)
	// changed are the stored classes that change, and stored classes with
	// the name of a class that is new: a subclass can move between the
	// two. rebased are the ones that change a supertype.
	changed := make(map[string]bool)
	rebased := make(map[string]bool)
	var roots []unresolvedKey
	for id := range touched {
		before, now := idx.classFacts(id, inBatch), after.facts(id)
		reached := make(map[unresolvedKey]bool)
		supers := symmetricDifference(before.supers, now.supers)
		if now.possible {
			maps.Copy(supers, before.supers)
		}
		for key := range supers {
			if len(idx.classes[key]) > 0 || len(after.classes[key]) > 0 {
				reached[key] = true
			}
		}
		keys := slices.Concat(after.keys[id], idx.classKeys(id))
		if before.declared != now.declared {
			// The subclasses can now name another class of the same name.
			for _, key := range keys {
				reached[key] = true
			}
		}
		methods := symmetricDifference(before.methods, now.methods)
		if len(reached) == 0 && len(methods) == 0 {
			continue
		}
		for m := range methods {
			names[m.name] = true
		}
		for key := range reached {
			roots = append(roots, key)
		}
		for _, key := range keys {
			modules[key.moduleKey] = true
			for _, same := range slices.Concat(idx.classes[key], []string{id}) {
				changed[same] = true
				if len(reached) > 0 {
					rebased[same] = true
				}
			}
		}
	}
	after.addMethodNames(idx, roots, names)
	if len(names) == 0 {
		return nil, nil
	}

	// A call on a receiver of unknown type can change in the members of
	// holders. A call that already resolves can change when its method is
	// in one of from or in one of their ancestors.
	holders := maps.Clone(rebased)
	from := maps.Clone(changed)
	for id := range changed {
		bfs.Levels(id, func(id string) []string { return idx.subs[id] }, func(level []string) bool {
			for _, sub := range level {
				holders[sub] = true
				if len(idx.supers[sub]) > 1 {
					from[sub] = true
				}
			}
			return false
		})
	}
	suppliers := maps.Clone(from)
	for id := range from {
		symbols.WalkSupertypes(id, idx.supers, func(sup string) bool {
			suppliers[sup] = true
			return false
		})
	}

	set := make(map[string]bool)
	add := func(files ...string) {
		for _, p := range files {
			if p != "" && !inBatch[p] {
				set[p] = true
			}
		}
	}
	for id := range suppliers {
		for _, m := range idx.methods[id] {
			if names[m.name] {
				add(idx.callers[m.id]...)
			}
		}
		// A call through a callable field is a read of the field, until a
		// method of that name comes into reach.
		for _, f := range idx.members[id] {
			if names[idx.fieldName[f]] {
				add(idx.readers[f]...)
			}
		}
	}
	for id := range holders {
		for _, m := range idx.methods[id] {
			add(m.path)
		}
		for _, f := range idx.members[id] {
			add(idx.pathOf[f])
		}
		for _, key := range idx.classKeys(id) {
			modules[key.moduleKey] = true
		}
	}

	skip := func(path string) bool { return inBatch[path] }
	match := func(f *schema.File, u *schema.UnresolvedName) bool {
		return names[u.GetName()] && (modules[u.GetModuleKey()] || methodIsValue(f.GetLanguage()))
	}
	waiting, err := filesWithUnresolved(idx.r0, skip, match)
	if err != nil {
		return nil, err
	}
	add(waiting...)
	return sortedBoolKeys(set), nil
}

// methodIsValue reports whether a class of lang has the methods of its
// base classes as values, as `d.run` without a call.
func methodIsValue(lang string) bool {
	switch lang {
	case "typescript", "tsx", "javascript", "python":
		return true
	}
	return false
}

// symmetricDifference returns the keys that are in one of a and b only.
func symmetricDifference[K comparable](a, b map[K]bool) map[K]bool {
	out := make(map[K]bool)
	for k := range a {
		if !b[k] {
			out[k] = true
		}
	}
	for k := range b {
		if !a[k] {
			out[k] = true
		}
	}
	return out
}

// classFacts are the facts of one class that the method calls of other
// files depend on: whether a file declares it, its supertypes by module
// key and name, and its methods. A method has a name and a visibility,
// because a subclass does not have a private method as a value. possible
// marks supers that hold each path of a glob name: the class has at most one
// of these supertypes.
type classFacts struct {
	declared bool
	possible bool
	supers   map[unresolvedKey]bool
	methods  map[ownerFact]bool
}

func newClassFacts() *classFacts {
	return &classFacts{supers: make(map[unresolvedKey]bool), methods: make(map[ownerFact]bool)}
}

// classFacts returns the facts of the stored class id that the files of
// inBatch gave it, which are the ones that the sync replaces. The facts
// are empty for a class that the store does not hold. The supertypes of a
// C# partial class have no file, so a part in inBatch counts for all.
func (x *storeIndex) classFacts(id string, inBatch map[string]bool) *classFacts {
	f := newClassFacts()
	for _, p := range x.classFiles[id] {
		f.declared = f.declared || inBatch[p]
	}
	if f.declared {
		for _, sup := range x.supers[id] {
			for _, key := range x.classKeys(sup) {
				f.supers[key] = true
			}
		}
	}
	for _, m := range x.methods[id] {
		if inBatch[m.path] {
			f.methods[ownerFact{m.name, m.visibility}] = true
		}
	}
	return f
}

// classKeys returns the module keys and the name of the stored class id:
// one key for each file that declares it.
func (x *storeIndex) classKeys(id string) []unresolvedKey {
	var keys []unresolvedKey
	for _, p := range x.classFiles[id] {
		n := x.class[id]
		keys = append(keys, unresolvedKey{symbols.ModuleKeyOf(x.modules[p], n), n.GetName()})
	}
	return keys
}

// classTable holds the classes of the new extraction results.
type classTable struct {
	byID map[string]*classFacts
	// classes maps a module key and name to the ids of its classes, and
	// keys is the reverse.
	classes map[unresolvedKey][]string
	keys    map[string][]unresolvedKey
	// in maps a path to the classes that it declares or adds a method to.
	in map[string][]string
}

func newClassTable(idx *storeIndex, results []goextract.FileResult) *classTable {
	t := &classTable{
		byID:    make(map[string]*classFacts),
		classes: make(map[unresolvedKey][]string),
		keys:    make(map[string][]unresolvedKey),
		in:      make(map[string][]string),
	}
	for i := range results {
		r := &results[i]
		for _, en := range r.Nodes {
			if n := en.Node; symbols.IsTypeKind(n.Kind) {
				key := unresolvedKey{symbols.ModuleKeyOf(r.ImportPath, n), n.Name}
				t.class(n.Id).declared = true
				t.classes[key] = append(t.classes[key], n.Id)
				t.keys[n.Id] = append(t.keys[n.Id], key)
				t.in[r.RelPath] = append(t.in[r.RelPath], n.Id)
			}
		}
	}
	for i := range results {
		t.addMembers(idx, &results[i])
	}
	return t
}

// addMembers records the supertypes and the methods that r gives to
// classes. A method can name a class of another file as its owner.
func (t *classTable) addMembers(idx *storeIndex, r *goextract.FileResult) {
	methods := make(map[string]ownerFact)
	for _, en := range r.Nodes {
		if n := en.Node; n.Kind == goextract.KindMethod {
			methods[n.Id] = ownerFact{n.Name, n.Visibility}
		}
	}
	own := func(class, method string) {
		if m, ok := methods[method]; ok {
			t.class(class).methods[m] = true
			t.in[r.RelPath] = append(t.in[r.RelPath], class)
		}
	}
	for _, ie := range r.IntraEdges {
		if e := ie.Edge; e.Kind == goextract.RefKindContains && t.byID[e.Source] != nil {
			own(e.Source, e.Target)
		}
	}
	for _, ref := range r.Unresolved {
		switch ref.Kind {
		case goextract.RefKindEmbeds:
			f := t.class(ref.FromID)
			for _, key := range superKeys(r, ref) {
				f.supers[key] = true
			}
			if _, glob := r.GlobNames[ref.PkgAlias]; glob {
				f.possible = true
			}
		case goextract.RefKindContains:
			key := unresolvedKey{r.ImportPath, ref.Name}
			if ref.PkgAlias != "" {
				key.moduleKey = r.Imports[ref.PkgAlias]
			}
			for _, ids := range [][]string{idx.classes[key], t.classes[key]} {
				for _, id := range ids {
					own(id, ref.FromID)
				}
			}
		}
	}
}

// superKeys returns the keys that the supertype ref of the file r can have.
// A name of a glob import has one for each path that can give it.
func superKeys(r *goextract.FileResult, ref goextract.UnresolvedRef) []unresolvedKey {
	if ref.PkgAlias == "" {
		return []unresolvedKey{{r.ImportPath, ref.Name}}
	}
	glob, ok := r.GlobNames[ref.PkgAlias]
	if !ok {
		return []unresolvedKey{{ownModuleKey(r, r.Imports[ref.PkgAlias]), ref.Name}}
	}
	keys := []unresolvedKey{pathKey(r, glob.Else)}
	for _, p := range glob.Paths {
		keys = append(keys, pathKey(r, p.Path))
	}
	return keys
}

// pathKey returns the key of path, a path of pass 1 in r.
func pathKey(r *goextract.FileResult, path string) unresolvedKey {
	module, name, ok := strings.CutLast(path, "::")
	if !ok {
		return unresolvedKey{r.ImportPath, path}
	}
	return unresolvedKey{ownModuleKey(r, module), name}
}

// ownModuleKey returns the module key of module, which can be an inline
// module of the file r (goextract.OwnModule).
func ownModuleKey(r *goextract.FileResult, module string) string {
	if own, ok := strings.CutPrefix(module, goextract.OwnModule); ok {
		return r.ImportPath + "::" + own
	}
	return module
}

func (t *classTable) class(id string) *classFacts {
	f := t.byID[id]
	if f == nil {
		f = newClassFacts()
		t.byID[id] = f
	}
	return f
}

// facts returns the facts of the class id, which are empty when no result
// holds it.
func (t *classTable) facts(id string) *classFacts {
	if f := t.byID[id]; f != nil {
		return f
	}
	return newClassFacts()
}

// addMethodNames adds to names the name of each method of the classes
// roots and of their ancestors, stored or new.
func (t *classTable) addMethodNames(idx *storeIndex, roots []unresolvedKey, names map[string]bool) {
	seen := make(map[unresolvedKey]bool)
	for len(roots) > 0 {
		key := roots[len(roots)-1]
		roots = roots[:len(roots)-1]
		if seen[key] {
			continue
		}
		seen[key] = true
		for _, id := range idx.classes[key] {
			for _, m := range idx.methods[id] {
				names[m.name] = true
			}
			for _, sup := range idx.supers[id] {
				roots = append(roots, idx.classKeys(sup)...)
			}
		}
		for _, id := range t.classes[key] {
			f := t.facts(id)
			for m := range f.methods {
				names[m.name] = true
			}
			for sup := range f.supers {
				roots = append(roots, sup)
			}
		}
	}
}
