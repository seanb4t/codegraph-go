// Package storetest holds helpers for tests that compare stores or that
// prepare the metadata, the nodes or the skipped paths of one. Only tests import it.
package storetest

import (
	"bytes"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/recordio"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// ExportNormalized opens the store at storeDir, exports it, and returns
// the stream with Meta.last_sync_unix_ms set to zero in the Meta frame: the
// one field that a run stamps from the clock (INDX-02). It decodes and
// encodes the frames through recordio, the framing of the export itself.
//
// With clearGeneration, it sets Meta.coverage_generation to zero too. That
// field counts the commits of one store, not the content of the graph, so
// two stores with one graph and different histories differ in it (WR-01).
// A test that compares such stores clears it. A test that compares one
// store with itself keeps it.
func ExportNormalized(t testing.TB, storeDir string, clearGeneration bool) []byte {
	t.Helper()

	store, err := graphstore.Open(storeDir)
	if err != nil {
		t.Fatalf("graphstore.Open: %v", err)
	}
	defer store.Close()

	var buf bytes.Buffer
	if err := store.Export(&buf); err != nil {
		t.Fatalf("Export: %v", err)
	}

	frames, err := recordio.ReadAll(&buf, 0)
	if err != nil {
		t.Fatalf("read export frames: %v", err)
	}
	for i, f := range frames {
		if f.Kind != graphstore.ExportKindMeta {
			continue
		}
		var m schema.Meta
		if err := proto.Unmarshal(f.Payload, &m); err != nil {
			t.Fatalf("unmarshal meta frame: %v", err)
		}
		m.LastSyncUnixMs = 0
		if clearGeneration {
			m.CoverageGeneration = 0
		}
		normalized, err := proto.Marshal(&m)
		if err != nil {
			t.Fatalf("marshal normalized meta frame: %v", err)
		}
		frames[i].Payload = normalized
	}
	return recordio.AppendFrames(nil, frames)
}

// SetExtractorRevision writes revision into the metadata of the store at
// storeDir and changes nothing else. A test uses it to make a store that an
// older or a newer indexer wrote.
func SetExtractorRevision(t testing.TB, storeDir string, revision uint32) {
	t.Helper()
	editMeta(t, storeDir, func(m *schema.Meta) { m.ExtractorRevision = revision })
}

// SetPlatform writes platform into the metadata of the store at storeDir and
// changes nothing else. A test uses it to make a store that a binary of
// another system wrote.
func SetPlatform(t testing.TB, storeDir, platform string) {
	t.Helper()
	editMeta(t, storeDir, func(m *schema.Meta) { m.Platform = platform })
}

// ClearCoverage makes the store at storeDir say that it does not record the
// paths it skipped, as a store of an old version does.
func ClearCoverage(t testing.TB, storeDir string) {
	t.Helper()
	editMeta(t, storeDir, func(m *schema.Meta) { m.HasCoverage = false })
}

// editMeta changes the metadata of the store at storeDir with edit.
func editMeta(t testing.TB, storeDir string, edit func(*schema.Meta)) {
	t.Helper()

	store, err := graphstore.Open(storeDir)
	if err != nil {
		t.Fatalf("graphstore.Open: %v", err)
	}
	defer store.Close()

	r, err := store.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	meta, err := r.GetMeta()
	r.Close()
	if err != nil {
		t.Fatalf("GetMeta: %v", err)
	}
	changed := proto.Clone(meta).(*schema.Meta)
	edit(changed)
	put(t, store, func(w graphstore.Writer) error { return w.PutMeta(changed) })
}

// put commits one batch of writes to store.
func put(t testing.TB, store graphstore.GraphStore, write func(graphstore.Writer) error) {
	t.Helper()

	w, err := store.NewWriter()
	if err != nil {
		t.Fatalf("NewWriter: %v", err)
	}
	if err := write(w); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := w.Commit(); err != nil {
		t.Fatalf("Commit: %v", err)
	}
}

// PutNode writes node into the store at storeDir and changes nothing else.
// A test uses it to make a store that holds a node no source file declares.
func PutNode(t testing.TB, storeDir string, node *schema.Node) {
	t.Helper()

	store, err := graphstore.Open(storeDir)
	if err != nil {
		t.Fatalf("graphstore.Open: %v", err)
	}
	defer store.Close()
	put(t, store, func(w graphstore.Writer) error { return w.PutNode(node) })
}

// SetExcludedFiles makes records the only skipped paths of the store at
// storeDir and changes nothing else.
func SetExcludedFiles(t testing.TB, storeDir string, records ...*schema.ExcludedFile) {
	t.Helper()

	store, err := graphstore.Open(storeDir)
	if err != nil {
		t.Fatalf("graphstore.Open: %v", err)
	}
	defer store.Close()
	put(t, store, func(w graphstore.Writer) error {
		if err := w.DeleteAllExcludedFiles(); err != nil {
			return err
		}
		for _, r := range records {
			if err := w.PutExcludedFile(r); err != nil {
				return err
			}
		}
		return nil
	})
}
