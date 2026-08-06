package subenum

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNormalizeResolver(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"8.8.8.8", "8.8.8.8:53"},
		{"1.1.1.1:53", "1.1.1.1:53"},
		{"9.9.9.9:5353", "9.9.9.9:5353"},
	}
	for _, tt := range tests {
		got := normalizeResolver(tt.in)
		if got != tt.want {
			t.Errorf("normalizeResolver(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestPickResolver(t *testing.T) {
	resolvers := []string{"8.8.8.8:53", "1.1.1.1:53", "9.9.9.9:53"}

	if got := pickResolver(resolvers, 0); got != "8.8.8.8:53" {
		t.Errorf("index 0: got %q", got)
	}
	if got := pickResolver(resolvers, 1); got != "1.1.1.1:53" {
		t.Errorf("index 1: got %q", got)
	}
	if got := pickResolver(resolvers, 3); got != "8.8.8.8:53" {
		t.Errorf("index 3 (wrap): got %q", got)
	}
	if got := pickResolver(nil, 0); got != defaultResolver {
		t.Errorf("empty list: got %q, want %q", got, defaultResolver)
	}
}

func TestLoadResolvers_EmptyPathUsesDefault(t *testing.T) {
	got, err := loadResolvers("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0] != defaultResolver {
		t.Fatalf("got %v, want [%s]", got, defaultResolver)
	}
}

func TestLoadResolvers_File(t *testing.T) {
	path := filepath.Join(t.TempDir(), "resolvers.txt")
	content := "# comment\n\n8.8.8.8\n1.1.1.1:53\n  \n# another\n9.9.9.9\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	got, err := loadResolvers(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"8.8.8.8:53", "1.1.1.1:53", "9.9.9.9:53"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("index %d: got %q, want %q", i, got[i], want[i])
		}
	}
}

func TestLoadResolvers_CommentsOnlyFallsBackToDefault(t *testing.T) {
	path := filepath.Join(t.TempDir(), "resolvers.txt")
	if err := os.WriteFile(path, []byte("# only comments\n\n"), 0644); err != nil {
		t.Fatal(err)
	}

	got, err := loadResolvers(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0] != defaultResolver {
		t.Fatalf("got %v, want [%s]", got, defaultResolver)
	}
}

func TestLoadResolvers_MissingFile(t *testing.T) {
	_, err := loadResolvers(filepath.Join(t.TempDir(), "missing.txt"))
	if err == nil {
		t.Fatal("expected error for missing resolver file")
	}
}
