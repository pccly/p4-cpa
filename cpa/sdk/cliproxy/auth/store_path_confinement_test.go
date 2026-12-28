package auth

import (
	"os"
	"path/filepath"
	"strings"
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

func TestAuthMetadataReadsAndSavesStayWithinRoot(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "auths")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(root, "outside.json")
	inside := filepath.Join(dir, "inside.json")
	for _, path := range []string{outside, inside} {
		if err := os.WriteFile(path, []byte("{}"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if data, err := ReadAuthFileInDir(inside, dir); err != nil || string(data) != "{}" {
		t.Fatal("valid metadata read failed", err)
	}
	if err := ValidateAuthSavePath(filepath.Join(dir, "team", "new.json"), dir); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "linked.json")
	if err := os.Symlink(outside, link); err != nil {
		t.Skip(err)
	}
	for _, path := range []string{outside, link, dir} {
		if _, err := ReadAuthFileInDir(path, dir); err == nil {
			t.Errorf("read %q", path)
		}
		if err := ValidateAuthSavePath(path, dir); err == nil {
			t.Errorf("accepted %q for save", path)
		}
	}
}

func TestAuthSavePathDistinguishesDotAndParentTraversal(t *testing.T) {
	dir := t.TempDir()
	sep := string(filepath.Separator)
	if err := ValidateAuthSavePath(dir+sep+"."+sep+"inside.json", dir); err != nil {
		t.Fatal(err)
	}
	if err := ValidateAuthSavePath(dir+sep+"alias"+sep+".."+sep+"inside.json", dir); err == nil {
		t.Fatal("parent traversal could cross a symlink")
	}
}

func TestRejectedAuthLinkOmitsCredentialName(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(t.TempDir(), "target")
	if err := os.WriteFile(target, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "private-identifier.json")
	if err := os.Symlink(target, path); err != nil {
		t.Skip(err)
	}
	hook := setupInfoTestLoggerHook(t)
	if _, err := ReadAuthFileInDir(path, dir); err == nil {
		t.Fatal("accepted external symlink")
	}
	if entry := hook.LastEntry(); entry == nil || strings.Contains(entry.Message, "private-identifier") {
		t.Fatal("expected warning without a credential name")
	}
}
