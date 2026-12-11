package rest

import (
	"context"
	"errors"
	"github.com/tonymontanov/go-hyperliquid/internal/hlerr"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestCloseCancelsRequest(t *testing.T) {
	var count atomic.Int32
	var entered chan struct{} = make(chan struct{})
	var release chan struct{} = make(chan struct{})
	var server *httptest.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if count.Add(1) == 1 {
			close(entered)
		}
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer server.Close()
	defer close(release)
	var client *Client = NewClient(Config{BaseURL: server.URL, HTTPClient: server.Client()}, nil)
	var request = func() (err error) {
		_, err = client.PostExchange(context.Background(), []byte("{}"), RequestMeta{})
		return err
	}
	var done chan error = make(chan error, 1)
	go func() { done <- request() }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("request did not reach server")
	}
	client.Close()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("pending request succeeded")
		}
	case <-time.After(time.Second):
		t.Fatal("request survived Close")
	}
	if request() == nil || count.Load() != 1 {
		t.Fatal("closed transport sent another request")
	}
}

func TestNilRequestContext(t *testing.T) {
	var client *Client = NewClient(Config{BaseURL: "http://fixture.invalid"}, nil)
	defer client.Close()
	var _, err = client.PostExchange(nil, nil, RequestMeta{})
	var sdkErr *hlerr.Error
	if !errors.As(err, &sdkErr) || sdkErr.Kind != hlerr.ErrorKindInvalidRequest {
		t.Fatalf("invalid context: %v", err)
	}
}
