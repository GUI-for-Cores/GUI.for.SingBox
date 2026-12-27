package files

import (
	"errors"
	"path/filepath"
	"strconv"
	"strings"
)

// Service resolves relative filenames against the executable or the active profile.
type Service struct {
	BasePath, DataDir string
	OpenFileManager   func(string, bool) error
	OpenFile          func(string) error
	OpenURL           func(string) error
}

func (p Service) AbsolutePath(path string) string {
	path = filepath.ToSlash(filepath.Clean(path))
	switch {
	case filepath.IsAbs(path):
		return path
	case path == "data":
		path = p.DataDir
	case strings.HasPrefix(path, "data/"):
		path = filepath.Join(p.DataDir, strings.TrimPrefix(path, "data/"))
	default:
		path = filepath.Join(p.BasePath, path)
	}
	return filepath.ToSlash(path)
}

func (p Service) OpenDir(path string) error {
	return p.OpenFileManager(p.AbsolutePath(path), false)
}

func (p Service) OpenURI(uri string) error {
	// Plugins and rulesets also pass absolute file paths through OpenURI.
	if filepath.IsAbs(uri) {
		return p.OpenFile(filepath.FromSlash(uri))
	}
	return p.OpenURL(uri)
}

func parseByteRange(s string, size int64) (start int64, end int64, err error) {
	if s == "" {
		return 0, size - 1, nil
	}

	s = strings.TrimSpace(s)

	// "bytes=100-200"
	s = strings.TrimPrefix(s, "bytes=")

	parts := strings.SplitN(s, "-", 2)
	if len(parts) != 2 {
		return 0, 0, errors.New("invalid range format")
	}

	startStr := strings.TrimSpace(parts[0])
	endStr := strings.TrimSpace(parts[1])

	// "-200" last 200 bytes
	if startStr == "" && endStr != "" {
		e, err2 := strconv.ParseInt(endStr, 10, 64)
		if err2 != nil || e < 0 {
			return 0, 0, errors.New("invalid range value")
		}
		if e > size {
			start = 0
		} else {
			start = size - e
		}
		end = size - 1
		return start, end, nil
	}

	// "100-" from start to EOF
	if startStr != "" && endStr == "" {
		start, err = strconv.ParseInt(startStr, 10, 64)
		if err != nil || start < 0 {
			return 0, 0, errors.New("invalid range value")
		}
		end = size - 1
		return start, end, nil
	}

	// "100-200"
	if startStr != "" && endStr != "" {
		start, err = strconv.ParseInt(startStr, 10, 64)
		if err != nil || start < 0 {
			return 0, 0, errors.New("invalid range value")
		}
		end, err = strconv.ParseInt(endStr, 10, 64)
		if err != nil || end < 0 {
			return 0, 0, errors.New("invalid range value")
		}
		if start > end {
			return 0, 0, errors.New("invalid range: start > end")
		}
		if end >= size {
			end = size - 1
		}
		if start > end {
			return 0, 0, errors.New("invalid range: start exceeds file size")
		}
		return start, end, nil
	}

	return 0, 0, errors.New("invalid range format")
}
