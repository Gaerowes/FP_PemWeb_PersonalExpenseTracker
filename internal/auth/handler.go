package auth

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/middleware"
)

const maxRequestBodyBytes = 1 << 20 // 1 MB

type Handler struct {
	service  *Service
	sessions *SessionManager
}

func NewHandler(service *Service, sessions *SessionManager) *Handler {
	return &Handler{
		service:  service,
		sessions: sessions,
	}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST_BODY", "Invalid JSON request body.")
		return
	}

	profile, err := h.service.Register(r.Context(), req)
	if err != nil {
		var valErr *ValidationError
		switch {
		case errors.As(err, &valErr):
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", valErr.Message)
		case errors.Is(err, ErrEmailAlreadyExists):
			writeError(w, http.StatusConflict, "EMAIL_ALREADY_EXISTS", "Email is already registered.")
		default:
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to register user.")
		}
		return
	}

	writeSuccess(w, http.StatusCreated, RegisterPayload{User: profile})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST_BODY", "Invalid JSON request body.")
		return
	}

	result, err := h.service.Login(r.Context(), req)
	if err != nil {
		var valErr *ValidationError
		switch {
		case errors.As(err, &valErr):
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", valErr.Message)
		case errors.Is(err, ErrInvalidCredentials):
			writeError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password.")
		case errors.Is(err, ErrAccountSuspended):
			writeError(w, http.StatusForbidden, "ACCOUNT_SUSPENDED", "Your account has been suspended.")
		default:
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to log in.")
		}
		return
	}

	h.sessions.SetSessionCookie(w, r, result.SessionID, result.ExpiresAt)
	writeSuccess(w, http.StatusOK, AuthPayload{
		User:      result.User,
		CSRFToken: result.CSRFToken,
	})
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(middleware.SessionCookieName); err == nil && cookie.Value != "" {
		h.service.Logout(cookie.Value)
	}

	h.sessions.ClearSessionCookie(w, r)
	writeSuccess(w, http.StatusOK, map[string]string{
		"message": "Logged out successfully.",
	})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.")
		return
	}

	cookie, err := r.Cookie(middleware.SessionCookieName)
	if err != nil || cookie.Value == "" {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.")
		return
	}

	sessionUserID, csrfToken, sessionOK := h.sessions.GetSession(cookie.Value)
	if !sessionOK || sessionUserID != userID || csrfToken == "" {
		writeError(w, http.StatusUnauthorized, "INVALID_SESSION", "Session is invalid or expired.")
		return
	}

	payload, err := h.service.GetProfile(r.Context(), userID, csrfToken)
	if err != nil {
		switch {
		case errors.Is(err, ErrAccountSuspended):
			h.sessions.DeleteSession(cookie.Value)
			h.sessions.ClearSessionCookie(w, r)
			writeError(w, http.StatusForbidden, "ACCOUNT_SUSPENDED", "Your account has been suspended.")
		case errors.Is(err, ErrUserNotFound):
			h.sessions.DeleteSession(cookie.Value)
			h.sessions.ClearSessionCookie(w, r)
			writeError(w, http.StatusUnauthorized, "INVALID_SESSION", "Session is invalid or expired.")
		default:
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch user profile.")
		}
		return
	}

	writeSuccess(w, http.StatusOK, payload)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return err
	}

	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("unexpected trailing JSON data")
	}

	return nil
}

func writeSuccess(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(middleware.APIResponse{
		Data:  data,
		Error: nil,
	})
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(middleware.APIResponse{
		Data: nil,
		Error: &middleware.APIError{
			Code:    code,
			Message: message,
		},
	})
}
