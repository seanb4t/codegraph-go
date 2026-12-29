package symbols

import (
	"iter"
	"maps"
	"slices"
	"sort"

	"github.com/seanb4t/codegraph-go/internal/bfs"
	"github.com/seanb4t/codegraph-go/internal/indexer/gobuild"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// View is the read-only declaration universe of one resolution, from
// Builder.Freeze. It has no method that writes. The slices it returns
// belong to the View, and callers must not change them.
//
// The whole view holds each declaration. In gives the view of one file.
// There, CandidatesIn, TypeIn, Members, IsTypeName and GoFieldsNamed leave
// out the Go declarations that the build of that file does not have. The
// other lookups answer for each declaration. One goroutine at a time can use
// the view of a file.
type View struct {
	d *data
	// file is the file that the view is of, and build its build. The whole
	// view has "" and nil.
	file  string
	build *gobuild.FileBuild
}

// In returns the view of file.
func (v View) In(file string) View {
	return View{d: v.d, file: file, build: v.d.builds.In(v.d.constraintOf[file])}
}

// Sees reports whether the build of the file of v has file. A file always
// sees itself, also when no build satisfies its constraint. The whole view
// sees each file.
func (v View) Sees(file string) bool {
	return v.build == nil || v.file == file || v.build.Sees(v.d.constraintOf[file])
}

// SeesNode reports whether v sees the file of the node id. It is true for
// an id that is no node.
func (v View) SeesNode(id string) bool { return v.Sees(v.d.nodes[id].GetFilePath()) }

// HasCommonBuild reports whether some build has the files of both nodes.
func (v View) HasCommonBuild(a, b string) bool {
	return v.d.builds.Common(v.d.constraintOf[v.d.nodes[a].GetFilePath()], v.d.constraintOf[v.d.nodes[b].GetFilePath()])
}

// narrow returns the items that seen takes. It returns items itself when
// that is all of them, which is the common case.
func narrow[T any](items []T, seen func(T) bool) []T {
	hidden := func(item T) bool { return !seen(item) }
	if !slices.ContainsFunc(items, hidden) {
		return items
	}
	return slices.DeleteFunc(slices.Clone(items), hidden)
}

func (v View) seesCandidate(c Candidate) bool { return v.Sees(c.FilePath) }

// CandidatesIn returns every candidate named name in moduleKey that v
// sees, in the order the Builder received them.
func (v View) CandidatesIn(moduleKey, name string) []Candidate {
	return narrow(v.d.candidates[moduleKey][name], v.seesCandidate)
}

// HasModule reports whether moduleKey holds a declaration.
func (v View) HasModule(moduleKey string) bool { return len(v.d.candidates[moduleKey]) > 0 }

// TypeIn returns the type named name in moduleKey: a struct, interface or
// type alias, chosen by Pick when v sees several.
func (v View) TypeIn(moduleKey, name string) (Candidate, bool) {
	var types []Candidate
	for _, c := range v.CandidatesIn(moduleKey, name) {
		if IsTypeKind(c.Kind) {
			types = append(types, c)
		}
	}
	if len(types) == 0 {
		return Candidate{}, false
	}
	winner := Pick(types)
	for _, c := range types {
		if c.ID == winner {
			return c, true
		}
	}
	panic("symbols: Pick chose an id outside its candidates")
}

// Members returns the candidates named name that ownerID contains and v
// sees.
func (v View) Members(ownerID, name string) []Candidate {
	return narrow(v.d.membersByOwner[ownerID][name], v.seesCandidate)
}

// HasMembers reports whether ownerID contains a member.
func (v View) HasMembers(ownerID string) bool { return len(v.d.membersByOwner[ownerID]) > 0 }

// Node returns the node id, or nil.
func (v View) Node(id string) *schema.Node { return v.d.nodes[id] }

// Nodes returns every node, in no fixed order.
func (v View) Nodes() iter.Seq[*schema.Node] { return maps.Values(v.d.nodes) }

// Kind returns the kind of the node id, or "".
func (v View) Kind(id string) string { return v.d.kinds[id] }

// Name returns the name of the node id, or "".
func (v View) Name(id string) string { return v.d.names[id] }

// StartLine returns the start line of the node id, or 0.
func (v View) StartLine(id string) int32 { return v.d.startLines[id] }

// Arity returns the parameter count of the method id, or 0.
func (v View) Arity(id string) int32 { return v.d.arity[id] }

// InterfaceMethods returns a copy of the method specs of every interface.
func (v View) InterfaceMethods() map[string][]goextract.MethodSpec {
	return maps.Clone(v.d.interfaceMethods)
}

// ModuleOf returns the module key of file, or "".
func (v View) ModuleOf(file string) string { return v.d.moduleOf[file] }

// IsTypeName reports whether v sees a type node named name.
func (v View) IsTypeName(name string) bool {
	return slices.ContainsFunc(v.d.typesByName[name], v.SeesNode)
}

// TypesNamed returns the ids of the type nodes named name, in id order.
func (v View) TypesNamed(name string) []string { return v.d.typesByName[name] }

// GoFieldsNamed returns the ids of the Go field nodes named name that v
// sees, in id order.
func (v View) GoFieldsNamed(name string) []string {
	return narrow(v.d.goFieldsByName[name], v.SeesNode)
}

// WalkSupertypes is the function WalkSupertypes for a file: it takes the
// supertypes of a type from supertypes, and passes through none that v does
// not see.
func (v View) WalkSupertypes(typeID string, supertypes func(id string) []string, visit func(supertypeID string) bool) bool {
	seen := func(id string) []string { return narrow(supertypes(id), v.SeesNode) }
	return bfs.Levels(typeID, seen, func(level []string) bool { return slices.ContainsFunc(level, visit) })
}

// CDefinitionsNamed returns the ids of the C and C++ free function
// definitions named name that are not static, in id order.
func (v View) CDefinitionsNamed(name string) []string { return v.d.cDefinitionsByName[name] }

// StoredSet returns the stored overload set id.
func (v View) StoredSet(id string) (StoredSet, bool) {
	s, ok := v.d.storedSets[id]
	return s, ok
}

// StoredSetIDs returns the ids of the stored overload sets, in id order.
func (v View) StoredSetIDs() []string {
	ids := slices.Collect(maps.Keys(v.d.storedSets))
	sort.Strings(ids)
	return ids
}

// StoredEdges returns the contains, embeds, extends, declared implements
// and binding edges of the files a sync does not reparse.
func (v View) StoredEdges() []*schema.Edge { return slices.Clip(v.d.storedEdges) }

// SyntaxErrorFiles returns, by module key, the files in which the parser
// recovered from a syntax error.
func (v View) SyntaxErrorFiles() map[string][]string {
	out := make(map[string][]string, len(v.d.syntaxErrorFiles))
	for f := range v.d.syntaxErrorFiles {
		out[v.d.moduleOf[f]] = append(out[v.d.moduleOf[f]], f)
	}
	return out
}

// Collisions returns the number of names that received more than one
// symbol.
func (v View) Collisions() int { return v.d.collisions }
