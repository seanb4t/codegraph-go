package indexer

import (
	"errors"
	"fmt"
	"maps"
	"strings"

	"github.com/seanb4t/codegraph-go/internal/bfs"
	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/indexer/resolve"
	"github.com/seanb4t/codegraph-go/internal/indexer/symbols"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// ownerDependents returns the files outside inBatch whose field
// references, or whose calls through a field or a variable, can resolve
// differently after the reparse of paths, in path order. It covers the
// languages of resolve.TracksOwners. results hold the new extraction
// results of paths, and those of every earlier wave of the sync.
//
// A reference to a field depends on the owner chain of the receiver: a
// subclass can gain or lose a shadowing field, a base class can gain or
// lose the field or change its access, and a new or removed subclass
// opens or closes a field to replacement. Only a path whose owner facts
// change counts: its types, their supertypes that name a stored or new
// type, or its fields and their visibility. The affected types are the
// types of such a path, before and after, and the supertypes they name.
// They are also the stored subtypes of these that have more than one
// supertype, because a member of one branch can hide a member of the
// other. The stored ancestors of all of these are affected too.
//
// These files are dependents:
//
//   - a file that refers to a field of an affected type, or whose
//     receiver names an affected type as an embedded struct
//   - a file with an unresolved name that is the name of a field of such
//     a path, of a field of an affected type or of an affected type,
//     because that field or embedded struct can now resolve it: a new
//     class between a reader and a field brings the field into reach and
//     declares none
//   - a file that refers to a field or a variable whose recorded type
//     names an affected type, or a stored subtype of one, because a call
//     through it looks for its method on that type
//
// A path that gains or loses a method changes only the last group: the
// type of the method counts there as an affected type.
func ownerDependents(idx *storeIndex, results []goextract.FileResult, paths []string, inBatch map[string]bool) ([]string, error) {
	typeNames := make(map[string]bool)
	fieldNames := make(map[string]bool)
	// methodTypes holds the names of the types that gain or lose a
	// method.
	methodTypes := make(map[string]bool)
	byPath := make(map[string]*goextract.FileResult, len(results))
	for i := range results {
		byPath[results[i].RelPath] = &results[i]
	}
	if err := idx.load(); err != nil {
		return nil, err
	}
	// known holds the stored types and the types of results. It is
	// filled when the first path seems to change.
	var known map[unresolvedKey]bool
	for _, p := range paths {
		before, err := storedOwnerFacts(idx, p)
		if err != nil {
			return nil, err
		}
		after := newOwnerFacts(byPath[p])
		for id, owner := range before.methods {
			if _, ok := after.methods[id]; !ok {
				methodTypes[owner] = true
			}
		}
		for id, owner := range after.methods {
			if _, ok := before.methods[id]; !ok {
				methodTypes[owner] = true
			}
		}
		if !before.equal(after) {
			if known == nil {
				known = newKnownTypes(idx, results)
			}
			before.keepKnownSupers(known)
			after.keepKnownSupers(known)
		}
		if before.equal(after) {
			continue
		}
		for _, f := range []ownerFacts{before, after} {
			for name := range f.types {
				typeNames[name] = true
			}
			for _, supers := range f.supers {
				for key := range supers {
					typeNames[key.name] = true
					// A step of a Go receiver can name an embedded
					// struct.
					fieldNames[key.name] = true
				}
			}
			for _, field := range f.fields {
				fieldNames[field.name] = true
			}
		}
	}
	if len(typeNames) == 0 && len(fieldNames) == 0 && len(methodTypes) == 0 {
		return nil, nil
	}

	types := make(map[string]bool)
	for name := range typeNames {
		for _, id := range idx.types[name] {
			types[id] = true
		}
	}

	// A subtype with one supertype reaches no other ancestors than the
	// types above, so it adds nothing.
	for _, id := range sortedBoolKeys(types) {
		bfs.Levels(id, func(id string) []string { return idx.subs[id] }, func(level []string) bool {
			for _, s := range level {
				if len(idx.supers[s]) > 1 {
					types[s] = true
				}
			}
			return false
		})
	}
	for _, id := range sortedBoolKeys(types) {
		symbols.WalkSupertypes(id, idx.supers, func(s string) bool {
			types[s] = true
			return false
		})
	}

	set := make(map[string]bool)
	add := func(p string) {
		if p != "" && !inBatch[p] {
			set[p] = true
		}
	}
	for id := range types {
		// A step of a Go receiver can name an affected type as an
		// embedded struct, also one that a struct between them embeds.
		fieldNames[idx.class[id].GetName()] = true
		for _, p := range idx.readers[id] {
			add(p)
		}
		for _, f := range idx.members[id] {
			fieldNames[idx.fieldName[f]] = true
			for _, p := range idx.readers[f] {
				add(p)
			}
		}
	}
	// named holds the names of the affected types, of the types that
	// gain or lose a method, and of the stored subtypes of both.
	named := maps.Clone(typeNames)
	seen := maps.Clone(types)
	for name := range methodTypes {
		for _, id := range idx.types[name] {
			seen[id] = true
		}
	}
	for queue := sortedBoolKeys(seen); len(queue) > 0; queue = queue[1:] {
		named[idx.class[queue[0]].GetName()] = true
		for _, sub := range idx.subs[queue[0]] {
			if !seen[sub] {
				seen[sub] = true
				queue = append(queue, sub)
			}
		}
	}
	for name := range named {
		for _, d := range idx.typed[name] {
			for _, p := range idx.readers[d] {
				add(p)
			}
		}
	}
	if len(fieldNames) > 0 {
		skip := func(path string) bool { return inBatch[path] }
		match := func(_ *schema.File, u *schema.UnresolvedName) bool { return fieldNames[u.GetName()] }
		waiting, err := filesWithUnresolved(idx.r0, skip, match)
		if err != nil {
			return nil, err
		}
		for _, p := range waiting {
			add(p)
		}
	}

	return sortedBoolKeys(set), nil
}

// ownerFact is one field of a file: its name and its visibility.
type ownerFact struct{ name, visibility string }

// ownerFacts are the facts of one file that the owner chains of other
// files depend on: its types, their supertypes, its fields by id, and
// its methods by id, each with the name of its type. Only the languages
// of resolve.TracksOwners count. supers maps the name of a type of the
// file to its supertypes, each by the module key where pass 2 looks for
// it and its name. hidden holds the types of a TypeScript or JavaScript
// file that carry no export, and esm tells whether a JavaScript file
// exports a declaration: both decide whether another file reaches a type
// (symbols.Reachable).
type ownerFacts struct {
	types   map[string]bool
	supers  map[string]map[unresolvedKey]bool
	fields  map[string]ownerFact
	methods map[string]string
	hidden  map[string]bool
	esm     bool
}

// equal reports whether a and b hold the same types, supertypes and
// fields, and the same types in reach of another file. It does not
// compare the methods.
func (a ownerFacts) equal(b ownerFacts) bool {
	return maps.Equal(a.types, b.types) && maps.EqualFunc(a.supers, b.supers, maps.Equal[map[unresolvedKey]bool]) &&
		maps.Equal(a.fields, b.fields) && maps.Equal(a.hidden, b.hidden) && a.esm == b.esm
}

// addSuper records that the type owner of the file has the supertype
// name of module.
func (f *ownerFacts) addSuper(owner, module, name string) {
	if f.supers[owner] == nil {
		f.supers[owner] = make(map[unresolvedKey]bool)
	}
	f.supers[owner][unresolvedKey{module, name}] = true
}

func (f *ownerFacts) add(n *schema.Node) {
	if !resolve.TracksOwners(n.Language) {
		return
	}
	modules := false
	switch n.Language {
	case "typescript", "tsx":
		modules = true
	case "javascript":
		modules = true
		f.esm = f.esm || n.IsExported
	}
	switch {
	case symbols.IsTypeKind(n.Kind):
		f.types[n.Name] = true
		if modules && !n.IsExported {
			f.hidden[n.Name] = true
		}
	case n.Kind == goextract.KindField:
		f.fields[n.Id] = ownerFact{n.Name, n.Visibility}
	case n.Kind == goextract.KindMethod:
		if owner, _, ok := strings.CutLast(n.QualifiedName, "."); ok {
			f.methods[n.Id] = owner[strings.LastIndex(owner, ".")+1:]
		}
	}
}

// keepKnownSupers removes the supertypes that are not in known. The
// store has an edge only to a supertype that resolves, and the
// extraction names every supertype. A supertype that no indexed type of
// its module can be, such as a library base class, is left out of both
// sides.
func (f *ownerFacts) keepKnownSupers(known map[unresolvedKey]bool) {
	for owner, supers := range f.supers {
		maps.DeleteFunc(supers, func(key unresolvedKey, _ bool) bool { return !known[key] })
		if len(supers) == 0 {
			delete(f.supers, owner)
		}
	}
}

// newKnownTypes returns the stored types and the types of the results of
// a sync, in the languages of resolve.TracksOwners, each by its module
// key and name.
func newKnownTypes(idx *storeIndex, results []goextract.FileResult) map[unresolvedKey]bool {
	known := make(map[unresolvedKey]bool)
	for _, ids := range idx.types {
		for _, id := range ids {
			for _, key := range idx.classKeys(id) {
				known[key] = true
			}
		}
	}
	for i := range results {
		f := newOwnerFacts(&results[i])
		for name := range f.types {
			known[unresolvedKey{results[i].ImportPath, name}] = true
		}
	}
	return known
}

func emptyOwnerFacts() ownerFacts {
	return ownerFacts{types: map[string]bool{}, supers: map[string]map[unresolvedKey]bool{}, fields: map[string]ownerFact{}, methods: map[string]string{}, hidden: map[string]bool{}}
}

// newOwnerFacts returns the owner facts of a new extraction result. The
// module of a supertype is the one where pass 2 resolves an embeds ref:
// the module that the alias of the ref imports, and the module of the
// file with no alias.
func newOwnerFacts(r *goextract.FileResult) ownerFacts {
	f := emptyOwnerFacts()
	if r == nil {
		return f
	}
	owners := make(map[string]string)
	for _, en := range r.Nodes {
		f.add(en.Node)
		if symbols.IsTypeKind(en.Node.Kind) {
			owners[en.Node.Id] = en.Node.Name
		}
	}
	if len(f.types) > 0 {
		for _, ref := range r.Unresolved {
			owner, ok := owners[ref.FromID]
			if ref.Kind != goextract.RefKindEmbeds || !ok {
				continue
			}
			module := r.ImportPath
			if ref.PkgAlias != "" {
				module = r.Imports[ref.PkgAlias]
			}
			f.addSuper(owner, module, ref.Name)
		}
	}
	return f
}

// storedOwnerFacts returns the owner facts that the store of idx holds
// for path. The module of a supertype is the module of its file.
func storedOwnerFacts(idx *storeIndex, path string) (ownerFacts, error) {
	r0 := idx.r0
	f := emptyOwnerFacts()
	it, err := r0.IterateFileIndex(path)
	if err != nil {
		return f, err
	}
	var ids []string
	for it.Next() {
		if e := it.Entry(); e.IsNode {
			ids = append(ids, e.NodeID)
		}
	}
	err = it.Err()
	it.Close()
	if err != nil {
		return f, err
	}
	for _, id := range ids {
		n, err := r0.GetNode(id)
		if err != nil {
			return f, fmt.Errorf("read node %s of the file index of %s: %w", id, path, err)
		}
		f.add(n)
		if !symbols.IsTypeKind(n.Kind) || !resolve.TracksOwners(n.Language) {
			continue
		}
		eit, err := r0.IterateEdges(id)
		if err != nil {
			return f, err
		}
		var targets []string
		for eit.Next() {
			switch e := eit.Edge(); e.Kind {
			case goextract.RefKindEmbeds, goextract.EdgeKindExtends, goextract.EdgeKindImplements:
				// The extraction names only the supertypes that a
				// declaration writes.
				if !isSynthesizedEdge(e) {
					targets = append(targets, e.Target)
				}
			}
		}
		err = eit.Err()
		eit.Close()
		if err != nil {
			return f, err
		}
		for _, target := range targets {
			s, err := r0.GetNode(target)
			switch {
			case errors.Is(err, graphstore.ErrNotFound):
				continue
			case err != nil:
				return f, err
			}
			f.addSuper(n.Name, idx.modules[s.FilePath], s.Name)
		}
	}
	return f, nil
}
