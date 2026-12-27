// Command indexrev keeps the record of the indexer revision,
// internal/schema/extractor_revision_gen.go. It hashes the tokens of the
// non-test Go sources of the indexer and the versions of the tree-sitter
// modules of go.mod. A hash that differs from the recorded one
// raises the recorded revision.
//
// Without -check it writes the record when the record does not pass the
// check. With -check it writes nothing and fails on a stale record. -base
// names the record of the base branch: the revision never goes below it,
// and goes above it when the hash differs from it.
//
// Exit codes: 0 = the record is current or was written, 1 = a stale record
// with -check, or an error.
package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"go/scanner"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/mod/modfile"
)

const (
	recordPath = "internal/schema/extractor_revision_gen.go"
	taskHint   = "run `task indexer:revision` and commit " + recordPath
)

// sourceDirs are the directories of the indexer: its own, and the package
// that reads the manifests that it takes module paths from. Each must have
// a source file.
var sourceDirs = []string{"internal/indexer", "internal/tomlline"}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("indexrev", flag.ContinueOnError)
	flags.SetOutput(stderr)
	check := flags.Bool("check", false, "write nothing, and fail when the record is stale")
	root := flags.String("root", ".", "the repository root")
	basePath := flags.String("base", "", "the record of the base branch, as a file")
	if err := flags.Parse(args); err != nil {
		return 1
	}
	if flags.NArg() > 0 {
		fmt.Fprintf(stderr, "indexrev: unexpected argument %q\n", flags.Arg(0))
		return 1
	}
	if err := sync(*root, *basePath, *check, stdout); err != nil {
		fmt.Fprintln(stderr, "indexrev:", err)
		return 1
	}
	return 0
}

// sync compares the record under root with the current inputs. With check
// it returns an error for a record that does not pass. Without check it
// writes the record that passes.
func sync(root, basePath string, check bool, stdout io.Writer) error {
	in, err := hashInputs(root)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "indexrev: hashed %d source files and %d modules\n", in.files, in.modules)
	if in.emptyDir != "" {
		return fmt.Errorf("found no source file under %s", in.emptyDir)
	}
	if in.modules == 0 {
		return errors.New("found no tree-sitter module in go.mod")
	}

	path := filepath.Join(root, filepath.FromSlash(recordPath))
	committed, hasCommitted, err := readRecord(path)
	if err != nil {
		return err
	}
	var base record
	hasBase := basePath != ""
	if hasBase {
		var found bool
		if base, found, err = readRecord(basePath); err != nil {
			return err
		}
		if !found {
			return fmt.Errorf("the base record %s does not exist", basePath)
		}
	}

	reason := stale(in.hash, committed, hasCommitted, base, hasBase)
	if reason == "" {
		fmt.Fprintf(stdout, "indexrev: %s is current (revision %d)\n", recordPath, committed.revision)
		return nil
	}
	if check {
		return fmt.Errorf("%s is stale: %s: %s", recordPath, reason, taskHint)
	}
	next := record{revision: max(committed.revision, base.revision) + 1, hash: in.hash}
	if err := os.WriteFile(path, next.source(), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "indexrev: wrote %s with revision %d\n", recordPath, next.revision)
	return nil
}

// stale returns why the committed record does not pass, for the hash or
// against the base record, or "" for a record that passes.
func stale(hash string, committed record, hasCommitted bool, base record, hasBase bool) string {
	switch {
	case !hasCommitted:
		return "it does not exist"
	case committed.hash != hash:
		return "the indexer sources or the tree-sitter module versions changed"
	case hasBase && committed.revision < base.revision:
		return fmt.Sprintf("its revision %d is below the revision %d of the base branch", committed.revision, base.revision)
	case hasBase && base.hash != hash && committed.revision <= base.revision:
		return fmt.Sprintf("its hash differs from the base branch and its revision %d is not above the revision %d there", committed.revision, base.revision)
	}
	return ""
}

// inputs is the hash of the sources and the modules, with their counts.
type inputs struct {
	hash           string
	files, modules int
	// emptyDir is a directory of sourceDirs with no source file, or "".
	emptyDir string
}

// hashInputs hashes the tokens of each non-test Go file under
// sourceDirs
// that is not under a testdata directory, with its slash path, and the
// path and version of each tree-sitter module that go.mod requires. A
// position is no part of the hash.
func hashInputs(root string) (inputs, error) {
	var in inputs
	h := sha256.New()
	part := func(s string) {
		var n [8]byte
		binary.BigEndian.PutUint64(n[:], uint64(len(s)))
		h.Write(n[:])
		h.Write([]byte(s))
	}

	var paths []string
	for _, sources := range sourceDirs {
		found := len(paths)
		err := filepath.WalkDir(filepath.Join(root, filepath.FromSlash(sources)), func(p string, d fs.DirEntry, err error) error {
			switch {
			case err != nil:
				return err
			case d.IsDir() && d.Name() == "testdata":
				return filepath.SkipDir
			case d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go"):
				return nil
			}
			rel, err := filepath.Rel(root, p)
			if err != nil {
				return err
			}
			paths = append(paths, filepath.ToSlash(rel))
			return nil
		})
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return in, err
		}
		if len(paths) == found {
			in.emptyDir = sources
		}
	}
	slices.Sort(paths)
	for _, rel := range paths {
		src, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return in, err
		}
		part(rel)
		if err := hashTokens(rel, src, part); err != nil {
			return in, err
		}
	}
	in.files = len(paths)

	modPath := filepath.Join(root, "go.mod")
	modSrc, err := os.ReadFile(modPath)
	if err != nil {
		return in, err
	}
	mod, err := modfile.Parse(modPath, modSrc, nil)
	if err != nil {
		return in, err
	}
	var modules []string
	for _, r := range mod.Require {
		if strings.Contains(r.Mod.Path, "tree-sitter") {
			modules = append(modules, r.Mod.Path+"\x00"+r.Mod.Version)
		}
	}
	slices.Sort(modules)
	for _, m := range modules {
		part(m)
	}
	in.modules = len(modules)

	in.hash = hex.EncodeToString(h.Sum(nil))
	return in, nil
}

// hashTokens gives part the kind and the literal of each token of src. A
// comment counts only when it starts with "//go:". A semicolon gives its
// kind only, so a written one and one that the scanner adds at a line end
// are equal.
func hashTokens(name string, src []byte, part func(string)) error {
	fset := token.NewFileSet()
	file := fset.AddFile(name, -1, len(src))
	var errs scanner.ErrorList
	var s scanner.Scanner
	s.Init(file, src, func(pos token.Position, msg string) { errs.Add(pos, msg) }, scanner.ScanComments)
	for {
		_, tok, lit := s.Scan()
		switch tok {
		case token.EOF:
			return errs.Err()
		case token.COMMENT:
			if !strings.HasPrefix(lit, "//go:") {
				continue
			}
		case token.SEMICOLON:
			lit = ""
		}
		part(tok.String())
		part(lit)
	}
}

// record is the content of the generated file.
type record struct {
	revision uint32
	hash     string
}

var (
	revisionLine = regexp.MustCompile(`(?m)^const ExtractorRevision uint32 = ([0-9]+)$`)
	hashLine     = regexp.MustCompile(`(?m)^const ExtractorSourcesHash = "([0-9a-f]{64})"$`)
)

// readRecord reads the record at path. A missing file is no record. A file
// that does not hold each constant exactly one time is an error.
func readRecord(path string) (record, bool, error) {
	src, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return record{}, false, nil
	}
	if err != nil {
		return record{}, false, err
	}
	revisions := revisionLine.FindAllSubmatch(src, -1)
	hashes := hashLine.FindAllSubmatch(src, -1)
	if len(revisions) != 1 || len(hashes) != 1 {
		return record{}, false, fmt.Errorf("%s does not hold one ExtractorRevision and one ExtractorSourcesHash: for a merge conflict, take the side of main, then %s", path, taskHint)
	}
	revision, err := strconv.ParseUint(string(revisions[0][1]), 10, 32)
	if err != nil {
		return record{}, false, fmt.Errorf("%s: %w", path, err)
	}
	return record{revision: uint32(revision), hash: string(hashes[0][1])}, true, nil
}

func (r record) source() []byte {
	return fmt.Appendf(nil, `// Code generated by tools/indexrev. DO NOT EDIT.
// Regenerate with `+"`task indexer:revision`"+`.

package schema

// ExtractorRevision is the revision of the indexer of this binary. A store
// records the revision of the indexer that wrote it.
const ExtractorRevision uint32 = %d

// ExtractorSourcesHash is the hash of the indexer sources and of the
// tree-sitter module versions that ExtractorRevision stands for.
const ExtractorSourcesHash = "%s"
`, r.revision, r.hash)
}
