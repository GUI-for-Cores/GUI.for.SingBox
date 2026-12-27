package geoip

import (
	"errors"
	"fmt"
	"net"
	"sync"

	"github.com/oschwald/geoip2-golang"
)

type database struct {
	Refs   map[string]bool
	Reader *geoip2.Reader
}

type Registry struct {
	Resolve func(string) string
	mu      sync.RWMutex
	open    map[string]*database
	closed  bool
}

func (r *Registry) ServiceShutdown() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.closed = true
	var errs []error
	for _, db := range r.open {
		if err := db.Reader.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	clear(r.open)
	return errors.Join(errs...)
}

func (r *Registry) Open(path, id string) error {
	dbPath := r.Resolve(path)
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.closed {
		return errors.New("application shutting down")
	}
	if r.open == nil {
		r.open = make(map[string]*database)
	}
	if db, exists := r.open[dbPath]; exists {
		db.Refs[id] = true
		return nil
	}

	reader, err := geoip2.Open(dbPath)
	if err != nil {
		return fmt.Errorf("Failed to open mmdb: %w", err)
	}

	r.open[dbPath] = &database{
		Refs:   map[string]bool{id: true},
		Reader: reader,
	}

	return nil
}

func (r *Registry) Close(path, id string) error {
	dbPath := r.Resolve(path)
	r.mu.Lock()
	defer r.mu.Unlock()

	db, exists := r.open[dbPath]

	if !exists {
		return errors.New("Database not open: " + dbPath)
	}

	if !db.Refs[id] {
		return errors.New("Reference not found for: " + id)
	}

	delete(db.Refs, id)

	if len(db.Refs) == 0 {
		if err := db.Reader.Close(); err != nil {
			return fmt.Errorf("Failed to close reader: %w", err)
		}
		delete(r.open, dbPath)
	}

	return nil
}

func (r *Registry) Query(path, ip, dataType string) (any, error) {
	dbPath := r.Resolve(path)
	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		return nil, errors.New("Invalid IP address")
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	db, ok := r.open[dbPath]
	if !ok {
		return nil, errors.New("Database not open: " + dbPath)
	}
	return queryByType(db.Reader, parsedIP, dataType)
}

func queryByType(reader *geoip2.Reader, ip net.IP, dataType string) (any, error) {
	switch dataType {
	case "ASN":
		return reader.ASN(ip)
	case "AnonymousIP":
		return reader.AnonymousIP(ip)
	case "City":
		return reader.City(ip)
	case "ConnectionType":
		return reader.ConnectionType(ip)
	case "Country":
		return reader.Country(ip)
	case "Domain":
		return reader.Domain(ip)
	case "Enterprise":
		return reader.Enterprise(ip)
	default:
		return nil, errors.New("Unsupported query type: " + dataType)
	}
}
