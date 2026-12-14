package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/ismlint/aihub/backend/internal/auth"
	"github.com/ismlint/aihub/backend/internal/response"
)

type identityKey struct{}

type Identity struct {
	UserID    uuid.UUID
	SessionID uuid.UUID
}

func Authenticate(tokens *auth.TokenManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			parts := strings.Fields(r.Header.Get("Authorization"))
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				response.ErrorJSON(w, http.StatusUnauthorized, "unauthenticated", "Authentication required", ID(r.Context()))
				return
			}
			claims, err := tokens.ValidateAccess(parts[1])
			if err != nil {
				response.ErrorJSON(w, http.StatusUnauthorized, "unauthenticated", "Authentication required", ID(r.Context()))
				return
			}
			ctx := context.WithValue(r.Context(), identityKey{}, Identity{UserID: claims.UserID, SessionID: claims.SessionID})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func CurrentIdentity(ctx context.Context) (Identity, bool) {
	identity, ok := ctx.Value(identityKey{}).(Identity)
	return identity, ok
}
