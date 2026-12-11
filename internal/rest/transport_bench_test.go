package rest

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type fixtureTransport struct{}

func (fixtureTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("{}")), Header: make(http.Header)}, nil
}
func BenchmarkPostTransport(b *testing.B) {
	var client *Client = NewClient(Config{BaseURL: "http://fixture.invalid", HTTPClient: &http.Client{Transport: fixtureTransport{}}}, nil)
	defer client.Close()
	var body []byte = []byte("{}")
	var bounded context.Context
	var cancel context.CancelFunc
	bounded, cancel = context.WithCancel(context.Background())
	defer cancel()
	for _, tc := range []struct {
		name string
		ctx  context.Context
	}{{"Background", context.Background()}, {"Cancelable", bounded}} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				var err error
				_, err = client.PostExchange(tc.ctx, body, RequestMeta{})
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
