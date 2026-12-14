package users

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/ismlint/aihub/backend/internal/domain"
	"github.com/ismlint/aihub/backend/internal/password"
	"github.com/ismlint/aihub/backend/internal/repository"
	"github.com/ismlint/aihub/backend/internal/validation"
)

var (
	ErrInvalidInput           = errors.New("users: invalid input")
	ErrInvalidCurrentPassword = errors.New("users: invalid current password")
)

type Service struct {
	users    repository.UserRepository
	sessions repository.SessionRepository
}

func NewService(users repository.UserRepository, sessions repository.SessionRepository) *Service {
	return &Service{users: users, sessions: sessions}
}

func (s *Service) GetProfile(ctx context.Context, userID uuid.UUID) (domain.User, error) {
	return s.users.GetByID(ctx, userID)
}

func (s *Service) UpdateProfile(ctx context.Context, userID uuid.UUID, username, email *string) (domain.User, error) {
	if username == nil && email == nil {
		return domain.User{}, ErrInvalidInput
	}
	if username != nil {
		if err := validation.Username(*username); err != nil {
			return domain.User{}, fmt.Errorf("%w: %s", ErrInvalidInput, err)
		}
	}
	if email != nil {
		normalized, err := validation.Email(*email)
		if err != nil {
			return domain.User{}, fmt.Errorf("%w: %s", ErrInvalidInput, err)
		}
		*email = normalized
	}
	return s.users.UpdateProfile(ctx, userID, username, email)
}

func (s *Service) ChangePassword(ctx context.Context, userID, currentSessionID uuid.UUID, currentPassword, newPassword string) error {
	if err := validation.Password(newPassword); err != nil {
		return fmt.Errorf("%w: %s", ErrInvalidInput, err)
	}
	credential, err := s.users.GetCredentialByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrInvalidCurrentPassword
		}
		return err
	}
	valid, err := password.Verify(credential.PasswordHash, currentPassword)
	if err != nil || !valid {
		return ErrInvalidCurrentPassword
	}
	hash, err := password.Hash(newPassword)
	if err != nil {
		return fmt.Errorf("hash new password: %w", err)
	}
	if err := s.users.UpdatePassword(ctx, userID, hash); err != nil {
		return err
	}
	if s.sessions == nil {
		return errors.New("users: session repository is not configured")
	}
	return s.sessions.RevokeOtherSessions(ctx, userID, currentSessionID)
}

func (s *Service) DeleteAccount(ctx context.Context, userID uuid.UUID) error {
	err := s.users.Delete(ctx, userID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil
	}
	return err
}
