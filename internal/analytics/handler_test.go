package analytics

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/middleware"
)

type analyticsSessionStore struct{}

func (s analyticsSessionStore) GetSession(
	sessionID string,
) (uint64, string, bool) {
	if sessionID == "valid-session" {
		return 1, "test-csrf-token", true
	}

	return 0, "", false
}

func newAuthenticatedHandler(handler http.HandlerFunc) http.Handler {
	return middleware.Authenticate(analyticsSessionStore{})(handler)
}

func newAuthenticatedRequest(method, target string) *http.Request {
	request := httptest.NewRequest(method, target, nil)

	request.AddCookie(&http.Cookie{
		Name:  middleware.SessionCookieName,
		Value: "valid-session",
	})

	return request
}

func TestSummaryHandlerSuccess(t *testing.T) {
	repo := &mockAnalyticsRepository{
		summary: Summary{
			TotalIncome:       "15000000.00",
			TotalExpense:      "6500000.00",
			TotalTransactions: 35,
		},
	}

	handler := NewHandler(NewService(repo))

	request := newAuthenticatedRequest(
		http.MethodGet,
		"/api/analytics/summary?year=2026&month=12",
	)

	recorder := httptest.NewRecorder()

	newAuthenticatedHandler(handler.Summary).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected HTTP 200, got %d: %s",
			recorder.Code, recorder.Body.String())
	}

	if !strings.Contains(recorder.Body.String(), `"balance":"8500000.00"`) {
		t.Errorf("expected correct balance, got: %s", recorder.Body.String())
	}

	if repo.lastUserID != 1 {
		t.Errorf("expected user ID 1, got %d", repo.lastUserID)
	}
}

func TestMonthlyHandlerSuccess(t *testing.T) {
	repo := &mockAnalyticsRepository{
		monthlyItems: []MonthlyReportItem{
			{
				Month:        1,
				Income:       "1000000.00",
				Expense:      "250000.00",
				Transactions: 5,
			},
		},
	}

	handler := NewHandler(NewService(repo))

	request := newAuthenticatedRequest(
		http.MethodGet,
		"/api/analytics/monthly?year=2026",
	)

	recorder := httptest.NewRecorder()

	newAuthenticatedHandler(handler.Monthly).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected HTTP 200, got %d: %s",
			recorder.Code, recorder.Body.String())
	}

	var response struct {
		Data MonthlyReport `json:"data"`
	}

	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(response.Data.Months) != 12 {
		t.Errorf("expected 12 months, got %d", len(response.Data.Months))
	}
}

func TestCategoriesHandlerSuccess(t *testing.T) {
	repo := &mockAnalyticsRepository{
		categoryStats: []CategoryStatistic{
			{
				CategoryID:       1,
				CategoryName:     "Food",
				Type:             "expense",
				TotalAmount:      "1500000.00",
				TransactionCount: 12,
			},
		},
	}

	handler := NewHandler(NewService(repo))

	request := newAuthenticatedRequest(
		http.MethodGet,
		"/api/analytics/categories?year=2026&month=12&type=expense",
	)

	recorder := httptest.NewRecorder()

	newAuthenticatedHandler(handler.Categories).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected HTTP 200, got %d: %s",
			recorder.Code, recorder.Body.String())
	}

	if !strings.Contains(recorder.Body.String(), `"category_name":"Food"`) {
		t.Errorf("expected Food category, got: %s", recorder.Body.String())
	}

	if repo.lastUserID != 1 {
		t.Errorf("expected user ID 1, got %d", repo.lastUserID)
	}
}

func TestAnalyticsHandlerUnauthorized(t *testing.T) {
	repo := &mockAnalyticsRepository{}
	handler := NewHandler(NewService(repo))

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/analytics/summary?year=2026&month=12",
		nil,
	)

	recorder := httptest.NewRecorder()

	newAuthenticatedHandler(handler.Summary).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Errorf("expected HTTP 401, got %d", recorder.Code)
	}

	if repo.called {
		t.Error("repository should not be called without authentication")
	}
}

func TestAnalyticsHandlerInvalidParameters(t *testing.T) {
	handler := NewHandler(NewService(&mockAnalyticsRepository{}))

	testCases := []struct {
		name   string
		target string
	}{
		{
			name:   "missing year",
			target: "/api/analytics/summary?month=12",
		},
		{
			name:   "missing month",
			target: "/api/analytics/summary?year=2026",
		},
		{
			name:   "invalid month",
			target: "/api/analytics/summary?year=2026&month=13",
		},
		{
			name:   "invalid category type",
			target: "/api/analytics/categories?year=2026&month=12&type=transfer",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			request := newAuthenticatedRequest(http.MethodGet, tc.target)
			recorder := httptest.NewRecorder()

			newAuthenticatedHandler(handler.Summary).ServeHTTP(recorder, request)

			if strings.Contains(tc.name, "category") {
				recorder = httptest.NewRecorder()
				newAuthenticatedHandler(handler.Categories).ServeHTTP(recorder, request)
			}

			if recorder.Code != http.StatusBadRequest {
				t.Errorf("expected HTTP 400, got %d: %s",
					recorder.Code, recorder.Body.String())
			}
		})
	}
}
