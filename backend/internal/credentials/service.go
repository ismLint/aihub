package credentials

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ismlint/aihub/backend/internal/crypto"
	"github.com/ismlint/aihub/backend/internal/domain"
	"github.com/ismlint/aihub/backend/internal/repository"
)

var (
	ErrInvalidInput        = errors.New("credentials: invalid input")
	ErrUnsupportedProvider = errors.New("credentials: unsupported provider")
)

var providerNames = map[string]string{
	"openai":    "OpenAI",
	"gemini":    "Google Gemini",
	"anthropic": "Anthropic",
	"deepseek":  "DeepSeek",
}

type Service struct {
	connections repository.ProviderConnectionRepository
	box         *crypto.SecretBox
}

type PublicConnection struct {
	ID           uuid.UUID `json:"id"`
	Provider     string    `json:"provider"`
	Name         string    `json:"name"`
	APIKeyMasked string    `json:"apiKeyMasked"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

func NewService(connections repository.ProviderConnectionRepository, box *crypto.SecretBox) *Service {
	return &Service{connections: connections, box: box}
}

func SupportedProvider(provider string) bool {
	_, ok := providerNames[strings.ToLower(provider)]
	return ok
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, provider, name, apiKey string) (PublicConnection, error) {
	provider = strings.ToLower(provider)
	if !SupportedProvider(provider) {
		return PublicConnection{}, ErrUnsupportedProvider
	}
	if strings.TrimSpace(apiKey) == "" {
		return PublicConnection{}, ErrInvalidInput
	}
	id := uuid.New()
	name, err := connectionName(provider, name, id)
	if err != nil {
		return PublicConnection{}, err
	}
	if s.box == nil {
		return PublicConnection{}, errors.New("credentials: encryption is not configured")
	}
	ciphertext, nonce, err := s.box.Encrypt([]byte(apiKey))
	if err != nil {
		return PublicConnection{}, fmt.Errorf("encrypt provider credential: %w", err)
	}
	connection, err := s.connections.Create(ctx, domain.ProviderConnection{ID: id, UserID: userID, Provider: provider, Name: name, EncryptedAPIKey: ciphertext, APIKeyNonce: nonce, KeyVersion: "aes-gcm-v1", APIKeyHint: maskAPIKey(apiKey)})
	if err != nil {
		return PublicConnection{}, err
	}
	return public(connection), nil
}

func (s *Service) List(ctx context.Context, userID uuid.UUID) ([]PublicConnection, error) {
	connections, err := s.connections.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	result := make([]PublicConnection, 0, len(connections))
	for _, connection := range connections {
		result = append(result, public(connection))
	}
	return result, nil
}

func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (PublicConnection, error) {
	connection, err := s.connections.GetByID(ctx, userID, id)
	if err != nil {
		return PublicConnection{}, err
	}
	return public(connection), nil
}

func (s *Service) Update(ctx context.Context, userID, id uuid.UUID, name, apiKey *string) (PublicConnection, error) {
	if name == nil && apiKey == nil {
		return PublicConnection{}, ErrInvalidInput
	}
	if name != nil {
		trimmed := strings.TrimSpace(*name)
		if trimmed == "" || len(trimmed) > 200 {
			return PublicConnection{}, ErrInvalidInput
		}
		*name = trimmed
	}
	var encrypted *repository.EncryptedCredential
	if apiKey != nil {
		if strings.TrimSpace(*apiKey) == "" {
			return PublicConnection{}, ErrInvalidInput
		}
		if s.box == nil {
			return PublicConnection{}, errors.New("credentials: encryption is not configured")
		}
		ciphertext, nonce, err := s.box.Encrypt([]byte(*apiKey))
		if err != nil {
			return PublicConnection{}, fmt.Errorf("encrypt provider credential: %w", err)
		}
		encrypted = &repository.EncryptedCredential{Ciphertext: ciphertext, Nonce: nonce, KeyVersion: "aes-gcm-v1", Hint: maskAPIKey(*apiKey)}
	}
	connection, err := s.connections.Update(ctx, userID, id, name, encrypted)
	if err != nil {
		return PublicConnection{}, err
	}
	return public(connection), nil
}

func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return s.connections.Delete(ctx, userID, id)
}

func connectionName(provider, name string, id uuid.UUID) (string, error) {
	if name = strings.TrimSpace(name); name != "" {
		if len(name) > 200 {
			return "", ErrInvalidInput
		}
		return name, nil
	}
	return fmt.Sprintf("%s connection %s", providerNames[provider], id.String()[:8]), nil
}

func maskAPIKey(apiKey string) string {
	if len(apiKey) < 4 {
		return "••••"
	}
	return "••••" + apiKey[len(apiKey)-4:]
}

func public(connection domain.ProviderConnection) PublicConnection {
	hint := connection.APIKeyHint
	if hint == "" {
		hint = "••••"
	}
	return PublicConnection{ID: connection.ID, Provider: connection.Provider, Name: connection.Name, APIKeyMasked: hint, CreatedAt: connection.CreatedAt, UpdatedAt: connection.UpdatedAt}
}
