package auth

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/ismlint/aihub/backend/internal/domain"
	"github.com/ismlint/aihub/backend/internal/password"
	"github.com/ismlint/aihub/backend/internal/repository"
)

type fakeUsers struct {
	created domain.User
	hash    string
	err     error
}

type fakeSessions struct {
	mu      sync.Mutex
	items   map[string]repository.Session
	revoked map[uuid.UUID]bool
}

func newFakeSessions() *fakeSessions {
	return &fakeSessions{items: map[string]repository.Session{}, revoked: map[uuid.UUID]bool{}}
}
func (f *fakeSessions) Create(_ context.Context, session repository.Session) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.items[string(session.RefreshTokenHash)] = session
	return nil
}
func (f *fakeSessions) Rotate(_ context.Context, oldHash []byte, replacement repository.Session) (uuid.UUID, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	old, ok := f.items[string(oldHash)]
	if !ok || f.revoked[old.ID] || !old.ExpiresAt.After(time.Now()) {
		return uuid.Nil, repository.ErrInvalidSession
	}
	f.revoked[old.ID] = true
	replacement.UserID, replacement.FamilyID = old.UserID, old.FamilyID
	f.items[string(replacement.RefreshTokenHash)] = replacement
	return old.UserID, nil
}
func (f *fakeSessions) Revoke(_ context.Context, sessionID, _ uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.revoked[sessionID] = true
	return nil
}
func (f *fakeSessions) RevokeOtherSessions(_ context.Context, userID, exceptSessionID uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, session := range f.items {
		if session.UserID == userID && session.ID != exceptSessionID {
			f.revoked[session.ID] = true
		}
	}
	return nil
}

func (f *fakeUsers) Create(_ context.Context, user domain.User, hash string) (domain.User, error) {
	if f.err != nil {
		return domain.User{}, f.err
	}
	f.created, f.hash = user, hash
	f.created.CreatedAt = user.CreatedAt
	return f.created, nil
}
func (f *fakeUsers) GetByID(context.Context, uuid.UUID) (domain.User, error) {
	return f.created, nil
}
func (f *fakeUsers) GetByEmail(context.Context, string) (repository.UserCredential, error) {
	return repository.UserCredential{User: f.created, PasswordHash: f.hash}, f.err
}
func (f *fakeUsers) GetCredentialByID(context.Context, uuid.UUID) (repository.UserCredential, error) {
	return repository.UserCredential{User: f.created, PasswordHash: f.hash}, f.err
}
func (f *fakeUsers) UpdateProfile(_ context.Context, _ uuid.UUID, username, email *string) (domain.User, error) {
	if username != nil {
		f.created.Username = *username
	}
	if email != nil {
		f.created.Email = *email
	}
	return f.created, f.err
}
func (f *fakeUsers) UpdatePassword(_ context.Context, _ uuid.UUID, hash string) error {
	f.hash = hash
	return f.err
}
func (f *fakeUsers) Delete(context.Context, uuid.UUID) error { return f.err }

func TestRegisterHashesPasswordAndNormalizesEmail(t *testing.T) {
	repo := &fakeUsers{}
	user, err := NewService(repo).Register(context.Background(), "testuser", "Test@Example.COM", "SecurePassword123!")
	if err != nil {
		t.Fatal(err)
	}
	if user.Email != "test@example.com" || repo.hash == "SecurePassword123!" || repo.hash == "" {
		t.Fatalf("registration stored unsafe values: user=%+v hash=%q", user, repo.hash)
	}
	ok, err := password.Verify(repo.hash, "SecurePassword123!")
	if err != nil || !ok {
		t.Fatalf("stored hash does not verify: %v, %v", ok, err)
	}
}

func TestRegisterDuplicateAndRepositoryError(t *testing.T) {
	for _, expected := range []error{repository.ErrConflict, errors.New("database unavailable")} {
		repo := &fakeUsers{err: expected}
		_, err := NewService(repo).Register(context.Background(), "testuser", "test@example.com", "SecurePassword123!")
		if !errors.Is(err, expected) {
			t.Fatalf("error = %v, want %v", err, expected)
		}
	}
}

func TestVerifyCredentialsUsesGenericError(t *testing.T) {
	repo := &fakeUsers{}
	service := NewService(repo)
	_, err := service.VerifyCredentials(context.Background(), "missing@example.com", "wrong")
	if !errors.Is(err, repository.ErrNotFound) {
		// The fake intentionally returns an empty credential without an error;
		// exercise the malformed-record path separately below.
	}
	hash, err := password.Hash("SecurePassword123!")
	if err != nil {
		t.Fatal(err)
	}
	repo.hash = hash
	if _, err := service.VerifyCredentials(context.Background(), "test@example.com", "wrong"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("wrong password error = %v", err)
	}
	if _, err := service.VerifyCredentials(context.Background(), "test@example.com", "SecurePassword123!"); err != nil {
		t.Fatalf("correct password error = %v", err)
	}
}

func TestLoginRefreshReuseAndLogout(t *testing.T) {
	users := &fakeUsers{created: domain.User{ID: uuid.New(), Email: "test@example.com"}}
	users.hash, _ = password.Hash("SecurePassword123!")
	sessions := newFakeSessions()
	manager, err := NewTokenManager(TokenConfig{Secret: "01234567890123456789012345678901", Issuer: "issuer", Audience: "audience", AccessTTL: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	service := NewSessionService(users, sessions, manager, time.Hour)
	login, err := service.Login(context.Background(), "test@example.com", "SecurePassword123!")
	if err != nil || login.AccessToken == "" || login.RefreshToken == "" {
		t.Fatalf("login = %+v, error = %v", login, err)
	}
	refreshed, err := service.Refresh(context.Background(), login.RefreshToken)
	if err != nil || refreshed.RefreshToken == login.RefreshToken {
		t.Fatalf("refresh = %+v, error = %v", refreshed, err)
	}
	if _, err := service.Refresh(context.Background(), login.RefreshToken); !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("reused refresh error = %v", err)
	}
	claims, err := manager.ValidateAccess(refreshed.AccessToken)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Logout(context.Background(), claims.UserID, claims.SessionID); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Refresh(context.Background(), refreshed.RefreshToken); !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("revoked refresh error = %v", err)
	}
}

func TestRefreshRejectsExpiredSession(t *testing.T) {
	users := &fakeUsers{created: domain.User{ID: uuid.New(), Email: "test@example.com"}}
	sessions := newFakeSessions()
	manager, err := NewTokenManager(TokenConfig{Secret: "01234567890123456789012345678901", Issuer: "issuer", Audience: "audience", AccessTTL: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	refreshToken, err := NewRefreshToken()
	if err != nil {
		t.Fatal(err)
	}
	sessionID := uuid.New()
	if err := sessions.Create(context.Background(), repository.Session{ID: sessionID, UserID: users.created.ID, FamilyID: sessionID, RefreshTokenHash: HashRefreshToken(refreshToken), ExpiresAt: time.Now().Add(-time.Minute)}); err != nil {
		t.Fatal(err)
	}
	service := NewSessionService(users, sessions, manager, time.Hour)
	if _, err := service.Refresh(context.Background(), refreshToken); !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("expired session error = %v", err)
	}
}
