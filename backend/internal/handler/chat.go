package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/ismlint/aihub/backend/internal/gateway"
	"github.com/ismlint/aihub/backend/internal/middleware"
	"github.com/ismlint/aihub/backend/internal/repository"
	"github.com/ismlint/aihub/backend/internal/response"
)

type ChatHandler struct{ service *gateway.Service }

func NewChatHandler(service *gateway.Service) *ChatHandler { return &ChatHandler{service: service} }

type completionRequest struct {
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
	result, err := h.service.Complete(r.Context(), identity.UserID, middleware.ID(r.Context()), gateway.CompletionRequest{ProviderConnectionID: connectionID, Model: input.Model, Messages: input.Messages, Temperature: input.Temperature, MaxTokens: input.MaxTokens})
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	response.Data(w, http.StatusOK, result)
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
