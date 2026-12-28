package store

import (
	"path/filepath"
	"testing"

	cliproxyauth "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/auth"
)

func TestRemoteStoreConfinesCredentialSaveBeforeStaging(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "auths")
	for _, store := range []cliproxyauth.Store{&ObjectTokenStore{authDir: dir}, &PostgresStore{authDir: dir}} {
		auth := &cliproxyauth.Auth{ID: "outside.json", Disabled: true, Attributes: map[string]string{"path": filepath.Join(root, "outside.json")}}
		if _, err := store.Save(t.Context(), auth); err == nil {
			t.Errorf("%T accepted an outside path", store)
		}
	}
}
