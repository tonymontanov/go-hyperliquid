package ws

import (
	"context"
	"errors"
	"github.com/gorilla/websocket"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestStartAfterCloseDoesNotLaunchSupervisor(t *testing.T) {
	var conn *Conn = NewConn(Config{}, nil, nil)
	conn.Close()
	conn.Start(context.Background())
	conn.mu.RLock()
	defer conn.mu.RUnlock()
	if conn.cancel != nil {
		t.Fatal("closed connection started supervisor")
	}
}

func TestCloseInterruptsUpgrade(t *testing.T) {
	var entered chan struct{} = make(chan struct{})
	var left chan struct{} = make(chan struct{})
	var release chan struct{} = make(chan struct{})
	var server *httptest.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(entered)
		select {
		case <-r.Context().Done():
			close(left)
		case <-release:
		}
	}))
	defer server.Close()
	defer close(release)
	var conn *Conn = NewConn(Config{URL: "ws" + strings.TrimPrefix(server.URL, "http"), HandshakeTimeout: time.Minute}, nil, nil)
	conn.Start(context.Background())
	defer conn.Close()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("missing upgrade")
	}
	conn.Close()
	select {
	case <-left:
	case <-time.After(time.Second):
		t.Fatal("upgrade still blocked after Close")
	}
}

func TestCloseWakesSentPost(t *testing.T) {
	var received chan struct{} = make(chan struct{})
	var onText = func(_ *websocket.Conn, frame string) {
		if strings.Contains(frame, "fixture") {
			close(received)
		}
	}
	var mock = newMockServer(t, onText)
	var conn *Conn = NewConn(testConfig(mock.url()), nil, nil)
	var ctx, cancel = context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	conn.Start(ctx)
	defer conn.Close()
	if err := conn.EnsureReady(ctx); err != nil {
		t.Fatal(err)
	}
	var result chan error = make(chan error, 1)
	go func() { var _, err = conn.Post(ctx, "fixture", []byte(`{}`), time.Minute); result <- err }()
	select {
	case <-received:
	case <-ctx.Done():
		t.Fatal("server did not receive request")
	}
	conn.Close()
	select {
	case err := <-result:
		if !errors.Is(err, ErrConnClosed) && !errors.Is(err, ErrDisconnected) {
			t.Fatalf("post: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("post still waiting")
	}
	if conn.IsConnected() {
		t.Fatal("closed socket is visible")
	}
}

func TestCloseWhileResetCallbackWaits(t *testing.T) {
	var peerClosed chan struct{} = make(chan struct{})
	var server *httptest.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var upgrader websocket.Upgrader
		var peer, err = upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer peer.Close()
		_, _, _ = peer.ReadMessage()
		close(peerClosed)
	}))
	defer server.Close()
	var conn *Conn = NewConn(testConfig("ws"+strings.TrimPrefix(server.URL, "http")), nil, nil)
	var entered chan struct{} = make(chan struct{})
	var release chan struct{} = make(chan struct{})
	var stopped chan struct{} = make(chan struct{})
	defer close(release)
	var err error = conn.Subscribe(&Subscription{Key: "fixture", Payload: []byte("{}"), Handler: func([]byte) {}, Reset: func() { close(entered); <-release }})
	if err != nil {
		t.Fatal(err)
	}
	conn.Start(context.Background())
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("missing reset")
	}
	go func() { conn.Close(); close(stopped) }()
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("Close blocked by subscriber")
	}
	if conn.IsConnected() {
		t.Fatal("socket published during reset")
	}
	select {
	case <-peerClosed:
	case <-time.After(time.Second):
		t.Fatal("unpublished socket still open during reset")
	}

}

func TestResetCanRemoveSubscriptionBeforeReplay(t *testing.T) {
	var frames chan string = make(chan string, 16)
	var onText = func(_ *websocket.Conn, frame string) { frames <- frame }
	var mock = newMockServer(t, onText)
	var conn *Conn = NewConn(testConfig(mock.url()), nil, nil)
	var sub *Subscription = &Subscription{Key: "fixture", Payload: []byte(`{"type":"fixture"}`), Handler: func([]byte) {}}
	sub.Reset = func() {
		if err := conn.Unsubscribe(sub); err != nil {
			t.Error(err)
		}
	}
	if err := conn.Subscribe(sub); err != nil {
		t.Fatal(err)
	}
	conn.Start(context.Background())
	defer conn.Close()
	var deadline *time.Timer = time.NewTimer(time.Second)
	defer deadline.Stop()
	for {
		select {
		case frame := <-frames:
			if strings.Contains(frame, "fixture") && strings.Contains(frame, `"subscribe"`) {
				t.Fatalf("removed subscription reached server: %s", frame)
			}
			if strings.Contains(frame, "ping") {
				return
			}
		case <-deadline.C:
			t.Fatal("missing keepalive after replay")
		}
	}
}
