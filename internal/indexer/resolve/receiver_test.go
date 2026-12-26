package resolve

import (
	"maps"
	"slices"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/indexer/symbols"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// fillWorld builds the declarations that a receiver fill reads: types,
// their fields and methods, the variables of a module and the supertype
// edges. A node id is its kind, its file and its qualified name.
type fillWorld struct {
	b     *symbols.Builder
	edges []*schema.Edge
	nodes map[string]*schema.Node
}

func newFillWorld() *fillWorld {
	return &fillWorld{b: symbols.NewBuilder(), nodes: map[string]*schema.Node{}}
}

// add records n as a node of file in module, and as a name of the module
// when bare is set.
func (w *fillWorld) add(module, file, lang string, n *schema.Node, bare bool) string {
	n.Id = n.Kind + ":" + file + ":" + n.QualifiedName
	n.FilePath, n.Language = file, lang
	w.nodes[n.Id] = n
	w.b.AddNode(n)
	w.b.SetModule(file, module)
	if bare {
		w.b.Add(module, n)
	}
	return n.Id
}

func (w *fillWorld) typ(module, file, lang, name string) string {
	return w.add(module, file, lang, &schema.Node{Kind: goextract.KindStruct, Name: name, QualifiedName: name}, true)
}

// member adds a member of the node owner, in the file of owner.
func (w *fillWorld) member(owner string, n *schema.Node) string {
	o := w.nodes[owner]
	n.QualifiedName = o.QualifiedName + "." + n.Name
	id := w.add("", o.FilePath, o.Language, n, false)
	w.b.AddMember(owner, n)
	w.edges = append(w.edges, &schema.Edge{Source: owner, Target: id, Kind: goextract.RefKindContains})
	return id
}

// field adds a field of owner that records typ in typModule.
func (w *fillWorld) field(owner, name, typ, typModule string) string {
	return w.member(owner, &schema.Node{Kind: goextract.KindField, Name: name, DeclaredType: typ, DeclaredTypeModule: typModule})
}

func (w *fillWorld) method(owner, name string) string {
	return w.member(owner, &schema.Node{Kind: goextract.KindMethod, Name: name})
}

func (w *fillWorld) variable(module, file, lang, name, typ, typModule string) string {
	return w.add(module, file, lang, &schema.Node{
		Kind: goextract.KindVariable, Name: name, QualifiedName: name, DeclaredType: typ, DeclaredTypeModule: typModule,
	}, true)
}

func (w *fillWorld) extends(sub, super string) {
	w.edges = append(w.edges, &schema.Edge{Source: sub, Target: super, Kind: goextract.EdgeKindExtends})
}

func (w *fillWorld) resolver() *resolver {
	view := w.b.Freeze()
	return newResolver(view, symbols.NewHierarchy(view, w.edges))
}

// TestFillReceiver checks what the fill of a receiver gives: the type,
// the module where the type resolves, the nodes it read, and the name it
// waits on when it stops. Where a case names a method, it also checks the
// target of a call of that method on the receiver.
func TestFillReceiver(t *testing.T) {
	member, variable := goextract.DeferredMember, goextract.DeferredVar

	w := newFillWorld()
	// Go, module m.
	set := w.typ("m", "set.go", "go", "Set")
	setInc := w.method(set, "Inc")
	w.typ("m", "set.go", "go", "Other")
	db := w.typ("m", "db.go", "go", "DB")
	dbSet := w.field(db, "set", "*Set", "m")
	dbMu := w.field(db, "mu", "", "")
	dbMuVersions := w.member(dbMu, &schema.Node{Kind: goextract.KindField, Name: "versions", DeclaredType: "*Set", DeclaredTypeModule: "m"})
	dbGhost := w.field(db, "ghost", "*Phantom", "m/other")
	dbList := w.field(db, "list", "[]*Set", "m")
	dbByName := w.field(db, "byName", "map[string]*Set", "m")
	base := w.typ("m", "base.go", "go", "Base")
	baseShared := w.field(base, "shared", "*Set", "m")
	w.extends(db, base)
	a := w.typ("m", "chain.go", "go", "A")
	bType := w.typ("m", "chain.go", "go", "B")
	c := w.typ("m", "chain.go", "go", "C")
	aB := w.field(a, "b", "B", "m")
	bC := w.field(bType, "c", "*C", "m")
	cD := w.field(c, "d", "*Set", "m")
	counter := w.variable("m", "a.go", "go", "counter", "*Set", "m")
	twiceLinux := w.variable("m", "twice_linux.go", "go", "twice", "*Set", "m")
	twiceDarwin := w.variable("m", "twice_darwin.go", "go", "twice", "*Other", "m")
	thing := w.typ("m", "thing.go", "go", "Thing")
	w.variable("m", "thing_var.go", "go", "Thing", "*Set", "m")
	untyped := w.variable("m", "a.go", "go", "pool", "", "")
	// Go, module m/store, m/manifest, m/db and m/tool.
	storeSet := w.typ("m/store", "store/store.go", "go", "Set")
	storeInc := w.method(storeSet, "Inc")
	storeDefault := w.variable("m/store", "store/store.go", "go", "Default", "*Set", "m/store")
	manifestSet := w.typ("m/manifest", "manifest/set.go", "go", "Set")
	manifestInc := w.method(manifestSet, "Inc")
	pkgDB := w.typ("m/db", "db/db.go", "go", "DB")
	pkgVersions := w.field(pkgDB, "Versions", "*manifest.Set", "m/manifest")
	pkgMu := w.field(pkgDB, "mu", "sync.Mutex", "sync")
	toolMutex := w.typ("m/tool", "tool/mutex.go", "go", "Mutex")
	w.method(toolMutex, "Lock")
	// TypeScript, modules src/holder, src/vars and src/use.
	tsCounter := w.typ("src/holder", "src/holder.ts", "typescript", "Counter")
	tsBump := w.method(tsCounter, "bump")
	tsHolder := w.typ("src/holder", "src/holder.ts", "typescript", "Holder")
	tsTyped := w.field(tsHolder, "typed", "Counter", "src/holder")
	tsLoose := w.field(tsHolder, "loose", "", "")
	tsMaybe := w.field(tsHolder, "maybe", "Counter | null", "src/holder")
	tsVar := w.variable("src/vars", "src/vars.ts", "typescript", "typed", "Counter", "src/holder")
	// Java, package p.
	jCounter := w.typ("p", "p/Counter.java", "java", "Counter")
	jBump := w.method(jCounter, "bump")
	jBase := w.typ("p", "p/Base.java", "java", "Base")
	jBaseCounter := w.member(jBase, &schema.Node{Kind: goextract.KindField, Name: "counter", Visibility: "protected", DeclaredType: "Counter", DeclaredTypeModule: "p"})
	w.member(jBase, &schema.Node{Kind: goextract.KindField, Name: "secret", Visibility: "private", DeclaredType: "Counter", DeclaredTypeModule: "p"})
	jHolder := w.typ("p", "p/Holder.java", "java", "Holder")
	jRun := w.method(jHolder, "run")
	w.extends(jHolder, jBase)
	// add sets the module of the file of a member to "" after its type
	// set it, so each file gets its module again.
	for file, module := range map[string]string{
		"set.go": "m", "db.go": "m", "base.go": "m", "chain.go": "m", "a.go": "m", "thing.go": "m",
		"store/store.go": "m/store", "manifest/set.go": "m/manifest", "db/db.go": "m/db", "tool/mutex.go": "m/tool",
		"src/holder.ts": "src/holder", "src/vars.ts": "src/vars",
		"p/Counter.java": "p", "p/Base.java": "p", "p/Holder.java": "p",
	} {
		w.b.SetModule(file, module)
	}
	rs := w.resolver()

	goFile := goextract.FileResult{RelPath: "use.go", ImportPath: "m", Language: "go", Imports: map[string]string{"store": "m/store"}}
	toolFile := goextract.FileResult{RelPath: "tool/use.go", ImportPath: "m/tool", Language: "go", Imports: map[string]string{"db": "m/db"}}
	tsFile := goextract.FileResult{RelPath: "src/use.ts", ImportPath: "src/use", Language: "typescript", Imports: map[string]string{"Holder": "src/holder", "t": "src/vars"}}
	javaFile := goextract.FileResult{RelPath: "p/Use.java", ImportPath: "p", Language: "java"}

	// The choice of a read of the name that two files declare.
	twiceRead, ok := rs.resolveRef(goFile, goextract.UnresolvedRef{Name: "twice"}, false)
	if !ok || (twiceRead != twiceLinux && twiceRead != twiceDarwin) {
		t.Fatalf("a read of twice resolves to %q, %v; want one of its two variables", twiceRead, ok)
	}
	twiceType := w.nodes[twiceRead].DeclaredType

	type want struct {
		ok           bool
		typ, module  string
		owner        string
		read         []string
		waitModule   string
		waitName     string
		method       string
		target       string
		methodModule string
		methodWait   string
	}
	cases := []struct {
		name string
		file goextract.FileResult
		from string
		form string
		want want
	}{
		{"a field of a type in another file", goFile, "", member("*DB", "set"),
			want{ok: true, typ: "*Set", module: "m", read: []string{dbSet}, method: "Inc", target: setInc}},
		{"a chain of three fields", goFile, "", member(member(member("*A", "b"), "c"), "d"),
			want{ok: true, typ: "*Set", module: "m", read: []string{aB, bC, cD}, method: "Inc", target: setInc}},
		{"a field node with contained fields as the next owner", goFile, "", member(member("*DB", "mu"), "versions"),
			want{ok: true, typ: "*Set", module: "m", read: []string{dbMu, dbMuVersions}, method: "Inc", target: setInc}},
		{"a field whose type is a struct with no name", goFile, "", member("*DB", "mu"),
			want{ok: true, owner: dbMu, read: []string{dbMu}}},
		{"a field with no type and no contained field", tsFile, "", member(variable("Holder", "Holder"), "loose"),
			want{read: []string{tsLoose}}},
		{"a promoted Go field", goFile, "", member("*DB", "shared"),
			want{ok: true, typ: "*Set", module: "m", read: []string{baseShared}, method: "Inc", target: setInc}},
		{"the name of an embedded Go struct as a step", goFile, "", member(member("*DB", "Base"), "shared"),
			want{ok: true, typ: "*Set", module: "m", read: []string{base, baseShared}, method: "Inc", target: setInc}},
		{"the name of an embedded Go struct alone", goFile, "", member("*DB", "Base"),
			want{ok: true, owner: base, read: []string{base}}},
		{"a superclass field in Java", javaFile, "", member("Holder", "counter"),
			want{ok: true, typ: "Counter", module: "p", read: []string{jBaseCounter}, method: "bump", target: jBump}},
		{"a bare Java name that a superclass declares", javaFile, jRun, variable("", "counter"),
			want{ok: true, typ: "Counter", module: "p", read: []string{jBaseCounter}, method: "bump", target: jBump}},
		{"a private superclass field", javaFile, "", member("Holder", "secret"),
			want{waitModule: "p", waitName: "secret"}},
		{"a variable with one candidate", goFile, "", variable("", "counter"),
			want{ok: true, typ: "*Set", module: "m", read: []string{counter}, method: "Inc", target: setInc}},
		{"a variable with two candidates", goFile, "", variable("", "twice"),
			want{ok: true, typ: twiceType, module: "m", read: []string{twiceRead}}},
		{"a variable that records no type", goFile, "", variable("", "pool"),
			want{read: []string{untyped}}},
		{"a variable of the module of an alias", goFile, "", variable("store", "Default"),
			want{ok: true, typ: "*Set", module: "m/store", read: []string{storeDefault}, method: "Inc", target: storeInc}},
		{"a variable that the file imports by name", tsFile, "", variable("t", "typed"),
			want{ok: true, typ: "Counter", module: "src/holder", read: []string{tsVar}, method: "bump", target: tsBump}},
		{"a name that is a type and a variable", goFile, "", variable("", "Thing"),
			want{ok: true, owner: thing}},
		{"a static field through the name of its class", tsFile, "", member(variable("Holder", "Holder"), "typed"),
			want{ok: true, typ: "Counter", module: "src/holder", read: []string{tsTyped}, method: "bump", target: tsBump}},
		{"a field type with a recorded module that the calling file does not import", toolFile, "", member("*db.DB", "Versions"),
			want{ok: true, typ: "*manifest.Set", module: "m/manifest", read: []string{pkgVersions}, method: "Inc", target: manifestInc}},
		{"a recorded type whose name is also a type of the calling module", toolFile, "", member("*db.DB", "mu"),
			want{ok: true, typ: "sync.Mutex", module: "sync", read: []string{pkgMu}, method: "Lock", methodModule: "sync", methodWait: "Mutex"}},
		{"a field whose type is a slice", goFile, "", member("*DB", "list"),
			want{ok: true, typ: "[]*Set", module: "m", read: []string{dbList}, method: "Inc"}},
		{"a field of a field whose type is a map", goFile, "", member(member("*DB", "byName"), "x"),
			want{read: []string{dbByName}}},
		{"a field whose type is a union", tsFile, "", member(variable("Holder", "Holder"), "maybe"),
			want{ok: true, typ: "Counter | null", module: "src/holder", read: []string{tsMaybe}, method: "bump"}},
		{"a recorded type with no such method", goFile, "", member("*DB", "set"),
			want{ok: true, typ: "*Set", module: "m", read: []string{dbSet}, method: "Missing", methodModule: "m", methodWait: "Missing"}},

		// The wait names of a fill that stops.
		{"a missing variable", goFile, "", variable("", "nope"),
			want{waitModule: "m", waitName: "nope"}},
		{"a missing variable of the module of an alias", goFile, "", variable("store", "Nope"),
			want{waitModule: "m/store", waitName: "Nope"}},
		{"a missing owner type that the calling file writes", goFile, "", member("*Ghost", "set"),
			want{waitModule: "m", waitName: "Ghost"}},
		{"a missing owner type of another module", toolFile, "", member("*db.Ghost", "set"),
			want{waitModule: "m/db", waitName: "Ghost"}},
		{"a missing type that a field records", goFile, "", member(member("*DB", "ghost"), "x"),
			want{read: []string{dbGhost}, waitModule: "m/other", waitName: "Phantom"}},
		{"a missing field", goFile, "", member("*DB", "missing"),
			want{waitModule: "m", waitName: "missing"}},
		{"a missing field of a type of another module", toolFile, "", member("*db.DB", "missing"),
			want{waitModule: "m/db", waitName: "missing"}},
		{"a missing field after a field", goFile, "", member(member("*DB", "set"), "missing"),
			want{read: []string{dbSet}, waitModule: "m", waitName: "missing"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ref := goextract.UnresolvedRef{FromID: c.from, Name: c.want.method, Kind: goextract.RefKindCalls, ReceiverType: c.form, ReceiverPath: c.form}
			f := rs.fillReceiver(c.file, ref, c.form)
			if f.ok != c.want.ok || f.typ != c.want.typ || f.module != c.want.module || f.ownerID != c.want.owner {
				t.Errorf("the fill gives ok %v, the type %q in the module %q and the owner %q; want %v, %q in %q and %q",
					f.ok, f.typ, f.module, f.ownerID, c.want.ok, c.want.typ, c.want.module, c.want.owner)
			}
			if !slices.Equal(f.read, c.want.read) {
				t.Errorf("the fill read %v, want %v", f.read, c.want.read)
			}
			if f.waitModule != c.want.waitModule || f.waitName != c.want.waitName {
				t.Errorf("the fill waits on %q in %q, want %q in %q", f.waitName, f.waitModule, c.want.waitName, c.want.waitModule)
			}
			if w := f.wait(); (w != nil) != (c.want.waitName != "") {
				t.Errorf("the fill gives the wait %v, want one only for a wait name", w)
			}
			if c.want.method == "" {
				return
			}
			out := rs.resolveCall(c.file, ref, true)
			if out.target != c.want.target || out.waitModule != c.want.methodModule || out.waitName != c.want.methodWait {
				t.Errorf("the call of %s resolves to %q and waits on %q in %q; want %q, and %q in %q",
					c.want.method, out.target, out.waitName, out.waitModule, c.want.target, c.want.methodWait, c.want.methodModule)
			}
			if !slices.Equal(out.reads, c.want.read) {
				t.Errorf("the call reads %v, want %v", out.reads, c.want.read)
			}
			if !out.filled || out.receiverType != c.want.typ {
				t.Errorf("the call records the receiver type %q (filled %v), want %q", out.receiverType, out.filled, c.want.typ)
			}
		})
	}

	t.Run("a bare receiver that names a variable", func(t *testing.T) {
		// Pass 1 writes the name as a candidate type, and the path as a
		// variable form.
		ref := goextract.UnresolvedRef{Name: "Inc", Kind: goextract.RefKindCalls, ReceiverType: "counter", ReceiverPath: variable("", "counter")}
		out := rs.resolveCall(goFile, ref, true)
		if out.target != setInc || !slices.Equal(out.reads, []string{counter}) {
			t.Errorf("the call resolves to %q and reads %v, want %q and the variable", out.target, out.reads, setInc)
		}
	})
	t.Run("a bare receiver that names a type", func(t *testing.T) {
		ref := goextract.UnresolvedRef{Name: "Missing", Kind: goextract.RefKindCalls, ReceiverType: "Thing", ReceiverPath: variable("", "Thing")}
		out := rs.resolveCall(goFile, ref, true)
		if out.target != "" || len(out.reads) != 0 || out.waitName != "Missing" || out.waitModule != "m" {
			t.Errorf("the call resolves to %q, reads %v and waits on %q in %q; want no target, no read and a wait on Missing in m",
				out.target, out.reads, out.waitName, out.waitModule)
		}
	})
	t.Run("a bare receiver that names nothing", func(t *testing.T) {
		ref := goextract.UnresolvedRef{Name: "Inc", Kind: goextract.RefKindCalls, ReceiverType: "nope", ReceiverPath: variable("", "nope")}
		out := rs.resolveCall(goFile, ref, true)
		if out.target != "" || out.waitName != "Inc" || out.waitModule != "m" {
			t.Errorf("the call resolves to %q and waits on %q in %q, want the wait of the method name in m", out.target, out.waitName, out.waitModule)
		}
		if out.pathWait == nil || out.pathWait.ModuleKey != "m" || out.pathWait.Name != "nope" {
			t.Errorf("the receiver path waits on %v, want nope in m", out.pathWait)
		}
	})
	t.Run("a path beside a type that pass 1 knows", func(t *testing.T) {
		ref := goextract.UnresolvedRef{Name: "Inc", Kind: goextract.RefKindCalls, ReceiverType: "*Set", ReceiverPath: member("*DB", "set")}
		out := rs.resolveCall(goFile, ref, true)
		if out.target != setInc || !slices.Equal(out.reads, []string{dbSet}) || out.filled {
			t.Errorf("the call resolves to %q, reads %v and is filled %v; want %q, the field and a type from pass 1", out.target, out.reads, out.filled, setInc)
		}
	})
	t.Run("a member of the return type of a call", func(t *testing.T) {
		form := member(goextract.DeferredTypePrefix+"3:9", "set")
		ref := goextract.UnresolvedRef{Name: "Inc", Kind: goextract.RefKindCalls, ReceiverType: form, ReceiverPath: form}
		if out := rs.resolveCall(goFile, ref, false); !out.deferred {
			t.Fatalf("the call is not deferred before the call it depends on resolves: %+v", out)
		}
		rs.recordTarget(goFile.RelPath, goextract.UnresolvedRef{EndLine: 3, EndCol: 9}, db)
		out := rs.resolveCall(goFile, ref, true)
		if out.target != setInc || !slices.Equal(out.reads, []string{dbSet}) {
			t.Errorf("the call resolves to %q and reads %v, want %q and the field", out.target, out.reads, setInc)
		}
	})
}

// pathFixture is one tree of hand-built extraction results for
// TestReceiverPathEdges: types.go declares DB with the fields set and mu,
// mu with the field versions, Set with the method Inc and the variable
// counter, and use.go declares one calling function for each case.
type pathFixture struct {
	results []goextract.FileResult
	ids     map[string]string
}

func newPathFixture(calls map[string][]goextract.UnresolvedRef) pathFixture {
	fx := pathFixture{ids: map[string]string{}}
	node := func(file, kind, qualified string, n *schema.Node) goextract.ExtractedNode {
		n.Id, n.Kind, n.QualifiedName, n.FilePath, n.Language = kind+":"+file+":"+qualified, kind, qualified, file, "go"
		if n.Name == "" {
			n.Name = qualified
		}
		fx.ids[qualified] = n.Id
		return goextract.ExtractedNode{Node: n}
	}
	types := goextract.FileResult{RelPath: "types.go", ImportPath: "example.com/p", Language: "go"}
	types.Nodes = []goextract.ExtractedNode{
		node("types.go", goextract.KindStruct, "Set", &schema.Node{}),
		node("types.go", goextract.KindMethod, "Set.Inc", &schema.Node{Name: "Inc"}),
		node("types.go", goextract.KindStruct, "DB", &schema.Node{}),
		node("types.go", goextract.KindField, "DB.set", &schema.Node{Name: "set", DeclaredType: "*Set", DeclaredTypeModule: "example.com/p"}),
		node("types.go", goextract.KindField, "DB.mu", &schema.Node{Name: "mu"}),
		node("types.go", goextract.KindField, "DB.mu.versions", &schema.Node{Name: "versions", DeclaredType: "*Set", DeclaredTypeModule: "example.com/p"}),
		node("types.go", goextract.KindVariable, "counter", &schema.Node{DeclaredType: "*Set", DeclaredTypeModule: "example.com/p"}),
	}
	for _, pair := range [][2]string{{"Set", "Set.Inc"}, {"DB", "DB.set"}, {"DB", "DB.mu"}, {"DB.mu", "DB.mu.versions"}} {
		types.IntraEdges = append(types.IntraEdges, goextract.IntraEdge{Edge: &schema.Edge{
			Source: fx.ids[pair[0]], Target: fx.ids[pair[1]], Kind: goextract.RefKindContains, Provenance: "ast",
		}})
	}
	use := goextract.FileResult{RelPath: "use.go", ImportPath: "example.com/p", Language: "go"}
	line := int32(1)
	for _, caller := range slices.Sorted(maps.Keys(calls)) {
		use.Nodes = append(use.Nodes, node("use.go", goextract.KindFunction, caller, &schema.Node{}))
		for _, ref := range calls[caller] {
			line++
			ref.FromID, ref.Line, ref.EndLine, ref.EndCol = fx.ids[caller], line, line, 40
			use.Unresolved = append(use.Unresolved, ref)
		}
	}
	fx.results = []goextract.FileResult{types, use}
	return fx
}

// TestReceiverPathEdges checks the references edges that the receiver
// path of a call gives: one edge with the role read from the caller to
// each field and variable of the receiver.
func TestReceiverPathEdges(t *testing.T) {
	member, variable := goextract.DeferredMember, goextract.DeferredVar
	call := func(method, receiverType, path string) goextract.UnresolvedRef {
		return goextract.UnresolvedRef{Name: method, Kind: goextract.RefKindCalls, ReceiverType: receiverType, ReceiverPath: path}
	}
	set := member("*DB", "set")
	versions := member(member("*DB", "mu"), "versions")
	fx := newPathFixture(map[string][]goextract.UnresolvedRef{
		"oneField":  {call("Inc", set, set)},
		"chain":     {call("Inc", versions, versions)},
		"variable":  {call("Inc", "counter", variable("", "counter"))},
		"knownType": {call("Inc", "*Set", set)},
		"noMethod":  {call("Missing", set, set)},
		"noField":   {call("Inc", member("*DB", "missing"), member("*DB", "missing"))},
		"twoCalls":  {call("Inc", set, set), call("Inc", set, set)},
		"readsWrite": {
			{Name: "set", Kind: goextract.RefKindReferences, ReceiverType: "*DB", Member: true, Access: goextract.AccessWrite},
			call("Inc", set, set),
		},
	})
	_, _, edges, files, _ := resolveRefs(fx.results, "example.com/p")

	cases := []struct {
		caller string
		// reads maps each node that the caller reads to the role of the
		// edge, and calls is the target of its call edge, or "".
		reads map[string]string
		calls string
	}{
		{"oneField", map[string]string{"DB.set": goextract.AccessRead}, "Set.Inc"},
		{"chain", map[string]string{"DB.mu": goextract.AccessRead, "DB.mu.versions": goextract.AccessRead}, "Set.Inc"},
		{"variable", map[string]string{"counter": goextract.AccessRead}, "Set.Inc"},
		{"knownType", map[string]string{"DB.set": goextract.AccessRead}, "Set.Inc"},
		{"noMethod", map[string]string{"DB.set": goextract.AccessRead}, ""},
		{"noField", map[string]string{}, ""},
		{"twoCalls", map[string]string{"DB.set": goextract.AccessRead}, "Set.Inc"},
		{"readsWrite", map[string]string{"DB.set": goextract.AccessReadWrite}, "Set.Inc"},
	}
	names := make(map[string]string, len(fx.ids))
	for name, id := range fx.ids {
		names[id] = name
	}
	for _, c := range cases {
		t.Run(c.caller, func(t *testing.T) {
			reads := map[string]string{}
			calls := ""
			for _, e := range edges {
				if e.Source != fx.ids[c.caller] {
					continue
				}
				switch e.Kind {
				case goextract.RefKindReferences:
					if _, twice := reads[names[e.Target]]; twice {
						t.Errorf("two references edges go from %s to %s", c.caller, names[e.Target])
					}
					reads[names[e.Target]] = e.Metadata[goextract.MetaAccess]
				case goextract.RefKindCalls:
					calls = names[e.Target]
					if goextract.IsDeferred(e.ReceiverType) {
						t.Errorf("the call edge of %s holds the deferred receiver type %q", c.caller, e.ReceiverType)
					}
				}
			}
			if !maps.Equal(reads, c.reads) {
				t.Errorf("%s has the references edges %v, want %v", c.caller, reads, c.reads)
			}
			if calls != c.calls {
				t.Errorf("%s calls %q, want %q", c.caller, calls, c.calls)
			}
		})
	}

	t.Run("the file waits on the missing field", func(t *testing.T) {
		for _, f := range files {
			if f.Path != "use.go" {
				continue
			}
			if got := unresolvedNameStrings(f); !slices.Contains(got, "example.com/p missing") {
				t.Errorf("use.go waits on %v, want the field name missing in example.com/p among them", got)
			}
			return
		}
		t.Fatal("the graph holds no file record of use.go")
	})
}
