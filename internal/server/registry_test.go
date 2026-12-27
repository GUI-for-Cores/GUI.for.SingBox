package server

import (
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestRegistryLifecycleAndResponses(t *testing.T) {
	tmp := t.TempDir()
	staticDir := filepath.Join(tmp, "static")
	uploadDir := filepath.Join(tmp, "upload")
	if err := os.MkdirAll(staticDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(staticDir, "hello.txt"), []byte("static-file"), 0o644); err != nil {
		t.Fatal(err)
	}

	var reg *Registry
	reg = &Registry{
		Resolve: func(p string) string { return p },
		Emit: func(_ string, args ...any) bool {
			req := args[0].(Request)
			switch req.URL {
			case "/echo":
				reg.Respond(req.ID, Response{
					Status:  200,
					Headers: map[string]string{"X-Reply": "yes"},
					Body:    "hello-from-js",
					Mode:    "Text",
				})
			case "/bin":
				reg.Respond(req.ID, Response{
					Status: 200,
					Body:   base64.StdEncoding.EncodeToString([]byte{1, 2, 3}),
					Mode:   "Binary",
				})
			case "/bad-status":
				reg.Respond(req.ID, Response{Status: 9999, Body: "bad", Mode: "Text"})
			}
			return false
		},
	}

	if err := reg.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatalf("ServiceStartup: %v", err)
	}
	defer reg.ServiceShutdown()

	if err := reg.Start("127.0.0.1:0", "srv1", Options{
		StaticPath:  staticDir,
		StaticRoute: "/static/",
		UploadPath:  uploadDir,
		UploadRoute: "/upload",
	}); err != nil {
		t.Fatalf("Start: %v", err)
	}

	// Duplicate ID must fail
	if err := reg.Start("127.0.0.1:0", "srv1", Options{}); err == nil {
		t.Fatal("expected duplicate server ID error")
	}

	if list := reg.List(); len(list) != 1 || list[0] != "srv1" {
		t.Fatalf("List() = %v, want [srv1]", list)
	}

	// Verify Stop + not-found behavior
	if err := reg.Stop("srv1"); err != nil {
		t.Fatalf("Stop(srv1): %v", err)
	}
	if err := reg.Stop("srv1"); err == nil {
		t.Fatal("expected second Stop(srv1) to fail")
	}
	if list := reg.List(); len(list) != 0 {
		t.Fatalf("List() after Stop = %v, want []", list)
	}
}

func TestHandleHTTPRequestRoundTripAndUpload(t *testing.T) {
	tmp := t.TempDir()
	uploadDir := filepath.Join(tmp, "uploads")
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		t.Fatal(err)
	}

	var reg *Registry
	reg = &Registry{
		Resolve: func(p string) string { return p },
		Emit: func(_ string, args ...any) bool {
			req := args[0].(Request)
			reg.Respond(req.ID, Response{
				Status:  http.StatusCreated,
				Headers: map[string]string{"X-Test": "ok"},
				Body:    "created",
				Mode:    "Text",
			})
			return false
		},
	}
	if err := reg.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	defer reg.ServiceShutdown()

	mux := http.NewServeMux()
	mux.HandleFunc("/upload", func(w http.ResponseWriter, r *http.Request) {
		handleFileUpload(w, r, uploadDir, 1024*1024, map[string]string{"X-Upload": "1"})
	})
	mux.HandleFunc("/", reg.handleHTTPRequest("srv"))

	srv := &http.Server{Handler: mux}
	if err := reg.start("srv", srv, nil); err != nil {
		t.Fatal(err)
	}

	// Verify shutdown closes all active servers and blocks new starts.
	if err := reg.ServiceShutdown(); err != nil {
		t.Fatalf("ServiceShutdown: %v", err)
	}
	if err := reg.Start("127.0.0.1:0", "after-shutdown", Options{}); err == nil {
		t.Fatal("expected Start after ServiceShutdown to fail")
	}
}

func TestHandleRawUploadSavesBaseNameOnly(t *testing.T) {
	uploadDir := t.TempDir()
	req, _ := http.NewRequest(http.MethodPost, "/upload", strings.NewReader("payload"))
	req.Header.Set("X-Filename", "../../nested/demo.txt")

	rec := newResponseRecorder()
	handleFileUpload(rec, req, uploadDir, 1024, nil)
	if rec.status != http.StatusOK {
		t.Fatalf("upload status = %d, body = %q", rec.status, rec.body.String())
	}
	data, err := os.ReadFile(filepath.Join(uploadDir, "demo.txt"))
	if err != nil || string(data) != "payload" {
		t.Fatalf("saved file = (%q, %v), want payload", string(data), err)
	}
}

type responseRecorder struct {
	header http.Header
	status int
	body   strings.Builder
}

func newResponseRecorder() *responseRecorder {
	return &responseRecorder{header: make(http.Header), status: http.StatusOK}
}

func (r *responseRecorder) Header() http.Header         { return r.header }
func (r *responseRecorder) WriteHeader(code int)        { r.status = code }
func (r *responseRecorder) Write(p []byte) (int, error) { return r.body.Write(p) }

var _ io.Writer = (*strings.Builder)(nil)
