package budget

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/middleware"
)

const maxRequestBodyBytes = 1 << 20 // 1 MB

// Handler exposes HTTP endpoints for budget CRUD and usage monitoring.
type Handler struct {
	service *Service
}

// NewHandler creates a budget HTTP handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// List handles GET /api/budgets (supports ?month=, ?year=, ?category_id=).
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.")
		return
	}

	query := r.URL.Query()
	var filter ListFilter

	if rawMonth := query.Get("month"); rawMonth != "" {
		m, err := strconv.ParseUint(rawMonth, 10, 8)
		if err != nil || m == 0 {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "month must be an integer between 1 and 12.")
			return
		}
		filter.Month = uint8(m)
	}

	if rawYear := query.Get("year"); rawYear != "" {
		y, err := strconv.ParseUint(rawYear, 10, 16)
		if err != nil || y == 0 {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "year must be a valid integer.")
			return
		}
		filter.Year = uint16(y)
	}

	if rawCatID := query.Get("category_id"); rawCatID != "" {
		catID, err := strconv.ParseUint(rawCatID, 10, 64)
		if err != nil || catID == 0 {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "category_id must be a positive integer.")
			return
		}
		filter.CategoryID = catID
	}

	payload, err := h.service.List(r.Context(), userID, filter)
	if err != nil {
		handleServiceError(w, err, "Failed to fetch budgets.")
		return
	}

	writeSuccess(w, http.StatusOK, payload)
}

// GetByID handles GET /api/budgets/{id}.
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	if _, ok := middleware.UserIDFromContext(r.Context()); !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.")
		return
	}

	id, err := parseIDParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_BUDGET_ID", "Invalid budget ID.")
		return
	}

	item, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		handleServiceError(w, err, "Failed to fetch budget.")
		return
	}

	writeSuccess(w, http.StatusOK, BudgetPayload{Budget: item})
}

// Create handles POST /api/budgets.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.")
		return
	}

	var req CreateBudgetRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST_BODY", "Invalid JSON request body.")
		return
	}

	item, err := h.service.Create(r.Context(), userID, req)
	if err != nil {
		handleServiceError(w, err, "Failed to create budget.")
		return
	}

	writeSuccess(w, http.StatusCreated, BudgetPayload{Budget: item})
}

// Update handles PUT /api/budgets/{id}.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	if _, ok := middleware.UserIDFromContext(r.Context()); !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.")
		return
	}

	id, err := parseIDParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_BUDGET_ID", "Invalid budget ID.")
		return
	}

	var req UpdateBudgetRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST_BODY", "Invalid JSON request body.")
		return
	}

	item, err := h.service.Update(r.Context(), id, req)
	if err != nil {
		handleServiceError(w, err, "Failed to update budget.")
		return
	}

	writeSuccess(w, http.StatusOK, BudgetPayload{Budget: item})
}

// Delete handles DELETE /api/budgets/{id}.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	if _, ok := middleware.UserIDFromContext(r.Context()); !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.")
		return
	}

	id, err := parseIDParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_BUDGET_ID", "Invalid budget ID.")
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		handleServiceError(w, err, "Failed to delete budget.")
		return
	}

	writeSuccess(w, http.StatusOK, map[string]string{
		"message": "Budget deleted successfully.",
	})
}

func parseIDParam(r *http.Request) (uint64, error) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id == 0 {
		return 0, errors.New("invalid budget id")
	}
	return id, nil
}

func handleServiceError(w http.ResponseWriter, err error, fallbackMsg string) {
	var valErr *ValidationError
	switch {
	case errors.As(err, &valErr):
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", valErr.Message)
	case errors.Is(err, ErrInvalidBudgetCategory):
		writeError(w, http.StatusBadRequest, "INVALID_BUDGET_CATEGORY", err.Error())
	case errors.Is(err, ErrCategoryNotFound):
		writeError(w, http.StatusNotFound, "CATEGORY_NOT_FOUND", "Category not found.")
	case errors.Is(err, ErrBudgetNotFound):
		writeError(w, http.StatusNotFound, "BUDGET_NOT_FOUND", "Budget not found.")
	case errors.Is(err, ErrForbidden):
		writeError(w, http.StatusForbidden, "FORBIDDEN", "You do not have permission to access this resource.")
	case errors.Is(err, ErrBudgetAlreadyExists):
		writeError(w, http.StatusConflict, "BUDGET_ALREADY_EXISTS", "A budget already exists for this category and period.")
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
