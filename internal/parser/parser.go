package parser

import (
	"errors"
	"fmt"
	"sync"
)

// MaxSourceBytes is the default file-size ceiling enforced before any bytes
// reach a backend's underlying parser. This is the mitigation for the
// pathological-input denial-of-service threat (Security Domain V5): a
// single multi-megabyte minified line handed to a tree-sitter grammar's
// external C scanner can consume unbounded time/memory. Implementations
// MUST reject input over this ceiling (or a caller-configured ceiling)
// with ErrSourceTooLarge BEFORE invoking the underlying C/WASM parser.
const MaxSourceBytes = 4 * 1024 * 1024 // 4 MiB

// ErrSourceTooLarge is returned by Parse when len(source) exceeds the
// configured ceiling. Implementations MUST return this sentinel (checked
// via errors.Is) without calling into the underlying C/WASM parser.
var ErrSourceTooLarge = errors.New("parser: source exceeds size ceiling")

// MaxTreeDepth is the largest number of levels of a tree that Parse
// returns. The extractors have many functions that call themselves one time
// for each level, and a stack of Go that is full ends the process: recover
// does not catch it. The stack ends at 1 GB and grows by doubling, so a walk
// can use 512 MB, which is 50 KB for each level. A function of an extractor
// uses less than 1 KB. The deepest file among 85,000 real ones had 968
// levels.
const MaxTreeDepth = 10_000

// ErrTreeTooDeep is returned by Parse for a source whose tree has more than
// MaxTreeDepth levels. Its text is the reason that a user reads.
var ErrTreeTooDeep = fmt.Errorf("nested more than %d,%03d levels deep", MaxTreeDepth/1000, MaxTreeDepth%1000)

// ErrTooManyIndents is returned by the Parse of a Python parser for a source
// that its scanner could end the process for. Its text is the reason that a
// user reads.
var ErrTooManyIndents = errors.New("more than 380 indentation widths")

// Tree is a backend-neutral syntax tree handle. Call sites never touch a
// backend-specific tree type directly (e.g. *tree_sitter.Tree) — every
// backend wraps its native tree behind this opaque type so storage and
// future extractors can be written against a single shape regardless of
// which Parser implementation produced the tree.
type Tree struct {
	// inner holds the backend-specific tree value. It is intentionally
	// untyped (any) here in the shared package; each backend package is
	// responsible for storing and retrieving its own concrete tree type,
	// typically by embedding/wrapping this Tree rather than reaching into
	// this field directly from outside the backend package.
	inner any

	// closeFn releases the backend-specific native tree's resources (e.g.
	// C-allocated tree-sitter memory). It is nil for trees that own no
	// native resources (e.g. test stubs).
	closeFn func()

	// closeOnce guards closeFn so a Tree double-closed sequentially or
	// concurrently invokes the backend's native release exactly once,
	// mirroring the guard CGoParser.Close() uses for the same class of
	// native double-free risk.
	closeOnce sync.Once
}

// NewTree wraps a backend-specific tree value in the shared, opaque Tree
// type. Backend packages call this after a successful parse. closeFn, if
// non-nil, is invoked exactly once by Close() to release the backend's
// native tree resources (e.g. C-allocated tree-sitter memory).
func NewTree(inner any, closeFn func()) *Tree {
	return &Tree{inner: inner, closeFn: closeFn}
}

// Inner returns the backend-specific tree value that was wrapped by
// NewTree. Callers that need to unwrap it must type-assert against the
// concrete type their own backend produced.
func (t *Tree) Inner() any {
	if t == nil {
		return nil
	}
	return t.inner
}

// Close releases any backend-native resources (e.g. C-allocated
// tree-sitter memory) held by this Tree. Safe to call on a nil Tree or a
// Tree with no associated closeFn, and safe to call more than once
// (sequentially or concurrently): closeFn is invoked at most once.
// Callers MUST call Close() exactly once when a Tree is discarded,
// including when it is superseded by a newer tree produced via
// incremental reparse — this guard exists as a backstop against that
// discipline slipping, not as license to skip it.
func (t *Tree) Close() error {
	if t == nil || t.closeFn == nil {
		return nil
	}
	t.closeOnce.Do(t.closeFn)
	return nil
}

// Parser is the narrow, backend-swappable seam between arbitrary source
// bytes and a syntax tree (D-05b). Both the CGo tree-sitter backend
// (internal/parser/cgo) and any future wazero-WASM backend implement this
// exact shape so callers (storage, extractors) never depend on a specific
// backend's types.
//
// Security contract (Security Domain V5 / threat T-01-03): implementations
// MUST reject source input larger than their configured ceiling (see
// MaxSourceBytes) by returning ErrSourceTooLarge, and MUST perform that
// check BEFORE handing the bytes to the underlying C or WASM parser. This
// bounds the pathological-input denial-of-service surface (e.g. a single
// multi-megabyte minified line) at the seam, before any backend-specific
// parsing cost is paid.
//
// Depth contract: implementations MUST return ErrTreeTooDeep, and no tree,
// for a source whose tree has more than MaxTreeDepth levels. An extractor
// can then walk each tree that it gets with a function that calls itself.
//
// Crash-isolation contract (threat T-01-01, accepted for Phase 1): a
// C-level segfault inside a tree-sitter grammar's external scanner (for
// example Python's INDENT/DEDENT scanner) runs in-process with no memory
// isolation from the Go host. This is NOT a Go panic and is NOT
// recoverable via Go's recover() — callers and implementations MUST NOT
// design any crash-isolation logic around recover() for this path. The
// CGo backend's crash-isolation behavior under adversarial input is
// measured (not eliminated) by the Plan 01-07 spike; a subprocess
// isolation boundary remains a Phase 2+ option if that risk proves
// unacceptable in practice.
//
// Resource contract: implementations allocate C or WASM-backed memory for
// parsers/trees. Callers MUST call Close() exactly once when done with a
// Parser to free those resources; Close() must be safe to call even if no
// Parse call was made. Callers MUST ALSO call Close() on every *Tree
// returned by Parse exactly once when done with it — including a
// superseded oldTree once an incremental reparse produces its
// replacement — to free the tree's own native memory, which is distinct
// from and not released by Parser.Close().
type Parser interface {
	// Parse produces a Tree from source bytes. If oldTree is non-nil,
	// implementations SHOULD perform an incremental reparse using it as a
	// starting point. Implementations MUST enforce the size ceiling
	// (returning ErrSourceTooLarge) before doing any backend-specific
	// parsing work, and the depth limit (returning ErrTreeTooDeep) before
	// they return the tree.
	Parse(source []byte, oldTree *Tree) (*Tree, error)

	// Close releases any resources (C memory, WASM instances) held by the
	// parser. Safe to call once; implementations should make repeat calls
	// a no-op rather than double-free.
	Close() error
}

// Range is one part of a source: its bytes from StartByte up to EndByte,
// and the zero-based row and column of both ends. A column counts bytes.
type Range struct {
	StartByte, EndByte uint
	StartRow, StartCol uint
	EndRow, EndCol     uint
}

// RangeParser is a Parser that can also parse one range of a source alone.
// A Parser need not implement it: a caller asks with a type assertion, and
// goes without the parse of a range when the answer is no.
type RangeParser interface {
	Parser

	// ParseRange produces a Tree from the bytes of r in source. Each node
	// has the byte offset, the row and the column that it has in the whole
	// source. The size ceiling of Parse holds for source, whatever the size
	// of r, and the depth limit of Parse holds for the tree of r. A range
	// that is not inside source gives an error. The next Parse reads its
	// whole source again.
	ParseRange(source []byte, r Range) (*Tree, error)
}
