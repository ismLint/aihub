package gateway

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	providercrypto "github.com/ismlint/aihub/backend/internal/crypto"
	"github.com/ismlint/aihub/backend/internal/repository"
)

const (
	MaxMessages       = 50
	MaxMessageContent = 32 * 1024
	MaxTotalContent   = 128 * 1024
	MaxModelLength    = 200
	MaxOutputTokens   = 128 * 1024
)

var (
	ErrInvalidRequest        = errors.New("gateway: invalid request")
	ErrConnectionNotFound    = errors.New("gateway: connection not found")
	ErrUnsupportedProvider   = errors.New("gateway: unsupported provider")
	ErrCredentialUnavailable = errors.New("gateway: credential unavailable")
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type CompletionRequest struct {
	ProviderConnectionID uuid.UUID
	Model                string
	Messages             []Message
	Temperature          *float64
	MaxTokens            int
}

type Usage struct {
	PromptTokens     int `json:"promptTokens,omitempty"`
	CompletionTokens int `json:"completionTokens,omitempty"`
	TotalTokens      int `json:"totalTokens,omitempty"`
}

type CompletionResponse struct {
	RequestID         string  `json:"requestId"`
	Provider          string  `json:"provider"`
	Model             string  `json:"model"`
	AssistantMessage  Message `json:"assistantMessage"`
	Usage             *Usage  `json:"usage,omitempty"`
	FinishReason      string  `json:"finishReason,omitempty"`
	ProviderRequestID string  `json:"providerRequestId,omitempty"`
}

type Adapter interface {
	ID() string
	Complete(context.Context, string, CompletionRequest) (CompletionResponse, error)
}

type StreamEventType string

const (
	StreamMessageStart StreamEventType = "message_start"
	StreamContentDelta StreamEventType = "content_delta"
	StreamMessageEnd   StreamEventType = "message_end"
	StreamError        StreamEventType = "error"
)

type StreamEvent struct {
	Type         StreamEventType
	RequestID    string
	Provider     string
	Model        string
	Text         string
	Usage        *Usage
	FinishReason string
	ErrorCode    string
	ErrorMessage string
}

type StreamAdapter interface {
	ID() string
	Stream(context.Context, string, CompletionRequest, func(StreamEvent) error) error
}

type ProviderErrorKind string

const (
	ProviderAuthenticationFailure ProviderErrorKind = "authentication_failure"
	ProviderRateLimited           ProviderErrorKind = "rate_limited"
	ProviderUnavailable           ProviderErrorKind = "unavailable"
	ProviderTimeout               ProviderErrorKind = "timeout"
	ProviderCanceled              ProviderErrorKind = "canceled"
	ProviderMalformedResponse     ProviderErrorKind = "malformed_response"
	ProviderInvalidRequest        ProviderErrorKind = "invalid_request"
)

type ProviderError struct {
	Kind              ProviderErrorKind
	Err               error
	RetryAfterSeconds *int
}

func (e *ProviderError) Error() string {
	return fmt.Sprintf("provider: %s", e.Kind)
}

func (e *ProviderError) Unwrap() error { return e.Err }

type Service struct {
	connections   repository.ProviderConnectionRepository
	box           *providercrypto.SecretBox
	adapters      map[string]Adapter
	streamers     map[string]StreamAdapter
	streamTimeout time.Duration
}

func NewService(connections repository.ProviderConnectionRepository, box *providercrypto.SecretBox, adapters ...Adapter) *Service {
	registered := make(map[string]Adapter, len(adapters))
	streamers := make(map[string]StreamAdapter)
	for _, adapter := range adapters {
		if adapter != nil {
			id := strings.ToLower(adapter.ID())
			registered[id] = adapter
			if streamer, ok := adapter.(StreamAdapter); ok {
				streamers[id] = streamer
			}
		}
	}
	return &Service{connections: connections, box: box, adapters: registered, streamers: streamers, streamTimeout: 5 * time.Minute}
}

func (s *Service) SetStreamTimeout(timeout time.Duration) {
	if timeout > 0 {
		s.streamTimeout = timeout
	}
}

func (s *Service) RegisterStreamer(adapter StreamAdapter) {
	if adapter != nil {
		if s.streamers == nil {
			s.streamers = make(map[string]StreamAdapter)
		}
		s.streamers[strings.ToLower(adapter.ID())] = adapter
	}
}

func (s *Service) Stream(ctx context.Context, userID uuid.UUID, requestID string, request CompletionRequest, emit func(StreamEvent) error) error {
	if err := ValidateRequest(request); err != nil {
		return err
	}
	connection, err := s.connections.GetByID(ctx, userID, request.ProviderConnectionID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrConnectionNotFound
		}
		return err
	}
	provider := strings.ToLower(connection.Provider)
	streamer, ok := s.streamers[provider]
	if !ok {
		return ErrUnsupportedProvider
	}
	if s.box == nil || len(connection.EncryptedAPIKey) == 0 || len(connection.APIKeyNonce) == 0 {
		return ErrCredentialUnavailable
	}
	secret, err := s.box.Decrypt(connection.EncryptedAPIKey, connection.APIKeyNonce)
	if err != nil {
		return ErrCredentialUnavailable
	}
	apiKey := string(secret)
	clear(secret)
	streamContext := ctx
	cancel := func() {}
	if s.streamTimeout > 0 {
		streamContext, cancel = context.WithTimeout(ctx, s.streamTimeout)
	}
	defer cancel()
	return streamer.Stream(streamContext, apiKey, request, func(event StreamEvent) error {
		event.RequestID = requestID
		event.Provider = provider
		if event.Model == "" {
			event.Model = request.Model
		}
		return emit(event)
	})
}

func (s *Service) Complete(ctx context.Context, userID uuid.UUID, requestID string, request CompletionRequest) (CompletionResponse, error) {
	if err := ValidateRequest(request); err != nil {
		return CompletionResponse{}, err
	}
	connection, err := s.connections.GetByID(ctx, userID, request.ProviderConnectionID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return CompletionResponse{}, ErrConnectionNotFound
		}
		return CompletionResponse{}, err
	}
	provider := strings.ToLower(connection.Provider)
	adapter, ok := s.adapters[provider]
	if !ok {
		return CompletionResponse{}, ErrUnsupportedProvider
	}
	if s.box == nil || len(connection.EncryptedAPIKey) == 0 || len(connection.APIKeyNonce) == 0 {
		return CompletionResponse{}, ErrCredentialUnavailable
	}
	secret, err := s.box.Decrypt(connection.EncryptedAPIKey, connection.APIKeyNonce)
	if err != nil {
		return CompletionResponse{}, ErrCredentialUnavailable
	}
	apiKey := string(secret)
	clear(secret)
	result, err := adapter.Complete(ctx, apiKey, request)
	if err != nil {
		return CompletionResponse{}, err
	}
	result.RequestID = requestID
	result.Provider = provider
	if result.Model == "" {
		result.Model = request.Model
	}
	return result, nil
}

func ValidateRequest(request CompletionRequest) error {
	if request.ProviderConnectionID == uuid.Nil || strings.TrimSpace(request.Model) == "" || len(request.Model) > MaxModelLength {
		return ErrInvalidRequest
	}
	if len(request.Messages) == 0 || len(request.Messages) > MaxMessages {
		return ErrInvalidRequest
	}
	total := 0
	for _, message := range request.Messages {
		if message.Role != "system" && message.Role != "user" && message.Role != "assistant" {
			return ErrInvalidRequest
		}
		if strings.TrimSpace(message.Content) == "" || len(message.Content) > MaxMessageContent {
			return ErrInvalidRequest
		}
		total += len(message.Content)
	}
	if total > MaxTotalContent {
		return ErrInvalidRequest
	}
	if request.Temperature != nil && (*request.Temperature < 0 || *request.Temperature > 2) {
		return ErrInvalidRequest
	}
	if request.MaxTokens < 0 || request.MaxTokens > MaxOutputTokens {
		return ErrInvalidRequest
	}
	return nil
}

func clear(value []byte) {
	for i := range value {
		value[i] = 0
	}
}
