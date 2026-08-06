package subenum

import "testing"

func TestLookup_KnownDomain(t *testing.T) {
	// google.com should reliably resolve to at least one of the queried types.
	records, err := lookup("google.com", defaultResolver)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(records) == 0 {
		t.Fatal("expected at least one record, got none")
	}
	t.Logf("google.com resolved to: %v", records)
}

func TestLookup_NonexistentDomain(t *testing.T) {
	// A domain that shouldn't exist — this should return no records and no error
	// (NXDOMAIN is a "not found," not a Go-level error).
	records, err := lookup("this-domain-should-not-exist-abc123xyz.com", defaultResolver)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(records) != 0 {
		t.Fatalf("expected no records for a nonexistent domain, got: %v", records)
	}
}
