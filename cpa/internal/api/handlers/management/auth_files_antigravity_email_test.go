package management

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/MoeForge/moego/json"
	"github.com/gin-gonic/gin"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	coreauth "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/auth"
)

func TestRequestAntigravityTokenLegacyV0RejectsUnsafeEmail(t *testing.T) {
	gin.SetMode(gin.TestMode)

	origFactory := newAntigravityOAuthService
	newAntigravityOAuthService = func(*config.Config) antigravityOAuthService {
		return &stubAntigravityProjectOAuthService{email: "../outside@example.com", projectID: "ag-proj-unsafe"}
	}
	t.Cleanup(func() { newAntigravityOAuthService = origFactory })

	authDir := t.TempDir()
	manager := coreauth.NewManager(nil, nil, nil)
	h := NewHandlerWithoutConfigFilePath(&config.Config{AuthDir: authDir}, manager)

	router := gin.New()
	router.GET("/v0/management/antigravity-auth-url", h.RequestAntigravityToken)
	router.GET("/status", h.GetAuthStatus)

	startRec := httptest.NewRecorder()
	router.ServeHTTP(startRec, httptest.NewRequest(http.MethodGet, "/v0/management/antigravity-auth-url", nil))
	if startRec.Code != http.StatusOK {
		t.Fatalf("legacy RequestAntigravityToken status = %d, body = %s", startRec.Code, startRec.Body.String())
	}
	var startResp struct {
		State string `json:"state"`
	}
	if errUnmarshal := json.Unmarshal(startRec.Body.Bytes(), &startResp); errUnmarshal != nil {
		t.Fatalf("unmarshal legacy start response: %v", errUnmarshal)
	}
	t.Cleanup(func() { CancelOAuthSession(startResp.State) })

	if _, errCb := WriteOAuthCallbackFileForPendingSession(authDir, "antigravity", startResp.State, "unsafe-code", ""); errCb != nil {
		t.Fatalf("write callback file: %v", errCb)
	}

	statusResp := waitForOAuthStatus(t, router, startResp.State)
	if statusResp.Status != "error" || statusResp.Error != "Failed to fetch user info" {
		t.Fatalf("status = %#v, want status=error error=%q", statusResp, "Failed to fetch user info")
	}
	entries, errReadDir := os.ReadDir(authDir)
	if errReadDir != nil {
		t.Fatalf("read authDir: %v", errReadDir)
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".json") {
			t.Fatalf("unexpected credential file persisted for unsafe email: %s", entry.Name())
		}
	}
	if registered := manager.List(); len(registered) != 0 {
		t.Fatalf("expected no registered auth for unsafe email, got %d", len(registered))
	}
}
