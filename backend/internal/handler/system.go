package handler

import (
	"context"
	"net/http"

	"github.com/ismlint/aihub/backend/internal/middleware"
	"github.com/ismlint/aihub/backend/internal/response"
)

type Pinger interface{ Ping(context.Context) error }

func Health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.ErrorJSON(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed", middleware.ID(r.Context()))
		return
	}
	response.Data(w, http.StatusOK, map[string]string{"status": "ok"})
}

func Ready(db Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			response.ErrorJSON(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed", middleware.ID(r.Context()))
			return
		}
		if err := db.Ping(r.Context()); err != nil {
			response.ErrorJSON(w, http.StatusServiceUnavailable, "not_ready", "Service is not ready", middleware.ID(r.Context()))
			return
		}
		response.Data(w, http.StatusOK, map[string]string{"status": "ready"})
	}
}

func Versioned(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.ErrorJSON(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed", middleware.ID(r.Context()))
		return
	}
	response.Data(w, http.StatusOK, map[string]string{"service": "aihub-api", "version": "v1"})
}
