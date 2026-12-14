package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/ismlint/aihub/backend/internal/auth"
	"github.com/ismlint/aihub/backend/internal/domain"
	"github.com/ismlint/aihub/backend/internal/middleware"
	"github.com/ismlint/aihub/backend/internal/password"
	"github.com/ismlint/aihub/backend/internal/repository"
)

type handlerUsers struct{ err error }

func (f handlerUsers) Create(_ context.Context, user domain.User, _ string) (domain.User, error) {
	if f.err != nil {
		return domain.User{}, f.err
	}
	user.ID = uuid.New()
	return user, nil
}

type authHandlerUsers struct {
	user domain.User
	hash string
}

func (f authHandlerUsers) Create(context.Context, domain.User, string) (domain.User, error) {
	return domain.User{}, errors.New("not used")
}
func (f authHandlerUsers) GetByID(context.Context, uuid.UUID) (domain.User, error) {
	return f.user, nil
}
func (f authHandlerUsers) GetByEmail(context.Context, string) (repository.UserCredential, error) {
	return repository.UserCredential{User: f.user, PasswordHash: f.hash}, nil
}
func (f authHandlerUsers) GetCredentialByID(context.Context, uuid.UUID) (repository.UserCredential, error) {
	return repository.UserCredential{User: f.user, PasswordHash: f.hash}, nil
}
func (f authHandlerUsers) UpdateProfile(context.Context, uuid.UUID, *string, *string) (domain.User, error) {
	return f.user, nil
}
func (authHandlerUsers) UpdatePassword(context.Context, uuid.UUID, string) error { return nil }
func (authHandlerUsers) Delete(context.Context, uuid.UUID) error                 { return nil }

type authHandlerSessions struct {
	mu       sync.Mutex
	sessions map[string]repository.Session
	revoked  map[uuid.UUID]bool
}

func newAuthHandlerSessions() *authHandlerSessions {
	return &authHandlerSessions{sessions: map[string]repository.Session{}, revoked: map[uuid.UUID]bool{}}
}
func (f *authHandlerSessions) Create(_ context.Context, session repository.Session) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sessions[string(session.RefreshTokenHash)] = session
	return nil
}
func (f *authHandlerSessions) Rotate(_ context.Context, oldHash []byte, replacement repository.Session) (uuid.UUID, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	old, ok := f.sessions[string(oldHash)]
	if !ok || f.revoked[old.ID] || !old.ExpiresAt.After(time.Now()) {
		return uuid.Nil, repository.ErrInvalidSession
	}
	f.revoked[old.ID] = true
	replacement.UserID, replacement.FamilyID = old.UserID, old.FamilyID
	f.sessions[string(replacement.RefreshTokenHash)] = replacement
	return old.UserID, nil
}
func (f *authHandlerSessions) Revoke(_ context.Context, sessionID, _ uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.revoked[sessionID] = true
	return nil
}
func (f *authHandlerSessions) RevokeOtherSessions(_ context.Context, userID, exceptSessionID uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, session := range f.sessions {
		if session.UserID == userID && session.ID != exceptSessionID {
			f.revoked[session.ID] = true
		}
	}
	return nil
}
func (handlerUsers) GetByID(context.Context, uuid.UUID) (domain.User, error) {
	return domain.User{}, repository.ErrNotFound
}
func (handlerUsers) GetByEmail(context.Context, string) (repository.UserCredential, error) {
	return repository.UserCredential{}, repository.ErrNotFound
}
func (handlerUsers) GetCredentialByID(context.Context, uuid.UUID) (repository.UserCredential, error) {
	return repository.UserCredential{}, repository.ErrNotFound
}
func (handlerUsers) UpdateProfile(context.Context, uuid.UUID, *string, *string) (domain.User, error) {
	return domain.User{}, repository.ErrNotFound
}
func (handlerUsers) UpdatePassword(context.Context, uuid.UUID, string) error {
	return repository.ErrNotFound
}
func (handlerUsers) Delete(context.Context, uuid.UUID) error { return repository.ErrNotFound }

func TestRegisterHandler(t *testing.T) {
	service := auth.NewService(handlerUsers{})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(`{"username":"testuser","email":"TEST@example.com","password":"SecurePassword123!"}`))
	recorder := httptest.NewRecorder()
	Register(service)(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	body := recorder.Body.String()
	if strings.Contains(body, "password") || strings.Contains(body, "password_hash") || strings.Contains(body, "SecurePassword123!") {
		t.Fatalf("response contains sensitive password data: %s", body)
	}
}

func TestRegisterHandlerInvalidJSONAndInternalError(t *testing.T) {
	service := auth.NewService(handlerUsers{err: errors.New("database unavailable")})
	for _, body := range []string{"{", `{"username":"testuser","email":"test@example.com","password":"SecurePassword123!","password_hash":"bad"}`} {
		recorder := httptest.NewRecorder()
		Register(service)(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(body)))
		if recorder.Code != http.StatusBadRequest {
			t.Errorf("invalid request status = %d", recorder.Code)
		}
	}
	recorder := httptest.NewRecorder()
	Register(service)(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(`{"username":"testuser","email":"test@example.com","password":"SecurePassword123!"}`)))
	if recorder.Code != http.StatusInternalServerError || strings.Contains(recorder.Body.String(), "database unavailable") {
		t.Fatalf("internal error response = %d %s", recorder.Code, recorder.Body.String())
	}
}

func TestAuthenticationHTTPHandlers(t *testing.T) {
	user := domain.User{ID: uuid.New(), Username: "testuser", Email: "test@example.com", CreatedAt: time.Now()}
	hash, err := password.Hash("SecurePassword123!")
	if err != nil {
		t.Fatal(err)
	}
	manager, err := auth.NewTokenManager(auth.TokenConfig{Secret: "01234567890123456789012345678901", Issuer: "issuer", Audience: "audience", AccessTTL: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	service := auth.NewSessionService(authHandlerUsers{user: user, hash: hash}, newAuthHandlerSessions(), manager, time.Hour)
	handler := NewAuthHandler(service)
	login := httptest.NewRecorder()
	handler.Login(login, httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"test@example.com","password":"SecurePassword123!"}`)))
	if login.Code != http.StatusOK || strings.Contains(login.Body.String(), "password_hash") || strings.Contains(login.Body.String(), "SecurePassword123!") {
		t.Fatalf("login response = %d %s", login.Code, login.Body.String())
	}
	invalid := httptest.NewRecorder()
	handler.Login(invalid, httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"test@example.com","password":"wrong-password"}`)))
	if invalid.Code != http.StatusUnauthorized {
		t.Fatalf("invalid credentials status = %d", invalid.Code)
	}
	missing := httptest.NewRecorder()
	handler.Login(missing, httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"test@example.com"}`)))
	if missing.Code != http.StatusBadRequest {
		t.Fatalf("missing field status = %d", missing.Code)
	}
	refreshToken := extractJSONField(t, login.Body.String(), "refreshToken")
	refresh := httptest.NewRecorder()
	handler.Refresh(refresh, httptest.NewRequest(http.MethodPost, "/refresh", strings.NewReader(`{"refresh_token":"`+refreshToken+`"}`)))
	if refresh.Code != http.StatusOK {
		t.Fatalf("refresh status = %d body=%s", refresh.Code, refresh.Body.String())
	}
	accessToken := extractJSONField(t, login.Body.String(), "accessToken")
	protected := middleware.Authenticate(manager)(http.HandlerFunc(handler.Me))
	me := httptest.NewRecorder()
	meRequest := httptest.NewRequest(http.MethodGet, "/me", nil)
	meRequest.Header.Set("Authorization", "Bearer "+accessToken)
	protected.ServeHTTP(me, meRequest)
	if me.Code != http.StatusOK || !strings.Contains(me.Body.String(), "test@example.com") {
		t.Fatalf("me response = %d %s", me.Code, me.Body.String())
	}
	unauthenticated := httptest.NewRecorder()
	protected.ServeHTTP(unauthenticated, httptest.NewRequest(http.MethodGet, "/me", nil))
	if unauthenticated.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated /me status = %d", unauthenticated.Code)
	}
}

func extractJSONField(t *testing.T, body, field string) string {
	t.Helper()
	needle := `"` + field + `":"`
	start := strings.Index(body, needle)
	if start < 0 {
		t.Fatalf("field %s missing from %s", field, body)
	}
	start += len(needle)
	end := strings.Index(body[start:], `"`)
	if end < 0 {
		t.Fatalf("field %s was not terminated", field)
	}
	return body[start : start+end]
}
