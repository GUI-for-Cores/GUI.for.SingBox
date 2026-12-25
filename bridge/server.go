package bridge

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

var requestCounter atomic.Uint64
var serverMap sync.Map

type serverEntry struct {
	server *http.Server
}

type ResponseData struct {
	Status         int
	Headers        map[string]string
	Body           string
	Mode           string
	RequestHeaders map[string]string
	Options        RequestOptions
}

func (a *App) StartServer(address string, serverID string, options ServerOptions) FlagResult {
	log.Printf("StartServer: %s %s %v", address, serverID, options)

	entry := &serverEntry{}
	if _, exists := serverMap.LoadOrStore(serverID, entry); exists {
		return FlagResult{false, "server already exists"}
	}
	started := false
	defer func() {
		if !started {
			serverMap.Delete(serverID)
		}
	}()

	mux := http.NewServeMux()

	if options.StaticPath != "" && options.StaticRoute != "" {
		static := resolvePath(options.StaticPath)
		fs := http.StripPrefix(options.StaticRoute, http.FileServer(http.Dir(static)))

		mux.HandleFunc(options.StaticRoute, func(w http.ResponseWriter, r *http.Request) {
			handleFileDownload(w, r, fs, options.StaticHeaders)
		})
	}

	if options.UploadPath != "" && options.UploadRoute != "" {
		uploadPath := resolvePath(options.UploadPath)
		if err := os.MkdirAll(uploadPath, os.ModePerm); err != nil {
			return FlagResult{false, "Failed to create upload directory: " + err.Error()}
		}

		maxUploadSize := options.MaxUploadSize
		if maxUploadSize <= 0 {
			maxUploadSize = 50 * 1024 * 1024 // 50MB
		}

		mux.HandleFunc(options.UploadRoute, func(w http.ResponseWriter, r *http.Request) {
			handleFileUpload(w, r, uploadPath, maxUploadSize, options.UploadHeaders)
		})
	}

	var listener net.Listener
	if options.Cert != "" && options.Key != "" {
		cert, err := tls.LoadX509KeyPair(resolvePath(options.Cert), resolvePath(options.Key))
		if err != nil {
			return FlagResult{false, "Failed to load TLS cert: " + err.Error()}
		}
		tlsConfig := &tls.Config{Certificates: []tls.Certificate{cert}}
		ln, err := net.Listen("tcp", address)
		if err != nil {
			return FlagResult{false, "Failed to bind address: " + err.Error()}
		}
		listener = tls.NewListener(ln, tlsConfig)
	} else {
		ln, err := net.Listen("tcp", address)
		if err != nil {
			return FlagResult{false, "Failed to bind address: " + err.Error()}
		}
		listener = ln
	}

	mux.HandleFunc("/", handleHttpRequest(a, serverID))

	server := &http.Server{
		Addr:    address,
		Handler: mux,
	}
	entry.server = server

	go func() {
		if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
			log.Printf("Server error on %s: %v", address, err)
			serverMap.Delete(serverID)
		}
	}()

	started = true
	return FlagResult{true, "Success"}
}

func (a *App) StopServer(id string) FlagResult {
	log.Printf("StopServer: %s", id)

	val, ok := serverMap.Load(id)
	if !ok {
		return FlagResult{false, "server not found"}
	}

	entry, ok := val.(*serverEntry)
	if !ok || entry.server == nil {
		return FlagResult{false, "invalid server type"}
	}

	err := entry.server.Close()
	if err != nil {
		return FlagResult{false, err.Error()}
	}

	serverMap.Delete(id)

	return FlagResult{true, "Success"}
}

func (a *App) ListServer() FlagResult {
	log.Printf("ListServer")

	var servers []string

	serverMap.Range(func(key, value any) bool {
		serverID, ok := key.(string)
		entry, entryOK := value.(*serverEntry)
		if ok && entryOK && entry.server != nil {
			servers = append(servers, serverID)
		}
		return true
	})

	return FlagResult{true, strings.Join(servers, "|")}
}

func handleHttpRequest(a *App, serverID string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 20*1024*1024) // 20MB
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Failed to read request body: "+err.Error(), 500)
			return
		}

		count := requestCounter.Add(1)
		requestID := serverID + strconv.FormatUint(count, 10)
		respChan := make(chan ResponseData, 1)

		ctx, cancel := context.WithTimeout(a.Ctx, 60*time.Second) // 60s
		defer cancel()

		runtime.EventsOn(ctx, requestID, func(data ...any) {
			resp := buildResponse(data)
			select {
			case respChan <- resp:
			default:
				log.Printf("Ignoring duplicate response for %s", requestID)
			}
		})
		defer runtime.EventsOff(ctx, requestID)

		runtime.EventsEmit(a.Ctx, serverID, requestID, r.Method, r.URL.RequestURI(), r.Header, body)

		select {
		case res := <-respChan:
			switch res.Mode {
			case "File":
				serveFileResponse(w, r, res)
				return
			case "Proxy":
				proxyResponse(w, r, body, res)
				return
			}
			for k, v := range res.Headers {
				w.Header().Set(k, v)
			}
			w.WriteHeader(res.Status)
			if _, err := w.Write([]byte(res.Body)); err != nil {
				log.Printf("Failed to write response for %s: %v", requestID, err)
			}
		case <-ctx.Done():
			http.Error(w, "Request timed out", http.StatusGatewayTimeout)
		}
	}
}

func buildResponse(data []any) ResponseData {
	resp := ResponseData{Status: 200, Headers: make(map[string]string), Body: "A sample http server"}
	if len(data) >= 4 {
		if status, ok := data[0].(float64); ok {
			resp.Status = int(status)
		}
		if headers, ok := data[1].(string); ok {
			json.Unmarshal([]byte(headers), &resp.Headers)
		}
		if body, ok := data[2].(string); ok {
			resp.Body = body
		}
		if optionsStr, ok := data[3].(string); ok {
			var ioOptions IOOptions
			json.Unmarshal([]byte(optionsStr), &ioOptions)
			json.Unmarshal([]byte(optionsStr), &resp.Options)
			resp.Mode = ioOptions.Mode
			if ioOptions.Mode == Binary {
				decoded, err := base64.StdEncoding.DecodeString(resp.Body)
				if err != nil {
					resp.Status = 500
					resp.Body = err.Error()
				} else {
					resp.Body = string(decoded)
				}
			}
		}
		if len(data) >= 5 {
			if headers, ok := data[4].(string); ok {
				json.Unmarshal([]byte(headers), &resp.RequestHeaders)
			}
		}
	}
	return resp
}

func serveFileResponse(w http.ResponseWriter, r *http.Request, res ResponseData) {
	path := resolvePath(res.Body)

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

func proxyResponse(w http.ResponseWriter, r *http.Request, body []byte, res ResponseData) {
	client, _, _ := withRequestOptionsClient(res.Options)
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

	headerTimeout := time.AfterFunc(requestTimeout(res.Options.Timeout), cancel)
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
				log.Printf("Failed to proxy response: %v", err)
			}
			break
		}
	}
}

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
		log.Printf("Failed to write upload response: %v", err)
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
		log.Printf("Failed to write upload response: %v", err)
	}
}
