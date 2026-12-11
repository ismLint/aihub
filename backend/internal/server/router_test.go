package server

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type routerPinger struct{}

func (routerPinger) Ping(context.Context) error { return nil }

func TestRouterEndpoints(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(httptest.NewRecorder(), nil))
	server := httptest.NewServer(NewRouter(routerPinger{}, logger))
	defer server.Close()
	for _, path := range []string{"/health", "/ready", "/api/v1"} {
		response, err := http.Get(server.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		response.Body.Close()
		if response.StatusCode != http.StatusOK {
			t.Fatalf("GET %s status = %d", path, response.StatusCode)
		}
		if response.Header.Get("X-Request-ID") == "" {
			t.Fatalf("GET %s has no request id", path)
		}
	}
}

func TestHTTPServerTimeouts(t *testing.T) {
	server := NewHTTPServer(":0", time.Second, time.Second, time.Second, time.Second, http.NewServeMux())
	if server.ReadTimeout != time.Second || server.ReadHeaderTimeout != time.Second || server.WriteTimeout != time.Second || server.IdleTimeout != time.Second {
		t.Fatal("HTTP server timeouts were not configured")
	}
}
