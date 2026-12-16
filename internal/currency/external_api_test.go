package currency

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestClient(server *httptest.Server) *FrankfurterClient {
	return &FrankfurterClient{
		httpClient: server.Client(),
		baseURL:    server.URL,
	}
}

func TestGetRate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rate/idr/usd" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
			"date": "2026-12-16",
			"base": "IDR",
			"quote": "USD",
			"rate": 0.000054292
		}`))
	}))
	defer server.Close()

	client := newTestClient(server)

	result, err := client.GetRate(context.Background(), "IDR", "USD")
	if err != nil {
		t.Fatalf("GetRate returned error: %v", err)
	}

	if result.Base != "IDR" || result.Quote != "USD" {
		t.Errorf("unexpected currencies: %s/%s", result.Base, result.Quote)
	}

	if result.Rate.String() != "0.000054292" {
		t.Errorf("unexpected rate: %s", result.Rate.String())
	}
}

func TestGetRates(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rates" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		if r.URL.Query().Get("base") != "idr" {
			t.Errorf("unexpected base: %s", r.URL.Query().Get("base"))
		}

		if r.URL.Query().Get("quotes") != "usd,sgd,eur" {
			t.Errorf("unexpected quotes: %s", r.URL.Query().Get("quotes"))
		}

		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`[
			{"date":"2026-12-16","base":"IDR","quote":"USD","rate":0.000054292},
			{"date":"2026-12-16","base":"IDR","quote":"SGD","rate":0.000070581},
			{"date":"2026-12-16","base":"IDR","quote":"EUR","rate":0.000050513}
		]`))
	}))
	defer server.Close()

	client := newTestClient(server)

	result, err := client.GetRates(
		context.Background(),
		"IDR",
		[]string{"USD", "SGD", "EUR"},
	)
	if err != nil {
		t.Fatalf("GetRates returned error: %v", err)
	}

	if len(result) != 3 {
		t.Fatalf("expected 3 rates, got %d", len(result))
	}
}

func TestGetCurrencies(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/currencies" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`[
			{
				"iso_code": "IDR",
				"iso_numeric": "360",
				"name": "Indonesian Rupiah",
				"symbol": "Rp",
				"type": "currency",
				"start_date": "1992-03-25",
				"end_date": "2026-12-16"
			}
		]`))
	}))
	defer server.Close()

	client := newTestClient(server)

	result, err := client.GetCurrencies(context.Background())
	if err != nil {
		t.Fatalf("GetCurrencies returned error: %v", err)
	}

	if len(result) != 1 {
		t.Fatalf("expected 1 currency, got %d", len(result))
	}

	if result[0].ISOCode != "IDR" {
		t.Errorf("expected IDR, got %s", result[0].ISOCode)
	}
}

func TestAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"message":"Currency not found"}`))
	}))
	defer server.Close()

	client := newTestClient(server)

	_, err := client.GetRate(context.Background(), "XXX", "USD")

	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	if !strings.Contains(err.Error(), "404") {
		t.Errorf("expected HTTP 404 error, got: %v", err)
	}
}
