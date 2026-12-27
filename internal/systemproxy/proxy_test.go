package systemproxy

import (
	"reflect"
	"testing"
)

func TestHelpers(t *testing.T) {
	host, port := splitServer("127.0.0.1:7890")
	if host != "127.0.0.1" || port != "7890" {
		t.Fatalf("splitServer ipv4 = (%q, %q)", host, port)
	}
	host, port = splitServer("[::1]:7890")
	if host != "::1" || port != "7890" {
		t.Fatalf("splitServer ipv6 = (%q, %q)", host, port)
	}
	host, port = splitServer("plain-host")
	if host != "plain-host" || port != "" {
		t.Fatalf("splitServer plain = (%q, %q)", host, port)
	}

	if got := splitBypass("localhost; 127.0.0.1 ; ; *.local"); !reflect.DeepEqual(got, []string{"localhost", "127.0.0.1", "*.local"}) {
		t.Fatalf("splitBypass = %v", got)
	}
	if got := normalizeBypass("a; b ; c", ","); got != "a,b,c" {
		t.Fatalf("normalizeBypass = %q", got)
	}
	if got := splitCommaSeparated("1.1.1.1, 8.8.8.8, "); !reflect.DeepEqual(got, []string{"1.1.1.1", "8.8.8.8"}) {
		t.Fatalf("splitCommaSeparated = %v", got)
	}
	if got := enabledURL(true, "http://127.0.0.1:7890", "0"); got != "http://127.0.0.1:7890" {
		t.Fatalf("enabledURL(true) = %q", got)
	}
	if got := enabledURL(false, "http://127.0.0.1:7890", "0"); got != "0" {
		t.Fatalf("enabledURL(false) = %q", got)
	}
	if got := cleanProxyValue("  '127.0.0.1'\r\n"); got != "127.0.0.1" {
		t.Fatalf("cleanProxyValue = %q", got)
	}
}
