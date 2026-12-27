package server

import (
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func handleFileDownload(w http.ResponseWriter, r *http.Request, fs http.Handler, headers map[string]string) {
	for key, value := range headers {
		w.Header().Set(key, value)
	}
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	fs.ServeHTTP(w, r)
}

func handleFileUpload(w http.ResponseWriter, r *http.Request, uploadPath string, maxUploadSize int64, headers map[string]string) {
	for key, value := range headers {
		w.Header().Set(key, value)
	}
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost && r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)

	contentType := r.Header.Get("Content-Type")

	if strings.HasPrefix(contentType, "multipart/form-data") {
		handleMultipartUpload(w, r, uploadPath)
	} else {
		handleRawUpload(w, r, uploadPath)
	}
}

func handleMultipartUpload(w http.ResponseWriter, r *http.Request, uploadPath string) {
	reader, err := r.MultipartReader()
	if err != nil {
		http.Error(w, "Invalid multipart form: "+err.Error(), http.StatusBadRequest)
		return
	}

	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			http.Error(w, "Error reading upload stream: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if part.FileName() == "" {
			part.Close()
			continue
		}

		dst, err := os.Create(filepath.Join(uploadPath, filepath.Base(part.FileName())))
		if err != nil {
			http.Error(w, "Error creating file: "+err.Error(), http.StatusInternalServerError)
			return
		}

		if _, err = io.Copy(dst, part); err != nil {
			dst.Close()
			part.Close()
			http.Error(w, "Error saving file: "+err.Error(), http.StatusInternalServerError)
			return
		}

		dst.Close()
		part.Close()
	}

	if _, err := w.Write([]byte("File uploaded successfully")); err != nil {
		slog.Warn("Failed to write upload response", "error", err)
	}
}

func handleRawUpload(w http.ResponseWriter, r *http.Request, uploadPath string) {
	name := r.Header.Get("X-Filename")
	if name == "" {
		http.Error(w, "Missing X-Filename", 400)
		return
	}

	dst, err := os.Create(filepath.Join(uploadPath, filepath.Base(name)))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, r.Body); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if _, err := w.Write([]byte("File uploaded successfully")); err != nil {
		slog.Warn("Failed to write upload response", "error", err)
	}
}
