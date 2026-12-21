package uiserver

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"

	uiv1 "github.com/seanb4t/codegraph-go/internal/uiproto/uiv1"
	"github.com/seanb4t/codegraph-go/internal/uiproto/uiv1/uiv1connect"
)

func linkIndexOutside(t *testing.T) (dir, outside string) {
	t.Helper()
	dir = copyGofixture(t)
	outside = t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dir, ".codegraph")); err != nil {
		t.Fatal(err)
	}
	return dir, outside
}

func TestGetStatusReportsIndexOutsideRoot(t *testing.T) {
	dir, outside := linkIndexOutside(t)
	srv := startedServer(t, dir)
	client := uiv1connect.NewUIServiceClient(connect.NewClient(connecthttp.NewTransport(http.DefaultClient, srv.URL(), connecthttp.WithReadMaxBytes(0))))

	_, err := client.GetStatus(context.Background(), &uiv1.GetStatusRequest{})
	if code := connect.CodeOf(err); code != connect.CodeFailedPrecondition {
		t.Fatalf("GetStatus code = %v (err %v), want CodeFailedPrecondition", code, err)
	}
	var cerr *connect.Error
	if !errors.As(err, &cerr) || cerr.Message() != indexOutsideRootMessage {
		t.Fatalf("GetStatus message = %v, want %q", err, indexOutsideRootMessage)
	}
	if strings.Contains(err.Error(), outside) {
		t.Fatalf("GetStatus error %q puts a host path on the wire", err)
	}
}

func TestGetStatusReportsAStoreThatIsTheRepositoryRoot(t *testing.T) {
	dir := copyGofixture(t)
	if err := os.Mkdir(filepath.Join(dir, ".codegraph"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("..", filepath.Join(dir, ".codegraph", "store")); err != nil {
		t.Fatal(err)
	}
	srv := startedServer(t, dir)
	client := uiv1connect.NewUIServiceClient(connect.NewClient(connecthttp.NewTransport(http.DefaultClient, srv.URL(), connecthttp.WithReadMaxBytes(0))))

	_, err := client.GetStatus(context.Background(), &uiv1.GetStatusRequest{})
	if code := connect.CodeOf(err); code != connect.CodeFailedPrecondition {
		t.Fatalf("GetStatus code = %v (err %v), want CodeFailedPrecondition", code, err)
	}
	var cerr *connect.Error
	if !errors.As(err, &cerr) || cerr.Message() != indexRootStoreMessage {
		t.Fatalf("GetStatus message = %v, want %q", err, indexRootStoreMessage)
	}
	if strings.Contains(err.Error(), dir) {
		t.Fatalf("GetStatus error %q puts a host path on the wire", err)
	}
}

func TestComputeChangeDoesNotPublishNotInitializedForIndexOutsideRoot(t *testing.T) {
	dir, _ := linkIndexOutside(t)

	if _, event, changed := computeChange(context.Background(), dir, liveSignature{}, false); changed {
		t.Fatalf("computeChange published %+v for an index that leads outside the repository", event)
	}
}

func linkInsideStore(t *testing.T) (dir, outside string) {
	t.Helper()
	dir = copyGofixture(t)
	indexGofixture(t, dir)
	outside = filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("keep me\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, ".codegraph", "store", "OPTIONS-999999")); err != nil {
		t.Fatal(err)
	}
	return dir, outside
}

func TestGetStatusReportsSymlinkInIndex(t *testing.T) {
	dir, outside := linkInsideStore(t)
	srv := startedServer(t, dir)
	client := uiv1connect.NewUIServiceClient(connect.NewClient(connecthttp.NewTransport(http.DefaultClient, srv.URL(), connecthttp.WithReadMaxBytes(0))))

	_, err := client.GetStatus(context.Background(), &uiv1.GetStatusRequest{})
	if code := connect.CodeOf(err); code != connect.CodeFailedPrecondition {
		t.Fatalf("GetStatus code = %v (err %v), want CodeFailedPrecondition", code, err)
	}
	var cerr *connect.Error
	if !errors.As(err, &cerr) || cerr.Message() != symlinkInIndexMessage {
		t.Fatalf("GetStatus message = %v, want %q", err, symlinkInIndexMessage)
	}
	if strings.Contains(err.Error(), outside) || strings.Contains(err.Error(), dir) {
		t.Fatalf("GetStatus error %q puts a host path on the wire", err)
	}
}

func TestComputeChangeDoesNotPublishNotInitializedForSymlinkInIndex(t *testing.T) {
	dir, _ := linkInsideStore(t)

	if _, event, changed := computeChange(context.Background(), dir, liveSignature{}, false); changed {
		t.Fatalf("computeChange published %+v for an index that holds a link", event)
	}
}
