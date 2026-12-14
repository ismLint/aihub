package chat

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/ismlint/aihub/backend/internal/conversations"
	"github.com/ismlint/aihub/backend/internal/domain"
	"github.com/ismlint/aihub/backend/internal/gateway"
)

type Service struct {
	gateway       *gateway.Service
	conversations *conversations.Service
}

func NewService(gatewayService *gateway.Service, conversationService *conversations.Service) *Service {
	return &Service{gateway: gatewayService, conversations: conversationService}
}

func (s *Service) Complete(ctx context.Context, userID uuid.UUID, requestID string, conversationID *uuid.UUID, request gateway.CompletionRequest) (gateway.CompletionResponse, error) {
	if conversationID == nil {
		return s.gateway.Complete(ctx, userID, requestID, request)
	}
	if err := s.prepare(ctx, userID, *conversationID, request); err != nil {
		return gateway.CompletionResponse{}, err
	}
	if err := s.saveLatestUser(ctx, userID, *conversationID, request); err != nil {
		return gateway.CompletionResponse{}, err
	}
	request, err := s.withPersistedContext(ctx, userID, *conversationID, request)
	if err != nil {
		return gateway.CompletionResponse{}, err
	}
	result, err := s.gateway.Complete(ctx, userID, requestID, request)
	if err != nil {
		return gateway.CompletionResponse{}, err
	}
	if _, err := s.conversations.Append(ctx, userID, *conversationID, domain.MessageRoleAssistant, result.AssistantMessage.Content); err != nil {
		return gateway.CompletionResponse{}, err
	}
	return result, nil
}

func (s *Service) Stream(ctx context.Context, userID uuid.UUID, requestID string, conversationID *uuid.UUID, request gateway.CompletionRequest, emit func(gateway.StreamEvent) error) error {
	if conversationID == nil {
		return s.gateway.Stream(ctx, userID, requestID, request, emit)
	}
	if err := s.prepare(ctx, userID, *conversationID, request); err != nil {
		return err
	}
	if err := s.saveLatestUser(ctx, userID, *conversationID, request); err != nil {
		return err
	}
	request, err := s.withPersistedContext(ctx, userID, *conversationID, request)
	if err != nil {
		return err
	}
	var assistant strings.Builder
	return s.gateway.Stream(ctx, userID, requestID, request, func(event gateway.StreamEvent) error {
		if event.Type == gateway.StreamContentDelta {
			assistant.WriteString(event.Text)
		}
		if event.Type == gateway.StreamMessageEnd {
			if strings.TrimSpace(assistant.String()) == "" {
				return gateway.ErrInvalidRequest
			}
			if _, err := s.conversations.Append(ctx, userID, *conversationID, domain.MessageRoleAssistant, assistant.String()); err != nil {
				return err
			}
		}
		return emit(event)
	})
}

func (s *Service) prepare(ctx context.Context, userID, conversationID uuid.UUID, request gateway.CompletionRequest) error {
	conversation, err := s.conversations.Get(ctx, userID, conversationID)
	if err != nil {
		return err
	}
	if conversation.ProviderConnectionID == nil || *conversation.ProviderConnectionID != request.ProviderConnectionID {
		return gateway.ErrInvalidRequest
	}
	return nil
}

func (s *Service) saveLatestUser(ctx context.Context, userID, conversationID uuid.UUID, request gateway.CompletionRequest) error {
	for index := len(request.Messages) - 1; index >= 0; index-- {
		if request.Messages[index].Role == string(domain.MessageRoleUser) {
			_, err := s.conversations.Append(ctx, userID, conversationID, domain.MessageRoleUser, request.Messages[index].Content)
			return err
		}
	}
	return gateway.ErrInvalidRequest
}

func (s *Service) withPersistedContext(ctx context.Context, userID, conversationID uuid.UUID, request gateway.CompletionRequest) (gateway.CompletionRequest, error) {
	history, err := s.conversations.History(ctx, userID, conversationID)
	if err != nil {
		return gateway.CompletionRequest{}, err
	}

	// System instructions are request-scoped and are not rewritten into the
	// conversation on every turn. Persisted user/assistant messages are the
	// source of truth for the dialogue; only system messages from this request
	// are prepended. This makes the just-saved user message appear exactly once.
	messages := make([]gateway.Message, 0, len(history)+len(request.Messages))
	for _, message := range request.Messages {
		if message.Role == string(domain.MessageRoleSystem) {
			messages = append(messages, gateway.Message{Role: message.Role, Content: message.Content})
		}
	}
	for _, message := range history {
		messages = append(messages, gateway.Message{Role: string(message.Role), Content: message.Content})
	}
	request.Messages = messages
	return request, nil
}
