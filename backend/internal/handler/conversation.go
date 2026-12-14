package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/ismlint/aihub/backend/internal/conversations"
	"github.com/ismlint/aihub/backend/internal/middleware"
	"github.com/ismlint/aihub/backend/internal/repository"
	"github.com/ismlint/aihub/backend/internal/response"
)

type ConversationHandler struct{ service *conversations.Service }

func NewConversationHandler(service *conversations.Service) *ConversationHandler {
	return &ConversationHandler{service: service}
}

type createConversationRequest struct {
	Title                string `json:"title"`
	ProviderConnectionID string `json:"provider_connection_id"`
}

func (h *ConversationHandler) Conversations(w http.ResponseWriter, r *http.Request) {
	identity, ok := middleware.CurrentIdentity(r.Context())
	if !ok {
		response.ErrorJSON(w, http.StatusUnauthorized, "unauthenticated", "Authentication required", middleware.ID(r.Context()))
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/conversations")
	if path == "" || path == "/" {
		h.collection(w, r, identity.UserID)
		return
	}
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 1 || len(parts) > 2 {
		response.ErrorJSON(w, http.StatusNotFound, "not_found", "Conversation not found", middleware.ID(r.Context()))
		return
	}
	id, err := uuid.Parse(parts[0])
	if err != nil {
		response.ErrorJSON(w, http.StatusNotFound, "not_found", "Conversation not found", middleware.ID(r.Context()))
		return
	}
	if len(parts) == 2 {
		if parts[1] != "messages" || r.Method != http.MethodGet {
			methodNotAllowed(w, r)
			return
		}
		limit, offset, parseErr := pageQuery(r)
		if parseErr != nil {
			h.writeError(w, r, conversations.ErrInvalidInput)
			return
		}
		page, serviceErr := h.service.Messages(r.Context(), identity.UserID, id, limit, offset)
		if serviceErr != nil {
			h.writeError(w, r, serviceErr)
			return
		}
		response.Data(w, http.StatusOK, page)
		return
	}
	switch r.Method {
	case http.MethodGet:
		conversation, serviceErr := h.service.Get(r.Context(), identity.UserID, id)
		if serviceErr != nil {
			h.writeError(w, r, serviceErr)
			return
		}
		response.Data(w, http.StatusOK, conversation)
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

func (h *ConversationHandler) collection(w http.ResponseWriter, r *http.Request, userID uuid.UUID) {
	switch r.Method {
	case http.MethodPost:
		var input createConversationRequest
		if !decodeJSON(w, r, &input) {
			response.ErrorJSON(w, http.StatusBadRequest, "invalid_request", "Invalid conversation request", middleware.ID(r.Context()))
			return
		}
		var connectionID *uuid.UUID
		if input.ProviderConnectionID != "" {
			parsed, err := uuid.Parse(input.ProviderConnectionID)
			if err != nil {
				h.writeError(w, r, conversations.ErrInvalidInput)
				return
			}
			connectionID = &parsed
		}
		conversation, err := h.service.Create(r.Context(), userID, input.Title, connectionID)
		if err != nil {
			h.writeError(w, r, err)
			return
		}
		response.Data(w, http.StatusCreated, conversation)
	case http.MethodGet:
		limit, offset, err := pageQuery(r)
		if err != nil {
			h.writeError(w, r, conversations.ErrInvalidInput)
			return
		}
		page, err := h.service.List(r.Context(), userID, limit, offset)
		if err != nil {
			h.writeError(w, r, err)
			return
		}
		response.Data(w, http.StatusOK, page)
	default:
		methodNotAllowed(w, r)
	}
}

func pageQuery(r *http.Request) (int, int, error) {
	limit, offset := 0, 0
	var err error
	if raw := r.URL.Query().Get("limit"); raw != "" {
		limit, err = strconv.Atoi(raw)
		if err != nil {
			return 0, 0, err
		}
	}
	if raw := r.URL.Query().Get("offset"); raw != "" {
		offset, err = strconv.Atoi(raw)
		if err != nil {
			return 0, 0, err
		}
	}
	return limit, offset, nil
}

func (h *ConversationHandler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	status, code, message := http.StatusInternalServerError, "internal_error", "Internal server error"
	switch {
	case errors.Is(err, conversations.ErrInvalidInput):
		status, code, message = http.StatusBadRequest, "invalid_request", "Invalid conversation request"
	case errors.Is(err, repository.ErrNotFound):
		status, code, message = http.StatusNotFound, "not_found", "Conversation not found"
	case errors.Is(err, repository.ErrConflict):
		status, code, message = http.StatusConflict, "conflict", "Conversation conflict"
	}
	response.ErrorJSON(w, status, code, message, middleware.ID(r.Context()))
}
