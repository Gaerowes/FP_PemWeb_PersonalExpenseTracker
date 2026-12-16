package currency

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newHandlerTestFixture(t *testing.T) (*Handler, *http.ServeMux) {
	t.Helper()

	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch r.URL.Path {
		case "/rate/idr/usd":
			w.Write([]byte(`{
				"date": "2026-12-16",
				"base": "IDR",
				"quote": "USD",
				"rate": 0.000054292
			}`))

		case "/rates":
			w.Write([]byte(`[
				{"date":"2026-12-16","base":"IDR","quote":"USD","rate":0.000054292},
				{"date":"2026-12-16","base":"IDR","quote":"SGD","rate":0.000070581}
			]`))

		case "/currencies":
			w.Write([]byte(`[
				{
					"iso_code":"IDR",
					"iso_numeric":360,
					"name":"Indonesian Rupiah",
					"symbol":"Rp",
					"type":"currency"
				},
				{
					"iso_code":"BTC",
					"name":"Bitcoin",
					"symbol":"BTC",
					"type":"crypto"
				}
			]`))

		default:
			http.NotFound(w, r)
		}
	}))

	t.Cleanup(apiServer.Close)

	service := NewCurrencyService(newTestClient(apiServer))
	handler := NewHandler(service)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	return handler, mux
}

func TestHandlerEndpoints(t *testing.T) {
	_, mux := newHandlerTestFixture(t)

	testCases := []struct {
		name       string
		method     string
		target     string
		body       string
		wantStatus int
	}{
		{
			name:       "get single rate",
			method:     http.MethodGet,
			target:     "/api/currency/rate?base=IDR&quote=USD",
			wantStatus: http.StatusOK,
		},
		{
			name:       "get multiple rates",
			method:     http.MethodGet,
			target:     "/api/currency/rates?base=IDR&quotes=USD,SGD",
			wantStatus: http.StatusOK,
		},
		{
			name:       "get currencies",
			method:     http.MethodGet,
			target:     "/api/currency/currencies",
			wantStatus: http.StatusOK,
		},
		{
			name:   "convert currency",
			method: http.MethodPost,
			target: "/api/currency/convert",
			body: `{
				"amount":"100000",
				"from":"IDR",
				"to":"USD"
			}`,
			wantStatus: http.StatusOK,
		},
		{
			name:       "missing rate parameters",
			method:     http.MethodGet,
			target:     "/api/currency/rate",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing multiple rate parameters",
			method:     http.MethodGet,
			target:     "/api/currency/rates?base=IDR",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid JSON body",
			method:     http.MethodPost,
			target:     "/api/currency/convert",
			body:       `{"amount":`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:   "unknown JSON field",
			method: http.MethodPost,
			target: "/api/currency/convert",
			body: `{
				"amount":"100000",
				"from":"IDR",
				"to":"USD",
				"role":"admin"
			}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:   "invalid conversion amount",
			method: http.MethodPost,
			target: "/api/currency/convert",
			body: `{
				"amount":"-100",
				"from":"IDR",
				"to":"USD"
			}`,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(
				tc.method,
				tc.target,
				strings.NewReader(tc.body),
			)

			recorder := httptest.NewRecorder()
			mux.ServeHTTP(recorder, request)

			if recorder.Code != tc.wantStatus {
				t.Errorf(
					"expected status %d, got %d; response: %s",
					tc.wantStatus,
					recorder.Code,
					recorder.Body.String(),
				)
			}

			if recorder.Header().Get("Content-Type") != "application/json" {
				t.Errorf(
					"expected application/json, got %s",
					recorder.Header().Get("Content-Type"),
				)
			}
		})
	}
}
