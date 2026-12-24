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

// storeIndex holds what bindingDependents, ownerDependents and
// includeDependents read from every stored file, node and edge of the
// sync snapshot r0. One scan of each fills it on first use. r0 is a
// point-in-time snapshot that a sync never writes, so one index serves
// every wave.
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
	// names maps the id of a data symbol, or of a type of those
	// languages, to its name.
	names map[string]string
	// typed maps the name of a type to the ids of the data symbols whose
	// recorded type names it.
	typed map[string][]string
	// binding are the stored binding edges.
	binding []*schema.Edge
	// readers maps a data symbol id to the paths of the files that refer
	// to it, one entry per references edge. It also maps the id of a type
	// to the files that read it as an embedded struct of a receiver.
	readers map[string][]string
	// supers maps a type id to the targets of its embeds, extends and
	// implements edges that a declaration writes.
	supers map[string][]string
	// subtypes maps a type id to the sources of those edges.
	subtypes map[string][]string
	// members maps the id of a type, or of a Go field whose type is a
	// struct with no name, to the ids of the fields it contains.
	members map[string][]string
	// includers maps a C or C++ file to the paths of the files that
	// include it, one entry per include edge.
	includers map[string][]string
}

// dataNode is one stored data symbol and the module key of its file.
type dataNode struct{ id, name, path, module string }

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
	x.names = make(map[string]string)
	x.typed = make(map[string][]string)
	x.subtypes = make(map[string][]string)
	x.readers = make(map[string][]string)
	x.supers = make(map[string][]string)
	x.members = make(map[string][]string)
	x.includers = make(map[string][]string)

	declared := make(map[string]string)
	fit, err := x.r0.IterateFiles()
	if err != nil {
		return err
	}
	for fit.Next() {
		if f := fit.File(); f.GetDeclaredModuleKey() != "" {
			declared[f.GetPath()] = f.GetDeclaredModuleKey()
		}
	}
	err = fit.Err()
	fit.Close()
	if err != nil {
		return err
	}

	nit, err := x.r0.IterateNodes()
	if err != nil {
		return err
	}
	for nit.Next() {
		n := nit.Node()
		x.pathOf[n.Id] = n.FilePath
		switch {
		case isDataID(n.Id):
			x.data = append(x.data, dataNode{n.Id, n.Name, n.FilePath, x.moduleOf(n.FilePath, declared[n.FilePath])})
			x.names[n.Id] = n.Name
			if name := resolve.RecordedTypeName(n.DeclaredType); name != "" {
				x.typed[name] = append(x.typed[name], n.Id)
			}
		case symbols.IsTypeKind(n.Kind) && resolve.TracksOwners(n.Language):
			x.types[n.Name] = append(x.types[n.Name], n.Id)
			x.names[n.Id] = n.Name
		}
	}
	err = nit.Err()
	nit.Close()
	if err != nil {
		return err
	}

	eit, err := x.r0.IterateEdges("")
	if err != nil {
		return err
	}
	for eit.Next() {
		e := eit.Edge()
		switch e.Kind {
		case goextract.RefKindEmbeds, goextract.EdgeKindExtends, goextract.EdgeKindImplements:
			// An edge that a pass synthesizes supplies no field and no
			// method to its source.
			if !isSynthesizedEdge(e) {
				x.supers[e.Source] = append(x.supers[e.Source], e.Target)
				x.subtypes[e.Target] = append(x.subtypes[e.Target], e.Source)
			}
		case goextract.RefKindContains:
			if nodeid.KindOf(e.Target) == goextract.KindField {
				x.members[e.Source] = append(x.members[e.Source], e.Target)
			}
		case goextract.RefKindImports:
			if resolve.IsIncludeEdge(e) {
				x.includers[x.pathOf[e.Target]] = append(x.includers[x.pathOf[e.Target]], x.pathOf[e.Source])
			}
		case goextract.RefKindReferences:
			if resolve.IsBindingEdge(e) {
				x.binding = append(x.binding, e)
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
	x.loaded = true
	return nil
}

// readsEmbedded reports whether the references edge e is the read of a
// type that a step of a receiver names as an embedded struct.
func readsEmbedded(e *schema.Edge) bool {
	return e.GetMetadata()[goextract.MetaAccess] == goextract.AccessRead && symbols.IsTypeKind(nodeid.KindOf(e.Target))
}
