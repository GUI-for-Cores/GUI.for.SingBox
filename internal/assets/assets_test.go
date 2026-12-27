package assets

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestMiddlewareHeadersWailsPassthroughAndOverlay(t *testing.T) {
	dataDir := t.TempDir()
	overlayDir := filepath.Join(dataDir, "rolling-release")
	if err := os.MkdirAll(overlayDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(overlayDir, "index.html"), []byte("overlay-index"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "secret.txt"), []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}

	fallback := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("fallback:" + r.URL.Path))
	})
	handler := Middleware(dataDir, true)(fallback)

	// /wails/* bypasses overlay and cache headers
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/wails/runtime", nil))
	if rec.Body.String() != "fallback:/wails/runtime" {
		t.Fatalf("wails route body = %q", rec.Body.String())
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "" {
		t.Fatalf("expected empty Cache-Control on /wails/ route, got %q", cc)
	}

	// Root serves overlay index.html with no-store
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Body.String() != "overlay-index" {
		t.Fatalf("root body = %q, want overlay-index", rec.Body.String())
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("root Cache-Control = %q, want no-store", cc)
	}

	// Traversal outside rolling-release must fall back and never read secret.txt
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/../secret.txt", nil))
	if rec.Body.String() == "secret" {
		t.Fatal("path traversal leaked file outside rolling-release")
	}
}

func TestExtractSkipsExistingFiles(t *testing.T) {
	dataDir := t.TempDir()
	src := fstest.MapFS{
		"frontend/dist/icons/a.ico": &fstest.MapFile{Data: []byte("new-icon")},
		"frontend/dist/imgs/b.png":  &fstest.MapFile{Data: []byte("new-img")},
	}

	// Pre-create icons/a.ico to ensure Extract preserves existing file
	existingPath := filepath.Join(dataDir, ".cache", "icons", "a.ico")
	if err := os.MkdirAll(filepath.Dir(existingPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(existingPath, []byte("custom-icon"), 0o644); err != nil {
		t.Fatal(err)
	}

	Extract(src, dataDir)

	gotIcon, err := os.ReadFile(existingPath)
	if err != nil || string(gotIcon) != "custom-icon" {
		t.Fatalf("existing icon = (%q, %v), want custom-icon", string(gotIcon), err)
	}
	gotImg, err := os.ReadFile(filepath.Join(dataDir, ".cache", "imgs", "b.png"))
	if err != nil || string(gotImg) != "new-img" {
		t.Fatalf("extracted img = (%q, %v), want new-img", string(gotImg), err)
	}
}
