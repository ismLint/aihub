package server

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/ismlint/aihub/backend/internal/handler"
	"github.com/ismlint/aihub/backend/internal/middleware"
)

func NewRouter(db handler.Pinger, logger *slog.Logger, authHandlers ...http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handler.Health)
	mux.HandleFunc("/ready", handler.Ready(db))
	mux.HandleFunc("/api/v1", handler.Versioned)
	mux.HandleFunc("/api/v1/", handler.Versioned)
	if len(authHandlers) > 0 && authHandlers[0] != nil {
		mux.Handle("/api/v1/auth/", http.StripPrefix("/api/v1/auth", authHandlers[0]))
	}
	if len(authHandlers) > 1 && authHandlers[1] != nil {
		mux.Handle("/api/v1/users/", http.StripPrefix("/api/v1/users", authHandlers[1]))
	}
	if len(authHandlers) > 2 && authHandlers[2] != nil {
		mux.Handle("/api/v1/providers/", http.StripPrefix("/api/v1/providers", authHandlers[2]))
	}
	if len(authHandlers) > 3 && authHandlers[3] != nil {
		mux.Handle("/api/v1/chat/", http.StripPrefix("/api/v1/chat", authHandlers[3]))
	}
	if len(authHandlers) > 4 && authHandlers[4] != nil {
		conversationHandler := http.StripPrefix("/api/v1/conversations", authHandlers[4])
		mux.Handle("/api/v1/conversations", conversationHandler)
		mux.Handle("/api/v1/conversations/", conversationHandler)
	}
	return middleware.RequestID(middleware.Logging(logger)(middleware.Recovery(logger)(mux)))
}

func NewHTTPServer(addr string, readTimeout, readHeaderTimeout, writeTimeout, idleTimeout time.Duration, router http.Handler) *http.Server {
	return &http.Server{Addr: addr, Handler: router, ReadTimeout: readTimeout, ReadHeaderTimeout: readHeaderTimeout, WriteTimeout: writeTimeout, IdleTimeout: idleTimeout}
}
