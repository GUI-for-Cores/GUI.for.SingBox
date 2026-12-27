package geoip

import "testing"

func TestRegistryValidationAndShutdown(t *testing.T) {
	reg := &Registry{Resolve: func(p string) string { return p }}

	if _, err := reg.Query("db.mmdb", "not-an-ip", "Country"); err == nil {
		t.Fatal("expected error for invalid IP")
	}
	if _, err := reg.Query("db.mmdb", "1.1.1.1", "Country"); err == nil {
		t.Fatal("expected error for unopened database")
	}
	if err := reg.Close("db.mmdb", "ref1"); err == nil {
		t.Fatal("expected error closing unopened database")
	}

	if err := reg.ServiceShutdown(); err != nil {
		t.Fatalf("ServiceShutdown: %v", err)
	}
	if err := reg.Open("db.mmdb", "ref1"); err == nil {
		t.Fatal("expected error opening database after shutdown")
	}
}
