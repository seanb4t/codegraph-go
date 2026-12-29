// Package gobuild reads the build constraint of a Go file, and decides
// which build the file is in and which other files that build has. It is a
// leaf package: the resolver, the sync and the route detection use it, and
// it imports none of them.
package gobuild

import (
	"go/build/constraint"
	"go/scanner"
	"go/token"
	"math"
	"math/bits"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
)

// systems and architectures are the names that count in the name of a file
// and as a tag, from internal/syslist of the Go toolchain, which exports
// neither. The search for the build of a file tries them in this order.
var (
	systems = []string{
		"linux", "darwin", "windows", "freebsd", "openbsd", "netbsd", "dragonfly", "solaris", "illumos",
		"aix", "android", "ios", "js", "wasip1", "plan9", "hurd", "nacl", "zos",
	}
	architectures = []string{
		"amd64", "arm64", "386", "arm", "riscv64", "ppc64le", "ppc64", "s390x", "loong64",
		"mips", "mipsle", "mips64", "mips64le", "wasm", "amd64p32", "armbe", "arm64be",
		"mips64p32", "mips64p32le", "ppc", "riscv", "s390", "sparc", "sparc64",
	}
	compilers = []string{"gc", "gccgo"}

	// unixSystems are the systems that the tag unix stands for.
	unixSystems = []string{
		"aix", "android", "darwin", "dragonfly", "freebsd", "hurd", "illumos", "ios",
		"linux", "netbsd", "openbsd", "solaris",
	}

	// supported holds the architectures of each system of `go tool dist
	// list`, from Go 1.27.
	supported = map[string][]string{
		"aix":       {"ppc64"},
		"android":   {"386", "amd64", "arm", "arm64"},
		"darwin":    {"amd64", "arm64"},
		"dragonfly": {"amd64"},
		"freebsd":   {"386", "amd64", "arm", "arm64"},
		"illumos":   {"amd64"},
		"ios":       {"amd64", "arm64"},
		"js":        {"wasm"},
		"linux": {
			"386", "amd64", "arm", "arm64", "loong64", "mips", "mips64", "mips64le", "mipsle",
			"ppc64", "ppc64le", "riscv64", "s390x",
		},
		"netbsd":  {"386", "amd64", "arm", "arm64"},
		"openbsd": {"386", "amd64", "arm", "arm64", "ppc64", "riscv64"},
		"plan9":   {"386", "amd64", "arm"},
		"solaris": {"amd64"},
		"wasip1":  {"wasm"},
		"windows": {"386", "amd64", "arm64"},
	}

	// parentSystem gives the second system tag that the go command turns on
	// for a system.
	parentSystem = map[string]string{"android": "linux", "illumos": "solaris", "ios": "darwin"}
)

// maxCustomTags is the most tags that are no system, architecture or
// compiler that the search for a build switches. The search tries each set
// of them.
const maxCustomTags = 10

// maxCommonWork bounds the time of all searches of Common, whose number can
// grow with the square of the number of constraints. The unit is one byte of
// the two constraints for one candidate, and the bound is about one second
// of work. The indexer asks for the pairs in one order, so an index and a
// sync of one tree get the same answers.
const maxCommonWork = 1 << 27

// maxPlusBuildLines is above the most // +build lines that one expression
// can hold: go/build/constraint parses no expression of more than 1,000
// parts. The limit keeps the time to join the lines short.
const maxPlusBuildLines = 1000

// Constraint returns the whole build constraint of the Go file name with
// the bytes src, as one expression, or "" for a file with none. It joins
// the //go:build line, or else the // +build lines, with cgo for a file
// that imports C, and with the system and the architecture of the name. A
// part that the line already requires is not written twice.
//
// A //go:build line that does not parse, and a second one, make the file
// one without any constraint line. So do lines that together are too long
// to parse as one expression.
func Constraint(name string, src []byte, cgo bool) string {
	var fixed []constraint.Expr
	if cgo {
		fixed = append(fixed, &constraint.TagExpr{Tag: "cgo"})
	}
	for _, tag := range nameTags(name) {
		fixed = append(fixed, &constraint.TagExpr{Tag: tag})
	}
	if lines := constraintLines(src); len(lines) > 0 {
		text := join(slices.Concat(lines, fixed))
		if _, err := parse(text); err == nil {
			return text
		}
	}
	return join(fixed)
}

// parse returns the expression of the text of a constraint.
func parse(text string) (constraint.Expr, error) { return constraint.Parse("//go:build " + text) }

// join returns the text of parts joined with &&, or "" for none. It leaves
// out a tag that the parts before it already require.
func join(parts []constraint.Expr) string {
	var whole constraint.Expr
	for _, x := range parts {
		switch tag, ok := x.(*constraint.TagExpr); {
		case whole == nil:
			whole = x
		case ok && requires(whole, tag.Tag):
		default:
			whole = &constraint.AndExpr{X: whole, Y: x}
		}
	}
	if whole == nil {
		return ""
	}
	return whole.String()
}

// requires reports whether tag is one of the parts that x joins with &&.
func requires(x constraint.Expr, tag string) bool {
	switch x := x.(type) {
	case *constraint.TagExpr:
		return x.Tag == tag
	case *constraint.AndExpr:
		return requires(x.X, tag) || requires(x.Y, tag)
	}
	return false
}

// constraintLines returns the expressions of the constraint lines above the
// package clause of src: the one //go:build line, or else each // +build
// line that parses. As in the go command, the first token that is no comment
// ends the search, also in a file that does not parse, and a // +build line
// counts only in the // comments at the top of the file, with a blank line
// after it.
func constraintLines(src []byte) []constraint.Expr {
	file := token.NewFileSet().AddFile("", -1, len(src))
	var head scanner.Scanner
	head.Init(file, src, nil, scanner.ScanComments)

	var goBuild []string
	// open holds the // +build lines with no blank line after them yet.
	var plusBuild, open []constraint.Expr
	atTop, last := true, 0
	for {
		pos, tok, text := head.Scan()
		// A //line directive does not change the line of PositionFor.
		line := file.PositionFor(pos, false).Line
		if atTop && line > last+1 {
			plusBuild, open = append(plusBuild, open...), nil
		}
		last = line
		if tok != token.COMMENT {
			break
		}
		atTop = atTop && strings.HasPrefix(text, "//")
		switch {
		case constraint.IsGoBuild(text):
			goBuild = append(goBuild, text)
		case atTop && constraint.IsPlusBuild(text):
			if x, err := constraint.Parse(text); err == nil {
				open = append(open, x)
			}
		}
	}
	if len(goBuild) == 0 {
		if len(plusBuild) > maxPlusBuildLines {
			return nil
		}
		return plusBuild
	}
	x, err := constraint.Parse(goBuild[0])
	if len(goBuild) > 1 || err != nil {
		return nil
	}
	return []constraint.Expr{x}
}

// nameTags returns the system and the architecture that the name of a Go
// file requires, by the rule of the go command: the last parts after an
// underscore, without the ending _test. A name that is only a system, such
// as linux.go, requires none.
func nameTags(name string) []string {
	name, _, _ = strings.Cut(name, ".")
	_, name, ok := strings.Cut(name, "_")
	if !ok {
		return nil
	}
	parts := strings.Split(name, "_")
	if parts[len(parts)-1] == "test" {
		parts = parts[:len(parts)-1]
	}
	n := len(parts)
	switch {
	case n >= 2 && slices.Contains(systems, parts[n-2]) && slices.Contains(architectures, parts[n-1]):
		return parts[n-2:]
	case n >= 1 && (slices.Contains(systems, parts[n-1]) || slices.Contains(architectures, parts[n-1])):
		return parts[n-1:]
	}
	return nil
}

// Platform is a system and an architecture, with the names of GOOS and
// GOARCH.
type Platform struct{ OS, Arch string }

// Host returns the platform of the running binary. It does not read the
// environment, so GOOS=linux changes nothing.
func Host() Platform { return Platform{OS: runtime.GOOS, Arch: runtime.GOARCH} }

// String returns the platform as the go command writes it, such as
// darwin/arm64.
func (p Platform) String() string { return p.OS + "/" + p.Arch }

// Build is one build of a module: a platform, a compiler and a set of tags.
type Build struct {
	Platform
	Compiler string
	// Switched holds the tags whose value is not the default one, in order:
	// a custom tag that is on, and cgo or a release tag that is off.
	Switched []string
}

// Has reports whether tag is true in b.
func (b Build) Has(tag string) bool {
	switch {
	case slices.Contains(systems, tag):
		return b.OS == tag || parentSystem[b.OS] == tag
	case tag == "unix":
		return slices.Contains(unixSystems, b.OS)
	case slices.Contains(architectures, tag):
		return b.Arch == tag
	case slices.Contains(compilers, tag):
		return b.Compiler == tag
	}
	return defaultOn(tag) != slices.Contains(b.Switched, tag)
}

// defaultOn reports whether the custom tag tag is on in the default build:
// cgo and each release tag. The experiments of a Go release are off,
// because their defaults change with the toolchain.
func defaultOn(tag string) bool {
	if tag == "cgo" {
		return true
	}
	release, ok := strings.CutPrefix(tag, "go1.")
	return ok && release != "" && strings.Trim(release, "0123456789") == ""
}

// Builds answers which build a file is in, for one default platform. It
// keeps the result of each search for a build, so their number follows the
// number of distinct constraints. Several goroutines can use it at once.
type Builds struct {
	standard Build
	// platforms holds the platforms that a search tries, by whether the
	// constraint names a system and whether it names an architecture.
	platforms [2][2]platformSet
	files     sync.Map // from a constraint to its parsed
	common    sync.Map // from the two constraints of Common to its answer
	// commonWork grows with each step of the searches of Common.
	commonWork atomic.Int64
}

// platformSet holds platforms in the order of a search: the ones that Go
// supports, and the others, for a constraint that no supported one satisfies.
type platformSet struct{ supported, others []Platform }

// parsed is a constraint and the build of a file with it. A nil expr is the
// constraint of a file with none.
type parsed struct {
	expr  constraint.Expr
	build Build
	// inDefault reports whether the default build has the file.
	inDefault bool
}

// NewBuilds returns the Builds whose default build is on platform, with the
// compiler gc, cgo and each release tag.
func NewBuilds(platform Platform) *Builds {
	b := &Builds{standard: Build{Platform: platform, Compiler: "gc"}}
	for i := range b.platforms {
		for j := range b.platforms[i] {
			b.platforms[i][j] = platformsFrom(platform, i == 1, j == 1)
		}
	}
	return b
}

// platformsFrom returns the platforms for the search from standard, itself
// first. One architecture stands for all of a system when the constraint
// names none, and one system for all of an architecture. The one with fewer
// changes comes first, so it is the one that stays.
func platformsFrom(standard Platform, namesOS, namesArch bool) platformSet {
	var set platformSet
	oses, arches := map[string]bool{}, map[string]bool{}
	for _, os := range startingWith(standard.OS, systems) {
		for _, arch := range startingWith(standard.Arch, architectures) {
			p := Platform{OS: os, Arch: arch}
			switch {
			case !namesArch && oses[os], !namesOS && arches[arch], !namesOS && !namesArch && p != standard:
			case p == standard || slices.Contains(supported[os], arch):
				set.supported = append(set.supported, p)
				oses[os], arches[arch] = true, true
			default:
				set.others = append(set.others, p)
			}
		}
	}
	set.others = slices.DeleteFunc(set.others, func(p Platform) bool {
		return !namesArch && (oses[p.OS] || p.Arch != standard.Arch) || !namesOS && (arches[p.Arch] || p.OS != standard.OS)
	})
	return set
}

// Of returns the build of a file with the constraint text: the build that
// satisfies it with the fewest changes from the default one. A change is
// another system, another architecture, another compiler or one switched
// tag. The build has a system and an architecture that Go supports together,
// unless no such build satisfies text. Of the builds with the same number of
// changes, one on the default platform wins, and then the first in the order
// of the systems, the architectures and the tags. When no build satisfies
// text, and when it has more than maxCustomTags custom tags, the file has the
// default build.
func (b *Builds) Of(text string) Build { return b.parse(text).build }

func (b *Builds) parse(text string) parsed {
	if text == "" {
		return parsed{build: b.standard, inDefault: true}
	}
	if p, ok := b.files.Load(text); ok {
		return p.(parsed)
	}
	p := parsed{build: b.standard, inDefault: true}
	if x, err := parse(text); err == nil {
		p.expr, p.inDefault = x, x.Eval(b.standard.Has)
		if !p.inDefault {
			if found, ok := b.fewestChanges(x); ok {
				p.build = found
			}
		}
	}
	b.files.Store(text, p)
	return p
}

// In returns the FileBuild of a file with the constraint from.
func (b *Builds) In(from string) *FileBuild {
	return &FileBuild{builds: b, build: b.Of(from), holds: make(map[string]bool)}
}

// FileBuild answers which declarations are in the build of one file. It
// keeps each answer, so a constraint costs one evaluation for each file that
// asks. One goroutine at a time can use it.
type FileBuild struct {
	builds *Builds
	build  Build
	holds  map[string]bool // by constraint
}

// Sees reports whether a declaration in a file with the constraint decl is
// in the build of the file.
func (f *FileBuild) Sees(decl string) bool {
	if decl == "" {
		return true
	}
	holds, known := f.holds[decl]
	if !known {
		x := f.builds.parse(decl).expr
		holds = x == nil || x.Eval(f.build.Has)
		f.holds[decl] = holds
	}
	return holds
}

// Common reports whether some build has both a file with the constraint x
// and a file with the constraint y. When the default build does not have
// both, it finds none for two constraints that together have more than
// maxCustomTags custom tags, and none for a new pair after maxCommonWork. So
// one goroutine must ask for the pairs, in an order that depends only on them.
func (b *Builds) Common(x, y string) bool {
	px, py := b.parse(x), b.parse(y)
	if px.inDefault && py.inDefault {
		return true
	}
	pair := [2]string{x, y}
	if known, ok := b.common.Load(pair); ok {
		return known.(bool)
	}
	if b.commonWork.Load() > maxCommonWork {
		return false
	}
	both := px.expr
	switch {
	case both == nil:
		both = py.expr
	case py.expr != nil:
		both = &constraint.AndExpr{X: both, Y: py.expr}
	}
	work := int64(len(x) + len(y))
	b.commonWork.Add(work)
	supported, others, tags, ok := b.candidates(both)
	satisfies := func(c Build) bool {
		b.commonWork.Add(work)
		return evalSets(both, c, tags) != tagSets{}
	}
	found := ok && (slices.ContainsFunc(supported, satisfies) || slices.ContainsFunc(others, satisfies))
	b.common.Store(pair, found)
	return found
}

// candidates returns the builds without switched tags that can differ in the
// value of x, the default one first, and the custom tags of x. The first
// list has the platforms that Go supports, and the second the others. It
// returns false when x has more than maxCustomTags custom tags.
func (b *Builds) candidates(x constraint.Expr) (supported, others []Build, tags []string, ok bool) {
	namesOS, namesArch, comps := 0, 0, []string{b.standard.Compiler}
	for _, tag := range tagsOf(x) {
		switch {
		case tag == "unix" || slices.Contains(systems, tag):
			namesOS = 1
		case slices.Contains(architectures, tag):
			namesArch = 1
		case slices.Contains(compilers, tag):
			comps = startingWith(b.standard.Compiler, compilers)
		default:
			tags = append(tags, tag)
		}
	}
	if len(tags) > maxCustomTags {
		return nil, nil, nil, false
	}
	on := func(platforms []Platform) []Build {
		out := make([]Build, 0, len(platforms)*len(comps))
		for _, p := range platforms {
			for _, compiler := range comps {
				out = append(out, Build{Platform: p, Compiler: compiler})
			}
		}
		return out
	}
	set := b.platforms[namesOS][namesArch]
	return on(set.supported), on(set.others), tags, true
}

// fewestChanges returns the build of Of for x, and false when the search
// finds none.
func (b *Builds) fewestChanges(x constraint.Expr) (Build, bool) {
	supported, others, tags, ok := b.candidates(x)
	if !ok {
		return Build{}, false
	}
	if best, ok := b.fewestOf(x, supported, tags); ok {
		return best, true
	}
	return b.fewestOf(x, others, tags)
}

// fewestOf returns the build with the fewest changes that satisfies x, of
// candidates and each set of switched tags, and false for none.
func (b *Builds) fewestOf(x constraint.Expr, candidates []Build, tags []string) (Build, bool) {
	var best Build
	lowest := math.MaxInt
	for _, candidate := range candidates {
		satisfying := evalSets(x, candidate, tags)
		for set := range uint(1) << len(tags) {
			cost := b.cost(candidate, bits.OnesCount(set))
			if cost >= lowest || satisfying[set/64]>>(set%64)&1 == 0 {
				continue
			}
			best, lowest = candidate, cost
			for i, tag := range tags {
				if set>>i&1 == 1 {
					best.Switched = append(best.Switched, tag)
				}
			}
		}
	}
	return best, lowest < math.MaxInt
}

// tagSets has one bit for each set of at most maxCustomTags switched tags.
// Bit i of the number of a set says whether the set switches tag i.
type tagSets [(1 << maxCustomTags) / 64]uint64

// evalSets returns the sets of switched tags with which candidate satisfies
// x. It evaluates x once for all of them, so the longest constraint that
// go/build/constraint parses costs milliseconds. An index of a repository
// that nobody trusts needs that bound.
func evalSets(x constraint.Expr, candidate Build, tags []string) tagSets {
	var out tagSets
	switch x := x.(type) {
	case *constraint.TagExpr:
		tag, custom := slices.BinarySearch(tags, x.Tag)
		on := candidate.Has(x.Tag)
		for i := range out {
			if custom {
				out[i] = switchedIn(tag, i)
			}
			if on {
				out[i] = ^out[i]
			}
		}
	case *constraint.NotExpr:
		out = evalSets(x.X, candidate, tags)
		for i := range out {
			out[i] = ^out[i]
		}
	case *constraint.AndExpr:
		left, right := evalSets(x.X, candidate, tags), evalSets(x.Y, candidate, tags)
		for i := range out {
			out[i] = left[i] & right[i]
		}
	case *constraint.OrExpr:
		left, right := evalSets(x.X, candidate, tags), evalSets(x.Y, candidate, tags)
		for i := range out {
			out[i] = left[i] | right[i]
		}
	}
	return out
}

// switchedIn returns word i of the tagSets that switch the tag number tag.
func switchedIn(tag, i int) uint64 {
	// The numbers of the 64 sets of a word differ in their low 6 bits.
	low := [6]uint64{
		0xAAAAAAAAAAAAAAAA, 0xCCCCCCCCCCCCCCCC, 0xF0F0F0F0F0F0F0F0,
		0xFF00FF00FF00FF00, 0xFFFF0000FFFF0000, 0xFFFFFFFF00000000,
	}
	switch {
	case tag < len(low):
		return low[tag]
	case i>>(tag-len(low))&1 == 1:
		return math.MaxUint64
	}
	return 0
}

// cost orders the candidates of fewestChanges: by the number of changes,
// and for one number a build on the default platform first.
func (b *Builds) cost(candidate Build, switched int) int {
	changes, moved := switched, 0
	if candidate.OS != b.standard.OS {
		changes, moved = changes+1, 1
	}
	if candidate.Arch != b.standard.Arch {
		changes, moved = changes+1, 1
	}
	if candidate.Compiler != b.standard.Compiler {
		changes++
	}
	return 2*changes + moved
}

// startingWith returns list with first at its start.
func startingWith(first string, list []string) []string {
	out := []string{first}
	for _, s := range list {
		if s != first {
			out = append(out, s)
		}
	}
	return out
}

// tagsOf returns the tags of x, sorted, each one once.
func tagsOf(x constraint.Expr) []string {
	var tags []string
	var walk func(constraint.Expr)
	walk = func(x constraint.Expr) {
		switch x := x.(type) {
		case *constraint.TagExpr:
			tags = append(tags, x.Tag)
		case *constraint.NotExpr:
			walk(x.X)
		case *constraint.AndExpr:
			walk(x.X)
			walk(x.Y)
		case *constraint.OrExpr:
			walk(x.X)
			walk(x.Y)
		}
	}
	walk(x)
	slices.Sort(tags)
	return slices.Compact(tags)
}
