package credentials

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

type fakeConnections struct {
	items map[uuid.UUID]domain.ProviderConnection
	err   error
	owner uuid.UUID
}

func newFakeConnections() *fakeConnections {
	return &fakeConnections{items: map[uuid.UUID]domain.ProviderConnection{}}
}
func (f *fakeConnections) Create(_ context.Context, connection domain.ProviderConnection) (domain.ProviderConnection, error) {
	if f.err != nil {
		return domain.ProviderConnection{}, f.err
	}
	connection.CreatedAt, connection.UpdatedAt = time.Now(), time.Now()
	f.items[connection.ID] = connection
	return connection, nil
}
func (f *fakeConnections) GetByID(_ context.Context, userID, id uuid.UUID) (domain.ProviderConnection, error) {
	connection, ok := f.items[id]
	if !ok || connection.UserID != userID {
		return domain.ProviderConnection{}, repository.ErrNotFound
	}
	return connection, f.err
}
func (f *fakeConnections) ListByUser(_ context.Context, userID uuid.UUID) ([]domain.ProviderConnection, error) {
	result := make([]domain.ProviderConnection, 0)
	for _, connection := range f.items {
		if connection.UserID == userID {
			result = append(result, connection)
		}
	}
	return result, f.err
}
func (f *fakeConnections) Update(_ context.Context, userID, id uuid.UUID, name *string, credential *repository.EncryptedCredential) (domain.ProviderConnection, error) {
	connection, err := f.GetByID(context.Background(), userID, id)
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
	return connection, f.err
}
func (f *fakeConnections) Delete(_ context.Context, userID, id uuid.UUID) error {
	connection, err := f.GetByID(context.Background(), userID, id)
	if err != nil {
		return err
	}
	delete(f.items, connection.ID)
	return f.err
}

func testBox(t *testing.T) *providercrypto.SecretBox {
	t.Helper()
	box, err := providercrypto.NewSecretBox(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	return box
}

func TestProviderValidationAndEncryptedLifecycle(t *testing.T) {
	repo := newFakeConnections()
	service := NewService(repo, testBox(t))
	userID := uuid.New()
	connection, err := service.Create(context.Background(), userID, "OpenAI", "Work", "sk-test-placeholder")
	if err != nil {
		t.Fatal(err)
	}
	if connection.Provider != "openai" || connection.APIKeyMasked != "••••lder" || connection.Name != "Work" {
		t.Fatalf("public connection = %+v", connection)
	}
	stored := repo.items[connection.ID]
	if string(stored.EncryptedAPIKey) == "sk-test-placeholder" || len(stored.APIKeyNonce) != 12 || stored.KeyVersion == "" {
		t.Fatal("credential was not encrypted before persistence")
	}
	plaintext, err := testBox(t).Decrypt(stored.EncryptedAPIKey, stored.APIKeyNonce)
	if err != nil || string(plaintext) != "sk-test-placeholder" {
		t.Fatalf("stored credential decryption = %q, %v", plaintext, err)
	}
	updated, err := service.Update(context.Background(), userID, connection.ID, strptr("Personal"), strptr("new-secret-1234"))
	if err != nil || updated.Name != "Personal" || updated.APIKeyMasked != "••••1234" {
		t.Fatalf("updated connection = %+v, error=%v", updated, err)
	}
	if _, err := service.Get(context.Background(), uuid.New(), connection.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("cross-user get error = %v", err)
	}
	if _, err := service.Create(context.Background(), userID, "unsupported", "", "secret"); !errors.Is(err, ErrUnsupportedProvider) {
		t.Fatalf("unsupported provider error = %v", err)
	}
	if _, err := service.Create(context.Background(), userID, "gemini", "", " "); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("empty api key error = %v", err)
	}
	if err := service.Delete(context.Background(), userID, connection.ID); err != nil {
		t.Fatal(err)
	}
}

func TestProviderListDoesNotDecrypt(t *testing.T) {
	repo := newFakeConnections()
	service := NewService(repo, testBox(t))
	userID := uuid.New()
	if _, err := service.Create(context.Background(), userID, "deepseek", "", "abcd"); err != nil {
		t.Fatal(err)
	}
	connections, err := service.List(context.Background(), userID)
	if err != nil || len(connections) != 1 || connections[0].APIKeyMasked != "••••abcd" {
		t.Fatalf("list = %+v, error = %v", connections, err)
	}
}

func strptr(value string) *string { return &value }
