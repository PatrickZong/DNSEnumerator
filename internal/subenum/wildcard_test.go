package subenum

import "testing"

func TestRecordFingerprint_OrderIndependent(t *testing.T) {
	a := []Record{
		{Type: "A", Value: "1.2.3.4"},
		{Type: "AAAA", Value: "::1"},
	}
	b := []Record{
		{Type: "AAAA", Value: "::1"},
		{Type: "A", Value: "1.2.3.4"},
	}
	if recordFingerprint(a) != recordFingerprint(b) {
		t.Fatalf("expected same fingerprint regardless of order")
	}
}

func TestRecordFingerprint_DifferentRecords(t *testing.T) {
	a := []Record{{Type: "A", Value: "1.2.3.4"}}
	b := []Record{{Type: "A", Value: "5.6.7.8"}}
	if recordFingerprint(a) == recordFingerprint(b) {
		t.Fatalf("expected different fingerprints for different A records")
	}
}

func TestRecordFingerprint_IncludesMXPriority(t *testing.T) {
	a := []Record{{Type: "MX", Value: "mail.example.com.", Priority: 10}}
	b := []Record{{Type: "MX", Value: "mail.example.com.", Priority: 20}}
	if recordFingerprint(a) == recordFingerprint(b) {
		t.Fatal("expected different fingerprints when MX priority differs")
	}
}

func TestRecordFingerprint_Empty(t *testing.T) {
	if got := recordFingerprint(nil); got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}

func TestMatchesWildcardA(t *testing.T) {
	info := WildcardInfo{
		Detected:     true,
		AFingerprint: recordFingerprint([]Record{{Type: "A", Value: "1.2.3.4"}}),
	}

	if !matchesWildcardA(info, []Record{{Type: "A", Value: "1.2.3.4"}}) {
		t.Fatal("expected matching A records to be treated as wildcard")
	}
	if matchesWildcardA(info, []Record{{Type: "A", Value: "9.9.9.9"}}) {
		t.Fatal("expected different A records not to match wildcard")
	}
	if matchesWildcardA(info, nil) {
		t.Fatal("expected empty A answer not to match wildcard (may still be a differentiated host)")
	}
	if matchesWildcardA(WildcardInfo{}, []Record{{Type: "A", Value: "1.2.3.4"}}) {
		t.Fatal("expected no match when wildcard not detected")
	}
}

func TestRandomLabel_Length(t *testing.T) {
	label, err := randomLabel()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(label) != 16 {
		t.Fatalf("expected 16-char hex label, got %q (len %d)", label, len(label))
	}
}

func TestRandomLabel_Uniqueish(t *testing.T) {
	a, err := randomLabel()
	if err != nil {
		t.Fatal(err)
	}
	b, err := randomLabel()
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatalf("expected distinct labels, both %q", a)
	}
}
