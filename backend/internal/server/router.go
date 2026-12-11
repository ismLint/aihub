package server

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/ismlint/aihub/backend/internal/handler"
	"github.com/ismlint/aihub/backend/internal/middleware"
)

func NewRouter(db handler.Pinger, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handler.Health)
	mux.HandleFunc("/ready", handler.Ready(db))
	mux.HandleFunc("/api/v1", handler.Versioned)
	mux.HandleFunc("/api/v1/", handler.Versioned)
	return middleware.RequestID(middleware.Logging(logger)(middleware.Recovery(logger)(mux)))
}

func NewHTTPServer(addr string, readTimeout, readHeaderTimeout, writeTimeout, idleTimeout time.Duration, router http.Handler) *http.Server {
	return &http.Server{Addr: addr, Handler: router, ReadTimeout: readTimeout, ReadHeaderTimeout: readHeaderTimeout, WriteTimeout: writeTimeout, IdleTimeout: idleTimeout}
}
