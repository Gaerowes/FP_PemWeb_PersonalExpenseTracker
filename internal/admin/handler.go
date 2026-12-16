package admin

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/middleware"
)

const maxRequestBodyBytes = 1 << 20

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.service.ListUsers(r.Context())
	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"LIST_USERS_FAILED",
			"Failed to retrieve users.",
		)
		return
	}

	writeSuccess(w, http.StatusOK, UsersPayload{Users: users})
}

func (h *Handler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || id == 0 {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_USER_ID",
			"Invalid user ID.",
		)
		return
	}

	var req UpdateUserRequest

	if err := decodeJSON(w, r, &req); err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_REQUEST_BODY",
			"Invalid JSON request body.",
		)
		return
	}

	actorID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(
			w,
			http.StatusUnauthorized,
			"UNAUTHORIZED",
			"Authentication required.",
		)
		return
	}

	user, err := h.service.UpdateUser(
		r.Context(),
		actorID,
		id,
		req,
	)

	switch {
	case errors.Is(err, ErrInvalidUpdate):
		writeError(w, http.StatusBadRequest, "INVALID_UPDATE", "Invalid role or status.")
		return

	case errors.Is(err, ErrCannotModifySelf):
		writeError(w, http.StatusForbidden, "SELF_MODIFICATION_NOT_ALLOWED", "You cannot modify your own account.")
		return

	case errors.Is(err, ErrUserNotFound):
		writeError(w, http.StatusNotFound, "USER_NOT_FOUND", "User not found.")
		return

	case errors.Is(err, ErrLastActiveAdmin):
		writeError(w, http.StatusConflict, "LAST_ACTIVE_ADMIN", "At least one active administrator must remain.")
		return

	case err != nil:
		writeError(w, http.StatusInternalServerError, "UPDATE_USER_FAILED", "Failed to update user.")
		return
	}

	writeSuccess(w, http.StatusOK, UserPayload{User: user})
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
