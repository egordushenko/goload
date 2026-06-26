package httpclient_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/egordushenko/goload/internal/httpclient"
)

func TestDoCapturesStatusLatencyAndBytes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s", r.Method)
		}
		if r.Header.Get("Authorization") != "Bearer abc" {
			t.Fatalf("authorization = %q", r.Header.Get("Authorization"))
		}
		body, _ := io.ReadAll(r.Body)
		if string(body) != `{"ok":true}` {
			t.Fatalf("body = %s", body)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("created"))
	}))
	defer srv.Close()

	c := httpclient.New(httpclient.Config{Timeout: time.Second})
	res := c.Do(context.Background(), httpclient.Request{
		Method:  http.MethodPost,
		URL:     srv.URL,
		Headers: map[string]string{"Authorization": "Bearer abc"},
		Body:    []byte(`{"ok":true}`),
	})

	if res.Err != nil {
		t.Fatalf("Do returned error: %v", res.Err)
	}
	if res.StatusCode != http.StatusCreated || res.BytesIn != int64(len("created")) || res.Latency == 0 {
		t.Fatalf("unexpected result: %+v", res)
	}
	if string(res.Body) != "created" {
		t.Fatalf("body = %q", res.Body)
	}
}

func TestDoCapturesTransportError(t *testing.T) {
	c := httpclient.New(httpclient.Config{Timeout: 10 * time.Millisecond})
	res := c.Do(context.Background(), httpclient.Request{Method: http.MethodGet, URL: "http://127.0.0.1:1"})
	if res.Err == nil {
		t.Fatalf("expected transport error, got %+v", res)
	}
	if res.Timestamp.IsZero() || res.Latency == 0 {
		t.Fatalf("expected timestamp and latency, got %+v", res)
	}
}
