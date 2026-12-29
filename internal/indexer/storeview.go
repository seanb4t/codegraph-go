package indexer

import (
	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/indexer/discover"
	"github.com/seanb4t/codegraph-go/internal/indexer/dispatch"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/indexer/resolve"
	"github.com/seanb4t/codegraph-go/internal/indexer/symbols"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// storeView is what a sync needs from the store beyond the declarations
// loadStoreView adds to the Builder. Except for setPaths, it covers only
// the files that the sync does not reparse.
type storeView struct {
	// synthesized maps each structural implements, override or overload
	// set edge an unchanged file owns to that file. The sync synthesizes
	// these again over the whole graph and keeps, adds or deletes each
	// one.
	synthesized map[resolve.EdgeTriple]string

	// setPaths maps the id of each stored overload set to its path, which is
	// "" for a set whose members span files. It holds the sets of the files
	// in exclude too.
	setPaths map[string]string

	// outsideMembers are the stored contains edges from a type in a file
	// that the sync reparses to a member in a file that it does not: a Go
	// method outside the file of its type. The type is not in the Builder
	// when loadStoreView reads the edge, so addOutsideMembers adds the
	// member after the results of the reparse.
	outsideMembers []*schema.Edge
}

// addOutsideMembers makes each member of v.outsideMembers a member of its
// type, when the reparse declares that type again. The caller runs it
// after Builder.AddResults. A full index gets these members from
// Declarations.OutsideMembers, which only a reparsed file has.
func (v *storeView) addOutsideMembers(b *symbols.Builder) {
	for _, e := range v.outsideMembers {
		if kind := b.Kind(e.Source); kind != "" && kind != goextract.KindFile {
			b.AddMember(e.Source, b.Node(e.Target))
		}
	}
}

// loadStoreView reads r's files, nodes and edges once each, skipping what
// files in exclude own: the files the sync reparses or deleted, whose
// symbols the batch supersedes or removes. Only setPaths takes the overload
// sets of these files too. It also skips each node in
// shared, the shared ids of the cycle, and their edges without an owner
// file: every file that emits one of them is in the reparse. It adds what the other files
// declare to b, so that kind checks and implements, override and
// conformance-retry matching see the whole graph as a fresh index does.
// The caller adds the results of the reparse to b next, and then calls
// addOutsideMembers on the view.
//
// A stored symbol goes under the key that Builder.AddResults would give
// it: the module its file declares (File.declared_module_key) when it
// declares one, and otherwise the file's ImportPath in discovered, which
// its language's extract.LanguageSpec.ModuleKey computed on this run. A
// type with parts in several files goes under the key of each of them.
// Only the nodes that symbols.Reachable admits become symbols, as in
// AddResults, so a nested declaration, an unexported TypeScript
// declaration and an overload set stay out, and collisions route
// through the same symbols.Pick tie-break (WR-01).
func loadStoreView(r graphstore.Reader, discovered map[string]discover.DiscoveredFile, exclude map[string]bool, shared map[string]bool, b *symbols.Builder) (*storeView, error) {
	v := &storeView{synthesized: make(map[resolve.EdgeTriple]string), setPaths: make(map[string]string)}

	declared := make(map[string]string)
	fit, err := r.IterateFiles()
	if err != nil {
		return nil, err
	}
	for fit.Next() {
		f := fit.File()
		if f.GetDeclaredModuleKey() != "" {
			declared[f.GetPath()] = f.GetDeclaredModuleKey()
		}
		if exclude[f.GetPath()] {
			continue
		}
		b.SetBuildConstraint(f.GetPath(), f.GetBuildConstraint())
		if f.GetSyntaxErrors() {
			b.MarkSyntaxErrors(f.GetPath())
		}
	}
	err = fit.Err()
	fit.Close()
	if err != nil {
		return nil, err
	}

	fileOf := make(map[string]string)
	fileExports := make(map[string]bool)
	moduleOf := make(map[string]string)
	var stored []*schema.Node
	nit, err := r.IterateNodes()
	if err != nil {
		return nil, err
	}
	for nit.Next() {
		n := nit.Node()
		fileOf[n.Id] = n.FilePath
		if n.Kind == goextract.KindOverloadSet {
			v.setPaths[n.Id] = n.FilePath
		}
		if exclude[n.FilePath] || n.Kind == resolve.KindPackage {
			continue
		}
		if shared[n.Id] {
			// The merged node of the reparse replaces the stored one.
			continue
		}
		b.AddNode(n)
		stored = append(stored, n)
		// The arity of the view is the one of Declarations.MethodArity,
		// which the Go extractor alone fills, so a full index has it
		// only for Go. The arity of another stored method must stay out
		// of the view, or the sync matches a method set by arity where
		// a full index matches it by name. Override pairing reads the
		// arity of the node for the languages that need one
		// (resolve.overrideArity).
		if n.Arity != 0 && n.Language == "go" {
			b.SetArity(n.Id, n.Arity)
		}
		if n.IsExported {
			fileExports[n.FilePath] = true
		}
		moduleKey, ok := declared[n.FilePath]
		if !ok {
			moduleKey = discovered[n.FilePath].ImportPath
		}
		moduleOf[n.FilePath] = moduleKey
		b.SetModule(n.FilePath, moduleKey)
	}
	err = nit.Err()
	nit.Close()
	if err != nil {
		return nil, err
	}
	for _, n := range stored {
		// A stored overload set is not a candidate: the resolver declares
		// sets again from their members, as a fresh index does.
		if !symbols.BareNameCandidate(n.Kind) || n.Kind == goextract.KindOverloadSet {
			continue
		}
		// A type that several files declare parts of has no file path. The
		// contains edges below give its modules.
		if n.FilePath != "" && symbols.Reachable(n, fileExports[n.FilePath]) {
			b.Add(symbols.ModuleKeyOf(moduleOf[n.FilePath], n), n)
		}
	}

	storedSets := make(map[string]symbols.StoredSet)
	eit, err := r.IterateEdges("")
	if err != nil {
		return nil, err
	}
	defer eit.Close()
	for eit.Next() {
		e := eit.Edge()
		owner, ok := fileOf[resolve.EdgeOwnerID(e)]
		if !ok || exclude[owner] {
			continue
		}
		if shared[resolve.EdgeOwnerID(e)] {
			// An edge that a shared id of the cycle owns: a base edge
			// from it, or a contains edge into it. The sync deletes it
			// and stages the ones that still hold. A stale one must not
			// reach the hierarchy or the whole-graph passes: the base
			// edge of a part that is gone would make an override that a
			// full index does not have.
			continue
		}
		k := resolve.EdgeTriple{Source: e.Source, Kind: e.Kind, Target: e.Target}
		switch {
		case isSynthesizedEdge(e):
			v.synthesized[k] = owner
			if e.Kind == "contains" {
				recordSetEdge(b, storedSets, e)
			}
		case resolve.IsBindingEdge(e):
			b.AddStoredEdge(e)
		case resolve.IsIncludeEdge(e):
			b.AddStoredInclude(e)
		case e.Kind == "contains", e.Kind == "embeds", e.Kind == goextract.EdgeKindExtends, e.Kind == goextract.EdgeKindImplements:
			b.AddStoredEdge(e)
			if e.Kind != "contains" {
				continue
			}
			member := b.Node(e.Target)
			switch kind := b.Kind(e.Source); {
			case member == nil:
			case kind == "":
				// The source is in a file of the reparse, or is gone.
				v.outsideMembers = append(v.outsideMembers, e)
			case kind != goextract.KindFile:
				b.AddMember(e.Source, member)
			case member.FilePath == "" && symbols.IsTypeKind(member.Kind):
				b.Add(moduleOf[fileOf[e.Source]], member)
			}
		}
	}
	if err := eit.Err(); err != nil {
		return nil, err
	}
	for id, set := range storedSets {
		b.AddStoredSet(id, set)
		if set.Owner == "" || b.Kind(set.Owner) == goextract.KindFile {
			continue
		}
		for _, m := range set.Members {
			if member := b.Node(m); member != nil {
				b.AddMember(set.Owner, member)
			}
		}
	}
	return v, nil
}

// recordSetEdge reads one stored overload set edge: owner to set, or set
// to member.
func recordSetEdge(b *symbols.Builder, sets map[string]symbols.StoredSet, e *schema.Edge) {
	switch {
	case b.Kind(e.Target) == goextract.KindOverloadSet:
		set := sets[e.Target]
		set.Owner = e.Source
		sets[e.Target] = set
	case b.Kind(e.Source) == goextract.KindOverloadSet:
		set := sets[e.Source]
		set.Members = append(set.Members, e.Target)
		sets[e.Source] = set
	}
}

// isSynthesizedEdge reports whether e comes from structural implements,
// override or overload set synthesis, not from resolving a reference in its
// owner's file.
func isSynthesizedEdge(e *schema.Edge) bool {
	switch e.Kind {
	case goextract.EdgeKindOverrides:
		return true
	case goextract.EdgeKindImplements:
		return e.Metadata["synthesizedBy"] == dispatch.SynthesizedBy
	case goextract.RefKindContains:
		return e.Metadata["synthesizedBy"] == resolve.SynthesizedBySet
	}
	return false
}
