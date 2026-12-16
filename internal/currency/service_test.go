package currency

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestService(server *httptest.Server) *CurrencyService {
	client := newTestClient(server)

	return NewCurrencyService(client)
}

func TestServiceGetCurrenciesFiltersCrypto(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`[
			{
				"iso_code": "IDR",
				"iso_numeric": "360",
				"name": "Indonesian Rupiah",
				"symbol": "Rp",
				"type": "currency"
			},
			{
				"iso_code": "USD",
				"iso_numeric": 840,
				"name": "United States Dollar",
				"symbol": "$",
				"type": "currency"
			},
			{
				"iso_code": "BTC",
				"name": "Bitcoin",
				"symbol": "BTC",
				"type": "crypto"
			}
		]`))
	}))
	defer server.Close()

	service := newTestService(server)

	result, err := service.GetCurrencies(context.Background())
	if err != nil {
		t.Fatalf("GetCurrencies returned error: %v", err)
	}

	if len(result) != 2 {
		t.Fatalf("expected 2 fiat currencies, got %d", len(result))
	}

	for _, currency := range result {
		if currency.Type != "currency" {
			t.Errorf("unexpected currency type: %s", currency.Type)
		}
	}
}

func TestServiceConvert(t *testing.T) {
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

	service := newTestService(server)

	request := ConversionRequest{
		Amount: "100000",
		From:   "IDR",
		To:     "USD",
	}

	result, err := service.Convert(context.Background(), request)
	if err != nil {
		t.Fatalf("Convert returned error: %v", err)
	}

	if result.ConvertedAmount != "5.4292" {
		t.Errorf("expected converted amount 5.4292, got %s", result.ConvertedAmount)
	}

	if result.Base != "IDR" || result.Quote != "USD" {
		t.Errorf("unexpected currencies: %s/%s", result.Base, result.Quote)
	}

	if result.RateDate != "2026-12-16" {
		t.Errorf("unexpected rate date: %s", result.RateDate)
	}
}

func TestServiceConvertInvalidAmount(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("API should not be called for invalid amount")
	}))
	defer server.Close()

	service := newTestService(server)

	testCases := []struct {
		name   string
		amount string
	}{
		{name: "non numeric", amount: "abc"},
		{name: "zero", amount: "0"},
		{name: "negative", amount: "-100"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			request := ConversionRequest{
				Amount: tc.amount,
				From:   "IDR",
				To:     "USD",
			}

			_, err := service.Convert(context.Background(), request)

			if err == nil {
				t.Errorf("expected error for amount %q", tc.amount)
			}
		})
	}
}
