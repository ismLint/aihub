package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/ismlint/aihub/backend/internal/auth"
	"github.com/ismlint/aihub/backend/internal/domain"
	"github.com/ismlint/aihub/backend/internal/middleware"
	"github.com/ismlint/aihub/backend/internal/password"
	"github.com/ismlint/aihub/backend/internal/repository"
	"github.com/ismlint/aihub/backend/internal/users"
)

type profileUsers struct {
	user      domain.User
	hash      string
	updateErr error
	deletedID uuid.UUID
}

func (f *profileUsers) Create(context.Context, domain.User, string) (domain.User, error) {
	return f.user, nil
}
func (f *profileUsers) GetByID(context.Context, uuid.UUID) (domain.User, error) { return f.user, nil }
func (f *profileUsers) GetByEmail(context.Context, string) (repository.UserCredential, error) {
	return repository.UserCredential{User: f.user, PasswordHash: f.hash}, nil
}
func (f *profileUsers) GetCredentialByID(context.Context, uuid.UUID) (repository.UserCredential, error) {
	return repository.UserCredential{User: f.user, PasswordHash: f.hash}, nil
}
func (f *profileUsers) UpdateProfile(_ context.Context, _ uuid.UUID, username, email *string) (domain.User, error) {
	if f.updateErr != nil {
		return domain.User{}, f.updateErr
	}
	if username != nil {
		f.user.Username = *username
	}
	if email != nil {
		f.user.Email = *email
	}
	return f.user, nil
}
func (f *profileUsers) UpdatePassword(_ context.Context, _ uuid.UUID, hash string) error {
	f.hash = hash
	return nil
}
func (f *profileUsers) Delete(_ context.Context, id uuid.UUID) error {
	f.deletedID = id
	return nil
}

type profileSessions struct{ revoked bool }

func (profileSessions) Create(context.Context, repository.Session) error { return nil }
func (profileSessions) Rotate(context.Context, []byte, repository.Session) (uuid.UUID, error) {
	return uuid.Nil, nil
}
func (profileSessions) Revoke(context.Context, uuid.UUID, uuid.UUID) error { return nil }
func (f *profileSessions) RevokeOtherSessions(context.Context, uuid.UUID, uuid.UUID) error {
	f.revoked = true
	return nil
}

func TestUserProfileHTTPHandlers(t *testing.T) {
	userID, sessionID := uuid.New(), uuid.New()
	hash, err := password.Hash("OldPassword123!")
	if err != nil {
		t.Fatal(err)
	}
	repo := &profileUsers{user: domain.User{ID: userID, Username: "testuser", Email: "test@example.com", CreatedAt: time.Now()}, hash: hash}
	sessions := &profileSessions{}
	service := users.NewService(repo, sessions)
	handler := NewUserHandler(service)
	manager, err := auth.NewTokenManager(auth.TokenConfig{Secret: "01234567890123456789012345678901", Issuer: "issuer", Audience: "audience", AccessTTL: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	token, _, err := manager.IssueAccess(userID, sessionID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	protected := middleware.Authenticate(manager)
	request := func(method, path, body string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+token)
		protected(http.HandlerFunc(handler.Profile)).ServeHTTP(recorder, r)
		return recorder
	}
	unauthorized := httptest.NewRecorder()
	protected(http.HandlerFunc(handler.Profile)).ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/users/me", nil))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized profile status = %d", unauthorized.Code)
	}
	get := request(http.MethodGet, "/users/me", "")
	if get.Code != http.StatusOK || strings.Contains(get.Body.String(), "password_hash") {
		t.Fatalf("profile response = %d %s", get.Code, get.Body.String())
	}
	patch := request(http.MethodPatch, "/users/me", `{"email":"NEW@EXAMPLE.COM"}`)
	if patch.Code != http.StatusOK || !strings.Contains(patch.Body.String(), "new@example.com") {
		t.Fatalf("profile patch response = %d %s", patch.Code, patch.Body.String())
	}
	repo.updateErr = repository.ErrConflict
	duplicate := request(http.MethodPatch, "/users/me", `{"username":"other"}`)
	if duplicate.Code != http.StatusConflict {
		t.Fatalf("duplicate profile status = %d", duplicate.Code)
	}
	repo.updateErr = nil
	passwordRecorder := httptest.NewRecorder()
	passwordRequest := httptest.NewRequest(http.MethodPatch, "/users/me/password", strings.NewReader(`{"current_password":"wrong","new_password":"NewSecurePassword456!"}`))
	passwordRequest.Header.Set("Authorization", "Bearer "+token)
	protected(http.HandlerFunc(handler.Password)).ServeHTTP(passwordRecorder, passwordRequest)
	if passwordRecorder.Code != http.StatusUnauthorized {
		t.Fatalf("wrong password status = %d", passwordRecorder.Code)
	}
	deleteRecorder := httptest.NewRecorder()
	deleteRequest := httptest.NewRequest(http.MethodDelete, "/users/me", strings.NewReader(`{"id":"`+uuid.NewString()+`"}`))
	deleteRequest.Header.Set("Authorization", "Bearer "+token)
	protected(http.HandlerFunc(handler.Delete)).ServeHTTP(deleteRecorder, deleteRequest)
	if deleteRecorder.Code != http.StatusOK || repo.deletedID != userID {
		t.Fatalf("delete response = %d %s, deleted id = %s", deleteRecorder.Code, deleteRecorder.Body.String(), repo.deletedID)
	}
}

func TestUserPasswordChangeHTTP(t *testing.T) {
	userID, sessionID := uuid.New(), uuid.New()
	hash, _ := password.Hash("OldPassword123!")
	repo := &profileUsers{user: domain.User{ID: userID}, hash: hash}
	sessions := &profileSessions{}
	handler := NewUserHandler(users.NewService(repo, sessions))
	manager, _ := auth.NewTokenManager(auth.TokenConfig{Secret: "01234567890123456789012345678901", Issuer: "issuer", Audience: "audience", AccessTTL: time.Minute})
	token, _, _ := manager.IssueAccess(userID, sessionID, time.Now())
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPatch, "/users/me/password", strings.NewReader(`{"current_password":"OldPassword123!","new_password":"NewSecurePassword456!"}`))
	request.Header.Set("Authorization", "Bearer "+token)
	middleware.Authenticate(manager)(http.HandlerFunc(handler.Password)).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK || !sessions.revoked {
		t.Fatalf("password change response = %d %s, revoked=%v", recorder.Code, recorder.Body.String(), sessions.revoked)
	}
	if _, err := password.Verify(repo.hash, "NewSecurePassword456!"); err != nil {
		t.Fatal(err)
	}
}
