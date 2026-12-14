package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/ismlint/aihub/backend/internal/auth"
	"github.com/ismlint/aihub/backend/internal/domain"
	"github.com/ismlint/aihub/backend/internal/middleware"
	"github.com/ismlint/aihub/backend/internal/repository"
	"github.com/ismlint/aihub/backend/internal/response"
)

type registerRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type publicUser struct {
	ID        string `json:"id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	CreatedAt string `json:"createdAt"`
}

type AuthHandler struct{ service *auth.Service }

func NewAuthHandler(service *auth.Service) *AuthHandler { return &AuthHandler{service: service} }

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type tokenResponse struct {
	User         publicUser `json:"user"`
	AccessToken  string     `json:"accessToken"`
	RefreshToken string     `json:"refreshToken"`
	ExpiresIn    int64      `json:"expiresIn"`
}

func Register(service *auth.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		requestID := middleware.ID(r.Context())
		if r.Method != http.MethodPost {
			response.ErrorJSON(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed", requestID)
			return
		}
		defer r.Body.Close()
		var input registerRequest
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != nil {
			response.ErrorJSON(w, http.StatusBadRequest, "invalid_request", "Invalid JSON request", requestID)
			return
		}
		var extra any
		if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
			response.ErrorJSON(w, http.StatusBadRequest, "invalid_request", "Request must contain one JSON object", requestID)
			return
		}
		user, err := service.Register(r.Context(), input.Username, input.Email, input.Password)
		if err != nil {
			if errors.Is(err, auth.ErrInvalidInput) {
				response.ErrorJSON(w, http.StatusBadRequest, "invalid_request", "Invalid registration details", requestID)
				return
			}
			if errors.Is(err, repository.ErrConflict) {
				response.ErrorJSON(w, http.StatusConflict, "conflict", "Username or email is already in use", requestID)
				return
			}
			response.ErrorJSON(w, http.StatusInternalServerError, "internal_error", "Internal server error", requestID)
			return
		}
		response.Data(w, http.StatusCreated, map[string]publicUser{"user": {
			ID: user.ID.String(), Username: user.Username, Email: user.Email,
			CreatedAt: user.CreatedAt.UTC().Format("2006-01-02T15:04:05.999999999Z07:00"),
		}})
	}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, r)
		return
	}
	var input loginRequest
	if !decodeJSON(w, r, &input) || input.Email == "" || input.Password == "" {
		response.ErrorJSON(w, http.StatusBadRequest, "invalid_request", "Invalid login request", middleware.ID(r.Context()))
		return
	}
	result, err := h.service.Login(r.Context(), input.Email, input.Password)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			response.ErrorJSON(w, http.StatusUnauthorized, "invalid_credentials", "Invalid credentials", middleware.ID(r.Context()))
			return
		}
		response.ErrorJSON(w, http.StatusInternalServerError, "internal_error", "Internal server error", middleware.ID(r.Context()))
		return
	}
	response.Data(w, http.StatusOK, tokenResponse{User: userResponse(result.User), AccessToken: result.AccessToken, RefreshToken: result.RefreshToken, ExpiresIn: int64(time.Until(result.ExpiresAt).Seconds())})
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, r)
		return
	}
	var input refreshRequest
	if !decodeJSON(w, r, &input) || input.RefreshToken == "" {
		response.ErrorJSON(w, http.StatusBadRequest, "invalid_request", "Invalid refresh request", middleware.ID(r.Context()))
		return
	}
	result, err := h.service.Refresh(r.Context(), input.RefreshToken)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidRefreshToken) {
			response.ErrorJSON(w, http.StatusUnauthorized, "invalid_refresh_token", "Invalid refresh token", middleware.ID(r.Context()))
			return
		}
		response.ErrorJSON(w, http.StatusInternalServerError, "internal_error", "Internal server error", middleware.ID(r.Context()))
		return
	}
	response.Data(w, http.StatusOK, tokenResponse{User: userResponse(result.User), AccessToken: result.AccessToken, RefreshToken: result.RefreshToken, ExpiresIn: int64(time.Until(result.ExpiresAt).Seconds())})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, r)
		return
	}
	identity, ok := middleware.CurrentIdentity(r.Context())
	if !ok {
		response.ErrorJSON(w, http.StatusUnauthorized, "unauthenticated", "Authentication required", middleware.ID(r.Context()))
		return
	}
	if err := h.service.Logout(r.Context(), identity.UserID, identity.SessionID); err != nil {
		response.ErrorJSON(w, http.StatusInternalServerError, "internal_error", "Internal server error", middleware.ID(r.Context()))
		return
	}
	response.Data(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w, r)
		return
	}
	identity, ok := middleware.CurrentIdentity(r.Context())
	if !ok {
		response.ErrorJSON(w, http.StatusUnauthorized, "unauthenticated", "Authentication required", middleware.ID(r.Context()))
		return
	}
	user, err := h.service.UserByID(r.Context(), identity.UserID)
	if err != nil {
		response.ErrorJSON(w, http.StatusInternalServerError, "internal_error", "Internal server error", middleware.ID(r.Context()))
		return
	}
	response.Data(w, http.StatusOK, map[string]publicUser{"user": userResponse(user)})
}

func userResponse(user domain.User) publicUser {
	return publicUser{ID: user.ID.String(), Username: user.Username, Email: user.Email, CreatedAt: user.CreatedAt.UTC().Format(time.RFC3339Nano)}
}

func methodNotAllowed(w http.ResponseWriter, r *http.Request) {
	response.ErrorJSON(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed", middleware.ID(r.Context()))
}

func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) bool {
	defer r.Body.Close()
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return false
	}
	var extra any
	return errors.Is(decoder.Decode(&extra), io.EOF)
}
