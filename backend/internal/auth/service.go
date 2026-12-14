package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ismlint/aihub/backend/internal/domain"
	"github.com/ismlint/aihub/backend/internal/password"
	"github.com/ismlint/aihub/backend/internal/repository"
	"github.com/ismlint/aihub/backend/internal/validation"
)

var (
	ErrInvalidInput        = errors.New("auth: invalid input")
	ErrInvalidCredentials  = errors.New("auth: invalid credentials")
	ErrInvalidRefreshToken = errors.New("auth: invalid refresh token")
)

type Service struct {
	users      repository.UserRepository
	sessions   repository.SessionRepository
	tokens     *TokenManager
	refreshTTL time.Duration
}

func NewService(users repository.UserRepository) *Service { return &Service{users: users} }

func NewSessionService(users repository.UserRepository, sessions repository.SessionRepository, tokens *TokenManager, refreshTTL time.Duration) *Service {
	return &Service{users: users, sessions: sessions, tokens: tokens, refreshTTL: refreshTTL}
}

type Authentication struct {
	User         domain.User
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
}

func (s *Service) Login(ctx context.Context, email, plainPassword string) (Authentication, error) {
	if s.sessions == nil || s.tokens == nil || s.refreshTTL <= 0 {
		return Authentication{}, errors.New("auth: session service is not configured")
	}
	user, err := s.VerifyCredentials(ctx, email, plainPassword)
	if err != nil {
		return Authentication{}, err
	}
	refreshToken, err := NewRefreshToken()
	if err != nil {
		return Authentication{}, err
	}
	now := time.Now().UTC()
	sessionID := uuid.New()
	session := repository.Session{ID: sessionID, UserID: user.ID, FamilyID: sessionID, RefreshTokenHash: HashRefreshToken(refreshToken), ExpiresAt: now.Add(s.refreshTTL)}
	if err := s.sessions.Create(ctx, session); err != nil {
		return Authentication{}, err
	}
	accessToken, expiresAt, err := s.tokens.IssueAccess(user.ID, session.ID, now)
	if err != nil {
		return Authentication{}, err
	}
	return Authentication{User: user, AccessToken: accessToken, RefreshToken: refreshToken, ExpiresAt: expiresAt}, nil
}

func (s *Service) Refresh(ctx context.Context, refreshToken string) (Authentication, error) {
	if s.sessions == nil || s.tokens == nil || s.refreshTTL <= 0 || refreshToken == "" {
		return Authentication{}, ErrInvalidRefreshToken
	}
	newRefreshToken, err := NewRefreshToken()
	if err != nil {
		return Authentication{}, err
	}
	now := time.Now().UTC()
	newSession := repository.Session{ID: uuid.New(), RefreshTokenHash: HashRefreshToken(newRefreshToken), ExpiresAt: now.Add(s.refreshTTL)}
	userID, err := s.sessions.Rotate(ctx, HashRefreshToken(refreshToken), newSession)
	if err != nil {
		if errors.Is(err, repository.ErrInvalidSession) || errors.Is(err, repository.ErrNotFound) {
			return Authentication{}, ErrInvalidRefreshToken
		}
		return Authentication{}, err
	}
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return Authentication{}, err
	}
	accessToken, expiresAt, err := s.tokens.IssueAccess(user.ID, newSession.ID, now)
	if err != nil {
		return Authentication{}, err
	}
	return Authentication{User: user, AccessToken: accessToken, RefreshToken: newRefreshToken, ExpiresAt: expiresAt}, nil
}

func (s *Service) Logout(ctx context.Context, userID, sessionID uuid.UUID) error {
	if s.sessions == nil || userID == uuid.Nil || sessionID == uuid.Nil {
		return errors.New("auth: session service is not configured")
	}
	return s.sessions.Revoke(ctx, sessionID, userID)
}

func (s *Service) UserByID(ctx context.Context, userID uuid.UUID) (domain.User, error) {
	return s.users.GetByID(ctx, userID)
}

func (s *Service) Register(ctx context.Context, username, email, plainPassword string) (domain.User, error) {
	if err := validation.Username(username); err != nil {
		return domain.User{}, fmt.Errorf("%w: %s", ErrInvalidInput, err)
	}
	normalizedEmail, err := validation.Email(email)
	if err != nil {
		return domain.User{}, fmt.Errorf("%w: %s", ErrInvalidInput, err)
	}
	if err := validation.Password(plainPassword); err != nil {
		return domain.User{}, fmt.Errorf("%w: %s", ErrInvalidInput, err)
	}
	hash, err := password.Hash(plainPassword)
	if err != nil {
		return domain.User{}, fmt.Errorf("hash password: %w", err)
	}
	user, err := s.users.Create(ctx, domain.User{ID: uuid.New(), Username: username, Email: normalizedEmail}, hash)
	if err != nil {
		return domain.User{}, err
	}
	return user, nil
}

// VerifyCredentials returns one generic error for unknown users and wrong passwords.
// It is kept separate from token issuance so callers cannot accidentally create
// an authenticated result without a persistent session.
func (s *Service) VerifyCredentials(ctx context.Context, email, plainPassword string) (domain.User, error) {
	credential, err := s.users.GetByEmail(ctx, strings.ToLower(email))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return domain.User{}, ErrInvalidCredentials
		}
		return domain.User{}, err
	}
	ok, err := password.Verify(credential.PasswordHash, plainPassword)
	if err != nil || !ok {
		return domain.User{}, ErrInvalidCredentials
	}
	return credential.User, nil
}
