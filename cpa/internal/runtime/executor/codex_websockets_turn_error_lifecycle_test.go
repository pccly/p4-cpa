package executor

import (
	"context"
	"errors"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	cliproxyexecutor "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/executor"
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
