package subenum

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestLookup_KnownDomain checks that a well-known domain returns at least one DNS record.
func TestLookup_KnownDomain(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping network test in short mode")
	}
	records, err := lookup("google.com", defaultResolver)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(records) == 0 {
		t.Fatal("expected at least one record, got none")
	}
	t.Logf("google.com resolved to: %v", records)
}

// TestLookup_NonexistentDomain checks that NXDOMAIN yields no records and no error.
func TestLookup_NonexistentDomain(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping network test in short mode")
	}
	records, err := lookup("this-domain-should-not-exist-abc123xyz.com", defaultResolver)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(records) != 0 {
		t.Fatalf("expected no records for a nonexistent domain, got: %v", records)
	}
}

// TestLookupA_KnownDomain checks A-only lookup returns A records when present.
func TestLookupA_KnownDomain(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping network test in short mode")
	}
	records, err := lookupA("google.com", defaultResolver)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(records) == 0 {
		t.Fatal("expected at least one A record")
	}
	for _, r := range records {
		if r.Type != "A" {
			t.Fatalf("lookupA returned non-A record: %+v", r)
		}
	}
}

// TestRun_EmptyWordlist returns an error without enumerating.
func TestRun_EmptyWordlist(t *testing.T) {
	_, _, err := Run(Options{Domain: "example.com", Wordlist: "", WordlistFile: ""})
	if err == nil {
		t.Fatal("expected error for empty wordlist")
	}
	if !strings.Contains(err.Error(), "empty") {
		t.Fatalf("unexpected error: %v", err)
	}
}

// TestRun_MissingWordlistFile returns an error.
func TestRun_MissingWordlistFile(t *testing.T) {
	_, _, err := Run(Options{
		Domain:       "example.com",
		WordlistFile: filepath.Join(t.TempDir(), "missing.txt"),
	})
	if err == nil {
		t.Fatal("expected error for missing wordlist file")
	}
}

// TestRun_NoHitsStopsAfterLevelOne verifies recursion stops when nothing is found.
func TestRun_NoHitsStopsAfterLevelOne(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping network test in short mode")
	}

	results, stats, err := Run(Options{
		Domain:   "this-root-should-not-exist-abc123xyz.invalid",
		Wordlist: "www,mail,api",
		Depth:    3,
		Threads:  2,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 0 {
		t.Fatalf("expected no hits, got %d", len(results))
	}
	if stats.LevelsRecursed != 1 {
		t.Fatalf("levels_recursed=%d, want 1 (no parents for deeper levels)", stats.LevelsRecursed)
	}
	if stats.MaxDepth != 3 {
		t.Fatalf("max_depth=%d, want 3", stats.MaxDepth)
	}
	if stats.WordsProcessed != 3 {
		t.Fatalf("words_processed=%d, want 3", stats.WordsProcessed)
	}
	if stats.CandidatesProcessed != 3 {
		t.Fatalf("candidates_processed=%d, want 3", stats.CandidatesProcessed)
	}
	if stats.ThreadsUsed != 2 {
		t.Fatalf("threads_used=%d, want 2", stats.ThreadsUsed)
	}
	if stats.TimeStarted.IsZero() {
		t.Fatal("expected time_started to be set")
	}
	if stats.TimeTaken <= 0 {
		t.Fatal("expected positive time_taken")
	}
}

// TestRun_DepthAndThreadsClamping checks defaults and max-depth cap.
func TestRun_DepthAndThreadsClamping(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping network test in short mode")
	}

	_, stats, err := Run(Options{
		Domain:   "this-root-should-not-exist-abc123xyz.invalid",
		Wordlist: "nope",
		Depth:    0,  // clamp to 1
		Threads:  -5, // clamp to 1
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stats.MaxDepth != 1 {
		t.Fatalf("max_depth=%d, want 1", stats.MaxDepth)
	}
	if stats.ThreadsUsed != 1 {
		t.Fatalf("threads_used=%d, want 1", stats.ThreadsUsed)
	}

	_, stats, err = Run(Options{
		Domain:   "this-root-should-not-exist-abc123xyz.invalid",
		Wordlist: "nope",
		Depth:    99, // clamp to maxDepth (5)
		Threads:  1,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stats.MaxDepth != maxDepth {
		t.Fatalf("max_depth=%d, want %d", stats.MaxDepth, maxDepth)
	}
	// Still only one level executed — no hits to recurse into.
	if stats.LevelsRecursed != 1 {
		t.Fatalf("levels_recursed=%d, want 1", stats.LevelsRecursed)
	}
}

// TestRun_FindsKnownSubdomains exercises the full loop against a real domain.
func TestRun_FindsKnownSubdomains(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping network test in short mode")
	}

	results, stats, err := Run(Options{
		Domain:   "google.com",
		Wordlist: "www,mail",
		Depth:    1,
		Threads:  2,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("expected at least one hit for www/mail under google.com")
	}
	if stats.HitsFound != len(results) {
		t.Fatalf("hits_found=%d len(results)=%d", stats.HitsFound, len(results))
	}
	if stats.LevelsRecursed != 1 {
		t.Fatalf("levels_recursed=%d, want 1", stats.LevelsRecursed)
	}

	seen := map[string]bool{}
	for _, a := range results {
		seen[a.Domain] = true
		if a.ParentDomain != "google.com" {
			t.Errorf("%s parent=%q, want google.com", a.Domain, a.ParentDomain)
		}
		if a.Depth != 1 {
			t.Errorf("%s depth=%d, want 1", a.Domain, a.Depth)
		}
		if len(a.Records) == 0 {
			t.Errorf("%s has no records", a.Domain)
		}
		if a.Timestamp.IsZero() {
			t.Errorf("%s missing timestamp", a.Domain)
		}
	}
	if !seen["www.google.com"] && !seen["mail.google.com"] {
		t.Fatalf("expected www and/or mail; got %v", seen)
	}
}

// TestRun_RecursesIntoDiscoveredParents checks depth>1 walks under hits.
func TestRun_RecursesIntoDiscoveredParents(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping network test in short mode")
	}

	results, stats, err := Run(Options{
		Domain:   "google.com",
		Wordlist: "www,cloud",
		Depth:    2,
		Threads:  4,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stats.MaxDepth != 2 {
		t.Fatalf("max_depth=%d, want 2", stats.MaxDepth)
	}
	if stats.LevelsRecursed < 1 {
		t.Fatal("expected at least one level")
	}

	var depth1, depth2 int
	for _, a := range results {
		switch a.Depth {
		case 1:
			depth1++
			if a.ParentDomain != "google.com" {
				t.Errorf("depth-1 hit %s parent=%q, want google.com", a.Domain, a.ParentDomain)
			}
		case 2:
			depth2++
			if a.ParentDomain == "google.com" {
				t.Errorf("depth-2 hit %s should not have root as parent", a.Domain)
			}
		}
	}
	if depth1 == 0 {
		t.Fatal("expected depth-1 hits")
	}
	// If any depth-1 hit exists, level 2 should have been attempted.
	if depth1 > 0 && stats.LevelsRecursed != 2 {
		t.Fatalf("levels_recursed=%d, want 2 after depth-1 hits", stats.LevelsRecursed)
	}
	t.Logf("hits=%d depth1=%d depth2=%d levels=%d candidates=%d",
		len(results), depth1, depth2, stats.LevelsRecursed, stats.CandidatesProcessed)
}

// TestRun_DedupesDomains ensures the same FQDN is not reported twice.
func TestRun_DedupesDomains(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping network test in short mode")
	}

	results, _, err := Run(Options{
		Domain:   "google.com",
		Wordlist: "www,www,www",
		Depth:    1,
		Threads:  1,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	seen := map[string]int{}
	for _, a := range results {
		seen[a.Domain]++
	}
	for domain, n := range seen {
		if n > 1 {
			t.Fatalf("domain %s appeared %d times", domain, n)
		}
	}
}

// TestTask_MissReturnsFalse checks NXDOMAIN candidates are not hits.
func TestTask_MissReturnsFalse(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping network test in short mode")
	}
	_, ok := task("notareallabelxyz", "this-root-should-not-exist-abc123xyz.invalid", 0, []string{defaultResolver}, WildcardInfo{})
	if ok {
		t.Fatal("expected miss for nonexistent name")
	}
}

// TestTask_HitReturnsAnswer checks a known subdomain becomes an Answer.
func TestTask_HitReturnsAnswer(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping network test in short mode")
	}
	answer, ok := task("www", "google.com", 0, []string{defaultResolver}, WildcardInfo{})
	if !ok {
		t.Fatal("expected hit for www.google.com")
	}
	if answer.Domain != "www.google.com" {
		t.Fatalf("domain=%q", answer.Domain)
	}
	if answer.ParentDomain != "google.com" {
		t.Fatalf("parent=%q", answer.ParentDomain)
	}
	if len(answer.Records) == 0 {
		t.Fatal("expected records")
	}
	if time.Since(answer.Timestamp) > time.Minute {
		t.Fatalf("unexpected timestamp %v", answer.Timestamp)
	}
}

// TestDetectWildcard_NonWildcardDomain typically finds no catch-all on google.com.
func TestDetectWildcard_NonWildcardDomain(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping network test in short mode")
	}
	info, err := detectWildcard("google.com", defaultResolver)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Detected {
		t.Fatal("did not expect wildcard detection on google.com")
	}
}

// TestRun_WordlistFile integrates loadWords file path through Run.
func TestRun_WordlistFile(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping network test in short mode")
	}

	path := filepath.Join(t.TempDir(), "words.txt")
	if err := os.WriteFile(path, []byte("www\n"), 0644); err != nil {
		t.Fatal(err)
	}

	results, stats, err := Run(Options{
		Domain:       "google.com",
		WordlistFile: path,
		Depth:        1,
		Threads:      1,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stats.WordsProcessed != 1 {
		t.Fatalf("words_processed=%d, want 1", stats.WordsProcessed)
	}
	found := false
	for _, a := range results {
		if a.Domain == "www.google.com" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected www.google.com in results: %+v", results)
	}
}
