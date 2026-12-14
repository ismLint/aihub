package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	chatservice "github.com/ismlint/aihub/backend/internal/chat"
	"github.com/ismlint/aihub/backend/internal/gateway"
	"github.com/ismlint/aihub/backend/internal/middleware"
	"github.com/ismlint/aihub/backend/internal/repository"
	"github.com/ismlint/aihub/backend/internal/response"
)

type ChatHandler struct {
	service *gateway.Service
	history *chatservice.Service
}

func NewChatHandler(service *gateway.Service, history ...*chatservice.Service) *ChatHandler {
	var historyService *chatservice.Service
	if len(history) > 0 {
		historyService = history[0]
	}
	return &ChatHandler{service: service, history: historyService}
}

type completionRequest struct {
	ConversationID       string            `json:"conversation_id"`
	ProviderConnectionID string            `json:"provider_connection_id"`
	Model                string            `json:"model"`
	Messages             []gateway.Message `json:"messages"`
	Temperature          *float64          `json:"temperature"`
	MaxTokens            int               `json:"max_tokens"`
}

func (h *ChatHandler) Completions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, r)
		return
	}
	identity, ok := middleware.CurrentIdentity(r.Context())
	if !ok {
		response.ErrorJSON(w, http.StatusUnauthorized, "unauthenticated", "Authentication required", middleware.ID(r.Context()))
		return
	}
	var input completionRequest
	if !decodeJSON(w, r, &input) {
		response.ErrorJSON(w, http.StatusBadRequest, "invalid_request", "Invalid completion request", middleware.ID(r.Context()))
		return
	}
	connectionID, err := uuid.Parse(input.ProviderConnectionID)
	if err != nil {
		h.writeError(w, r, gateway.ErrInvalidRequest)
		return
	}
	conversationID, err := optionalUUID(input.ConversationID)
	if err != nil {
		h.writeError(w, r, gateway.ErrInvalidRequest)
		return
	}
	request := gateway.CompletionRequest{ProviderConnectionID: connectionID, Model: input.Model, Messages: input.Messages, Temperature: input.Temperature, MaxTokens: input.MaxTokens}
	var result gateway.CompletionResponse
	if h.history != nil && conversationID != nil {
		result, err = h.history.Complete(r.Context(), identity.UserID, middleware.ID(r.Context()), conversationID, request)
	} else {
		result, err = h.service.Complete(r.Context(), identity.UserID, middleware.ID(r.Context()), request)
	}
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	response.Data(w, http.StatusOK, result)
}

func (h *ChatHandler) Stream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, r)
		return
	}
	identity, ok := middleware.CurrentIdentity(r.Context())
	if !ok {
		response.ErrorJSON(w, http.StatusUnauthorized, "unauthenticated", "Authentication required", middleware.ID(r.Context()))
		return
	}
	var input completionRequest
	if !decodeJSON(w, r, &input) {
		response.ErrorJSON(w, http.StatusBadRequest, "invalid_request", "Invalid completion request", middleware.ID(r.Context()))
		return
	}
	connectionID, err := uuid.Parse(input.ProviderConnectionID)
	if err != nil {
		h.writeError(w, r, gateway.ErrInvalidRequest)
		return
	}
	conversationID, err := optionalUUID(input.ConversationID)
	if err != nil {
		h.writeError(w, r, gateway.ErrInvalidRequest)
		return
	}
	request := gateway.CompletionRequest{ProviderConnectionID: connectionID, Model: input.Model, Messages: input.Messages, Temperature: input.Temperature, MaxTokens: input.MaxTokens}
	started := false
	stream := func(event gateway.StreamEvent) error {
		if !started {
			if _, ok := w.(http.Flusher); !ok {
				return errors.New("streaming is not supported by response writer")
			}
			w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("X-Accel-Buffering", "no")
			// The gateway stream timeout bounds the upstream lifetime. Clear the
			// server's ordinary write deadline so an idle provider stream is not
			// cut off by HTTP_WRITE_TIMEOUT.
			_ = http.NewResponseController(w).SetWriteDeadline(time.Time{})
			w.WriteHeader(http.StatusOK)
			started = true
		}
		return writeSSE(w, event)
	}
	if h.history != nil && conversationID != nil {
		err = h.history.Stream(r.Context(), identity.UserID, middleware.ID(r.Context()), conversationID, request, stream)
	} else {
		err = h.service.Stream(r.Context(), identity.UserID, middleware.ID(r.Context()), request, stream)
	}
	if err == nil {
		return
	}
	if !started {
		h.writeError(w, r, err)
		return
	}
	if r.Context().Err() != nil {
		return
	}
	_ = writeSSE(w, gateway.StreamEvent{Type: gateway.StreamError, ErrorCode: streamErrorCode(err), ErrorMessage: streamErrorMessage(err)})
}

func optionalUUID(value string) (*uuid.UUID, error) {
	if value == "" {
		return nil, nil
	}
	parsed, err := uuid.Parse(value)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func writeSSE(w http.ResponseWriter, event gateway.StreamEvent) error {
	var payload any
	switch event.Type {
	case gateway.StreamMessageStart:
		payload = struct {
			RequestID string `json:"requestId"`
			Provider  string `json:"provider"`
			Model     string `json:"model"`
		}{event.RequestID, event.Provider, event.Model}
	case gateway.StreamContentDelta:
		payload = struct {
			Text string `json:"text"`
		}{event.Text}
	case gateway.StreamMessageEnd:
		payload = struct {
			FinishReason string         `json:"finishReason,omitempty"`
			Usage        *gateway.Usage `json:"usage,omitempty"`
		}{event.FinishReason, event.Usage}
	case gateway.StreamError:
		payload = struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		}{event.ErrorCode, event.ErrorMessage}
	default:
		return errors.New("unknown stream event")
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	if _, err := w.Write([]byte("event: " + string(event.Type) + "\ndata: " + string(data) + "\n\n")); err != nil {
		return err
	}
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
		return nil
	}
	return errors.New("streaming is not supported by response writer")
}

func streamErrorCode(err error) string {
	if errors.Is(err, context.Canceled) {
		return "request_canceled"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "provider_timeout"
	}
	var providerErr *gateway.ProviderError
	if errors.As(err, &providerErr) {
		_, code, _ := providerStatus(providerErr.Kind)
		return code
	}
	switch {
	case errors.Is(err, gateway.ErrInvalidRequest):
		return "invalid_request"
	case errors.Is(err, gateway.ErrConnectionNotFound):
		return "not_found"
	case errors.Is(err, gateway.ErrUnsupportedProvider):
		return "unsupported_provider"
	case errors.Is(err, gateway.ErrCredentialUnavailable):
		return "provider_error"
	default:
		return "internal_error"
	}
}

func streamErrorMessage(err error) string {
	if errors.Is(err, context.Canceled) {
		return "Request canceled"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "Provider request timed out"
	}
	var providerErr *gateway.ProviderError
	if errors.As(err, &providerErr) {
		_, _, message := providerStatus(providerErr.Kind)
		return message
	}
	switch {
	case errors.Is(err, gateway.ErrInvalidRequest):
		return "Invalid completion request"
	case errors.Is(err, gateway.ErrConnectionNotFound):
		return "Provider connection not found"
	case errors.Is(err, gateway.ErrUnsupportedProvider):
		return "Unsupported provider"
	case errors.Is(err, gateway.ErrCredentialUnavailable):
		return "Provider request failed"
	default:
		return "Provider request failed"
	}
}

func (h *ChatHandler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	status, code, message := http.StatusInternalServerError, "internal_error", "Internal server error"
	switch {
	case errors.Is(err, gateway.ErrInvalidRequest):
		status, code, message = http.StatusBadRequest, "invalid_request", "Invalid completion request"
	case errors.Is(err, gateway.ErrConnectionNotFound):
		status, code, message = http.StatusNotFound, "not_found", "Provider connection not found"
	case errors.Is(err, gateway.ErrUnsupportedProvider):
		status, code, message = http.StatusBadRequest, "unsupported_provider", "Unsupported provider"
	case errors.Is(err, gateway.ErrCredentialUnavailable):
		status, code, message = http.StatusBadGateway, "provider_error", "Provider request failed"
	case errors.Is(err, repository.ErrConflict):
		status, code, message = http.StatusConflict, "conflict", "Request conflict"
	case errors.Is(err, repository.ErrNotFound):
		status, code, message = http.StatusNotFound, "not_found", "Conversation not found"
	}
	var providerErr *gateway.ProviderError
	if errors.As(err, &providerErr) {
		if providerErr.RetryAfterSeconds != nil && providerErr.Kind == gateway.ProviderRateLimited {
			w.Header().Set("Retry-After", strconv.Itoa(*providerErr.RetryAfterSeconds))
		}
		status, code, message = providerStatus(providerErr.Kind)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		status, code, message = http.StatusGatewayTimeout, "provider_timeout", "Provider request timed out"
	}
	response.ErrorJSON(w, status, code, message, middleware.ID(r.Context()))
}
func providerStatus(kind gateway.ProviderErrorKind) (int, string, string) {
	switch kind {
	case gateway.ProviderAuthenticationFailure:
		return http.StatusBadGateway, "provider_authentication_failed", "Provider authentication failed"
	case gateway.ProviderRateLimited:
		return http.StatusTooManyRequests, "provider_rate_limited", "Provider rate limited"
	case gateway.ProviderUnavailable:
		return http.StatusServiceUnavailable, "provider_unavailable", "Provider unavailable"
	case gateway.ProviderTimeout:
		return http.StatusGatewayTimeout, "provider_timeout", "Provider request timed out"
	case gateway.ProviderCanceled:
		return 499, "request_canceled", "Request canceled"
	case gateway.ProviderInvalidRequest:
		return http.StatusBadRequest, "provider_invalid_request", "Provider rejected the request"
	default:
		return http.StatusBadGateway, "provider_malformed_response", "Provider returned an invalid response"
	}
}
