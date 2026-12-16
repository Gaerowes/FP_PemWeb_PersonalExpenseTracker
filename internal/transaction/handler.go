package transaction

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/middleware"
)

const maxRequestBodyBytes = 1 << 20 // 1 MB

// Handler exposes HTTP endpoints for transaction CRUD operations.
type Handler struct {
	service *Service
}

// NewHandler creates a transaction HTTP handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// List handles GET /api/transactions (supports ?type=, ?category_id=, ?start_date=, ?end_date=).
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.")
		return
	}

	query := r.URL.Query()
	var categoryID uint64
	if rawCatID := query.Get("category_id"); rawCatID != "" {
		parsedID, err := strconv.ParseUint(rawCatID, 10, 64)
		if err != nil || parsedID == 0 {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "category_id must be a positive integer.")
			return
		}
		categoryID = parsedID
	}

	filter := ListFilter{
		Type:       query.Get("type"),
		CategoryID: categoryID,
		StartDate:  query.Get("start_date"),
		EndDate:    query.Get("end_date"),
	}

	transactions, err := h.service.List(r.Context(), userID, filter)
	if err != nil {
		handleServiceError(w, err, "Failed to fetch transactions.")
		return
	}

	writeSuccess(w, http.StatusOK, TransactionsPayload{Transactions: transactions})
}

// GetByID handles GET /api/transactions/{id}.
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	if _, ok := middleware.UserIDFromContext(r.Context()); !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.")
		return
	}

	id, err := parseIDParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_TRANSACTION_ID", "Invalid transaction ID.")
		return
	}

	item, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		handleServiceError(w, err, "Failed to fetch transaction.")
		return
	}

	writeSuccess(w, http.StatusOK, TransactionPayload{Transaction: item})
}

// Create handles POST /api/transactions.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.")
		return
	}

	var req CreateTransactionRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST_BODY", "Invalid JSON request body.")
		return
	}

	item, err := h.service.Create(r.Context(), userID, req)
	if err != nil {
		handleServiceError(w, err, "Failed to create transaction.")
		return
	}

	writeSuccess(w, http.StatusCreated, TransactionPayload{Transaction: item})
}

// Update handles PUT /api/transactions/{id}.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	if _, ok := middleware.UserIDFromContext(r.Context()); !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.")
		return
	}

	id, err := parseIDParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_TRANSACTION_ID", "Invalid transaction ID.")
		return
	}

	var req UpdateTransactionRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST_BODY", "Invalid JSON request body.")
		return
	}

	item, err := h.service.Update(r.Context(), id, req)
	if err != nil {
		handleServiceError(w, err, "Failed to update transaction.")
		return
	}

	writeSuccess(w, http.StatusOK, TransactionPayload{Transaction: item})
}

// Delete handles DELETE /api/transactions/{id}.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	if _, ok := middleware.UserIDFromContext(r.Context()); !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required.")
		return
	}

	id, err := parseIDParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_TRANSACTION_ID", "Invalid transaction ID.")
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		handleServiceError(w, err, "Failed to delete transaction.")
		return
	}

	writeSuccess(w, http.StatusOK, map[string]string{
		"message": "Transaction deleted successfully.",
	})
}

func parseIDParam(r *http.Request) (uint64, error) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id == 0 {
		return 0, errors.New("invalid transaction id")
	}
	return id, nil
}

func handleServiceError(w http.ResponseWriter, err error, fallbackMsg string) {
	var valErr *ValidationError
	switch {
	case errors.As(err, &valErr):
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", valErr.Message)
	case errors.Is(err, ErrCategoryTypeMismatch):
		writeError(w, http.StatusBadRequest, "CATEGORY_TYPE_MISMATCH", err.Error())
	case errors.Is(err, ErrCategoryNotFound):
		writeError(w, http.StatusNotFound, "CATEGORY_NOT_FOUND", "Category not found.")
	case errors.Is(err, ErrTransactionNotFound):
		writeError(w, http.StatusNotFound, "TRANSACTION_NOT_FOUND", "Transaction not found.")
	case errors.Is(err, ErrForbidden):
		writeError(w, http.StatusForbidden, "FORBIDDEN", "You do not have permission to access this resource.")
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
