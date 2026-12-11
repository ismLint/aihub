package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/ismlint/aihub/backend/internal/domain"
)

var (
	ErrNotFound        = errors.New("repository: not found")
	ErrConflict        = errors.New("repository: conflict")
	ErrInvalidArgument = errors.New("repository: invalid argument")
)

type UserRepository interface {
	Create(context.Context, domain.User) (domain.User, error)
	GetByID(context.Context, uuid.UUID) (domain.User, error)
}

type ProviderConnectionRepository interface {
	Create(context.Context, domain.ProviderConnection) (domain.ProviderConnection, error)
	GetByID(context.Context, uuid.UUID, uuid.UUID) (domain.ProviderConnection, error)
	ListByUser(context.Context, uuid.UUID) ([]domain.ProviderConnection, error)
}

type ConversationRepository interface {
	Create(context.Context, domain.Conversation) (domain.Conversation, error)
	GetByID(context.Context, uuid.UUID, uuid.UUID) (domain.Conversation, error)
	ListByUser(context.Context, uuid.UUID) ([]domain.Conversation, error)
}

type MessageRepository interface {
	Create(context.Context, domain.Message) (domain.Message, error)
	ListByConversation(context.Context, uuid.UUID) ([]domain.Message, error)
}
