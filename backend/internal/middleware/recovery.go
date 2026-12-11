package middleware

import (
	"log/slog"
	"net/http"

	"github.com/ismlint/aihub/backend/internal/response"
)

func Recovery(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if recovered := recover(); recovered != nil {
					logger.ErrorContext(r.Context(), "panic recovered", "request_id", ID(r.Context()))
					response.ErrorJSON(w, http.StatusInternalServerError, "internal_error", "Internal server error", ID(r.Context()))
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
