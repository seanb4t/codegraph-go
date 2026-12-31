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

// bindingFacts are the facts that some files give and that decide which
// function a call through a data symbol reaches, in any file. The resolver
// reads no other fact of these files for such a call (resolve.Global). Each
// fact is one key, so two sets of facts compare as sets.
type bindingFacts struct {
	// values are the values that the files write to data symbols.
	values map[valueFact]bool
	// declared are the ids that the files declare and that a stored binding
	// of any file has as a value. A value in a Go keyed literal has no edge
	// of its own, so only this fact leads from it to the literal.
	declared map[string]bool
	// damaged are the files with a syntax error. A syntax error in a module
	// ends the calls through each symbol that a file of the module declares
	// or writes.
	damaged map[damageFact]bool
	// subtypes are the declared supertypes of the types of the files: a
	// type with a subtype has fields that the subtype can write.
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

// boundValues returns the data symbol that the binding edge e writes or
// initializes, and the values that it gives it.
func boundValues(e *schema.Edge) (symbol string, values []string) {
	if goextract.IsInitBinding(e) {
		return e.Source, []string{e.Target}
	}
	return e.Target, strings.Split(e.Metadata[goextract.MetaBinds], ",")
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
		_, values := boundValues(e)
		for _, v := range values {
			if paths[idx.pathOf[v]] {
				f.declared[v] = true
			}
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

// resolvedBindingFacts returns the facts that g, the graph of results over
// view, holds for the files of results. before are the stored facts of these
// files.
func resolvedBindingFacts(view symbols.View, g resolve.Graph, results []goextract.FileResult, before bindingFacts) bindingFacts {
	f := newBindingFacts()
	for _, r := range results {
		if r.SyntaxErrors {
			f.damaged[damageFact{r.ImportPath, r.RelPath}] = true
		}
		for _, n := range r.Nodes {
			if id := n.Node.Id; before.declared[id] {
				f.declared[id] = true
			}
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

// bindingDependents returns the files outside inBatch that refer to a data
// symbol whose calls can reach another function when the facts of the
// files in inBatch change from before to after, in path order. A call
// through a data symbol is a reference to it, so these files hold every
// such call. They do not include the callers of a function that a file
// starts or stops to replace: the index has no readers of a function.
//
// The affected symbols are the ones with a changed value, the values that
// no file declares any more, the fields of a type that gains or loses a
// subtype, and the symbols that a file declares or writes in a module that
// gains or loses a file with a syntax error. The set then grows over the
// stored binding edges: a symbol that holds an affected symbol is affected.
// The stored edges are enough: a chain of values that changes has a first
// symbol that changes, and the edges before that symbol are the stored
// ones.
func bindingDependents(idx *storeIndex, before, after bindingFacts, inBatch map[string]bool) ([]string, error) {
	affected := make(map[string]bool)
	for v := range symmetricDifference(before.values, after.values) {
		affected[v.symbol] = true
	}
	maps.Copy(affected, symmetricDifference(before.declared, after.declared))
	damaged := symmetricDifference(before.damaged, after.damaged)
	subtypes := symmetricDifference(before.subtypes, after.subtypes)
	if len(affected) == 0 && len(damaged) == 0 && len(subtypes) == 0 {
		return nil, nil
	}

	if err := idx.load(); err != nil {
		return nil, err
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
			modules[d.module] = true
			if d.module == "" {
				// The key of a deleted file is not known unless the file
				// declared one, so its directory stands in for it.
				dirs[filepath.Dir(d.file)] = true
			}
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
		}
	}
	set := make(map[string]bool)
	for queue := sortedBoolKeys(affected); len(queue) > 0; queue = queue[1:] {
		for _, p := range idx.readers[queue[0]] {
			if p != "" && !inBatch[p] {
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
