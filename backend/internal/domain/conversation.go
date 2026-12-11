package domain

import (
	"time"

	"github.com/google/uuid"
)

type Conversation struct {
	ID                   uuid.UUID
	UserID               uuid.UUID
	ProviderConnectionID *uuid.UUID
	Title                string
	CreatedAt            time.Time
	UpdatedAt            time.Time
}
