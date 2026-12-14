package chat

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/ismlint/aihub/backend/internal/conversations"
	providercrypto "github.com/ismlint/aihub/backend/internal/crypto"
	"github.com/ismlint/aihub/backend/internal/domain"
	"github.com/ismlint/aihub/backend/internal/gateway"
	"github.com/ismlint/aihub/backend/internal/repository"
)

type contextConversationRepo struct{ value domain.Conversation }

func (r *contextConversationRepo) Create(_ context.Context, value domain.Conversation) (domain.Conversation, error) {
	value.ID = uuid.New()
	value.CreatedAt = time.Now()
	value.UpdatedAt = value.CreatedAt
	r.value = value
	return value, nil
}
func (r *contextConversationRepo) GetByID(_ context.Context, userID, id uuid.UUID) (domain.Conversation, error) {
	if r.value.ID != id || r.value.UserID != userID {
		return domain.Conversation{}, repository.ErrNotFound
	}
	return r.value, nil
}
func (r *contextConversationRepo) ListByUser(context.Context, uuid.UUID) ([]domain.Conversation, error) {
	return []domain.Conversation{r.value}, nil
}
func (r *contextConversationRepo) Touch(context.Context, uuid.UUID, uuid.UUID) error { return nil }

type contextMessageRepo struct{ items []domain.Message }

func (r *contextMessageRepo) Create(_ context.Context, value domain.Message) (domain.Message, error) {
	value.ID = uuid.New()
	value.CreatedAt = time.Now()
	r.items = append(r.items, value)
	return value, nil
}
func (r *contextMessageRepo) ListByConversation(_ context.Context, id uuid.UUID) ([]domain.Message, error) {
	items := make([]domain.Message, 0, len(r.items))
	for _, value := range r.items {
		if value.ConversationID == id {
			items = append(items, value)
		}
	}
	return items, nil
}

type contextConnectionRepo struct{ connection domain.ProviderConnection }

func (r contextConnectionRepo) Create(context.Context, domain.ProviderConnection) (domain.ProviderConnection, error) {
	return r.connection, nil
}
func (r contextConnectionRepo) GetByID(_ context.Context, userID, id uuid.UUID) (domain.ProviderConnection, error) {
	if r.connection.UserID != userID || r.connection.ID != id {
		return domain.ProviderConnection{}, repository.ErrNotFound
	}
	return r.connection, nil
}
func (r contextConnectionRepo) ListByUser(context.Context, uuid.UUID) ([]domain.ProviderConnection, error) {
	return nil, nil
}
func (r contextConnectionRepo) Update(context.Context, uuid.UUID, uuid.UUID, *string, *repository.EncryptedCredential) (domain.ProviderConnection, error) {
	return r.connection, nil
}
func (r contextConnectionRepo) Delete(context.Context, uuid.UUID, uuid.UUID) error { return nil }

type captureAdapter struct {
	requests []gateway.CompletionRequest
}

func (a *captureAdapter) ID() string { return "openai" }
func (a *captureAdapter) Complete(_ context.Context, _ string, request gateway.CompletionRequest) (gateway.CompletionResponse, error) {
	a.requests = append(a.requests, request)
	return gateway.CompletionResponse{AssistantMessage: gateway.Message{Role: "assistant", Content: "answer"}}, nil
}

func (a *captureAdapter) Stream(_ context.Context, _ string, request gateway.CompletionRequest, emit func(gateway.StreamEvent) error) error {
	a.requests = append(a.requests, request)
	if err := emit(gateway.StreamEvent{Type: gateway.StreamMessageStart}); err != nil {
		return err
	}
	if err := emit(gateway.StreamEvent{Type: gateway.StreamContentDelta, Text: "answer"}); err != nil {
		return err
	}
	return emit(gateway.StreamEvent{Type: gateway.StreamMessageEnd, FinishReason: "stop"})
}

func newContextService(t *testing.T) (*Service, *conversations.Service, *captureAdapter, uuid.UUID, uuid.UUID) {
	t.Helper()
	userID, connectionID := uuid.New(), uuid.New()
	conversationRepo := &contextConversationRepo{value: domain.Conversation{ID: uuid.New(), UserID: userID, ProviderConnectionID: &connectionID, Title: "context"}}
	messageRepo := &contextMessageRepo{}
	box, err := providercrypto.NewSecretBox(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, nonce, err := box.Encrypt([]byte("test-key"))
	if err != nil {
		t.Fatal(err)
	}
	connectionRepo := contextConnectionRepo{connection: domain.ProviderConnection{ID: connectionID, UserID: userID, Provider: "openai", EncryptedAPIKey: ciphertext, APIKeyNonce: nonce}}
	adapter := &captureAdapter{}
	gatewayService := gateway.NewService(connectionRepo, box, adapter)
	conversationService := conversations.NewService(conversationRepo, messageRepo, connectionRepo)
	return NewService(gatewayService, conversationService), conversationService, adapter, userID, conversationRepo.value.ID
}

func TestCompleteBuildsPersistedContextWithoutDuplicateCurrentMessage(t *testing.T) {
	service, conversationService, adapter, userID, conversationID := newContextService(t)
	connectionID := uuid.New()
	// The test repository's conversation owns this connection ID; obtain it from
	// the request by reading the conversation through the service boundary.
	conversation, err := conversationService.Get(context.Background(), userID, conversationID)
	if err != nil {
		t.Fatal(err)
	}
	connectionID = *conversation.ProviderConnectionID
	if _, err := conversationService.Append(context.Background(), userID, conversationID, domain.MessageRoleUser, "first"); err != nil {
		t.Fatal(err)
	}
	if _, err := conversationService.Append(context.Background(), userID, conversationID, domain.MessageRoleAssistant, "first answer"); err != nil {
		t.Fatal(err)
	}
	request := gateway.CompletionRequest{ProviderConnectionID: connectionID, Model: "model", Messages: []gateway.Message{{Role: "system", Content: "be concise"}, {Role: "user", Content: "second"}}, Temperature: float64ptr(0.7), MaxTokens: 42}
	if _, err := service.Complete(context.Background(), userID, "request", &conversationID, request); err != nil {
		t.Fatal(err)
	}
	got := adapter.requests[0]
	want := []gateway.Message{{Role: "system", Content: "be concise"}, {Role: "user", Content: "first"}, {Role: "assistant", Content: "first answer"}, {Role: "user", Content: "second"}}
	if len(got.Messages) != len(want) {
		t.Fatalf("message count = %d, want %d: %+v", len(got.Messages), len(want), got.Messages)
	}
	for i := range want {
		if got.Messages[i] != want[i] {
			t.Fatalf("message %d = %+v, want %+v", i, got.Messages[i], want[i])
		}
	}
	if got.Temperature == nil || *got.Temperature != 0.7 || got.MaxTokens != 42 {
		t.Fatalf("generation options were not preserved: %+v", got)
	}
}

func TestStreamBuildsTheSameContextAndEnforcesOwnership(t *testing.T) {
	service, _, adapter, userID, conversationID := newContextService(t)
	connectionID := uuid.New()
	request := gateway.CompletionRequest{ProviderConnectionID: connectionID, Model: "model", Messages: []gateway.Message{{Role: "user", Content: "current"}}}
	if err := service.Stream(context.Background(), uuid.New(), "request", &conversationID, request, func(gateway.StreamEvent) error { return nil }); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("foreign owner error = %v", err)
	}
	conversation, err := service.conversations.Get(context.Background(), userID, conversationID)
	if err != nil {
		t.Fatal(err)
	}
	request.ProviderConnectionID = *conversation.ProviderConnectionID
	if err := service.Stream(context.Background(), userID, "request", &conversationID, request, func(gateway.StreamEvent) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if len(adapter.requests) != 1 || len(adapter.requests[0].Messages) != 1 || adapter.requests[0].Messages[0].Content != "current" {
		t.Fatalf("stream context = %+v", adapter.requests)
	}
}

func float64ptr(value float64) *float64 { return &value }
