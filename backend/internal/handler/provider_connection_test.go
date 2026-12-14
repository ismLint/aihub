package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/ismlint/aihub/backend/internal/auth"
	"github.com/ismlint/aihub/backend/internal/credentials"
	"github.com/ismlint/aihub/backend/internal/crypto"
	"github.com/ismlint/aihub/backend/internal/domain"
	"github.com/ismlint/aihub/backend/internal/middleware"
	"github.com/ismlint/aihub/backend/internal/repository"
)

type handlerConnections struct {
	items map[uuid.UUID]domain.ProviderConnection
}

func (f *handlerConnections) Create(_ context.Context, connection domain.ProviderConnection) (domain.ProviderConnection, error) {
	connection.CreatedAt, connection.UpdatedAt = time.Now(), time.Now()
	f.items[connection.ID] = connection
	return connection, nil
}
func (f *handlerConnections) GetByID(_ context.Context, userID, id uuid.UUID) (domain.ProviderConnection, error) {
	connection, ok := f.items[id]
	if !ok || connection.UserID != userID {
		return domain.ProviderConnection{}, repository.ErrNotFound
	}
	return connection, nil
}
func (f *handlerConnections) ListByUser(_ context.Context, userID uuid.UUID) ([]domain.ProviderConnection, error) {
	result := make([]domain.ProviderConnection, 0)
	for _, connection := range f.items {
		if connection.UserID == userID {
			result = append(result, connection)
		}
	}
	return result, nil
}
func (f *handlerConnections) Update(ctx context.Context, userID, id uuid.UUID, name *string, credential *repository.EncryptedCredential) (domain.ProviderConnection, error) {
	connection, err := f.GetByID(ctx, userID, id)
	if err != nil {
		return domain.ProviderConnection{}, err
	}
	if name != nil {
		connection.Name = *name
	}
	if credential != nil {
		connection.EncryptedAPIKey, connection.APIKeyNonce, connection.KeyVersion, connection.APIKeyHint = credential.Ciphertext, credential.Nonce, credential.KeyVersion, credential.Hint
	}
	f.items[id] = connection
	return connection, nil
}
func (f *handlerConnections) Delete(ctx context.Context, userID, id uuid.UUID) error {
	if _, err := f.GetByID(ctx, userID, id); err != nil {
		return err
	}
	delete(f.items, id)
	return nil
}

func TestProviderConnectionHTTPHandlers(t *testing.T) {
	box, err := crypto.NewSecretBox(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	repo := &handlerConnections{items: map[uuid.UUID]domain.ProviderConnection{}}
	service := credentials.NewService(repo, box)
	handler := NewProviderConnectionHandler(service)
	manager, err := auth.NewTokenManager(auth.TokenConfig{Secret: "01234567890123456789012345678901", Issuer: "issuer", Audience: "audience", AccessTTL: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	userID, sessionID := uuid.New(), uuid.New()
	token, _, err := manager.IssueAccess(userID, sessionID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	protected := middleware.Authenticate(manager)(http.HandlerFunc(handler.Connections))
	unauthorized := httptest.NewRecorder()
	protected.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/connections", nil))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status = %d", unauthorized.Code)
	}
	request := func(method, path, body string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+token)
		protected.ServeHTTP(recorder, r)
		return recorder
	}
	created := request(http.MethodPost, "/connections", `{"provider":"openai","name":"Work","api_key":"sk-secret-value"}`)
	if created.Code != http.StatusCreated || strings.Contains(created.Body.String(), "sk-secret-value") || strings.Contains(created.Body.String(), "encrypted") || strings.Contains(created.Body.String(), "nonce") {
		t.Fatalf("create response = %d %s", created.Code, created.Body.String())
	}
	id := repoFirstID(repo)
	listed := request(http.MethodGet, "/connections", "")
	if listed.Code != http.StatusOK || !strings.Contains(listed.Body.String(), "apiKeyMasked") {
		t.Fatalf("list response = %d %s", listed.Code, listed.Body.String())
	}
	detail := request(http.MethodGet, "/connections/"+id.String(), "")
	if detail.Code != http.StatusOK || strings.Contains(detail.Body.String(), "sk-secret-value") {
		t.Fatalf("detail response = %d %s", detail.Code, detail.Body.String())
	}
	updated := request(http.MethodPatch, "/connections/"+id.String(), `{"name":"Personal"}`)
	if updated.Code != http.StatusOK || !strings.Contains(updated.Body.String(), "Personal") {
		t.Fatalf("update response = %d %s", updated.Code, updated.Body.String())
	}
	deleted := request(http.MethodDelete, "/connections/"+id.String(), "")
	if deleted.Code != http.StatusOK {
		t.Fatalf("delete response = %d %s", deleted.Code, deleted.Body.String())
	}
}

func repoFirstID(repo *handlerConnections) uuid.UUID {
	for id := range repo.items {
		return id
	}
	return uuid.Nil
}
