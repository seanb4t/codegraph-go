package extract

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/seanb4t/codegraph-go/internal/indexer/mainstream/rustextract"
	"github.com/seanb4t/codegraph-go/internal/tomlline"
)

// rustProjectDescriptor gives the module key of each Rust file from the
// Cargo.toml files above it. It is present for every root, because a
// package can start in any directory. It reads each manifest one time and
// it is not safe for concurrent use: the file loop of discovery is its
// only caller.
type rustProjectDescriptor struct {
	root string
	// packages maps a directory, relative to root, to the package that its
	// Cargo.toml declares, or to nil for none.
	packages map[string]*rustPackage
}

func newRustDescriptor(root string) *rustProjectDescriptor {
	return &rustProjectDescriptor{root: root, packages: make(map[string]*rustPackage)}
}

// ModulePath returns the package name of the root manifest, or "".
func (d *rustProjectDescriptor) ModulePath() string {
	if p := d.packageAt("."); p != nil {
		return p.name
	}
	return ""
}

// packageAt returns the package that the manifest in dir declares, or nil.
// A missing manifest declares none, and so does the manifest of a
// workspace with no package of its own. A manifest that no read opens
// declares a package with no name, so that its files do not fall to a
// package above it.
func (d *rustProjectDescriptor) packageAt(dir string) *rustPackage {
	p, ok := d.packages[dir]
	if !ok {
		data, err := os.ReadFile(filepath.Join(d.root, filepath.FromSlash(dir), "Cargo.toml"))
		switch {
		case err == nil:
			p = newRustPackage(scanRustManifest(string(data)))
		case !errors.Is(err, fs.ErrNotExist):
			p = &rustPackage{}
		}
		d.packages[dir] = p
	}
	return p
}

// moduleKey returns the module key of the Rust file relPath: the crate of
// the file and then its module path, with "::" between the names. The
// package of the file is the nearest one above it. A file in no package,
// or in no source directory of its package, keeps its path as its key.
func (d *rustProjectDescriptor) moduleKey(relPath string) string {
	for dir := path.Dir(relPath); ; dir = path.Dir(dir) {
		if p := d.packageAt(dir); p != nil {
			if key, ok := p.moduleKey(strings.TrimPrefix(relPath, dir+"/")); ok {
				return key
			}
			return relPath
		}
		if dir == "." || dir == "/" {
			return relPath
		}
	}
}

// rustManifest is what the scan reads from one Cargo.toml. A field with no
// value is "".
type rustManifest struct {
	// hasPackage reports a package table, also one whose name the scan
	// does not read.
	hasPackage                    bool
	packageName, libName, libPath string
	// targetPaths are the paths of the [[bin]], [[test]], [[bench]] and
	// [[example]] sections, as written.
	targetPaths []string
}

// scanRustManifest reads the names and the target paths of a Cargo.toml
// line by line. It is no TOML parser: it reads a value that is one string
// on the line of its key, in a section or behind a dotted key. It does
// not read an inline table, such as `lib = { path = "x.rs" }`. It returns
// for any text.
func scanRustManifest(text string) rustManifest {
	var m rustManifest
	var state tomlline.State
	section := ""
	for _, line := range tomlline.Split(text) {
		if !state.Neutral() {
			state.Scan(line.Text)
			continue
		}
		state.Scan(line.Text)
		if tomlline.IsHeader(line.Text) {
			section = tomlline.HeaderPath(line.Text) + "."
			m.hasPackage = m.hasPackage || section == "package."
			continue
		}
		key, raw, ok := tomlline.KeyValue(line.Text)
		if !ok {
			continue
		}
		if name := section + key; name == "package" || strings.HasPrefix(name, "package.") {
			m.hasPackage = true
		}
		value, ok := tomlline.String(raw)
		if !ok {
			continue
		}
		switch section + key {
		case "package.name":
			m.packageName = value
		case "lib.name":
			m.libName = value
		case "lib.path":
			m.libPath = value
		case "bin.path", "test.path", "bench.path", "example.path":
			m.targetPaths = append(m.targetPaths, value)
		}
	}
	return m
}

// rustPackage is one Cargo package: its name, and where the root files and
// the modules of its crates are. Each path is relative to the package. The
// zero value is a package whose name is not known: each file in it keeps
// its path as its key.
type rustPackage struct {
	name string
	// crates maps each source directory to its crate key. The key of the
	// library is its name, and each target in its directory shares it, such
	// as src/main.rs. The key of any other crate is that name, then "/" and
	// the directory, which no path in Rust source can name, as no other
	// crate can import a binary, a test, a bench or an example.
	crates map[string]string
	// roots are the root files that the manifest declares, and those of the
	// default library and binary. A root file that Cargo finds in one of
	// rustextract.TargetDirs is not here: it has the key of a module.
	roots map[string]bool
}

// newRustPackage returns the package that m declares, or nil when m has no
// package table. The package has no name when the scan reads none, as in a
// template with `name = "{{project-name}}"`.
func newRustPackage(m rustManifest) *rustPackage {
	switch {
	case !m.hasPackage:
		return nil
	case !isRustPackageName(m.packageName):
		return &rustPackage{}
	}
	lib := strings.ReplaceAll(m.packageName, "-", "_")
	if isRustPackageName(m.libName) {
		lib = m.libName
	}
	p := &rustPackage{name: m.packageName, crates: make(map[string]string), roots: make(map[string]bool)}
	libPath, ok := rustTargetPath(m.libPath)
	if !ok {
		libPath = "src/lib.rs"
	}
	p.crates[path.Dir(libPath)] = lib
	p.crates["src"] = lib
	p.roots[libPath] = true
	p.roots["src/main.rs"] = true

	// A directory of the library keeps the key of the library.
	add := func(dir string) {
		if _, ok := p.crates[dir]; !ok {
			p.crates[dir] = lib + "/" + dir
		}
	}
	for _, written := range m.targetPaths {
		if target, ok := rustTargetPath(written); ok {
			add(path.Dir(target))
			p.roots[target] = true
		}
	}
	for _, dir := range rustextract.TargetDirs {
		add(dir)
	}
	return p
}

// isRustPackageName reports whether name has only the characters that
// Cargo allows in the name of a package or a library. So no crate key
// holds the "::" of a module path.
func isRustPackageName(name string) bool {
	return name != "" && !strings.ContainsFunc(name, func(r rune) bool {
		return r != '-' && r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

// rustTargetPath cleans the path of a target section. It returns false for
// a path that names no file of the package, and for a path with the "::"
// of a module path.
func rustTargetPath(written string) (string, bool) {
	if written == "" || strings.Contains(written, "::") {
		return "", false
	}
	p := path.Clean(written)
	if p == "." || p == ".." || path.IsAbs(p) || strings.HasPrefix(p, "../") {
		return "", false
	}
	return p, true
}

// moduleKey returns the module key of file, a path relative to the
// package. The file belongs to the longest source directory that holds
// it. It returns false for a file in none, such as build.rs.
func (p *rustPackage) moduleKey(file string) (string, bool) {
	dir := path.Dir(file)
	for {
		if _, ok := p.crates[dir]; ok {
			break
		}
		if dir == "." {
			return "", false
		}
		dir = path.Dir(dir)
	}
	crate := p.crates[dir]
	if p.roots[file] {
		return crate, true
	}
	module := strings.TrimSuffix(strings.TrimPrefix(file, dir+"/"), ".rs")
	if module == "mod" {
		return crate, true
	}
	module = strings.TrimSuffix(module, "/mod")
	return crate + "::" + strings.ReplaceAll(module, "/", "::"), true
}
