package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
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

// awaitRefusedSyncs waits until the standard logger holds n lines of a sync
// that the watcher's daemon ran and that refused the store.
func awaitRefusedSyncs(t *testing.T, logged *syncWriter, n int) {
	t.Helper()
	timeout := time.After(30 * time.Second)
	for {
		if strings.Count(logged.String(), "daemon: sync: "+newerStoreRefusal) >= n {
			return
		}
		select {
		case <-logged.wrote:
		case <-timeout:
			t.Fatalf("the daemon logged fewer than %d refused syncs within 30s; log:\n%s", n, logged.String())
		}
	}
}

// callersOfHelper asks the codegraph_callers tool of a server on dir for the
// callers of helper, and returns the text of the answer.
func callersOfHelper(t *testing.T, dir string) string {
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

	result, err := session.CallTool(ctx, &sdk.CallToolParams{
		Name:      "codegraph_callers",
		Arguments: map[string]any{"symbol": "helper"},
	})
	if err != nil {
		t.Fatalf("codegraph_callers: %v", err)
	}
	if result.IsError || len(result.Content) == 0 {
		t.Fatalf("codegraph_callers returned an error or no content: %+v", result)
	}
	text, ok := result.Content[0].(*sdk.TextContent)
	if !ok {
		t.Fatalf("codegraph_callers returned content that is not text: %+v", result.Content[0])
	}
	return text.Text
}

// TestServeAnswersFromANewerStoreAfterAnEdit starts the watcher of the
// server on a store from a newer indexer. The sync that follows a file
// change refuses the store. The server then still answers from the store as
// it is, and the watcher still runs.
func TestServeAnswersFromANewerStoreAfterAnEdit(t *testing.T) {
	t.Setenv("CODEGRAPH_DEBOUNCE_MS", "20")
	dir, storeDir, _ := newerStoreFixture(t)
	before := storetest.ExportNormalized(t, storeDir, false)

	logged := newSyncWriter()
	previous := log.Writer()
	log.SetOutput(logged)
	t.Cleanup(func() { log.SetOutput(previous) })

	stderr := newSyncWriter()
	cancel, done := serveWatchStart(dir, true, nil, false, true, indexer.Options{Quiet: true}, stderr, nil)
	stopped := false
	stop := func() {
		if stopped {
			return
		}
		stopped = true
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("the watcher goroutine did not end within 5s of cancel()")
		}
	}
	t.Cleanup(stop)
	awaitDaemonLock(t, dir, stderr)

	// The first refusal is the catch-up sync of the watcher start. The
	// second one follows the file change.
	awaitRefusedSyncs(t, logged, 1)
	addCallerOfHelper(t, dir)
	awaitRefusedSyncs(t, logged, 2)

	answer := callersOfHelper(t, dir)
	if !strings.Contains(answer, "Alpha") || strings.Contains(answer, "Fresh") {
		t.Errorf("codegraph_callers = %q, want the caller Alpha that the store holds, and not Fresh", answer)
	}

	select {
	case <-done:
		t.Fatalf("the watcher stopped after a refused sync; stderr:\n%s", stderr.String())
	default:
	}
	awaitDaemonLock(t, dir, stderr)

	stop()
	if after := storetest.ExportNormalized(t, storeDir, false); !bytes.Equal(before, after) {
		t.Error("the refused syncs changed the store")
	}
}
