package platform

import (
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Prefer an existing fixed runtime. Fall back to the installed WebView2
// when the portable profile contains neither a runtime nor a usable CAB.
func FixedWebViewPath(dataDir string) string {
	dir := filepath.Join(dataDir, "WebView2")
	if path := findWebViewRuntime(dir); path != "" {
		return path
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if !os.IsNotExist(err) {
			slog.Warn("Read WebView2 directory", "error", err)
		}
		return ""
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(name), ".cab") || !strings.Contains(name, "Microsoft.WebView2.FixedVersionRuntime") {
			continue
		}
		cmd := exec.Command("expand.exe", "-F:*", filepath.Join(dir, name), dir)
		SetCmdWindowHidden(cmd)
		if err := cmd.Run(); err != nil {
			slog.Warn("Extract WebView2 runtime", "error", err)
			return ""
		}
		return findWebViewRuntime(dir)
	}
	return ""
}

func findWebViewRuntime(dir string) string {
	var result string
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && strings.EqualFold(entry.Name(), "msedgewebview2.exe") {
			result = filepath.Dir(path)
			return filepath.SkipAll
		}
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		slog.Warn("Find WebView2 runtime", "error", err)
	}
	return result
}
