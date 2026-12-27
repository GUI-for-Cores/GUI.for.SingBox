package files

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func newTestService(t *testing.T) Service {
	t.Helper()
	root := t.TempDir()
	return Service{
		BasePath: filepath.ToSlash(filepath.Join(root, "base")),
		DataDir:  filepath.ToSlash(filepath.Join(root, "data")),
	}
}

func TestAbsolutePath(t *testing.T) {
	svc := newTestService(t)

	if got := svc.AbsolutePath("data"); got != svc.DataDir {
		t.Fatalf("AbsolutePath(data) = %q, want %q", got, svc.DataDir)
	}
	if got := svc.AbsolutePath("data/sub/file.yaml"); got != svc.DataDir+"/sub/file.yaml" {
		t.Fatalf("AbsolutePath(data/sub/file.yaml) = %q, want %q", got, svc.DataDir+"/sub/file.yaml")
	}
	if got := svc.AbsolutePath("core/sing-box"); got != svc.BasePath+"/core/sing-box" {
		t.Fatalf("AbsolutePath(core/sing-box) = %q, want %q", got, svc.BasePath+"/core/sing-box")
	}
	abs := filepath.ToSlash(filepath.Join(t.TempDir(), "abs.txt"))
	if got := svc.AbsolutePath(abs); got != abs {
		t.Fatalf("AbsolutePath(%q) = %q", abs, got)
	}
}

func TestParseByteRange(t *testing.T) {
	tests := []struct {
		spec    string
		size    int64
		start   int64
		end     int64
		wantErr bool
	}{
		{"", 10, 0, 9, false},
		{"bytes=2-5", 10, 2, 5, false},
		{"2-20", 10, 2, 9, false},
		{"3-", 10, 3, 9, false},
		{"-4", 10, 6, 9, false},
		{"-50", 10, 0, 9, false},
		{"5-2", 10, 0, 0, true},
		{"12-15", 10, 0, 0, true},
		{"invalid", 10, 0, 0, true},
		{"-", 10, 0, 0, true},
	}

	for _, tc := range tests {
		start, end, err := parseByteRange(tc.spec, tc.size)
		if tc.wantErr {
			if err == nil {
				t.Errorf("parseByteRange(%q, %d) expected error, got (%d, %d)", tc.spec, tc.size, start, end)
			}
			continue
		}
		if err != nil {
			t.Errorf("parseByteRange(%q, %d) unexpected error: %v", tc.spec, tc.size, err)
			continue
		}
		if start != tc.start || end != tc.end {
			t.Errorf("parseByteRange(%q, %d) = (%d, %d), want (%d, %d)", tc.spec, tc.size, start, end, tc.start, tc.end)
		}
	}
}

func TestReadWriteAndMetadata(t *testing.T) {
	svc := newTestService(t)

	if err := svc.WriteFile("data/hello.txt", "hello world", Options{Mode: Text}); err != nil {
		t.Fatalf("WriteFile text: %v", err)
	}
	exists, err := svc.FileExists("data/hello.txt")
	if err != nil || !exists {
		t.Fatalf("FileExists = (%v, %v), want (true, nil)", exists, err)
	}

	got, err := svc.ReadFile("data/hello.txt", Options{Mode: Text})
	if err != nil || got != "hello world" {
		t.Fatalf("ReadFile = (%q, %v), want (%q, nil)", got, err, "hello world")
	}

	// Range overwrite + range read
	if err := svc.WriteFile("data/hello.txt", "WAILS", Options{Mode: Text, Range: "6-10"}); err != nil {
		t.Fatalf("WriteFile range: %v", err)
	}
	sub, err := svc.ReadFile("data/hello.txt", Options{Mode: Text, Range: "6-10"})
	if err != nil || sub != "WAILS" {
		t.Fatalf("ReadFile range = (%q, %v), want (%q, nil)", sub, err, "WAILS")
	}

	// Binary write/read + SHA256
	raw := []byte{0, 1, 2, 255}
	encoded := base64.StdEncoding.EncodeToString(raw)
	if err := svc.WriteFile("data/bin.dat", encoded, Options{Mode: Binary}); err != nil {
		t.Fatalf("WriteFile binary: %v", err)
	}
	gotBin, err := svc.ReadFile("data/bin.dat", Options{Mode: Binary})
	if err != nil || gotBin != encoded {
		t.Fatalf("ReadFile binary = (%q, %v), want (%q, nil)", gotBin, err, encoded)
	}
	sum, err := svc.FileSHA256("data/bin.dat")
	wantSum := fmt.Sprintf("%x", sha256.Sum256(raw))
	if err != nil || sum != wantSum {
		t.Fatalf("FileSHA256 = (%q, %v), want (%q, nil)", sum, err, wantSum)
	}

	entries, err := svc.ReadDir("data")
	if err != nil || len(entries) != 2 {
		t.Fatalf("ReadDir = (%v, %v), want 2 entries", entries, err)
	}
}

func TestArchiveEntryPathPreventsZipSlip(t *testing.T) {
	outDir := t.TempDir()
	if _, ok := archiveEntryPath(outDir, "../escape.txt"); ok {
		t.Fatal("expected traversal path to be rejected")
	}
	if _, ok := archiveEntryPath(outDir, "a/../../escape.txt"); ok {
		t.Fatal("expected nested traversal path to be rejected")
	}
	if _, ok := archiveEntryPath(outDir, "/etc/passwd"); ok {
		t.Fatal("expected absolute path to be rejected")
	}
	if p, ok := archiveEntryPath(outDir, "dir/file.txt"); !ok || p == "" {
		t.Fatalf("expected valid path to be accepted, got (%q, %v)", p, ok)
	}
}

func TestUnzipArchives(t *testing.T) {
	svc := newTestService(t)
	if err := os.MkdirAll(svc.DataDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// ZIP with a normal entry and a zip-slip attempt
	zipPath := filepath.Join(svc.DataDir, "test.zip")
	zf, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(zf)
	w, err := zw.Create("sub/ok.txt")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write([]byte("zip-ok"))
	evil, err := zw.Create("../evil.txt")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = evil.Write([]byte("nope"))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	_ = zf.Close()

	if err := svc.UnzipZIPFile("data/test.zip", "data/zipout"); err != nil {
		t.Fatalf("UnzipZIPFile: %v", err)
	}
	if got, err := svc.ReadFile("data/zipout/sub/ok.txt", Options{Mode: Text}); err != nil || got != "zip-ok" {
		t.Fatalf("unzipped content = (%q, %v), want zip-ok", got, err)
	}
	if exists, _ := svc.FileExists("data/evil.txt"); exists {
		t.Fatal("zip-slip file should not have been extracted")
	}

	// GZ file
	gzPath := filepath.Join(svc.DataDir, "single.gz")
	gf, err := os.Create(gzPath)
	if err != nil {
		t.Fatal(err)
	}
	gw := gzip.NewWriter(gf)
	_, _ = gw.Write([]byte("gz-content"))
	_ = gw.Close()
	_ = gf.Close()

	if err := svc.UnzipGZFile("data/single.gz", "data/single.txt"); err != nil {
		t.Fatalf("UnzipGZFile: %v", err)
	}
	if got, err := svc.ReadFile("data/single.txt", Options{Mode: Text}); err != nil || got != "gz-content" {
		t.Fatalf("UnzipGZFile content = (%q, %v)", got, err)
	}

	// TAR.GZ file
	tgzPath := filepath.Join(svc.DataDir, "bundle.tar.gz")
	tf, err := os.Create(tgzPath)
	if err != nil {
		t.Fatal(err)
	}
	tgw := gzip.NewWriter(tf)
	tw := tar.NewWriter(tgw)
	body := []byte("tar-content")
	_ = tw.WriteHeader(&tar.Header{Name: "nested/a.txt", Mode: 0o644, Size: int64(len(body))})
	_, _ = tw.Write(body)
	_ = tw.Close()
	_ = tgw.Close()
	_ = tf.Close()

	if err := svc.UnzipTarGZFile("data/bundle.tar.gz", "data/tarout"); err != nil {
		t.Fatalf("UnzipTarGZFile: %v", err)
	}
	if got, err := svc.ReadFile("data/tarout/nested/a.txt", Options{Mode: Text}); err != nil || got != "tar-content" {
		t.Fatalf("UnzipTarGZFile content = (%q, %v)", got, err)
	}
}
