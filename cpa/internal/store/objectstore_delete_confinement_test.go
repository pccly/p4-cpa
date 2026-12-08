package store

import (
	"path/filepath"
	"testing"
)

func TestObjectTokenStoreDeletePathConfinedToAuthDir(t *testing.T) {
	root := t.TempDir()
	authDir := filepath.Join(root, "auths")
	s := &ObjectTokenStore{authDir: authDir}
	for _, id := range []string{filepath.Join(root, "outside.json"), "../outside.json", "team/../../outside.json"} {
		if got, err := s.resolveDeletePath(id); err == nil {
			t.Fatalf("resolveDeletePath(%q) = %q, want error", id, got)
		}
	}
	inside := filepath.Join(authDir, "claude-a.json")
	for _, id := range []string{"claude-a.json", inside} {
		if got, err := s.resolveDeletePath(id); err != nil || got != inside {
			t.Fatalf("resolveDeletePath(%q) = %q, %v; want %q", id, got, err, inside)
		}
	}
}
