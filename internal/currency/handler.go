package currency

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// Handler handles HTTP requests related to currency operations.
type Handler struct {
	service *CurrencyService
}

// NewHandler creates a new currency HTTP handler.
func NewHandler(service *CurrencyService) *Handler {
	return &Handler{
		service: service,
	}
}

// RegisterRoutes registers all currency endpoints.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/currency/rate", h.GetRate)
	mux.HandleFunc("GET /api/currency/rates", h.GetRates)
	mux.HandleFunc("GET /api/currency/currencies", h.GetCurrencies)
	mux.HandleFunc("POST /api/currency/convert", h.Convert)
}

// GetRate handles requests for a single exchange rate.
func (h *Handler) GetRate(w http.ResponseWriter, r *http.Request) {
	base := r.URL.Query().Get("base")
	quote := r.URL.Query().Get("quote")

	if strings.TrimSpace(base) == "" || strings.TrimSpace(quote) == "" {
		writeError(w, http.StatusBadRequest, "base and quote parameters are required")
		return
	}

	result, err := h.service.GetRate(r.Context(), base, quote)
	if err != nil {
		writeError(
			w,
			http.StatusBadGateway,
			"Currency exchange service is temporarily unavailable.",
		)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": result,
	})
}

// GetRates handles requests for multiple exchange rates.
func (h *Handler) GetRates(w http.ResponseWriter, r *http.Request) {
	base := r.URL.Query().Get("base")
	quotesParam := r.URL.Query().Get("quotes")

	if strings.TrimSpace(base) == "" || strings.TrimSpace(quotesParam) == "" {
		writeError(w, http.StatusBadRequest, "base and quotes parameters are required")
		return
	}

	quotes := strings.Split(quotesParam, ",")

	result, err := h.service.GetRates(r.Context(), base, quotes)
	if err != nil {
		writeError(
			w,
			http.StatusBadGateway,
			"Currency exchange service is temporarily unavailable.",
		)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": result,
	})
}

// GetCurrencies handles requests for supported fiat currencies.
func (h *Handler) GetCurrencies(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.GetCurrencies(r.Context())
	if err != nil {
		writeError(
			w,
			http.StatusBadGateway,
			"Unable to retrieve supported currencies.",
		)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": result,
	})
}

// Convert handles currency conversion requests.
func (h *Handler) Convert(w http.ResponseWriter, r *http.Request) {
	var request ConversionRequest

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request body")
		return
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		writeError(
			w,
			http.StatusBadRequest,
			"request body must contain only one JSON object",
		)
		return
	}

	result, err := h.service.Convert(r.Context(), request)
	if err != nil {
		message := err.Error()

		switch {
		case strings.HasPrefix(message, "invalid amount:"):
			writeError(
				w,
				http.StatusBadRequest,
				"Amount must be a valid number.",
			)

		case message == "amount must be greater than zero":
			writeError(
				w,
				http.StatusBadRequest,
				"Amount must be greater than zero.",
			)

		case message == "source and target currencies are required":
			writeError(
				w,
				http.StatusBadRequest,
				"Source and target currencies are required.",
			)

		default:
			writeError(
				w,
				http.StatusBadGateway,
				"Currency conversion service is temporarily unavailable.",
			)
		}

		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": result,
	})
}

// writeJSON writes a JSON response.
func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		return
	}
}

// writeError writes a standardized JSON error response.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}
