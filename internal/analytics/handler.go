package analytics

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/middleware"
)

// Handler exposes HTTP endpoints for analytics.
type Handler struct {
	service *Service
}

// NewHandler creates a new analytics handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Summary handles GET /api/analytics/summary.
func (h *Handler) Summary(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.")
		return
	}

	year, month, err := parseYearMonth(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	result, err := h.service.GetSummary(r.Context(), userID, year, month)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeSuccess(w, http.StatusOK, result)
}

// Monthly handles GET /api/analytics/monthly.
func (h *Handler) Monthly(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.")
		return
	}

	year, err := parseYear(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	result, err := h.service.GetMonthlyReport(r.Context(), userID, year)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeSuccess(w, http.StatusOK, result)
}

// Categories handles GET /api/analytics/categories.
func (h *Handler) Categories(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.")
		return
	}

	year, month, err := parseYearMonth(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	categoryType := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("type")))

	result, err := h.service.GetCategoryStatistics(
		r.Context(),
		userID,
		year,
		month,
		categoryType,
	)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeSuccess(w, http.StatusOK, result)
}

// parseYearMonth retrieves and parses required year and month parameters.
func parseYearMonth(r *http.Request) (int, int, error) {
	year, err := parseYear(r)
	if err != nil {
		return 0, 0, err
	}

	monthValue := r.URL.Query().Get("month")
	if monthValue == "" {
		return 0, 0, errors.New("month parameter is required")
	}

	month, err := strconv.Atoi(monthValue)
	if err != nil {
		return 0, 0, errors.New("month must be a valid number")
	}

	return year, month, nil
}

// parseYear retrieves and parses the required year parameter.
func parseYear(r *http.Request) (int, error) {
	yearValue := r.URL.Query().Get("year")
	if yearValue == "" {
		return 0, errors.New("year parameter is required")
	}

	year, err := strconv.Atoi(yearValue)
	if err != nil {
		return 0, errors.New("year must be a valid number")
	}

	return year, nil
}

// handleServiceError maps service errors to HTTP responses.
func handleServiceError(w http.ResponseWriter, err error) {
	var validationErr *ValidationError

	switch {
	case errors.Is(err, ErrInvalidUser):
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.")

	case errors.Is(err, ErrInvalidType):
		writeError(w, http.StatusBadRequest, "INVALID_TYPE", "Type must be either 'income' or 'expense'.")

	case errors.As(err, &validationErr):
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", validationErr.Message)

	default:
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve analytics.")
	}
}

// writeSuccess writes a standardized successful JSON response.
func writeSuccess(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(middleware.APIResponse{
		Data:  data,
		Error: nil,
	})
}

// writeError writes a standardized error JSON response.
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
