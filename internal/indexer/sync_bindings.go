package indexer

import (
	"maps"
	"path/filepath"
	"strings"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/indexer/nodeid"
	"github.com/seanb4t/codegraph-go/internal/indexer/resolve"
	"github.com/seanb4t/codegraph-go/internal/indexer/symbols"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// isDataID reports whether the node id names a data symbol.
func isDataID(id string) bool {
	return goextract.IsDataKind(nodeid.KindOf(id))
}

// bindingFacts are the facts of a set of files that decide which function
// a call through a data symbol reaches, in any file, and whether a call by
// the name of a function is a call of it. A fact that bindings.target or
// bindings.holdsOnlyItself of the resolve package reads must be here, with
// two exceptions: a changed build constraint rebuilds the store, and a
// file with data symbols has a module that follows from its path. Each fact
// is one key, so two sets of facts compare as sets.
type bindingFacts struct {
	// values are the values that the files write to a symbol or initialize
	// it to. The file is a part of the fact: a write in a test file or in a
	// module with a syntax error counts in another way.
	values map[valueFact]bool
	// declared are the ids of the nodes of the files. A value in a Go keyed
	// literal has no edge of its own, so only this fact leads from the
	// value to the literal.
	declared map[string]bool
	// damaged are the files with a syntax error. A syntax error in a module
	// ends the calls through each symbol that a file of the module declares
	// or writes.
	damaged map[damageFact]bool
	// subtypes are the pairs of a type of the files and a supertype that
	// its declaration names. A subtype can write the fields of its
	// supertype.
	subtypes map[subtypeFact]bool
}

type (
	valueFact   struct{ symbol, value, file string }
	subtypeFact struct{ super, sub string }
	damageFact  struct{ module, file string }
)

func newBindingFacts() bindingFacts {
	return bindingFacts{
		values:   make(map[valueFact]bool),
		declared: make(map[string]bool),
		damaged:  make(map[damageFact]bool),
		subtypes: make(map[subtypeFact]bool),
	}
}

// addValues adds what the binding edge e of a file writes.
func (f bindingFacts) addValues(e *schema.Edge, file string) {
	symbol, values := boundValues(e)
	for _, v := range values {
		f.values[valueFact{symbol, v, file}] = true
	}
}

// boundValues returns the symbol that the binding edge e writes or
// initializes, and the ids of the values that e gives to the symbol, or
// goextract.BindsUnknown. The symbol of a write can be a function.
func boundValues(e *schema.Edge) (symbol string, values []string) {
	if goextract.IsInitBinding(e) {
		return e.Source, []string{e.Target}
	}
	return e.Target, writtenValues(e)
}

// writtenValues returns the ids of the values that the references edge e
// writes to its target, or goextract.BindsUnknown, and nothing for an edge
// that writes none.
func writtenValues(e *schema.Edge) []string {
	binds := e.GetMetadata()[goextract.MetaBinds]
	if binds == "" {
		return nil
	}
	return strings.Split(binds, ",")
}

// storedBindingFacts returns the facts that the store holds for the files
// in paths.
func storedBindingFacts(idx *storeIndex, paths map[string]bool) (bindingFacts, error) {
	f := newBindingFacts()
	if err := idx.load(); err != nil {
		return f, err
	}
	for _, e := range idx.binding {
		if p := idx.pathOf[e.Source]; paths[p] {
			f.addValues(e, p)
		}
	}
	for id, p := range idx.pathOf {
		// The link step makes the overload sets, so the results of a
		// reparse hold none.
		if paths[p] && nodeid.KindOf(id) != goextract.KindOverloadSet {
			f.declared[id] = true
		}
	}
	for p := range idx.damaged {
		if paths[p] {
			f.damaged[damageFact{idx.modules[p], p}] = true
		}
	}
	for sub, supers := range idx.supers {
		if !paths[idx.pathOf[sub]] {
			continue
		}
		for _, super := range supers {
			f.subtypes[subtypeFact{super, sub}] = true
		}
	}
	return f, nil
}

// resolvedBindingFacts returns the facts of the files of results. g is the
// graph of results over view.
func resolvedBindingFacts(view symbols.View, g resolve.Graph, results []goextract.FileResult) bindingFacts {
	f := newBindingFacts()
	for _, r := range results {
		if r.SyntaxErrors {
			f.damaged[damageFact{r.ImportPath, r.RelPath}] = true
		}
		for _, n := range r.Nodes {
			f.declared[n.Node.Id] = true
		}
	}
	for _, e := range g.Edges {
		file := view.Node(e.Source).GetFilePath()
		switch {
		case file == "":
			// A shared node has no file, and its language has no data
			// symbols.
		case resolve.IsBindingEdge(e):
			f.addValues(e, file)
		case isSupertypeEdge(e):
			f.subtypes[subtypeFact{e.Target, e.Source}] = true
		}
	}
	return f
}

// bindingDependents returns the files outside inBatch with a call that can
// reach another function when the facts of the files in inBatch change from
// before to after, in path order. Such a call is through a data symbol,
// which is a reference to the symbol, or by the name of a function that a
// file replaces, so it has a stored edge to an affected symbol. reverse
// returns the stored calls and references edges by target.
//
// The affected symbols are the ones that gain or lose a value or a file
// that writes it, the values that no file declares any more, the fields of
// a type that gains or loses a subtype in a language of
// resolve.InheritsMembers, and the symbols that a file declares or writes
// in a module that gains or loses a file with a syntax error. The set then
// grows over the stored binding edges: a symbol that holds an affected
// symbol is affected. The stored edges are enough: on the chain from a call
// to its function, each edge before the first changed symbol is unchanged,
// so the store has it.
func bindingDependents(idx *storeIndex, reverse func() (map[string][]*schema.Edge, error), before, after bindingFacts, inBatch map[string]bool) ([]string, error) {
	values := symmetricDifference(before.values, after.values)
	damaged := symmetricDifference(before.damaged, after.damaged)
	subtypes := symmetricDifference(before.subtypes, after.subtypes)
	gone := maps.Clone(before.declared)
	maps.DeleteFunc(gone, func(id string, _ bool) bool { return after.declared[id] })
	if len(values) == 0 && len(damaged) == 0 && len(subtypes) == 0 && len(gone) == 0 {
		return nil, nil
	}

	if err := idx.load(); err != nil {
		return nil, err
	}
	affected := make(map[string]bool)
	for v := range values {
		affected[v.symbol] = true
	}
	for s := range subtypes {
		if !resolve.InheritsMembers(idx.class[s.super].GetLanguage()) {
			continue
		}
		for _, field := range idx.members[s.super] {
			affected[field] = true
		}
	}
	if len(damaged) > 0 {
		modules, dirs := make(map[string]bool), make(map[string]bool)
		for d := range damaged {
			if d.module != "" {
				modules[d.module] = true
				continue
			}
			// The key of a deleted file is not known unless the file
			// declared one, so its directory stands in for it. A Python
			// module can have files in two directories, and the directory
			// finds one of them only.
			dirs[filepath.Dir(d.file)] = true
		}
		inDamage := func(path string) bool { return modules[idx.modules[path]] || dirs[filepath.Dir(path)] }
		for _, n := range idx.data {
			if inDamage(n.path) {
				affected[n.id] = true
			}
		}
		for _, e := range idx.binding {
			if inDamage(idx.pathOf[e.Source]) {
				symbol, _ := boundValues(e)
				affected[symbol] = true
			}
		}
	}

	holders := make(map[string][]string)
	for _, e := range idx.binding {
		symbol, values := boundValues(e)
		for _, v := range values {
			holders[v] = append(holders[v], symbol)
			if gone[v] {
				affected[v] = true
			}
		}
	}
	if len(affected) == 0 {
		return nil, nil
	}
	rev, err := reverse()
	if err != nil {
		return nil, err
	}
	set := make(map[string]bool)
	for queue := sortedBoolKeys(affected); len(queue) > 0; queue = queue[1:] {
		for _, e := range rev[queue[0]] {
			if e.Kind != goextract.RefKindCalls && e.Kind != goextract.RefKindReferences {
				continue
			}
			if p := idx.pathOf[e.Source]; p != "" && !inBatch[p] {
				set[p] = true
			}
		}
		for _, symbol := range holders[queue[0]] {
			if !affected[symbol] {
				affected[symbol] = true
				queue = append(queue, symbol)
			}
		}
	}
	return sortedBoolKeys(set), nil
}
