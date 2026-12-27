package server

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"time"

	"guiforcores/internal/network"
)

func (s *Registry) proxyResponse(w http.ResponseWriter, r *http.Request, body []byte, res Response) {
	client := network.NewHTTPClient(s.Client, *res.Proxy)
	client.Timeout = 0

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, r.Method, res.Body, bytes.NewReader(body))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	for _, key := range []string{
		"Content-Type", "Content-Encoding",
		"Range", "If-Range", "If-None-Match", "If-Modified-Since",
		"Accept", "Accept-Language",
	} {
		if values, ok := r.Header[key]; ok {
			req.Header[key] = values
		}
	}
	for k, v := range res.RequestHeaders {
		req.Header.Set(k, v)
	}

	headerTimeout := time.AfterFunc(network.Timeout(res.Proxy.Timeout), cancel)
	resp, err := client.Do(req)
	headerTimeout.Stop()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	for k, values := range resp.Header {
		switch k {
		case "Connection", "Keep-Alive", "Proxy-Authenticate", "Proxy-Authorization", "Te", "Trailer", "Transfer-Encoding", "Upgrade":
			continue
		}
		w.Header()[k] = values
	}
	for k, v := range res.Headers {
		w.Header().Set(k, v)
	}

	w.WriteHeader(resp.StatusCode)

	rc := http.NewResponseController(w)
	buf := make([]byte, 32*1024)
	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := w.Write(buf[:n]); werr != nil {
				break
			}
			rc.Flush()
		}
		if err != nil {
			if err != io.EOF {
				slog.Warn("Failed to proxy response", "error", err)
			}
			break
		}
	}
}
