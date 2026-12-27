package assets

import (
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Middleware keeps the native runtime and IPC routes outside the release overlay.
func Middleware(dataDir string, rolling bool) func(http.Handler) http.Handler {
	dir := filepath.Join(dataDir, "rolling-release")
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			name := strings.TrimPrefix(r.URL.Path, "/")
			if strings.HasPrefix(name, "wails/") {
				next.ServeHTTP(w, r)
				return
			}
			if name == "" || name == "index.html" {
				name = "index.html"
				w.Header().Set("Cache-Control", "no-store")
			} else {
				w.Header().Set("Cache-Control", "max-age=31536000, immutable")
			}
			if rolling && serveReleaseFile(w, r, dir, name) {
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func serveReleaseFile(w http.ResponseWriter, r *http.Request, dir, name string) bool {
	path, err := filepath.Localize(name)
	if err != nil {
		return false
	}
	file, err := os.OpenInRoot(dir, path)
	if err != nil {
		return false
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	http.ServeContent(w, r, info.Name(), info.ModTime(), file)
	return true
}

func Extract(source fs.FS, dataDir string) {
	for _, name := range []string{"icons", "imgs"} {
		src := "frontend/dist/" + name
		dst := filepath.Join(dataDir, ".cache", name)
		files, err := fs.ReadDir(source, src)
		if err != nil {
			slog.Warn("Read embedded assets", "directory", name, "error", err)
			continue
		}
		if err := os.MkdirAll(dst, 0755); err != nil {
			slog.Warn("Create asset directory", "path", dst, "error", err)
			continue
		}
		for _, entry := range files {
			if entry.IsDir() {
				continue
			}
			path := filepath.Join(dst, entry.Name())
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				continue
			}
			data, err := fs.ReadFile(source, src+"/"+entry.Name())
			if err == nil {
				err = os.WriteFile(path, data, 0644)
			}
			if err != nil {
				slog.Warn("Extract asset", "path", path, "error", err)
			}
		}
	}
}
