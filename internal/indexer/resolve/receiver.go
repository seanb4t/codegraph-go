package resolve

import (
	"slices"
	"strings"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/indexer/symbols"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// receiverFill is what fillReceiver finds for a receiver, or for a part
// of one.
type receiverFill struct {
	// typ is the type of the value as written, or "" when ownerID names
	// the value.
	typ string
	// module is where typ resolves. With recorded set, a node recorded
	// typ, and module is the only module where its head type resolves.
	// Otherwise module is the module of the callee whose return type typ
	// is, or "" for a type that the calling file writes.
	module   string
	recorded bool
	// file is the file of the node that recorded typ, or "".
	file string
	// ownerID is the node that holds the members of the value when no
	// type text names it: the type that a name gave, a struct that a Go
	// struct embeds, or a field whose type is a struct with no name.
	ownerID string
	// read holds the ids of the field and variable nodes that the fill
	// read, in the order of the receiver.
	read []string
	// waitModule and waitName name the declaration whose absence stopped
	// the fill, or "" for none.
	waitModule, waitName string
	// ok is false when the fill found no value.
	ok bool
}

// wait returns the name that a stopped fill waits on, or nil.
func (f receiverFill) wait() *schema.UnresolvedName {
	if f.ok || f.waitName == "" {
		return nil
	}
	return &schema.UnresolvedName{ModuleKey: f.waitModule, Name: f.waitName}
}

// dependsOnCall reports whether typ is the deferred type of a call, or a
// member form whose innermost owner is one. Such a type needs the target
// of another call of the file.
func dependsOnCall(typ string) bool {
	for {
		d, ok := goextract.ReadDeferred(typ)
		if !ok {
			return false
		}
		if d.Kind != goextract.DeferredMemberForm {
			return d.Kind == goextract.DeferredCallForm
		}
		typ = d.Owner
	}
}

// fillReceiver reads the receiver text typ of the call ref in file r: a
// type as written, or a deferred type of any form. A member form reads
// one field for each step, and a variable form reads a type or a
// variable of that name. It reads only the symbol view, the hierarchy
// and the targets of the calls of r.
func (rs *resolver) fillReceiver(r goextract.FileResult, ref goextract.UnresolvedRef, typ string) receiverFill {
	// The steps of a chain, outermost first.
	var steps []string
	root := typ
	for {
		d, ok := goextract.ReadDeferred(root)
		if !ok || d.Kind != goextract.DeferredMemberForm {
			break
		}
		steps = append(steps, d.Name)
		root = d.Owner
	}

	var f receiverFill
	switch d, ok := goextract.ReadDeferred(root); {
	case !ok && isDeferred(root):
		// Text with the prefix of a form that no constructor writes.
	case !ok:
		f = receiverFill{typ: root, ok: root != ""}
	case d.Kind == goextract.DeferredCallForm:
		f.typ, f.module, f.ok = rs.fillDeferred(r.RelPath, root)
	default:
		f = rs.fillVar(r, ref, d.Alias, d.Name)
	}
	for _, name := range slices.Backward(steps) {
		if !f.ok {
			break
		}
		f = rs.fillMember(r, ref, f, name)
	}
	return f
}

// fillVar reads the name of the module that alias names in r, or of the
// module of r for an empty alias. A type of that name wins. With no type,
// the name is a variable or a constant, chosen as a read of the name
// chooses it among the declarations that are no method: a method needs a
// receiver, so the name of a value is never one. In Java, a bare name
// with no variable is a field of the enclosing type or of a superclass.
func (rs *resolver) fillVar(r goextract.FileResult, ref goextract.UnresolvedRef, alias, name string) receiverFill {
	module := r.ImportPath
	if alias != "" {
		mod, ok := r.Imports[alias]
		if !ok {
			return receiverFill{}
		}
		module = mod
		if c, ok := rs.typeIn(r, mod, name); ok {
			return receiverFill{ownerID: c.ID, ok: true}
		}
	} else if c, _, ok := rs.findType(r, "", name, "", ref.Line, ref.Col); ok {
		return receiverFill{ownerID: c.ID, ok: true}
	}
	read := goextract.UnresolvedRef{Name: name, PkgAlias: alias, Line: ref.Line, Col: ref.Col}
	value := func(kind string) bool {
		return kind != goextract.KindFile && kind != goextract.KindOverloadSet && kind != goextract.KindMethod
	}
	if id, ok := rs.resolveName(r, read, value); ok {
		if n := rs.view.Node(id); n != nil && (n.Kind == goextract.KindVariable || n.Kind == goextract.KindConstant) {
			return rs.fromNode(n, nil)
		}
	}
	if r.Language == "java" && alias == "" {
		if owner, ok := rs.h.OwnerOf(ref.FromID); ok {
			if n := rs.fieldOf(r.Language, owner, name); n != nil {
				return rs.fromNode(n, nil)
			}
		}
	}
	return receiverFill{waitModule: module, waitName: name}
}

// fillMember reads the field name of the value owner.
func (rs *resolver) fillMember(r goextract.FileResult, ref goextract.UnresolvedRef, owner receiverFill, name string) receiverFill {
	ownerID, module, missing, ok := rs.fillOwner(r, ref, owner)
	if !ok {
		return receiverFill{read: owner.read, waitModule: module, waitName: missing}
	}
	if r.Language == "go" {
		// A step can name a struct that the owner embeds, which has no
		// field node. The call then reads the struct.
		field, embedded := rs.goSelector(ownerID, name)
		switch {
		case field != nil:
			return rs.fromNode(field, owner.read)
		case embedded != "":
			return receiverFill{ownerID: embedded, read: append(slices.Clip(owner.read), embedded), ok: true}
		}
	} else if n := rs.fieldOf(r.Language, ownerID, name); n != nil {
		return rs.fromNode(n, owner.read)
	}
	return receiverFill{read: owner.read, waitModule: module, waitName: name}
}

// goSelector finds what the selector name gives on a value of the Go
// struct ownerID: a field, or a struct that the value embeds. It follows
// the embedded structs one depth at a time, and the least deep one
// decides. At one depth, the fields of the structs come before the
// structs that they embed. It skips a struct that the build of the calling
// file does not have. It returns nil and "" when there is none.
func (rs *resolver) goSelector(ownerID, name string) (field *schema.Node, embedded string) {
	seen := map[string]bool{ownerID: true}
	for level := []string{ownerID}; len(level) > 0; {
		var fields []symbols.Candidate
		for _, id := range level {
			fields = append(fields, fieldsOnly(rs.view.Members(id, name))...)
		}
		if len(fields) > 0 {
			winner := symbols.Pick(fields)
			i := slices.IndexFunc(fields, func(c symbols.Candidate) bool { return c.ID == winner })
			return fields[i].Node, ""
		}
		var next []string
		for _, id := range level {
			for _, sup := range rs.h.Supertypes(id) {
				if seen[sup] || !rs.view.SeesNode(sup) {
					continue
				}
				seen[sup] = true
				next = append(next, sup)
				if embedded == "" && rs.view.Name(sup) == name {
					embedded = sup
				}
			}
		}
		if embedded != "" {
			return nil, embedded
		}
		level = next
	}
	return nil, ""
}

// fillOwner returns the node that holds the members of the value f, and
// the module of that node. When the type of f names no node, it returns
// false, the module where the type is missing and the name of the type.
// The name is "" for a type whose values have no member, such as a slice.
func (rs *resolver) fillOwner(r goextract.FileResult, ref goextract.UnresolvedRef, f receiverFill) (id, module, missing string, ok bool) {
	switch {
	case f.ownerID != "":
		if n := rs.view.Node(f.ownerID); n != nil {
			module = rs.view.ModuleOf(n.FilePath)
		}
		return f.ownerID, module, "", true
	case !namesOneType(f.typ):
		return "", "", "", false
	case f.recorded:
		c, ok := rs.recordedType(r, f.module, baseTypeName(f.typ), f.file)
		return c.ID, f.module, baseTypeName(f.typ), ok
	}
	c, module, ok := rs.findType(r, "", f.typ, f.module, ref.Line, ref.Col)
	if ok && f.module == "" {
		if own := rs.callerType(r, ref, c); own != "" {
			return own, module, baseTypeName(f.typ), true
		}
	}
	return c.ID, module, baseTypeName(f.typ), ok
}

// callerType returns the type that contains the caller of ref when that
// type and found are two types of one name in the file r, and "" in each
// other case. The file writes the name inside the type of the caller, so
// the name is that type and not another type of the file with its name,
// such as a member class of another class.
func (rs *resolver) callerType(r goextract.FileResult, ref goextract.UnresolvedRef, found symbols.Candidate) string {
	own, ok := rs.h.OwnerOf(ref.FromID)
	if !ok || own == found.ID {
		return ""
	}
	a, b := rs.view.Node(own), rs.view.Node(found.ID)
	if a == nil || b == nil || a.Name != b.Name || a.FilePath != r.RelPath || b.FilePath != r.RelPath {
		return ""
	}
	return own
}

// recordedType finds the type name that a node of file recorded in
// module. A type that file declares outside a function comes first when
// file is of that module: the declaration of the node sees that type,
// also where the module does not give it to another file, and before a
// type of that name in another file of the module. A module that is the
// target of the Java import of a nested class gives the type of the
// package of the outer class (nestedType).
func (rs *resolver) recordedType(r goextract.FileResult, module, name, file string) (symbols.Candidate, bool) {
	if file != "" && rs.view.ModuleOf(file) == module {
		var local []symbols.Candidate
		for _, id := range rs.view.TypesNamed(name) {
			if n := rs.view.Node(id); n != nil && n.FilePath == file && !n.Nested {
				local = append(local, symbols.CandidateOf(n))
			}
		}
		if len(local) > 0 {
			winner := symbols.Pick(local)
			if i := slices.IndexFunc(local, func(c symbols.Candidate) bool { return c.ID == winner }); i >= 0 {
				return local[i], true
			}
		}
	}
	if c, ok := rs.typeIn(r, module, name); ok {
		return c, true
	}
	c, _, ok := rs.nestedType(r, module, name)
	return c, ok
}

// namesOneType reports whether the recorded type text typ names one type
// whose members a value of typ has. A slice, an array, a map, a channel,
// a function, a tuple, a union and an intersection do not: their values
// have none of the members of a type that the text holds. The type
// arguments of a generic type do not count.
func namesOneType(typ string) bool {
	t := strings.TrimLeft(strings.TrimSpace(typ), "*&")
	for _, prefix := range []string{"[", "map[", "chan ", "chan<-", "<-chan ", "func(", "(", "readonly "} {
		if strings.HasPrefix(t, prefix) {
			return false
		}
	}
	return !strings.HasSuffix(t, "[]") && !outsideBrackets(t, "|&")
}

// outsideBrackets reports whether t holds one of chars outside each pair
// of brackets.
func outsideBrackets(t, chars string) bool {
	depth := 0
	for i, c := range t {
		switch c {
		case '<', '(', '[', '{':
			depth++
		case '>', ')', ']', '}':
			// The `>` of `=>` closes nothing.
			if c != '>' || i == 0 || t[i-1] != '=' {
				depth--
			}
		default:
			if depth <= 0 && strings.ContainsRune(chars, c) {
				return true
			}
		}
	}
	return false
}

// RecordedTypeName returns the name of the one type that the recorded
// type text typ names, or "" for a text that names no owner.
func RecordedTypeName(typ string) string {
	if typ == "" || !namesOneType(typ) {
		return ""
	}
	return baseTypeName(typ)
}

// fieldOf returns the field name of ownerID, or of the nearest supertype
// that supplies one: a struct that a Go struct embeds, or a superclass,
// whose private fields a subclass does not reach. It returns nil when
// there is none.
func (rs *resolver) fieldOf(lang, ownerID, name string) *schema.Node {
	fields := fieldsOnly(rs.view.Members(ownerID, name))
	if len(fields) == 0 {
		fields = rs.inSupertypes(ownerID, name, func(ms []symbols.Candidate) []symbols.Candidate {
			if lang != "go" {
				ms = inheritableMembers(lang, ms)
			}
			return fieldsOnly(ms)
		})
	}
	if len(fields) == 0 {
		return nil
	}
	winner := symbols.Pick(fields)
	for _, c := range fields {
		if c.ID == winner {
			return c.Node
		}
	}
	return nil
}

// fromNode is the fill that the field or variable node n gives, after the
// nodes in read: its recorded type, or the node itself for a field whose
// type is a struct with no name. A node that records no type and holds no
// field gives no value.
func (rs *resolver) fromNode(n *schema.Node, read []string) receiverFill {
	read = append(slices.Clip(read), n.Id)
	switch {
	case n.DeclaredType != "":
		return receiverFill{typ: n.DeclaredType, module: n.DeclaredTypeModule, file: n.FilePath, recorded: true, read: read, ok: true}
	case n.Kind == goextract.KindField && rs.view.HasMembers(n.Id):
		return receiverFill{ownerID: n.Id, read: read, ok: true}
	}
	return receiverFill{read: read}
}

// methodOn decides the call ref on a receiver with the value f. A type
// that f names and that the index does not hold is the name to wait on.
func (rs *resolver) methodOn(r goextract.FileResult, ref goextract.UnresolvedRef, f receiverFill, argTypes []string) callOutcome {
	ownerID, module, missing, ok := rs.fillOwner(r, ref, f)
	if !ok {
		return waitOn(module, missing)
	}
	return rs.choose(r, ref, rs.membersOf(r.Language, ownerID, ref.Name), argTypes, module)
}
