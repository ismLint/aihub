package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type TokenConfig struct {
	Secret    string
	Issuer    string
	Audience  string
	AccessTTL time.Duration
}

type TokenManager struct {
	secret    []byte
	issuer    string
	audience  string
	accessTTL time.Duration
}

type AccessClaims struct {
	UserID    uuid.UUID
	SessionID uuid.UUID
	ExpiresAt time.Time
}

func NewTokenManager(config TokenConfig) (*TokenManager, error) {
	if len([]byte(config.Secret)) < 32 {
		return nil, errors.New("auth: JWT secret must be at least 32 bytes")
	}
	if config.Issuer == "" || config.Audience == "" || config.AccessTTL <= 0 {
		return nil, errors.New("auth: invalid JWT configuration")
	}
	return &TokenManager{secret: []byte(config.Secret), issuer: config.Issuer, audience: config.Audience, accessTTL: config.AccessTTL}, nil
}

func (m *TokenManager) IssueAccess(userID, sessionID uuid.UUID, now time.Time) (string, time.Time, error) {
	if userID == uuid.Nil || sessionID == uuid.Nil {
		return "", time.Time{}, errors.New("auth: invalid token identity")
	}
	now = now.UTC().Truncate(time.Second)
	expiresAt := now.Add(m.accessTTL)
	claims := jwt.RegisteredClaims{
		Issuer:    m.issuer,
		Subject:   userID.String(),
		Audience:  jwt.ClaimStrings{m.audience},
		ExpiresAt: jwt.NewNumericDate(expiresAt),
		IssuedAt:  jwt.NewNumericDate(now),
		ID:        sessionID.String(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign access token: %w", err)
	}
	return signed, expiresAt, nil
}

func (m *TokenManager) ValidateAccess(tokenString string) (AccessClaims, error) {
	var claims jwt.RegisteredClaims
	parser := jwt.NewParser(jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithIssuer(m.issuer), jwt.WithAudience(m.audience), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	token, err := parser.ParseWithClaims(tokenString, &claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return m.secret, nil
	})
	if err != nil || !token.Valid {
		return AccessClaims{}, errors.New("auth: invalid access token")
	}
	userID, err := uuid.Parse(claims.Subject)
	if err != nil || userID == uuid.Nil {
		return AccessClaims{}, errors.New("auth: invalid access subject")
	}
	sessionID, err := uuid.Parse(claims.ID)
	if err != nil || sessionID == uuid.Nil || claims.ExpiresAt == nil {
		return AccessClaims{}, errors.New("auth: invalid access session")
	}
	return AccessClaims{UserID: userID, SessionID: sessionID, ExpiresAt: claims.ExpiresAt.Time}, nil
}

func NewRefreshToken() (string, error) {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", fmt.Errorf("generate refresh token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}

func HashRefreshToken(token string) []byte {
	hash := sha256.Sum256([]byte(token))
	return hash[:]
}
