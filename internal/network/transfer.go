package network

import (
	"context"
	"crypto/sha256"
	"fmt"
	"hash"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
)

func (c *Client) Download(ctx context.Context, method string, url string, path string, headers map[string]string, event string, options RequestOptions) (Response, error) {
	path = c.Resolve(path)
	client := NewHTTPClient(c, options.ClientOptions)

	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return Response{}, err
	}

	req.Header = requestHeaders(headers)

	resp, err := client.Do(req)
	if err != nil {
		return Response{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Response{}, fmt.Errorf("HTTP %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	}

	err = os.MkdirAll(filepath.Dir(path), os.ModePerm)
	if err != nil {
		return Response{}, err
	}

	file, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return Response{}, err
	}
	tmpPath := file.Name()
	renamed := false
	defer func() {
		if !renamed {
			_ = os.Remove(tmpPath)
		}
	}()

	mode := os.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	_ = file.Chmod(mode)

	reader := c.withProgress(resp.Body, resp.ContentLength, event)
	writer := io.Writer(file)

	var digest hash.Hash
	if options.SHA256 != "" {
		digest = sha256.New()
		writer = io.MultiWriter(file, digest)
	}

	written, err := io.Copy(writer, reader)
	if err != nil {
		file.Close()
		return Response{}, err
	}
	if err := file.Close(); err != nil {
		return Response{}, err
	}

	if resp.ContentLength > 0 && written != resp.ContentLength {
		return Response{}, fmt.Errorf("incomplete download: %s, expected %d bytes, got %d", filepath.Base(path), resp.ContentLength, written)
	}

	if options.SHA256 != "" {
		actual := fmt.Sprintf("%x", digest.Sum(nil))
		if actual != options.SHA256 {
			return Response{}, fmt.Errorf("SHA256 mismatch: %s, expected %s, got %s", filepath.Base(path), options.SHA256, actual)
		}
	}

	if err := os.Rename(tmpPath, path); err != nil {
		return Response{}, err
	}
	renamed = true

	return response(resp, ""), nil
}

func (c *Client) Upload(ctx context.Context, method string, url string, path string, headers map[string]string, event string, options RequestOptions) (Response, error) {
	path = c.Resolve(path)
	file, err := os.Open(path)
	if err != nil {
		return Response{}, err
	}

	fileStat, err := file.Stat()
	if err != nil {
		file.Close()
		return Response{}, err
	}

	bodyReader, bodyWriter := io.Pipe()
	writer := multipart.NewWriter(bodyWriter)
	copyErr := make(chan error, 1)

	go func() {
		defer file.Close()

		part, err := writer.CreateFormFile(options.FileField, filepath.Base(path))
		if err == nil {
			_, err = io.Copy(part, c.withProgress(file, fileStat.Size(), event))
		}
		if closeErr := writer.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			_ = bodyWriter.CloseWithError(err)
		} else {
			_ = bodyWriter.Close()
		}
		copyErr <- err
	}()

	client := NewHTTPClient(c, options.ClientOptions)

	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		_ = bodyReader.CloseWithError(err)
		<-copyErr
		return Response{}, err
	}

	req.Header = requestHeaders(headers)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := client.Do(req)
	if err != nil {
		_ = bodyReader.CloseWithError(err)
		<-copyErr
		return Response{}, err
	}
	defer resp.Body.Close()

	if err := <-copyErr; err != nil {
		return Response{}, err
	}

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return Response{}, err
	}

	return response(resp, string(b)), nil
}

type progressWriter struct {
	total, progress, last int64
	emit                  func(int64, int64)
}

func (w *progressWriter) Write(data []byte) (int, error) {
	w.progress += int64(len(data))
	if w.total <= 0 || w.progress-w.last >= 128*1024 || w.progress == w.total {
		w.emit(w.progress, w.total)
		w.last = w.progress
	}
	return len(data), nil
}

func (c *Client) withProgress(r io.Reader, size int64, event string) io.Reader {
	if event == "" {
		return r
	}
	return io.TeeReader(r, &progressWriter{
		total: size,
		emit:  func(progress, total int64) { c.Emit(event, progress, total) },
	})
}
