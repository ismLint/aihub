package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/ismlint/aihub/backend/internal/domain"
)

var (
	ErrNotFound        = errors.New("repository: not found")
	ErrConflict        = errors.New("repository: conflict")
	ErrInvalidArgument = errors.New("repository: invalid argument")
	ErrInvalidSession  = errors.New("repository: invalid session")
)

type UserRepository interface {
	Create(context.Context, domain.User, string) (domain.User, error)
	GetByID(context.Context, uuid.UUID) (domain.User, error)
	GetByEmail(context.Context, string) (UserCredential, error)
	GetCredentialByID(context.Context, uuid.UUID) (UserCredential, error)
	UpdateProfile(context.Context, uuid.UUID, *string, *string) (domain.User, error)
	UpdatePassword(context.Context, uuid.UUID, string) error
	Delete(context.Context, uuid.UUID) error
}

// UserCredential is restricted to the authentication boundary. PasswordHash
// must never be copied into a domain user or an HTTP response.
type UserCredential struct {
	User         domain.User
	PasswordHash string
}

type Session struct {
	ID               uuid.UUID
	UserID           uuid.UUID
	FamilyID         uuid.UUID
	RefreshTokenHash []byte
	ExpiresAt        time.Time
	CreatedAt        time.Time
	LastUsedAt       *time.Time
	RevokedAt        *time.Time
}

type SessionRepository interface {
	Create(context.Context, Session) error
	Rotate(context.Context, []byte, Session) (uuid.UUID, error)
	Revoke(context.Context, uuid.UUID, uuid.UUID) error
	RevokeOtherSessions(context.Context, uuid.UUID, uuid.UUID) error
}

type ProviderConnectionRepository interface {
	Create(context.Context, domain.ProviderConnection) (domain.ProviderConnection, error)
	GetByID(context.Context, uuid.UUID, uuid.UUID) (domain.ProviderConnection, error)
	ListByUser(context.Context, uuid.UUID) ([]domain.ProviderConnection, error)
	Update(context.Context, uuid.UUID, uuid.UUID, *string, *EncryptedCredential) (domain.ProviderConnection, error)
	Delete(context.Context, uuid.UUID, uuid.UUID) error
}

type EncryptedCredential struct {
	Ciphertext []byte
	Nonce      []byte
	KeyVersion string
	Hint       string
}

type ConversationRepository interface {
	Create(context.Context, domain.Conversation) (domain.Conversation, error)
	GetByID(context.Context, uuid.UUID, uuid.UUID) (domain.Conversation, error)
	ListByUser(context.Context, uuid.UUID) ([]domain.Conversation, error)
}

type ConversationPage struct {
	Items   []domain.Conversation
	HasMore bool
}

type PagedConversationRepository interface {
	ListByUserPage(context.Context, uuid.UUID, int, int) (ConversationPage, error)
}

type ConversationDeleter interface {
	Delete(context.Context, uuid.UUID, uuid.UUID) error
}

type ConversationToucher interface {
	Touch(context.Context, uuid.UUID, uuid.UUID) error
}

type MessageRepository interface {
	Create(context.Context, domain.Message) (domain.Message, error)
	ListByConversation(context.Context, uuid.UUID) ([]domain.Message, error)
}

type MessagePage struct {
	Items   []domain.Message
	HasMore bool
}

type PagedMessageRepository interface {
	ListByConversationPage(context.Context, uuid.UUID, int, int) (MessagePage, error)
}
