package resolve

import (
	"maps"
	"slices"
	"strings"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/indexer/symbols"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// bindGlobs returns r with a path in place of each alias of r.GlobNames in
// its references. No code after it sees such an alias, so none gets into an
// edge or a wait. waits holds each path that can give one of the names: the
// file waits on a path that gave a declaration too, because a second one
// ends the call.
func bindGlobs(view symbols.View, r goextract.FileResult) (bound goextract.FileResult, waits []*schema.UnresolvedName) {
	if len(r.GlobNames) == 0 {
		return r, nil
	}
	rs := newResolver(view, symbols.Hierarchy{})
	b := globBinder{paths: make(map[string]string, len(r.GlobNames)), imports: maps.Clone(r.Imports), types: make(map[string]string)}
	for _, alias := range slices.Sorted(maps.Keys(r.GlobNames)) {
		name := r.GlobNames[alias]
		b.paths[alias] = rs.globPath(r, name)
		for _, p := range name.Paths {
			if module, item, ok := strings.CutLast(p.Path, "::"); ok && !strings.HasPrefix(p.Path, goextract.OwnModule) {
				waits = append(waits, &schema.UnresolvedName{ModuleKey: module, Name: item})
			}
		}
	}
	r.Unresolved = slices.Clone(r.Unresolved)
	for i := range r.Unresolved {
		b.bind(&r.Unresolved[i])
	}
	r.Imports = b.imports
	return r, waits
}

// globPath returns the path of the one declaration that the paths of name
// give, name.Else for none, and "" for two. The copies of a declaration in
// one module are one declaration.
func (rs *resolver) globPath(r goextract.FileResult, name goextract.GlobName) string {
	want := func(kind string) bool { return kind == goextract.KindFunction || symbols.IsTypeKind(kind) }
	if name.Type {
		want = symbols.IsTypeKind
	}
	found, path := "", name.Else
	for _, p := range name.Paths {
		cands := slices.DeleteFunc(rs.declarationsAt(r, p.Path, want), func(c symbols.Candidate) bool {
			return p.Public && !c.Node.IsExported
		})
		if len(cands) == 0 {
			continue
		}
		switch id := symbols.Pick(cands); found {
		case "":
			found, path = id, p.Path
		case id:
		default:
			return ""
		}
	}
	return path
}

// declarationsAt returns the declarations of path, a path of pass 1 in a
// language whose aliases are full paths. Only kinds that want accepts count.
func (rs *resolver) declarationsAt(r goextract.FileResult, path string, want func(kind string) bool) []symbols.Candidate {
	module, name, ok := strings.CutLast(path, "::")
	if !ok {
		return rs.inModule(r, "", path, want)
	}
	if own, ok := strings.CutPrefix(module, goextract.OwnModule); ok {
		return rs.inModule(r, own, name, want)
	}
	var out []symbols.Candidate
	for _, c := range rs.view.CandidatesIn(module, name) {
		if want(c.Kind) {
			out = append(out, c)
		}
	}
	return out
}

// globBinder puts paths in place of the aliases of glob names.
type globBinder struct {
	// paths maps each alias to its path, or to "" for none.
	paths map[string]string
	// imports is the import map of the file, with each module that a bound
	// reference names.
	imports map[string]string
	// types maps each type that typ read to its result, so that all
	// references with one type share the text.
	types map[string]string
}

func (b globBinder) bind(ref *goextract.UnresolvedRef) {
	path, isGlob := b.paths[ref.PkgAlias]
	isPath := ref.PkgAlias == ref.ReceiverType
	unknown := isGlob && path == ""
	if _, _, _, ok := goextract.CutGlobAlias(ref.ReceiverType); ok {
		ref.ReceiverType = b.typ(ref.ReceiverType)
		unknown = unknown || ref.ReceiverType == ""
	}
	switch {
	case unknown:
		ref.PkgAlias = goextract.UnknownAlias("use_wildcard")
	case isGlob && strings.HasPrefix(path, "::"):
		ref.PkgAlias, ref.ReceiverType = b.module(strings.TrimPrefix(path, "::")), ""
	case isGlob && isPath:
		// The alias of a call through a path is the whole path.
		ref.PkgAlias = b.module(path)
	case isGlob:
		module, name, ok := strings.CutLast(path, "::")
		if !ok {
			module, name = "", path
		}
		ref.PkgAlias, ref.Name = b.module(module), name
	}
	if slices.ContainsFunc(ref.ArgTypes, func(typ string) bool { return b.typ(typ) != typ }) {
		ref.ArgTypes = slices.Clone(ref.ArgTypes)
		for i, typ := range ref.ArgTypes {
			ref.ArgTypes[i] = b.typ(typ)
		}
	}
}

// module makes path an entry of the imports, and returns its alias.
func (b globBinder) module(path string) string {
	if path != "" {
		b.imports[path] = strings.ReplaceAll(path, "r#", "")
	}
	return path
}

// typ returns typ with the path of the glob name in it, or "" when the name
// has none.
func (b globBinder) typ(typ string) string {
	before, alias, after, ok := goextract.CutGlobAlias(typ)
	if !ok {
		return typ
	}
	bound, ok := b.types[typ]
	if !ok {
		if path := b.paths[alias]; path != "" {
			bound = before + path + after
		}
		b.types[typ] = bound
	}
	return bound
}
