package antigravity

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestCredentialFileNameConfinesProviderIdentity(t *testing.T) {
	for _, email := range []string{"user%tag+label@example.com", "user%2Fname@example.com"} {
		name := CredentialFileName(email)
		if !strings.Contains(name, email) || filepath.Base(name) != name || strings.ContainsAny(name, "/\\:\x00") {
			t.Fatalf("safe legacy email %q filename = %q", email, name)
		}
	}
	for _, email := range []string{"../../outside@example.com", `..\..\outside@example.com`, "user/name@example.com", "C:alternate@example.com", "null\x00@example.com"} {
		if name := CredentialFileName(email); name != "" {
			t.Fatalf("unsafe identity %q produced filename %q", email, name)
		}
	}
}
