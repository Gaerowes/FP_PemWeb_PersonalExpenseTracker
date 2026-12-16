package category

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/middleware"
)

const maxRequestBodyBytes = 1 << 20 // 1 MB

// Handler exposes HTTP endpoints for category CRUD operations.
type Handler struct {
	service *Service
}

// NewHandler creates a category HTTP handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// List handles GET /api/categories (supports optional ?type=income|expense).
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.")
		return
	}

	categoryType := r.URL.Query().Get("type")
	categories, err := h.service.List(r.Context(), userID, categoryType)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", valErr.Message)
			return
		}
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch categories.")
		return
	}

	writeSuccess(w, http.StatusOK, CategoriesPayload{Categories: categories})
}

// GetByID handles GET /api/categories/{id}.
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	if _, ok := middleware.UserIDFromContext(r.Context()); !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.")
		return
	}

	categoryID, err := parseIDParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_CATEGORY_ID", "Invalid category ID.")
		return
	}

	cat, err := h.service.GetByID(r.Context(), categoryID)
	if err != nil {
		handleServiceError(w, err, "Failed to fetch category.")
		return
	}

	writeSuccess(w, http.StatusOK, CategoryPayload{Category: cat})
}

// Create handles POST /api/categories.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.")
		return
	}

	var req CreateCategoryRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST_BODY", "Invalid JSON request body.")
		return
	}

	cat, err := h.service.Create(r.Context(), userID, req)
	if err != nil {
		handleServiceError(w, err, "Failed to create category.")
		return
	}

	writeSuccess(w, http.StatusCreated, CategoryPayload{Category: cat})
}

// Update handles PUT /api/categories/{id}.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.")
		return
	}

	categoryID, err := parseIDParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_CATEGORY_ID", "Invalid category ID.")
		return
	}

	var req UpdateCategoryRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST_BODY", "Invalid JSON request body.")
		return
	}

	cat, err := h.service.Update(r.Context(), userID, categoryID, req)
	if err != nil {
		handleServiceError(w, err, "Failed to update category.")
		return
	}

	writeSuccess(w, http.StatusOK, CategoryPayload{Category: cat})
}

// Delete handles DELETE /api/categories/{id}.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	if _, ok := middleware.UserIDFromContext(r.Context()); !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.")
		return
	}

	categoryID, err := parseIDParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_CATEGORY_ID", "Invalid category ID.")
		return
	}

	if err := h.service.Delete(r.Context(), categoryID); err != nil {
		handleServiceError(w, err, "Failed to delete category.")
		return
	}

	writeSuccess(w, http.StatusOK, map[string]string{
		"message": "Category deleted successfully.",
	})
}

func parseIDParam(r *http.Request) (uint64, error) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id == 0 {
		return 0, errors.New("invalid category id")
	}
	return id, nil
}

func handleServiceError(w http.ResponseWriter, err error, fallbackMsg string) {
	var valErr *ValidationError
	switch {
	case errors.As(err, &valErr):
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", valErr.Message)
	case errors.Is(err, ErrCategoryNotFound):
		writeError(w, http.StatusNotFound, "CATEGORY_NOT_FOUND", "Category not found.")
	case errors.Is(err, ErrDefaultImmutable):
		writeError(w, http.StatusForbidden, "DEFAULT_CATEGORY_IMMUTABLE", "System default categories cannot be modified or deleted.")
	case errors.Is(err, ErrForbidden):
		writeError(w, http.StatusForbidden, "FORBIDDEN", "You do not have permission to access this category.")
	case errors.Is(err, ErrCategoryAlreadyExists):
		writeError(w, http.StatusConflict, "CATEGORY_ALREADY_EXISTS", "Category with the same name and type already exists.")
	case errors.Is(err, ErrCategoryInUse):
		writeError(w, http.StatusConflict, "CATEGORY_IN_USE", "Category is currently used by existing transactions or budgets.")
	default:
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", fallbackMsg)
	}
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
