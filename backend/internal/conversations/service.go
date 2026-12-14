package conversations

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ismlint/aihub/backend/internal/domain"
	"github.com/ismlint/aihub/backend/internal/repository"
)

const (
	DefaultPageLimit = 20
	MaxPageLimit     = 100
	MaxOffset        = 1_000_000
	MaxTitleLength   = 200
	MaxMessageLength = 128 * 1024
)

var ErrInvalidInput = errors.New("conversations: invalid input")

type PublicConversation struct {
	ID                   uuid.UUID  `json:"id"`
	ProviderConnectionID *uuid.UUID `json:"providerConnectionId,omitempty"`
	Title                string     `json:"title"`
	CreatedAt            time.Time  `json:"createdAt"`
	UpdatedAt            time.Time  `json:"updatedAt"`
}

type PublicMessage struct {
	ID             uuid.UUID          `json:"id"`
	ConversationID uuid.UUID          `json:"conversationId"`
	Role           domain.MessageRole `json:"role"`
	Content        string             `json:"content"`
	CreatedAt      time.Time          `json:"createdAt"`
}

type Page[T any] struct {
	Items      []T  `json:"items"`
	NextOffset *int `json:"nextOffset"`
}

type Service struct {
	conversations repository.ConversationRepository
	messages      repository.MessageRepository
	connections   repository.ProviderConnectionRepository
}

func NewService(conversations repository.ConversationRepository, messages repository.MessageRepository, connections ...repository.ProviderConnectionRepository) *Service {
	var connectionRepo repository.ProviderConnectionRepository
	if len(connections) > 0 {
		connectionRepo = connections[0]
	}
	return &Service{conversations: conversations, messages: messages, connections: connectionRepo}
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, title string, providerConnectionID *uuid.UUID) (PublicConversation, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		title = "New conversation"
	}
	if len(title) > MaxTitleLength {
		return PublicConversation{}, ErrInvalidInput
	}
	if providerConnectionID != nil && *providerConnectionID != uuid.Nil && s.connections != nil {
		if _, err := s.connections.GetByID(ctx, userID, *providerConnectionID); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return PublicConversation{}, repository.ErrNotFound
			}
			return PublicConversation{}, err
		}
	}
	conversation, err := s.conversations.Create(ctx, domain.Conversation{UserID: userID, ProviderConnectionID: providerConnectionID, Title: title})
	if err != nil {
		return PublicConversation{}, err
	}
	return publicConversation(conversation), nil
}

func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (PublicConversation, error) {
	conversation, err := s.conversations.GetByID(ctx, userID, id)
	if err != nil {
		return PublicConversation{}, err
	}
	return publicConversation(conversation), nil
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, limit, offset int) (Page[PublicConversation], error) {
	limit, offset, err := normalizePage(limit, offset)
	if err != nil {
		return Page[PublicConversation]{}, err
	}
	var conversations []domain.Conversation
	hasMore := false
	if paged, ok := s.conversations.(repository.PagedConversationRepository); ok {
		page, pageErr := paged.ListByUserPage(ctx, userID, limit, offset)
		if pageErr != nil {
			return Page[PublicConversation]{}, pageErr
		}
		conversations, hasMore = page.Items, page.HasMore
	} else {
		all, listErr := s.conversations.ListByUser(ctx, userID)
		if listErr != nil {
			return Page[PublicConversation]{}, listErr
		}
		if offset < len(all) {
			end := offset + limit
			if end < len(all) {
				hasMore = true
			} else {
				end = len(all)
			}
			conversations = all[offset:end]
		}
	}
	items := make([]PublicConversation, 0, len(conversations))
	for _, conversation := range conversations {
		items = append(items, publicConversation(conversation))
	}
	return Page[PublicConversation]{Items: items, NextOffset: nextOffset(offset, limit, hasMore)}, nil
}

func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) error {
	deleter, ok := s.conversations.(repository.ConversationDeleter)
	if !ok {
		return errors.New("conversations: delete is not supported")
	}
	return deleter.Delete(ctx, userID, id)
}

func (s *Service) Messages(ctx context.Context, userID, conversationID uuid.UUID, limit, offset int) (Page[PublicMessage], error) {
	if _, err := s.conversations.GetByID(ctx, userID, conversationID); err != nil {
		return Page[PublicMessage]{}, err
	}
	limit, offset, err := normalizePage(limit, offset)
	if err != nil {
		return Page[PublicMessage]{}, err
	}
	var messages []domain.Message
	hasMore := false
	if paged, ok := s.messages.(repository.PagedMessageRepository); ok {
		page, pageErr := paged.ListByConversationPage(ctx, conversationID, limit, offset)
		if pageErr != nil {
			return Page[PublicMessage]{}, pageErr
		}
		messages, hasMore = page.Items, page.HasMore
	} else {
		all, listErr := s.messages.ListByConversation(ctx, conversationID)
		if listErr != nil {
			return Page[PublicMessage]{}, listErr
		}
		if offset < len(all) {
			end := offset + limit
			if end < len(all) {
				hasMore = true
			} else {
				end = len(all)
			}
			messages = all[offset:end]
		}
	}
	items := make([]PublicMessage, 0, len(messages))
	for _, message := range messages {
		items = append(items, publicMessage(message))
	}
	return Page[PublicMessage]{Items: items, NextOffset: nextOffset(offset, limit, hasMore)}, nil
}

// History returns the complete owner-scoped message history for internal chat
// orchestration. It deliberately performs the conversation ownership check
// before reading messages so a conversation ID cannot be used as an oracle.
func (s *Service) History(ctx context.Context, userID, conversationID uuid.UUID) ([]domain.Message, error) {
	if _, err := s.conversations.GetByID(ctx, userID, conversationID); err != nil {
		return nil, err
	}
	return s.messages.ListByConversation(ctx, conversationID)
}

func (s *Service) Append(ctx context.Context, userID, conversationID uuid.UUID, role domain.MessageRole, content string) (PublicMessage, error) {
	if role != domain.MessageRoleUser && role != domain.MessageRoleAssistant && role != domain.MessageRoleSystem {
		return PublicMessage{}, ErrInvalidInput
	}
	content = strings.TrimSpace(content)
	if content == "" || len(content) > MaxMessageLength {
		return PublicMessage{}, ErrInvalidInput
	}
	if _, err := s.conversations.GetByID(ctx, userID, conversationID); err != nil {
		return PublicMessage{}, err
	}
	message, err := s.messages.Create(ctx, domain.Message{ConversationID: conversationID, Role: role, Content: content})
	if err != nil {
		return PublicMessage{}, err
	}
	if toucher, ok := s.conversations.(repository.ConversationToucher); ok {
		if err := toucher.Touch(ctx, userID, conversationID); err != nil {
			return PublicMessage{}, err
		}
	}
	return publicMessage(message), nil
}

func normalizePage(limit, offset int) (int, int, error) {
	if limit == 0 {
		limit = DefaultPageLimit
	}
	if limit < 1 || limit > MaxPageLimit || offset < 0 || offset > MaxOffset {
		return 0, 0, ErrInvalidInput
	}
	return limit, offset, nil
}

func nextOffset(offset, limit int, hasMore bool) *int {
	if !hasMore {
		return nil
	}
	next := offset + limit
	return &next
}

func publicConversation(value domain.Conversation) PublicConversation {
	return PublicConversation{ID: value.ID, ProviderConnectionID: value.ProviderConnectionID, Title: value.Title, CreatedAt: value.CreatedAt, UpdatedAt: value.UpdatedAt}
}

func publicMessage(value domain.Message) PublicMessage {
	return PublicMessage{ID: value.ID, ConversationID: value.ConversationID, Role: value.Role, Content: value.Content, CreatedAt: value.CreatedAt}
}
