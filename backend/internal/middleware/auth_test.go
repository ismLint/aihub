package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/ismlint/aihub/backend/internal/auth"
)

func TestAuthenticateMiddleware(t *testing.T) {
	manager, err := auth.NewTokenManager(auth.TokenConfig{Secret: "01234567890123456789012345678901", Issuer: "issuer", Audience: "audience", AccessTTL: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	userID, sessionID := uuid.New(), uuid.New()
	token, _, err := manager.IssueAccess(userID, sessionID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	protected := Authenticate(manager)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		identity, ok := CurrentIdentity(r.Context())
		if !ok || identity.UserID != userID || identity.SessionID != sessionID {
			t.Fatal("identity was not propagated")
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, header := range []string{"", "Basic token", "Bearer invalid"} {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Header.Set("Authorization", header)
		protected.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusUnauthorized {
			t.Errorf("header %q status = %d", header, recorder.Code)
		}
	}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	protected.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("valid token status = %d", recorder.Code)
	}
}
