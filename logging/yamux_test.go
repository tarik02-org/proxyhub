package logging

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/hashicorp/yamux"
	"github.com/tarik02/proxyhub/wsstream"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestYamuxLoggerPeerDisconnect(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		end          func(*websocket.Conn) error
		isDisconnect bool
		warnings     int
	}{
		"without close frame": {
			end:          func(conn *websocket.Conn) error { return conn.NetConn().Close() },
			isDisconnect: true,
		},
		"with close frame": {
			end: func(conn *websocket.Conn) error {
				return conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
			},
			isDisconnect: true,
		},
		"protocol error": {
			end: func(conn *websocket.Conn) error {
				return conn.WriteMessage(websocket.BinaryMessage, []byte(strings.Repeat("x", 12)))
			},
			warnings: 1,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			core, logs := observer.New(zap.DebugLevel)
			acceptErr := make(chan error, 1)

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				upgrader := websocket.Upgrader{}
				conn, err := upgrader.Upgrade(w, r, nil)
				if err != nil {
					acceptErr <- err
					return
				}
				defer conn.Close()

				config := yamux.DefaultConfig()
				ConfigureYamuxLogger(config, zap.New(core))
				session, err := yamux.Client(wsstream.New(conn), config)
				if err != nil {
					acceptErr <- err
					return
				}
				_, err = session.AcceptStream()
				acceptErr <- err
			}))
			defer server.Close()

			conn, res, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), nil)
			if err != nil {
				t.Fatalf("Dial() error = %v", err)
			}
			_ = res.Body.Close()
			defer conn.Close()

			if err := tc.end(conn); err != nil {
				t.Fatalf("end() error = %v", err)
			}

			if err := <-acceptErr; wsstream.IsDisconnect(err) != tc.isDisconnect {
				t.Errorf("IsDisconnect(%v) = %v, want %v", err, !tc.isDisconnect, tc.isDisconnect)
			}

			warnings := logs.Filter(func(e observer.LoggedEntry) bool { return e.Level >= zap.WarnLevel }).All()
			if len(warnings) != tc.warnings {
				t.Errorf("warnings = %v, want %d", warnings, tc.warnings)
			}
		})
	}
}
