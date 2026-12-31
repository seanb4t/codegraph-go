package indexer

import (
	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/indexer/discover"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/indexer/nodeid"
	"github.com/seanb4t/codegraph-go/internal/indexer/resolve"
	"github.com/seanb4t/codegraph-go/internal/indexer/symbols"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// storeIndex holds what the dependency passes of a sync (bindingDependents,
// ownerDependents, methodDependents and includeDependents) read from every
// stored file, node and edge of the sync snapshot r0. One scan of each
// fills it on first use. r0 is a point-in-time snapshot that a sync never
// writes, so one index can serve every wave.
type storeIndex struct {
	r0         graphstore.Reader
	discovered map[string]discover.DiscoveredFile
	loaded     bool

	// pathOf maps a node id to the path of its file.
	pathOf map[string]string
	// data are the stored data symbols.
	data []dataNode
	// types maps a name to the ids of the types of that name in the
	// languages of resolve.TracksOwners.
	types map[string][]string
	// binding are the stored binding edges.
	binding []*schema.Edge
	// readers maps a data symbol id to the paths of the files that refer
	// to it, one entry per references edge. It also maps the id of a type
	// to the files that read it as an embedded struct of a receiver.
	readers map[string][]string
	// supers maps a type id to the targets of its embeds, extends and
	// implements edges. An implements edge that the sync synthesizes from
	// the methods of a Go type is left out, because no member goes
	// through it.
	supers map[string][]string
	// subs is the reverse of supers.
	subs map[string][]string
	// members maps the id of a type, or of a Go field whose type is a
	// struct with no name, to the ids of the fields it contains.
	members map[string][]string
	// typed maps the name of a type to the ids of the data symbols whose
	// recorded type names it.
	typed map[string][]string
	// fieldName maps a field id to the name of the field.
	fieldName map[string]string
	// modules maps a path to its module key, and damaged holds the paths of
	// the files with a syntax error.
	modules map[string]string
	damaged map[string]bool
	// class maps the id of a type, in any language, to its node, and
	// classFiles to the files that declare it. A C# partial type can have
	// several files, and the node of such a type has no path.
	class      map[string]*schema.Node
	classFiles map[string][]string
	// classes maps a module key and a name to the ids of the types.
	classes map[unresolvedKey][]string
	// classesIn maps a path to the types that it declares or adds a
	// method to.
	classesIn map[string][]string
	// methods maps a type id to the methods it contains and to the
	// overload sets that hold some of them.
	methods map[string][]methodNode
	// callers maps the id of a method or an overload set to the paths of
	// the files that call it, refer to it or bind it as a value, one entry
	// per use.
	callers map[string][]string
	// includers maps a C or C++ file to the paths of the files that
	// include it, one entry per include edge.
	includers map[string][]string
}

// dataNode is one stored data symbol.
type dataNode struct{ id, path string }

// methodNode is one stored method or overload set. The path of a set
// whose members span files is empty.
type methodNode struct{ id, name, visibility, path string }

// newStoreIndex returns an index of r0. discovered are the files of the
// tree that the sync found.
func newStoreIndex(r0 graphstore.Reader, discovered map[string]discover.DiscoveredFile) *storeIndex {
	return &storeIndex{r0: r0, discovered: discovered}
}

// moduleOf returns the module key of path as the resolver reads it from
// the store: the key that its File record declares, or else the key of
// the discovered file. It returns "" when neither is known.
func (x *storeIndex) moduleOf(path, declared string) string {
	if declared != "" {
		return declared
	}
	return x.discovered[path].ImportPath
}

// load fills the index from r0 unless an earlier call did.
func (x *storeIndex) load() error {
	if x.loaded {
		return nil
	}
	x.pathOf = make(map[string]string)
	x.types = make(map[string][]string)
	x.readers = make(map[string][]string)
	x.supers = make(map[string][]string)
	x.subs = make(map[string][]string)
	x.members = make(map[string][]string)
	x.typed = make(map[string][]string)
	x.fieldName = make(map[string]string)
	x.includers = make(map[string][]string)
	x.modules = make(map[string]string)
	x.damaged = make(map[string]bool)
	x.class = make(map[string]*schema.Node)
	x.classFiles = make(map[string][]string)
	x.classes = make(map[unresolvedKey][]string)
	x.classesIn = make(map[string][]string)
	x.methods = make(map[string][]methodNode)
	x.callers = make(map[string][]string)

	fit, err := x.r0.IterateFiles()
	if err != nil {
		return err
	}
	for fit.Next() {
		f := fit.File()
		x.modules[f.GetPath()] = x.moduleOf(f.GetPath(), f.GetDeclaredModuleKey())
		if f.GetSyntaxErrors() {
			x.damaged[f.GetPath()] = true
		}
	}
	err = fit.Err()
	fit.Close()
	if err != nil {
		return err
	}

	methodOf := make(map[string]methodNode)
	nit, err := x.r0.IterateNodes()
	if err != nil {
		return err
	}
	for nit.Next() {
		n := nit.Node()
		x.pathOf[n.Id] = n.FilePath
		switch {
		case isDataID(n.Id):
			x.data = append(x.data, dataNode{n.Id, n.FilePath})
			if n.Kind == goextract.KindField {
				x.fieldName[n.Id] = n.Name
			}
			if name := resolve.RecordedTypeName(n.DeclaredType); name != "" {
				x.typed[name] = append(x.typed[name], n.Id)
			}
		case symbols.IsTypeKind(n.Kind):
			x.class[n.Id] = n
			if resolve.TracksOwners(n.Language) {
				x.types[n.Name] = append(x.types[n.Name], n.Id)
			}
		case n.Kind == goextract.KindMethod, n.Kind == goextract.KindOverloadSet:
			methodOf[n.Id] = methodNode{n.Id, n.Name, n.Visibility, n.FilePath}
		}
	}
	err = nit.Err()
	nit.Close()
	if err != nil {
		return err
	}

	// setMembers maps an overload set to its members, and classSets are
	// the sets of each type.
	setMembers := make(map[string][]string)
	classSets := make(map[string][]string)
	eit, err := x.r0.IterateEdges("")
	if err != nil {
		return err
	}
	for eit.Next() {
		e := eit.Edge()
		switch e.Kind {
		case goextract.RefKindEmbeds, goextract.EdgeKindExtends, goextract.EdgeKindImplements:
			if !isSupertypeEdge(e) {
				continue
			}
			x.supers[e.Source] = append(x.supers[e.Source], e.Target)
			x.subs[e.Target] = append(x.subs[e.Target], e.Source)
		case goextract.RefKindContains:
			switch kind := nodeid.KindOf(e.Target); {
			case kind == goextract.KindField:
				x.members[e.Source] = append(x.members[e.Source], e.Target)
			case symbols.IsTypeKind(kind) && nodeid.KindOf(e.Source) == goextract.KindFile:
				x.classFiles[e.Target] = append(x.classFiles[e.Target], x.pathOf[e.Source])
			case nodeid.KindOf(e.Source) == goextract.KindOverloadSet:
				setMembers[e.Source] = append(setMembers[e.Source], e.Target)
			case symbols.IsTypeKind(nodeid.KindOf(e.Source)):
				x.methods[e.Source] = append(x.methods[e.Source], methodOf[e.Target])
				if kind == goextract.KindOverloadSet {
					classSets[e.Source] = append(classSets[e.Source], e.Target)
				}
			}
		case goextract.RefKindImports:
			if resolve.IsIncludeEdge(e) {
				x.includers[x.pathOf[e.Target]] = append(x.includers[x.pathOf[e.Target]], x.pathOf[e.Source])
			}
		case goextract.RefKindCalls:
			if _, ok := methodOf[e.Target]; ok {
				x.callers[e.Target] = append(x.callers[e.Target], x.pathOf[e.Source])
			}
		case goextract.RefKindReferences:
			if _, ok := methodOf[e.Target]; ok {
				x.callers[e.Target] = append(x.callers[e.Target], x.pathOf[e.Source])
			}
			if resolve.IsBindingEdge(e) {
				x.binding = append(x.binding, e)
				for _, v := range writtenValues(e) {
					if _, ok := methodOf[v]; ok {
						x.callers[v] = append(x.callers[v], x.pathOf[e.Source])
					}
				}
			}
			if isDataID(e.Target) || readsEmbedded(e) {
				x.readers[e.Target] = append(x.readers[e.Target], x.pathOf[e.Source])
			}
		}
	}
	err = eit.Err()
	eit.Close()
	if err != nil {
		return err
	}
	for class, sets := range classSets {
		for _, set := range sets {
			for _, m := range setMembers[set] {
				x.methods[class] = append(x.methods[class], methodOf[m])
			}
		}
	}
	for id, files := range x.classFiles {
		for _, key := range x.classKeys(id) {
			x.classes[key] = append(x.classes[key], id)
		}
		for _, p := range files {
			x.classesIn[p] = append(x.classesIn[p], id)
		}
	}
	for id, methods := range x.methods {
		for _, m := range methods {
			x.classesIn[m.path] = append(x.classesIn[m.path], id)
		}
	}
	x.loaded = true
	return nil
}

// isSupertypeEdge reports whether e goes from a type to a supertype that
// its declaration names.
func isSupertypeEdge(e *schema.Edge) bool {
	switch e.Kind {
	case goextract.RefKindEmbeds, goextract.EdgeKindExtends, goextract.EdgeKindImplements:
		return !isSynthesizedEdge(e)
	}
	return false
}

// readsEmbedded reports whether the references edge e is the read of a
// type that a step of a receiver names as an embedded struct.
func readsEmbedded(e *schema.Edge) bool {
	return e.GetMetadata()[goextract.MetaAccess] == goextract.AccessRead && symbols.IsTypeKind(nodeid.KindOf(e.Target))
}
