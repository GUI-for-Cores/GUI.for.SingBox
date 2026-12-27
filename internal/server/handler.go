package server

import (
	"context"
	"encoding/base64"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"guiforcores/internal/network"
)

type Request struct {
	ID      string      `json:"id"`
	Method  string      `json:"method"`
	URL     string      `json:"url"`
	Headers http.Header `json:"headers"`
	Body    []byte      `json:"body"`
}

type Response struct {
	Status         int                    `json:"status"`
	Headers        map[string]string      `json:"headers"`
	Body           string                 `json:"body"`
	Mode           string                 `json:"mode"`
	RequestHeaders map[string]string      `json:"requestHeaders,omitempty"`
	Proxy          *network.ClientOptions `json:"proxy,omitempty"`
}

// Respond completes one request. A late or duplicate reply has no recipient.
func (s *Registry) Respond(id string, response Response) {
	s.mu.Lock()
	ch := s.pending[id]
	delete(s.pending, id)
	s.mu.Unlock()
	if ch != nil {
		ch <- response
	}
}

func (s *Registry) handleHTTPRequest(serverID string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 20*1024*1024) // 20MB
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Failed to read request body: "+err.Error(), 500)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), time.Minute)
		defer cancel()

		respChan := make(chan Response, 1)
		s.mu.Lock()
		s.requestCounter++
		requestID := serverID + ":" + strconv.FormatUint(s.requestCounter, 10)
		s.pending[requestID] = respChan
		s.mu.Unlock()

		s.Emit(serverID, Request{
			ID:      requestID,
			Method:  r.Method,
			URL:     r.URL.RequestURI(),
			Headers: r.Header,
			Body:    body,
		})

		select {
		case res := <-respChan:
			s.writeResponse(w, r, body, res)
		case <-ctx.Done():
			s.mu.Lock()
			delete(s.pending, requestID)
			s.mu.Unlock()
			http.Error(w, "Request timed out", http.StatusGatewayTimeout)
		}
	}
}

func (s *Registry) writeResponse(w http.ResponseWriter, r *http.Request, body []byte, res Response) {
	switch res.Mode {
	case "File":
		s.serveFileResponse(w, r, res)
		return
	case "Proxy":
		if res.Proxy == nil {
			http.Error(w, "Missing proxy options", http.StatusInternalServerError)
			return
		}
		s.proxyResponse(w, r, body, res)
		return
	}

	content := []byte(res.Body)
	if res.Mode == "Binary" {
		var err error
		content, err = base64.StdEncoding.DecodeString(res.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	if res.Status < 100 || res.Status > 999 {
		http.Error(w, "Invalid response status", http.StatusInternalServerError)
		return
	}
	for k, v := range res.Headers {
		w.Header().Set(k, v)
	}
	w.WriteHeader(res.Status)
	if _, err := w.Write(content); err != nil {
		slog.Warn("Failed to write response", "path", r.URL.Path, "error", err)
	}
}

func (s *Registry) serveFileResponse(w http.ResponseWriter, r *http.Request, res Response) {
	path := s.Resolve(res.Body)

	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}

	file, err := os.Open(path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	for k, v := range res.Headers {
		w.Header().Set(k, v)
	}

	http.ServeContent(w, r, info.Name(), info.ModTime(), file)
}
