package auth

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveDeleteAuthPathConfinesToBaseDir(t *testing.T) {
	root := t.TempDir()
	base := filepath.Join(root, "auths")
	outside := filepath.Join(root, "outside.json")
	for _, tc := range []struct {
		name, id string
		wantErr  bool
		want     string
	}{
		{"plain name", "claude-a.json", false, filepath.Join(base, "claude-a.json")},
		{"nested name", "team/claude-a.json", false, filepath.Join(base, "team", "claude-a.json")},
		{"base-prefixed id", filepath.Join(base, "claude-a.json"), false, filepath.Join(base, "claude-a.json")},
		{"absolute outside", outside, true, ""},
		{"relative escape", "../outside.json", true, ""},
		{"nested escape", "team/../../outside.json", true, ""},
		{"base itself", ".", true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, _, err := ResolveDeleteAuthPath(tc.id, base, false)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ResolveDeleteAuthPath(%q) = %q, want error", tc.id, got)
				}
				return
			}
			if err != nil || filepath.Clean(got) != tc.want {
				t.Fatalf("ResolveDeleteAuthPath(%q) = %q, %v; want %q", tc.id, got, err, tc.want)
			}
		})
	}
	if got, _, err := ResolveDeleteAuthPath(outside, "", false); err != nil || got != outside {
		t.Fatalf("without a base directory = %q, %v; want %q", got, err, outside)
	}
}

func TestLegacyExtensionlessAuthPathConfinesAbsoluteIDs(t *testing.T) {
	root := t.TempDir()
	base := filepath.Join(root, "auths")
	if err := os.MkdirAll(base, 0o700); err != nil {
		t.Fatal(err)
	}
	inside := filepath.Join(base, "claude-legacy")
	outside := filepath.Join(root, "claude-outside")
	for _, path := range []string{inside, outside} {
		if err := os.WriteFile(path, []byte(`{"type":"claude"}`), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	saved := filepath.Join(base, "claude-legacy.json")
	if got := LegacyExtensionlessAuthPath(&Auth{ID: outside, Provider: "claude"}, saved, base, ""); got != "" {
		t.Fatalf("absolute ID outside the base directory resolved to %q", got)
	}
	if got := LegacyExtensionlessAuthPath(&Auth{ID: inside, Provider: "claude"}, saved, base, ""); got != inside {
		t.Fatalf("absolute ID inside the base directory = %q, want %q", got, inside)
	}
}
