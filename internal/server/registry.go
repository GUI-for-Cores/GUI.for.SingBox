package server

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"os"
	"slices"
	"sync"

	"guiforcores/internal/network"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type Options struct {
	Cert          string
	Key           string
	StaticPath    string
	StaticRoute   string
	StaticHeaders map[string]string
	UploadPath    string
	UploadRoute   string
	UploadHeaders map[string]string
	MaxUploadSize int64
}

type Registry struct {
	Resolve func(string) string
	Emit    func(string, ...any) bool
	Client  *network.Client

	mu             sync.Mutex
	active         map[string]*http.Server
	closed         bool
	requestCounter uint64
	pending        map[string]chan Response
	ctx            context.Context
}

// Listeners live for the lifetime of the service, beyond the Start call.
func (s *Registry) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	s.ctx = ctx
	s.active = make(map[string]*http.Server)
	s.pending = make(map[string]chan Response)
	return nil
}

func (s *Registry) ServiceShutdown() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	var errs []error
	for _, server := range s.active {
		if err := server.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	clear(s.active)
	return errors.Join(errs...)
}

func (s *Registry) Start(address string, serverID string, options Options) error {
	mux := http.NewServeMux()

	if options.StaticPath != "" && options.StaticRoute != "" {
		static := s.Resolve(options.StaticPath)
		fs := http.StripPrefix(options.StaticRoute, http.FileServer(http.Dir(static)))

		mux.HandleFunc(options.StaticRoute, func(w http.ResponseWriter, r *http.Request) {
			handleFileDownload(w, r, fs, options.StaticHeaders)
		})
	}

	if options.UploadPath != "" && options.UploadRoute != "" {
		uploadPath := s.Resolve(options.UploadPath)
		if err := os.MkdirAll(uploadPath, os.ModePerm); err != nil {
			return fmt.Errorf("Failed to create upload directory: %w", err)
		}

		maxUploadSize := options.MaxUploadSize
		if maxUploadSize <= 0 {
			maxUploadSize = 50 * 1024 * 1024 // 50MB
		}

		mux.HandleFunc(options.UploadRoute, func(w http.ResponseWriter, r *http.Request) {
			handleFileUpload(w, r, uploadPath, maxUploadSize, options.UploadHeaders)
		})
	}

	mux.HandleFunc("/", s.handleHTTPRequest(serverID))
	var config *tls.Config
	if options.Cert != "" && options.Key != "" {
		cert, err := tls.LoadX509KeyPair(s.Resolve(options.Cert), s.Resolve(options.Key))
		if err != nil {
			return fmt.Errorf("Failed to load TLS cert: %w", err)
		}
		config = &tls.Config{Certificates: []tls.Certificate{cert}}
	}
	server := &http.Server{
		Addr:        address,
		Handler:     mux,
		BaseContext: func(net.Listener) context.Context { return s.ctx },
	}
	return s.start(serverID, server, config)
}

func (s *Registry) start(id string, server *http.Server, config *tls.Config) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return errors.New("application shutting down")
	}
	if _, exists := s.active[id]; exists {
		return errors.New("server already exists")
	}
	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		return fmt.Errorf("Failed to bind address: %w", err)
	}
	if config != nil {
		listener = tls.NewListener(listener, config)
	}
	s.active[id] = server
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Warn("Server stopped", "address", server.Addr, "error", err)
			s.mu.Lock()
			if s.active[id] == server {
				delete(s.active, id)
			}
			s.mu.Unlock()
		}
	}()
	return nil
}

func (s *Registry) Stop(id string) error {
	s.mu.Lock()
	server, ok := s.active[id]
	if !ok {
		s.mu.Unlock()
		return errors.New("server not found")
	}
	delete(s.active, id)
	s.mu.Unlock()
	return server.Close()
}

func (s *Registry) List() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Sorted(maps.Keys(s.active))
}
