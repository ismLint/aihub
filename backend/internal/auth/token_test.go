package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func testTokenManager(t *testing.T) *TokenManager {
	t.Helper()
	manager, err := NewTokenManager(TokenConfig{Secret: "01234567890123456789012345678901", Issuer: "test-issuer", Audience: "test-audience", AccessTTL: 15 * time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	return manager
}

func TestAccessTokenValidation(t *testing.T) {
	manager := testTokenManager(t)
	userID, sessionID := uuid.New(), uuid.New()
	token, expiresAt, err := manager.IssueAccess(userID, sessionID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	claims, err := manager.ValidateAccess(token)
	if err != nil || claims.UserID != userID || claims.SessionID != sessionID || !claims.ExpiresAt.Equal(expiresAt) {
		t.Fatalf("claims = %+v, error = %v", claims, err)
	}
	if _, err := manager.ValidateAccess(token + "tampered"); err == nil {
		t.Fatal("tampered token was accepted")
	}
}

func TestAccessTokenRejectsExpiredIssuerAudienceAndAlgorithm(t *testing.T) {
	manager := testTokenManager(t)
	userID, sessionID := uuid.New(), uuid.New()
	expired, _, err := manager.IssueAccess(userID, sessionID, time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := manager.ValidateAccess(expired); err == nil {
		t.Fatal("expired token was accepted")
	}
	other, err := NewTokenManager(TokenConfig{Secret: "01234567890123456789012345678901", Issuer: "other", Audience: "other", AccessTTL: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	wrongClaims, _, _ := other.IssueAccess(userID, sessionID, time.Now())
	if _, err := manager.ValidateAccess(wrongClaims); err == nil {
		t.Fatal("wrong issuer/audience token was accepted")
	}
	if _, err := manager.ValidateAccess(strings.Replace(wrongClaims, "eyJhbGciOiJIUzI1NiIs", "eyJhbGciOiJSUzI1NiIs", 1)); err == nil {
		t.Fatal("unexpected algorithm token was accepted")
	}
}

func TestRefreshTokenRandomnessAndHashing(t *testing.T) {
	first, err := NewRefreshToken()
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewRefreshToken()
	if err != nil {
		t.Fatal(err)
	}
	if first == second || len(HashRefreshToken(first)) != 32 || first == "" {
		t.Fatal("refresh tokens were not random/hashable")
	}
	if strings.ContainsAny(first, "+/") {
		t.Fatal("refresh token is not URL-safe")
	}
}
