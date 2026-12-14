package users

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/ismlint/aihub/backend/internal/domain"
	"github.com/ismlint/aihub/backend/internal/password"
	"github.com/ismlint/aihub/backend/internal/repository"
)

type fakeUserRepository struct {
	user      domain.User
	hash      string
	updateErr error
	deleteErr error
}

func (f *fakeUserRepository) Create(context.Context, domain.User, string) (domain.User, error) {
	return f.user, nil
}
func (f *fakeUserRepository) GetByID(context.Context, uuid.UUID) (domain.User, error) {
	return f.user, nil
}
func (f *fakeUserRepository) GetByEmail(context.Context, string) (repository.UserCredential, error) {
	return repository.UserCredential{User: f.user, PasswordHash: f.hash}, nil
}
func (f *fakeUserRepository) GetCredentialByID(context.Context, uuid.UUID) (repository.UserCredential, error) {
	return repository.UserCredential{User: f.user, PasswordHash: f.hash}, nil
}
func (f *fakeUserRepository) UpdateProfile(_ context.Context, _ uuid.UUID, username, email *string) (domain.User, error) {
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
func (f *fakeUserRepository) UpdatePassword(_ context.Context, _ uuid.UUID, hash string) error {
	f.hash = hash
	return f.updateErr
}
func (f *fakeUserRepository) Delete(context.Context, uuid.UUID) error { return f.deleteErr }

type fakeSessionRepository struct {
	revokedUser uuid.UUID
	except      uuid.UUID
	err         error
}

func (fakeSessionRepository) Create(context.Context, repository.Session) error { return nil }
func (fakeSessionRepository) Rotate(context.Context, []byte, repository.Session) (uuid.UUID, error) {
	return uuid.Nil, nil
}
func (fakeSessionRepository) Revoke(context.Context, uuid.UUID, uuid.UUID) error { return nil }
func (f *fakeSessionRepository) RevokeOtherSessions(_ context.Context, userID, except uuid.UUID) error {
	f.revokedUser, f.except = userID, except
	return f.err
}

func TestProfileUpdateAndValidation(t *testing.T) {
	repo := &fakeUserRepository{user: domain.User{ID: uuid.New(), Username: "oldname", Email: "old@example.com"}}
	service := NewService(repo, &fakeSessionRepository{})
	updated, err := service.UpdateProfile(context.Background(), repo.user.ID, nil, strptr("New@Example.COM"))
	if err != nil || updated.Email != "new@example.com" || updated.Username != "oldname" {
		t.Fatalf("partial update = %+v, error = %v", updated, err)
	}
	if _, err := service.UpdateProfile(context.Background(), repo.user.ID, nil, nil); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("empty update error = %v", err)
	}
	if _, err := service.UpdateProfile(context.Background(), repo.user.ID, strptr("bad-name"), nil); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("invalid username error = %v", err)
	}
}

func TestChangePasswordVerifiesAndRevokesOtherSessions(t *testing.T) {
	repo := &fakeUserRepository{user: domain.User{ID: uuid.New()}, hash: mustHash(t, "OldPassword123!")}
	sessions := &fakeSessionRepository{}
	service := NewService(repo, sessions)
	currentSession := uuid.New()
	if err := service.ChangePassword(context.Background(), repo.user.ID, currentSession, "OldPassword123!", "NewSecurePassword456!"); err != nil {
		t.Fatal(err)
	}
	if sessions.revokedUser != repo.user.ID || sessions.except != currentSession {
		t.Fatal("other sessions were not revoked while preserving current session")
	}
	ok, err := password.Verify(repo.hash, "NewSecurePassword456!")
	if err != nil || !ok {
		t.Fatalf("new password hash verification = %v, %v", ok, err)
	}
	if err := service.ChangePassword(context.Background(), repo.user.ID, currentSession, "wrong", "AnotherSecurePassword789!"); !errors.Is(err, ErrInvalidCurrentPassword) {
		t.Fatalf("wrong current password error = %v", err)
	}
}

func TestDeleteAccountTreatsMissingUserAsIdempotent(t *testing.T) {
	repo := &fakeUserRepository{deleteErr: repository.ErrNotFound}
	if err := NewService(repo, nil).DeleteAccount(context.Background(), uuid.New()); err != nil {
		t.Fatal(err)
	}
	repo.deleteErr = errors.New("database unavailable")
	if err := NewService(repo, nil).DeleteAccount(context.Background(), uuid.New()); !errors.Is(err, repo.deleteErr) {
		t.Fatalf("delete error = %v", err)
	}
}

func mustHash(t *testing.T, value string) string {
	t.Helper()
	hash, err := password.Hash(value)
	if err != nil {
		t.Fatal(err)
	}
	return hash
}

func strptr(value string) *string { return &value }
