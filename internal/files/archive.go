package files

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

func (p Service) UnzipZIPFile(path string, output string) error {
	fullPath := p.AbsolutePath(path)
	outputPath := p.AbsolutePath(output)

	archive, err := zip.OpenReader(fullPath)
	if err != nil {
		return err
	}
	defer archive.Close()

	for _, f := range archive.File {
		filePath, ok := archiveEntryPath(outputPath, f.Name)
		if !ok {
			continue
		}

		if f.FileInfo().IsDir() {
			os.MkdirAll(filePath, os.ModePerm)
			continue
		}

		if err := os.MkdirAll(filepath.Dir(filePath), os.ModePerm); err != nil {
			slog.Warn("Create zip entry directory", "path", filePath, "error", err)
			continue
		}

		fileInArchive, err := f.Open()
		if err != nil {
			slog.Warn("Open zip entry", "name", f.Name, "error", err)
			continue
		}

		dstFile, err := os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			slog.Warn("Create extracted zip file", "path", filePath, "error", err)
			fileInArchive.Close()
			continue
		}

		if _, err := io.Copy(dstFile, fileInArchive); err != nil {
			slog.Warn("Extract zip entry", "path", filePath, "error", err)
			fileInArchive.Close()
			dstFile.Close()
			continue
		}

		fileInArchive.Close()
		if err := dstFile.Close(); err != nil {
			slog.Warn("Close extracted zip file", "path", filePath, "error", err)
			continue
		}
	}

	return nil
}

func (p Service) UnzipTarGZFile(path string, output string) error {
	fullPath := p.AbsolutePath(path)
	outputPath := p.AbsolutePath(output)

	gzipFile, err := os.Open(fullPath)
	if err != nil {
		return err
	}
	defer gzipFile.Close()

	gzipReader, err := gzip.NewReader(gzipFile)
	if err != nil {
		return err
	}
	defer gzipReader.Close()

	tarReader := tar.NewReader(gzipReader)

	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		filePath, ok := archiveEntryPath(outputPath, header.Name)
		if !ok {
			continue
		}

		if header.Typeflag == tar.TypeDir {
			os.MkdirAll(filePath, os.ModePerm)
			continue
		}

		if err := os.MkdirAll(filepath.Dir(filePath), os.ModePerm); err != nil {
			slog.Warn("Create tar entry directory", "path", filePath, "error", err)
			continue
		}

		dstFile, err := os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, header.FileInfo().Mode())
		if err != nil {
			slog.Warn("Create extracted tar file", "path", filePath, "error", err)
			continue
		}

		if _, err := io.Copy(dstFile, tarReader); err != nil {
			slog.Warn("Extract tar entry", "path", filePath, "error", err)
			dstFile.Close()
			continue
		}

		if err := dstFile.Close(); err != nil {
			slog.Warn("Close extracted tar file", "path", filePath, "error", err)
			continue
		}
	}

	return nil
}

func (p Service) UnzipGZFile(path string, output string) error {
	fullPath := p.AbsolutePath(path)
	outputPath := p.AbsolutePath(output)

	gzipFile, err := os.Open(fullPath)
	if err != nil {
		return err
	}
	defer gzipFile.Close()

	outputFile, err := os.Create(outputPath)
	if err != nil {
		return err
	}

	gzipReader, err := gzip.NewReader(gzipFile)
	if err != nil {
		outputFile.Close()
		return err
	}
	defer gzipReader.Close()

	if _, err := io.Copy(outputFile, gzipReader); err != nil {
		outputFile.Close()
		return err
	}
	return outputFile.Close()
}

func archiveEntryPath(outputPath, entryName string) (string, bool) {
	if strings.HasPrefix(entryName, "/") || strings.HasPrefix(entryName, "\\") {
		return "", false
	}
	cleanName := filepath.Clean(filepath.FromSlash(entryName))
	if cleanName == "." || !filepath.IsLocal(cleanName) {
		return "", false
	}

	targetPath := filepath.Join(outputPath, cleanName)
	rel, err := filepath.Rel(outputPath, targetPath)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", false
	}

	return filepath.ToSlash(targetPath), true
}
