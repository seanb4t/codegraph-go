package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/seanb4t/codegraph-go/internal/graphstore/storetest"
	"github.com/seanb4t/codegraph-go/internal/indexer"
	"github.com/seanb4t/codegraph-go/internal/mcp"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// newerStoreRefusal is the start of the error of a sync that refuses a
// store from a newer indexer.
const newerStoreRefusal = "a newer codegraph wrote this index"

// newerStoreFixture indexes the Go fixture and then records a revision in
// its store that is one above the revision of this binary. In the fixture,
// Alpha calls helper.
func newerStoreFixture(t *testing.T) (dir, storeDir string, newer uint32) {
	t.Helper()
	dir = setupIndexedFixture(t)
	storeDir = filepath.Join(dir, codegraphDirName, storeDirName)
	newer = schema.ExtractorRevision + 1
	storetest.SetExtractorRevision(t, storeDir, newer)
	return dir, storeDir, newer
}

// requireNewerStoreText fails the test unless text names both revisions
// and both ways out: an upgrade and "codegraph index".
func requireNewerStoreText(t *testing.T, text string, newer uint32) {
	t.Helper()
	for _, want := range []string{
		newerStoreRefusal,
		fmt.Sprintf("index revision %d", newer),
		fmt.Sprintf("this codegraph has %d", schema.ExtractorRevision),
		"upgrade codegraph",
		`"codegraph index"`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("%q does not contain %q", text, want)
		}
	}
}

// addCallerOfHelper writes a new file to the fixture whose function Fresh
// calls helper.
func addCallerOfHelper(t *testing.T, dir string) {
	t.Helper()
	src := "package pkga\n\nfunc Fresh() int {\n\treturn helper()\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "pkga", "fresh.go"), []byte(src), 0o644); err != nil {
		t.Fatalf("write fresh.go: %v", err)
	}
}

func TestSyncCommandRefusesANewerStore(t *testing.T) {
	dir, storeDir, newer := newerStoreFixture(t)
	addCallerOfHelper(t, dir)
	before := storetest.ExportNormalized(t, storeDir, false)

	out, _, err := execCmd("sync", dir)

	if !errors.Is(err, indexer.ErrStoreNewer) {
		t.Fatalf("sync returned %v, want indexer.ErrStoreNewer", err)
	}
	requireNewerStoreText(t, err.Error(), newer)
	if out != "" {
		t.Errorf("sync printed %q on stdout, want nothing", out)
	}
	if after := storetest.ExportNormalized(t, storeDir, false); !bytes.Equal(before, after) {
		t.Error("the refused sync changed the store")
	}
}

func TestCallersReadsANewerStore(t *testing.T) {
	dir, _, _ := newerStoreFixture(t)

	out, _, err := execCmd("callers", "helper", "-p", dir, "--json")
	if err != nil {
		t.Fatalf("callers: %v", err)
	}
	var result struct {
		Callers []struct {
			Name string `json:"name"`
		} `json:"callers"`
	}
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		t.Fatalf("callers --json: %v\noutput: %s", err, out)
	}
	if len(result.Callers) != 1 || result.Callers[0].Name != "Alpha" {
		t.Fatalf("callers(helper) = %+v, want Alpha alone", result.Callers)
	}
}

func TestServeReconcileSkipsANewerStore(t *testing.T) {
	dir, storeDir, newer := newerStoreFixture(t)
	addCallerOfHelper(t, dir)
	before := storetest.ExportNormalized(t, storeDir, false)

	var stderr bytes.Buffer
	if err := serveReconcile(dir, &stderr); err != nil {
		t.Fatalf("serveReconcile: %v (stderr %q)", err, stderr.String())
	}

	out := stderr.String()
	if strings.Count(out, "\n") != 1 || !strings.HasPrefix(out, "codegraph serve: startup reconcile skipped — ") {
		t.Fatalf("stderr = %q, want one line that says that the startup reconcile was skipped", out)
	}
	requireNewerStoreText(t, out, newer)
	if after := storetest.ExportNormalized(t, storeDir, false); !bytes.Equal(before, after) {
		t.Error("the skipped reconcile changed the store")
	}
}

// TestServeReconcileRebuildsAnOlderStore covers a server that starts on a
// store from an older indexer. The store holds a node that no source file
// declares, and no file changed, so an incremental sync keeps that node.
// The startup sync rebuilds the store.
func TestServeReconcileRebuildsAnOlderStore(t *testing.T) {
	dir := setupIndexedFixture(t)
	storeDir := filepath.Join(dir, codegraphDirName, storeDirName)
	fresh := storetest.ExportNormalized(t, storeDir, true)

	storetest.PutNode(t, storeDir, &schema.Node{Id: "function:Stale:pkga/pkga.go", Kind: "function", Name: "Stale", FilePath: "pkga/pkga.go"})
	storetest.SetExtractorRevision(t, storeDir, schema.ExtractorRevision-1)
	if older := storetest.ExportNormalized(t, storeDir, true); bytes.Equal(older, fresh) {
		t.Fatal("the store of the older indexer equals the store of a fresh index")
	}

	var stderr bytes.Buffer
	if err := serveReconcile(dir, &stderr); err != nil {
		t.Fatalf("serveReconcile: %v (stderr %q)", err, stderr.String())
	}

	if rebuilt := storetest.ExportNormalized(t, storeDir, true); !bytes.Equal(rebuilt, fresh) {
		t.Error("after the startup sync, the store differs from the store of a fresh index")
	}
}

// callTool calls one tool of a server on dir and returns the text of the
// answer.
func callTool(t *testing.T, dir, name string, args map[string]any) string {
	t.Helper()
	companions, _ := mcp.ResolveCompanions("", false)
	server := mcp.BuildServer(true, companions, dir, dir)

	serverTransport, clientTransport := sdk.NewInMemoryTransports()
	ctx := t.Context()
	go func() { _ = server.Run(ctx, serverTransport) }()
	client := sdk.NewClient(&sdk.Implementation{Name: "codegraph-cli-test", Version: "0.0.0"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer session.Close()

	result, err := session.CallTool(ctx, &sdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if result.IsError || len(result.Content) == 0 {
		t.Fatalf("%s returned an error or no content: %+v", name, result)
	}
	text, ok := result.Content[0].(*sdk.TextContent)
	if !ok {
		t.Fatalf("%s returned content that is not text: %+v", name, result.Content[0])
	}
	return text.Text
}

// TestServeAnswersFromANewerStoreAfterItsWatcherStops starts the watcher of
// the server on a store from a newer indexer. The first sync refuses the
// store, so the watcher stops, releases the lock and says so on stderr. The
// server still answers from the store as it is, also after an edit.
func TestServeAnswersFromANewerStoreAfterItsWatcherStops(t *testing.T) {
	t.Setenv("CODEGRAPH_DEBOUNCE_MS", "20")
	dir, storeDir, newer := newerStoreFixture(t)
	before := storetest.ExportNormalized(t, storeDir, false)

	stderr := newSyncWriter()
	cancel, done := serveWatchStart(dir, true, nil, false, true, indexer.Options{Quiet: true}, stderr, nil)
	t.Cleanup(func() {
		cancel()
		<-done
	})
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatalf("the watcher still runs 30s after its start on a newer store; stderr:\n%s", stderr.String())
	}

	if _, err := os.Lstat(filepath.Join(dir, codegraphDirName, "daemon.lock")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Lstat(daemon.lock) = %v, want the lock released", err)
	}
	out := stderr.String()
	if strings.Count(out, "\n") != 1 || !strings.HasPrefix(out, "codegraph serve: watcher stopped, and auto-sync stays off until this server restarts — ") {
		t.Errorf("stderr = %q, want one line that says that auto-sync stays off until the server restarts", out)
	}
	requireNewerStoreText(t, out, newer)

	addCallerOfHelper(t, dir)
	answer := callTool(t, dir, "codegraph_callers", map[string]any{"symbol": "helper"})
	if !strings.Contains(answer, "Alpha") || strings.Contains(answer, "Fresh") {
		t.Errorf("codegraph_callers = %q, want the caller Alpha that the store holds, and not Fresh", answer)
	}
	if after := storetest.ExportNormalized(t, storeDir, false); !bytes.Equal(before, after) {
		t.Error("the refused sync changed the store")
	}
}

func TestDaemonStartFailsOnANewerStore(t *testing.T) {
	t.Setenv("CODEGRAPH_DEBOUNCE_MS", "20")
	t.Setenv("CODEGRAPH_FORCE_WATCH", "1")
	dir, _, newer := newerStoreFixture(t)

	root := newRootCmd()
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	root.SetArgs([]string{"daemon", "start", "--quiet", "-p", dir})
	ctx, cancel := context.WithCancel(t.Context())
	ended := make(chan error, 1)
	go func() { ended <- root.ExecuteContext(ctx) }()

	var err error
	select {
	case err = <-ended:
		cancel()
	case <-time.After(30 * time.Second):
		cancel()
		t.Fatalf("daemon start still ran 30s after its start on a newer store, and returned %v after a cancel", <-ended)
	}
	if !errors.Is(err, indexer.ErrStoreNewer) {
		t.Fatalf("daemon start = %v, want indexer.ErrStoreNewer", err)
	}
	requireNewerStoreText(t, err.Error(), newer)
}
