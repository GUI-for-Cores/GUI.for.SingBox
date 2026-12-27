package files

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
)

const (
	Binary = "Binary"
	Text   = "Text"
)

type Options struct {
	Mode  string // Binary / Text
	Range string // "start-end" / "start-" / "-end"
}

func (p Service) WriteFile(path string, content string, options Options) error {
	fullPath := p.AbsolutePath(path)

	if err := os.MkdirAll(filepath.Dir(fullPath), os.ModePerm); err != nil {
		return err
	}

	var data []byte
	var err error

	switch options.Mode {
	case Text:
		data = []byte(content)
	case Binary:
		data, err = base64.StdEncoding.DecodeString(content)
		if err != nil {
			return err
		}
	default:
		return errors.New("Unsupported IO mode: " + options.Mode)
	}

	file, err := os.OpenFile(fullPath, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		return err
	}
	fileSize := stat.Size()

	var start int64

	if options.Range == "" {
		if err := file.Truncate(0); err != nil {
			return err
		}
	} else {
		var end int64
		start, end, err = parseByteRange(options.Range, fileSize)
		if err != nil {
			return err
		}

		writeLength := int64(len(data))
		if writeLength != end-start+1 {
			return errors.New("data length does not match range length")
		}
	}

	_, err = file.WriteAt(data, start)
	return err
}

func (p Service) ReadFile(path string, options Options) (string, error) {
	fullPath := p.AbsolutePath(path)

	file, err := os.Open(fullPath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		return "", err
	}
	fileSize := stat.Size()

	start, end, err := parseByteRange(options.Range, fileSize)
	if err != nil {
		return "", err
	}

	length := end - start + 1
	if length <= 0 {
		return "", nil
	}
	buf := make([]byte, length)

	n, err := file.ReadAt(buf, start)
	if err != nil && err != io.EOF {
		return "", err
	}
	buf = buf[:n]

	switch options.Mode {
	case Text:
		return string(buf), nil
	case Binary:
		return base64.StdEncoding.EncodeToString(buf), nil
	default:
		return "", errors.New("Unsupported IO mode: " + options.Mode)
	}
}

func (p Service) MoveFile(source string, target string) error {
	fullSource := p.AbsolutePath(source)
	fullTarget := p.AbsolutePath(target)

	if err := os.MkdirAll(filepath.Dir(fullTarget), os.ModePerm); err != nil {
		return err
	}

	return os.Rename(fullSource, fullTarget)
}

func (p Service) RemoveFile(path string) error {
	return os.RemoveAll(p.AbsolutePath(path))
}

func (p Service) CopyFile(src string, dst string) error {
	srcPath := p.AbsolutePath(src)
	dstPath := p.AbsolutePath(dst)

	srcFile, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	if err := os.MkdirAll(filepath.Dir(dstPath), os.ModePerm); err != nil {
		return err
	}

	dstFile, err := os.Create(dstPath)
	if err != nil {
		return err
	}

	if _, err := io.Copy(dstFile, srcFile); err != nil {
		dstFile.Close()
		return err
	}
	return dstFile.Close()
}

func (p Service) Chmod(path string, mode int) error {
	if runtime.GOOS == "windows" {
		return nil
	}

	return os.Chmod(p.AbsolutePath(path), os.FileMode(mode))
}

func (p Service) MakeDir(path string) error {
	return os.MkdirAll(p.AbsolutePath(path), os.ModePerm)
}

type Entry struct {
	Name  string `json:"name"`
	Size  int64  `json:"size"`
	IsDir bool   `json:"isDir"`
}

func (p Service) ReadDir(path string) ([]Entry, error) {
	entries, err := os.ReadDir(p.AbsolutePath(path))
	if err != nil {
		return nil, err
	}
	result := make([]Entry, 0, len(entries))
	for _, entry := range entries {
		if info, err := entry.Info(); err == nil {
			result = append(result, Entry{Name: info.Name(), Size: info.Size(), IsDir: info.IsDir()})
		}
	}
	return result, nil
}

func (p Service) FileExists(path string) (bool, error) {
	_, err := os.Stat(p.AbsolutePath(path))
	if os.IsNotExist(err) {
		return false, nil
	}
	return err == nil, err
}

func (p Service) FileSHA256(path string) (string, error) {
	fullPath := p.AbsolutePath(path)

	file, err := os.Open(fullPath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		return "", err
	}
	if stat.IsDir() {
		return "", errors.New("path is a directory")
	}

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}
