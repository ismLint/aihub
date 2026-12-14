package handler

import (
	"errors"
	"net/http"

	"github.com/ismlint/aihub/backend/internal/middleware"
	"github.com/ismlint/aihub/backend/internal/repository"
	"github.com/ismlint/aihub/backend/internal/response"
	"github.com/ismlint/aihub/backend/internal/users"
)

type UserHandler struct{ service *users.Service }

func NewUserHandler(service *users.Service) *UserHandler { return &UserHandler{service: service} }

type profileUpdateRequest struct {
	Username *string `json:"username"`
	Email    *string `json:"email"`
}

type passwordUpdateRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (h *UserHandler) Profile(w http.ResponseWriter, r *http.Request) {
	identity, ok := middleware.CurrentIdentity(r.Context())
	if !ok {
		response.ErrorJSON(w, http.StatusUnauthorized, "unauthenticated", "Authentication required", middleware.ID(r.Context()))
		return
	}
	switch r.Method {
	case http.MethodGet:
		user, err := h.service.GetProfile(r.Context(), identity.UserID)
		if err != nil {
			h.writeServiceError(w, r, err)
			return
		}
		response.Data(w, http.StatusOK, userResponse(user))
	case http.MethodPatch:
		var input profileUpdateRequest
		if !decodeJSON(w, r, &input) {
			response.ErrorJSON(w, http.StatusBadRequest, "invalid_request", "Invalid profile update request", middleware.ID(r.Context()))
			return
		}
		user, err := h.service.UpdateProfile(r.Context(), identity.UserID, input.Username, input.Email)
		if err != nil {
			h.writeServiceError(w, r, err)
			return
		}
		response.Data(w, http.StatusOK, userResponse(user))
	case http.MethodDelete:
		h.Delete(w, r)
	default:
		methodNotAllowed(w, r)
	}
}

func (h *UserHandler) Password(w http.ResponseWriter, r *http.Request) {
	identity, ok := middleware.CurrentIdentity(r.Context())
	if !ok {
		response.ErrorJSON(w, http.StatusUnauthorized, "unauthenticated", "Authentication required", middleware.ID(r.Context()))
		return
	}
	if r.Method != http.MethodPatch {
		methodNotAllowed(w, r)
		return
	}
	var input passwordUpdateRequest
	if !decodeJSON(w, r, &input) || input.CurrentPassword == "" || input.NewPassword == "" {
		response.ErrorJSON(w, http.StatusBadRequest, "invalid_request", "Invalid password update request", middleware.ID(r.Context()))
		return
	}
	if err := h.service.ChangePassword(r.Context(), identity.UserID, identity.SessionID, input.CurrentPassword, input.NewPassword); err != nil {
		if errors.Is(err, users.ErrInvalidCurrentPassword) {
			response.ErrorJSON(w, http.StatusUnauthorized, "invalid_credentials", "Invalid current password", middleware.ID(r.Context()))
			return
		}
		h.writeServiceError(w, r, err)
		return
	}
	response.Data(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	identity, ok := middleware.CurrentIdentity(r.Context())
	if !ok {
		response.ErrorJSON(w, http.StatusUnauthorized, "unauthenticated", "Authentication required", middleware.ID(r.Context()))
		return
	}
	if r.Method != http.MethodDelete {
		methodNotAllowed(w, r)
		return
	}
	if err := h.service.DeleteAccount(r.Context(), identity.UserID); err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	response.Data(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *UserHandler) writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	requestID := middleware.ID(r.Context())
	switch {
	case errors.Is(err, users.ErrInvalidInput):
		response.ErrorJSON(w, http.StatusBadRequest, "invalid_request", "Invalid user data", requestID)
	case errors.Is(err, repository.ErrConflict):
		response.ErrorJSON(w, http.StatusConflict, "conflict", "Username or email is already in use", requestID)
	case errors.Is(err, repository.ErrNotFound):
		response.ErrorJSON(w, http.StatusNotFound, "not_found", "User not found", requestID)
	default:
		response.ErrorJSON(w, http.StatusInternalServerError, "internal_error", "Internal server error", requestID)
	}
}
