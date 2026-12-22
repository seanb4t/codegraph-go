package graphstore

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/schema"
)

// openStoreChildEnv names the store that a child process of
// TestParallelProcessesAllOpen opens. It is set only in those children.
const openStoreChildEnv = "CODEGRAPH_TEST_OPEN_STORE"

// TestOpenStoreChild is the body of a child process of
// TestParallelProcessesAllOpen. It does nothing in a normal test run.
//
// The child prints "ready", waits for one line on standard input, opens the
// store, reads it and closes it, as a read-only CLI query does. It prints
// "opened" only after all of that succeeded.
func TestOpenStoreChild(t *testing.T) {
	dir := os.Getenv(openStoreChildEnv)
	if dir == "" {
		return
	}
	fmt.Println("ready")
	if _, err := bufio.NewReader(os.Stdin).ReadString('\n'); err != nil {
		t.Fatalf("waiting for the start line: %v", err)
	}
	s, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	r, err := s.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	if _, err := r.GetMeta(); err != nil {
		t.Fatalf("GetMeta: %v", err)
	}
	if err := r.Close(); err != nil {
		t.Fatalf("closing the snapshot: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	fmt.Println("opened")
}

// TestParallelProcessesAllOpen checks that, when several processes open one
// store at the same moment, every one of them gets the store.
// Pebble lets one process hold a store at a time, so the others wait for it.
func TestParallelProcessesAllOpen(t *testing.T) {
	const processes = 16

	dir := t.TempDir()
	created := mustOpen(t, dir)
	w, err := created.NewWriter()
	if err != nil {
		t.Fatalf("NewWriter: %v", err)
	}
	if err := w.PutMeta(schema.NewMeta()); err != nil {
		t.Fatalf("PutMeta: %v", err)
	}
	if err := w.Commit(); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	mustClose(t, created)

	type child struct {
		cmd   *exec.Cmd
		stdin io.WriteCloser
		out   *bufio.Reader
	}
	children := make([]child, processes)
	for i := range children {
		cmd := exec.Command(os.Args[0], "-test.run=^TestOpenStoreChild$", "-test.count=1")
		cmd.Env = append(os.Environ(), openStoreChildEnv+"="+dir)
		stdin, err := cmd.StdinPipe()
		if err != nil {
			t.Fatalf("StdinPipe: %v", err)
		}
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatalf("StdoutPipe: %v", err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatalf("starting child %d: %v", i, err)
		}
		children[i] = child{cmd: cmd, stdin: stdin, out: bufio.NewReader(stdout)}
	}

	// Every child is past its start-up before any of them opens the store,
	// so the opens begin together.
	for i, c := range children {
		if line, err := c.out.ReadString('\n'); err != nil || line != "ready\n" {
			t.Fatalf("child %d printed %q, %v; want ready", i, line, err)
		}
	}
	for i, c := range children {
		if _, err := io.WriteString(c.stdin, "go\n"); err != nil {
			t.Fatalf("starting the open of child %d: %v", i, err)
		}
	}

	outputs := make([]string, processes)
	errs := make([]error, processes)
	var wg sync.WaitGroup
	for i, c := range children {
		wg.Go(func() {
			rest, _ := io.ReadAll(c.out)
			outputs[i] = string(rest)
			errs[i] = c.cmd.Wait()
		})
	}
	wg.Wait()

	for i := range children {
		if errs[i] != nil || !strings.Contains(outputs[i], "opened\n") {
			t.Errorf("child %d did not open the store: %v\n%s", i, errs[i], outputs[i])
		}
	}
}
