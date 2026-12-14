package gateway

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	providercrypto "github.com/ismlint/aihub/backend/internal/crypto"
	"github.com/ismlint/aihub/backend/internal/domain"
	"github.com/ismlint/aihub/backend/internal/repository"
)

type fakeConnections struct{ connection domain.ProviderConnection }

func (f fakeConnections) Create(context.Context, domain.ProviderConnection) (domain.ProviderConnection, error) {
	return f.connection, nil
}
func (f fakeConnections) GetByID(_ context.Context, userID, id uuid.UUID) (domain.ProviderConnection, error) {
	if f.connection.ID != id || f.connection.UserID != userID {
		return domain.ProviderConnection{}, repository.ErrNotFound
	}
	return f.connection, nil
}
func (f fakeConnections) ListByUser(context.Context, uuid.UUID) ([]domain.ProviderConnection, error) {
	return nil, nil
}
func (f fakeConnections) Update(context.Context, uuid.UUID, uuid.UUID, *string, *repository.EncryptedCredential) (domain.ProviderConnection, error) {
	return f.connection, nil
}
func (f fakeConnections) Delete(context.Context, uuid.UUID, uuid.UUID) error { return nil }

type fakeAdapter struct{ called bool }

func (a *fakeAdapter) ID() string { return "openai" }
func (a *fakeAdapter) Complete(_ context.Context, apiKey string, request CompletionRequest) (CompletionResponse, error) {
	a.called = apiKey == "secret"
	return CompletionResponse{Model: request.Model, AssistantMessage: Message{Role: "assistant", Content: "ok"}}, nil
}

func TestGatewayValidatesOwnershipAndDecryptsOnlyForAdapter(t *testing.T) {
	box, err := providercrypto.NewSecretBox(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, nonce, err := box.Encrypt([]byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	connection := domain.ProviderConnection{ID: uuid.New(), UserID: uuid.New(), Provider: "openai", EncryptedAPIKey: ciphertext, APIKeyNonce: nonce, CreatedAt: time.Now()}
	adapter := &fakeAdapter{}
	service := NewService(fakeConnections{connection: connection}, box, adapter)
	request := CompletionRequest{ProviderConnectionID: connection.ID, Model: "gpt-test", Messages: []Message{{Role: "user", Content: "hello"}}}
	result, err := service.Complete(context.Background(), connection.UserID, "request-1", request)
	if err != nil || !adapter.called || result.RequestID != "request-1" || result.Provider != "openai" {
		t.Fatalf("result = %+v, adapter called=%v, error=%v", result, adapter.called, err)
	}
	if _, err := service.Complete(context.Background(), uuid.New(), "request-2", request); !errors.Is(err, ErrConnectionNotFound) {
		t.Fatalf("cross-user error = %v", err)
	}
}

func TestValidateCompletionRequest(t *testing.T) {
	valid := CompletionRequest{ProviderConnectionID: uuid.New(), Model: "model", Messages: []Message{{Role: "user", Content: "hello"}}}
	if err := ValidateRequest(valid); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []CompletionRequest{
		{ProviderConnectionID: valid.ProviderConnectionID, Model: "model", Messages: []Message{{Role: "tool", Content: "bad"}}},
		{ProviderConnectionID: valid.ProviderConnectionID, Model: "model", Messages: nil},
		{ProviderConnectionID: valid.ProviderConnectionID, Model: "model", Messages: valid.Messages, Temperature: floatptr(2.1)},
		{ProviderConnectionID: valid.ProviderConnectionID, Model: "model", Messages: valid.Messages, MaxTokens: MaxOutputTokens + 1},
	} {
		if !errors.Is(ValidateRequest(invalid), ErrInvalidRequest) {
			t.Errorf("invalid request accepted: %+v", invalid)
		}
	}
}

func floatptr(value float64) *float64 { return &value }
