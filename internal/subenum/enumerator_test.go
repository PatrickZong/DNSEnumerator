package subenum

import "testing"

func TestLookupA_KnownDomain(t *testing.T) {
	// google.com should reliably resolve to at least one A record.
	ips, err := lookupA("google.com", defaultResolver)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ips) == 0 {
		t.Fatal("expected at least one IP address, got none")
	}
	t.Logf("google.com resolved to: %v", ips)
}

func TestLookupA_NonexistentDomain(t *testing.T) {
	// A domain that shouldn't exist — this should return no IPs and no error
	// (NXDOMAIN is a "not found," not a Go-level error).
	ips, err := lookupA("this-domain-should-not-exist-abc123xyz.com", defaultResolver)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ips) != 0 {
		t.Fatalf("expected no IPs for a nonexistent domain, got: %v", ips)
	}
}
