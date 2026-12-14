package domain

import (
	"time"

	"github.com/google/uuid"
)

// ProviderConnection contains ciphertext metadata only. It never contains a plaintext API key.
type ProviderConnection struct {
	ID              uuid.UUID
	UserID          uuid.UUID
	Provider        string
	Name            string
	EncryptedAPIKey []byte
	APIKeyNonce     []byte
	KeyVersion      string
	APIKeyHint      string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
