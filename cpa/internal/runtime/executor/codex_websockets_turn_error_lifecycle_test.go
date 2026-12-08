package executor

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	cliproxyauth "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/auth"
	cliproxyexecutor "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/executor"
	sdktranslator "github.com/router-for-me/CLIProxyAPI/v8/sdk/translator"
)

type recordingTurnLifecycle struct {
	ended     []string
	turnEnded []string
}

func (*recordingTurnLifecycle) Bind(func() error) error { return nil }
func (l *recordingTurnLifecycle) End(reason string)     { l.ended = append(l.ended, reason) }
func (l *recordingTurnLifecycle) EndWebsocketTurn(_ context.Context, reason string) {
	l.turnEnded = append(l.turnEnded, reason)
}

func TestCodexWebsocketInvalidateKeepsTurnAttemptForDeliveredErrors(t *testing.T) {
	for _, tc := range []struct {
		name, reason string
		err          error
		wantTurnEnd  bool
	}{
		{"upstream error event", "upstream_error", errors.New("terminal failure"), true},
		{"send error returned to the caller", "send_error", errors.New("write failed"), true},
		{"send error retried by the executor", codexWebsocketSendRetryReason, errors.New("write failed"), false},
		{"closed without error", "duplex_closed", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			exec := NewCodexWebsocketsExecutor(&config.Config{})
			exec.store = &codexWebsocketSessionStore{sessions: make(map[string]*codexWebsocketSession)}
			sess := exec.getOrCreateSession("turn-lifecycle-session")
			conn := &websocket.Conn{}
			lifecycle := &recordingTurnLifecycle{}
			turnCtx := context.Background()
			sess.connMu.Lock()
			sess.sessionID = "turn-lifecycle-session"
			sess.conn = conn
			sess.lifecycle = lifecycle
			sess.turnContext = turnCtx
			sess.connMu.Unlock()

			exec.invalidateUpstreamConnWithoutDisconnectNotify(sess, conn, tc.reason, tc.err)

			if tc.wantTurnEnd {
				if len(lifecycle.turnEnded) != 1 || len(lifecycle.ended) != 0 {
					t.Fatalf("EndWebsocketTurn=%v End=%v; want the turn attempt preserved", lifecycle.turnEnded, lifecycle.ended)
				}
				return
			}
			if len(lifecycle.ended) != 1 || len(lifecycle.turnEnded) != 0 {
				t.Fatalf("EndWebsocketTurn=%v End=%v; want a plain End", lifecycle.turnEnded, lifecycle.ended)
			}
		})
	}
}

func TestCodexWebsocketSendRetryLeavesHomeTurnsToConductor(t *testing.T) {
	writeErr := errors.New("write failed")
	for _, tc := range []struct {
		name       string
		opts       cliproxyexecutor.Options
		err        error
		wantRetry  bool
		wantReason string
	}{
		{"direct retryable", cliproxyexecutor.Options{}, writeErr, true, codexWebsocketSendRetryReason},
		{"direct request scoped", cliproxyexecutor.Options{}, codexWebsocketMessageTooBigError{}, false, "send_error"},
		{"home retryable", cliproxyexecutor.Options{ExecutionLifecycle: &recordingTurnLifecycle{}}, writeErr, false, "send_error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			retry, reason := codexWebsocketSendRetry(tc.opts, tc.err)
			if retry != tc.wantRetry || reason != tc.wantReason {
				t.Fatalf("codexWebsocketSendRetry = %v, %q; want %v, %q", retry, reason, tc.wantRetry, tc.wantReason)
			}
		})
	}
}

func TestCodexWebsocketExecuteEmptyIncompleteKeepsTurnAttempt(t *testing.T) {
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, errUpgrade := upgrader.Upgrade(w, r, nil)
		if errUpgrade != nil {
			t.Errorf("upgrade websocket: %v", errUpgrade)
			return
		}
		defer func() { _ = conn.Close() }()
		if _, _, errRead := conn.ReadMessage(); errRead != nil {
			return
		}
		incomplete := []byte(`{"type":"response.incomplete","response":{"output":[],"usage":{"output_tokens":0}}}`)
		if errWrite := conn.WriteMessage(websocket.TextMessage, incomplete); errWrite != nil {
			t.Errorf("write incomplete response: %v", errWrite)
		}
		_, _, _ = conn.ReadMessage()
	}))
	defer server.Close()

	exec := NewCodexWebsocketsExecutor(&config.Config{SDKConfig: config.SDKConfig{DisableImageGeneration: config.DisableImageGenerationAll}})
	exec.store = &codexWebsocketSessionStore{sessions: make(map[string]*codexWebsocketSession)}
	auth := &cliproxyauth.Auth{ID: "auth-a", Provider: "codex", Attributes: map[string]string{"api_key": "sk-test", "base_url": server.URL}}
	req := cliproxyexecutor.Request{Model: "gpt-5-codex", Payload: []byte(`{"model":"gpt-5-codex","input":[{"type":"message","role":"user","content":"hello"}]}`)}
	lifecycle := &recordingTurnLifecycle{}
	opts := cliproxyexecutor.Options{
		SourceFormat:       sdktranslator.FromString("openai-response"),
		ResponseFormat:     sdktranslator.FromString("openai-response"),
		ExecutionLifecycle: lifecycle,
		Metadata: map[string]any{
			cliproxyexecutor.ExecutionSessionMetadataKey: "empty-incomplete",
		},
	}

	if _, errExecute := exec.Execute(context.Background(), auth, req, opts); errExecute == nil {
		t.Fatal("Execute() error = nil, want empty incomplete error")
	}
	if len(lifecycle.turnEnded) != 1 || lifecycle.turnEnded[0] != "terminal_empty_incomplete" || len(lifecycle.ended) != 0 {
		t.Fatalf("EndWebsocketTurn=%v End=%v; want the turn attempt preserved for the returned error", lifecycle.turnEnded, lifecycle.ended)
	}
}
