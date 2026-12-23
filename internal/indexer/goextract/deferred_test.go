package goextract

import (
	"fmt"
	"testing"

	"pgregory.net/rapid"
)

// deferredTree is a deferred type as a tree: a plain type, a call, a
// variable, or a member of another tree.
type deferredTree struct {
	kind        DeferredKind
	plain       string
	line, col   int32
	alias, name string
	owner       *deferredTree
}

// text writes the tree as the constructors write it.
func (d *deferredTree) text() string {
	switch d.kind {
	case DeferredCallForm:
		return fmt.Sprintf("%s%d:%d", DeferredTypePrefix, d.line, d.col)
	case DeferredVarForm:
		return DeferredVar(d.alias, d.name)
	case DeferredMemberForm:
		return DeferredMember(d.owner.text(), d.name)
	}
	return d.plain
}

// requireReadsBack fails unless typ reads back to the parts of want, at
// every level.
func requireReadsBack(t interface{ Fatalf(string, ...any) }, typ string, want *deferredTree) {
	got, ok := ReadDeferred(typ)
	if want.kind == 0 {
		if ok || IsDeferred(typ) {
			t.Fatalf("ReadDeferred(%q) = %+v, %v; want no form", typ, got, ok)
		}
		if typ != want.plain {
			t.Fatalf("the plain type reads back as %q, want %q", typ, want.plain)
		}
		return
	}
	if !ok || !IsDeferred(typ) || got.Kind != want.kind {
		t.Fatalf("ReadDeferred(%q) = %+v, %v; want the kind %d", typ, got, ok, want.kind)
	}
	switch want.kind {
	case DeferredCallForm:
		if got.Line != want.line || got.Col != want.col {
			t.Fatalf("ReadDeferred(%q) = %d:%d, want %d:%d", typ, got.Line, got.Col, want.line, want.col)
		}
	case DeferredVarForm:
		if got.Alias != want.alias || got.Name != want.name {
			t.Fatalf("ReadDeferred(%q) = the name %q of %q, want %q of %q", typ, got.Name, got.Alias, want.name, want.alias)
		}
	case DeferredMemberForm:
		if got.Name != want.name {
			t.Fatalf("ReadDeferred(%q) = the field %q, want %q", typ, got.Name, want.name)
		}
		requireReadsBack(t, got.Owner, want.owner)
	}
}

// TestDeferredForms checks that each deferred form reads back to its
// parts, that a plain type is no form, and that a form which nests the
// forms to any depth reads back to the same parts.
func TestDeferredForms(t *testing.T) {
	plain := func(typ string) *deferredTree { return &deferredTree{plain: typ} }
	cases := []struct {
		name string
		typ  string
		want *deferredTree
	}{
		{"a call", DeferredTypePrefix + "12:8", &deferredTree{kind: DeferredCallForm, line: 12, col: 8}},
		{"a variable of the module of the file", DeferredVar("", "pool"), &deferredTree{kind: DeferredVarForm, name: "pool"}},
		{"a variable of the module of an alias", DeferredVar("db", "Pool"), &deferredTree{kind: DeferredVarForm, alias: "db", name: "Pool"}},
		{"a member of a type as written", DeferredMember("*DB", "set"), &deferredTree{kind: DeferredMemberForm, name: "set", owner: plain("*DB")}},
		{"a member of a type with a space", DeferredMember("map[string]chan int", "set"), &deferredTree{kind: DeferredMemberForm, name: "set", owner: plain("map[string]chan int")}},
		{
			"a member of a member of a variable", DeferredMember(DeferredMember(DeferredVar("", "store"), "db"), "set"),
			&deferredTree{kind: DeferredMemberForm, name: "set", owner: &deferredTree{
				kind: DeferredMemberForm, name: "db", owner: &deferredTree{kind: DeferredVarForm, name: "store"},
			}},
		},
		{
			"a member of a call", DeferredMember(DeferredTypePrefix+"3:14", "set"),
			&deferredTree{kind: DeferredMemberForm, name: "set", owner: &deferredTree{kind: DeferredCallForm, line: 3, col: 14}},
		},
		{"a plain type", "*Set", plain("*Set")},
		{"a plain qualified type", "manifest.Set", plain("manifest.Set")},
		{"no type", "", plain("")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { requireReadsBack(t, c.typ, c.want) })
	}

	for _, typ := range []string{
		deferredMemberPrefix,          // no field and no owner
		deferredMemberPrefix + "set",  // no owner
		deferredMemberPrefix + " *DB", // no field
		deferredVarPrefix,             // no name
		deferredVarPrefix + "db",      // no separator
		deferredVarPrefix + "db:",     // no name after the alias
	} {
		if d, ok := ReadDeferred(typ); ok {
			t.Errorf("ReadDeferred(%q) = %+v, true; want false", typ, d)
		}
	}

	t.Run("a nested form", func(t *testing.T) {
		identifier := rapid.StringMatching(`[A-Za-z_$][A-Za-z0-9_$]{0,8}`)
		written := rapid.StringMatching(`(\*|\[\]|map\[string\])?([a-z]{1,6}\.)?[A-Z][A-Za-z0-9]{0,8}(\[int\])?`)
		var tree *rapid.Generator[*deferredTree]
		leaf := rapid.OneOf(
			rapid.Custom(func(t *rapid.T) *deferredTree { return &deferredTree{plain: written.Draw(t, "type")} }),
			rapid.Custom(func(t *rapid.T) *deferredTree {
				return &deferredTree{kind: DeferredCallForm, line: rapid.Int32Min(0).Draw(t, "line"), col: rapid.Int32Min(0).Draw(t, "col")}
			}),
			rapid.Custom(func(t *rapid.T) *deferredTree {
				return &deferredTree{kind: DeferredVarForm, alias: rapid.OneOf(rapid.Just(""), identifier).Draw(t, "alias"), name: identifier.Draw(t, "name")}
			}),
		)
		tree = rapid.Custom(func(t *rapid.T) *deferredTree {
			d := leaf.Draw(t, "leaf")
			for range rapid.IntRange(0, 6).Draw(t, "depth") {
				d = &deferredTree{kind: DeferredMemberForm, name: identifier.Draw(t, "field"), owner: d}
			}
			return d
		})
		members := 0
		rapid.Check(t, func(t *rapid.T) {
			d := tree.Draw(t, "tree")
			if d.kind == DeferredMemberForm {
				members++
			}
			requireReadsBack(t, d.text(), d)
		})
		if members == 0 {
			t.Errorf("no generated form was a member form")
		}
	})
}
