package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/ismlint/aihub/backend/internal/credentials"
	"github.com/ismlint/aihub/backend/internal/middleware"
	"github.com/ismlint/aihub/backend/internal/repository"
	"github.com/ismlint/aihub/backend/internal/response"
)

type ProviderConnectionHandler struct{ service *credentials.Service }

func NewProviderConnectionHandler(service *credentials.Service) *ProviderConnectionHandler {
	return &ProviderConnectionHandler{service: service}
}

type createConnectionRequest struct {
	Provider string `json:"provider"`
	Name     string `json:"name"`
	APIKey   string `json:"api_key"`
}

type updateConnectionRequest struct {
	Name   *string `json:"name"`
	APIKey *string `json:"api_key"`
}

func (h *ProviderConnectionHandler) Connections(w http.ResponseWriter, r *http.Request) {
	identity, ok := middleware.CurrentIdentity(r.Context())
	if !ok {
		response.ErrorJSON(w, http.StatusUnauthorized, "unauthenticated", "Authentication required", middleware.ID(r.Context()))
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/connections")
	if path == "" || path == "/" {
		h.collection(w, r, identity.UserID)
		return
	}
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) != 1 {
		response.ErrorJSON(w, http.StatusNotFound, "not_found", "Provider connection not found", middleware.ID(r.Context()))
		return
	}
	id, err := uuid.Parse(parts[0])
	if err != nil {
		response.ErrorJSON(w, http.StatusNotFound, "not_found", "Provider connection not found", middleware.ID(r.Context()))
		return
	}
	switch r.Method {
	case http.MethodGet:
		connection, serviceErr := h.service.Get(r.Context(), identity.UserID, id)
		if serviceErr != nil {
			h.writeError(w, r, serviceErr)
			return
		}
		response.Data(w, http.StatusOK, connection)
	case http.MethodPatch:
		var input updateConnectionRequest
		if !decodeJSON(w, r, &input) {
			response.ErrorJSON(w, http.StatusBadRequest, "invalid_request", "Invalid provider connection update request", middleware.ID(r.Context()))
			return
		}
		connection, serviceErr := h.service.Update(r.Context(), identity.UserID, id, input.Name, input.APIKey)
		if serviceErr != nil {
			h.writeError(w, r, serviceErr)
			return
		}
		response.Data(w, http.StatusOK, connection)
	case http.MethodDelete:
		if serviceErr := h.service.Delete(r.Context(), identity.UserID, id); serviceErr != nil {
			h.writeError(w, r, serviceErr)
			return
		}
		response.Data(w, http.StatusOK, map[string]bool{"ok": true})
	default:
		methodNotAllowed(w, r)
	}
}

func (h *ProviderConnectionHandler) collection(w http.ResponseWriter, r *http.Request, userID uuid.UUID) {
	switch r.Method {
	case http.MethodPost:
		var input createConnectionRequest
		if !decodeJSON(w, r, &input) {
			response.ErrorJSON(w, http.StatusBadRequest, "invalid_request", "Invalid provider connection request", middleware.ID(r.Context()))
			return
		}
		connection, err := h.service.Create(r.Context(), userID, input.Provider, input.Name, input.APIKey)
		if err != nil {
			h.writeError(w, r, err)
			return
		}
		response.Data(w, http.StatusCreated, connection)
	case http.MethodGet:
		connections, err := h.service.List(r.Context(), userID)
		if err != nil {
			h.writeError(w, r, err)
			return
		}
		response.Data(w, http.StatusOK, map[string]any{"connections": connections})
	default:
		methodNotAllowed(w, r)
	}
}

func (h *ProviderConnectionHandler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	code, status, message := "internal_error", http.StatusInternalServerError, "Internal server error"
	switch {
	case errors.Is(err, credentials.ErrUnsupportedProvider):
		code, status, message = "unsupported_provider", http.StatusBadRequest, "Unsupported provider"
	case errors.Is(err, credentials.ErrInvalidInput):
		code, status, message = "invalid_request", http.StatusBadRequest, "Invalid provider connection data"
	case errors.Is(err, repository.ErrNotFound):
		code, status, message = "not_found", http.StatusNotFound, "Provider connection not found"
	case errors.Is(err, repository.ErrConflict):
		code, status, message = "conflict", http.StatusConflict, "Provider connection already exists"
	}
	response.ErrorJSON(w, status, code, message, middleware.ID(r.Context()))
}
