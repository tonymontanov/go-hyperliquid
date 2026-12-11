package hyperliquid

import (
	"context"
	"errors"
	"github.com/tonymontanov/go-hyperliquid/internal/ws"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestCloseDuringFirstSubscriptionAndPost(t *testing.T) {
	var server *httptest.Server = httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	var cfg Config = DefaultConfig()
	cfg.WS.URL = "ws" + strings.TrimPrefix(server.URL, "http")
	var client, err = NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	var sub *ws.Subscription = &ws.Subscription{Key: "fixture", Payload: []byte("{}"), Handler: func([]byte) {}}
	var start chan struct{} = make(chan struct{})
	var wg sync.WaitGroup
	for _, run := range []func(){
		func() { _ = client.StreamConn().Subscribe(sub) },
		func() { _ = client.WarmUpPost(context.Background()) },
		func() { _ = client.Close() },
		func() { _ = client.Close() },
	} {
		wg.Add(1)
		go func() { defer wg.Done(); <-start; run() }()
	}
	close(start)
	var done chan struct{} = make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Close or warmup still blocked")
	}
	if err = client.StreamConn().Subscribe(sub); !errors.Is(err, ws.ErrConnClosed) {
		t.Fatalf("late subscribe: %v", err)
	}
	if err = client.WarmUpPost(context.Background()); !errors.Is(err, ws.ErrConnClosed) {
		t.Fatalf("late post warmup: %v", err)
	}
}
