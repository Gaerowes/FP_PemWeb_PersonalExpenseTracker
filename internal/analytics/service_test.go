package analytics

import (
	"context"
	"testing"
)

type mockAnalyticsRepository struct {
	summary          Summary
	monthlyItems     []MonthlyReportItem
	categoryStats    []CategoryStatistic
	called           bool
	lastUserID       uint64
	lastYear         int
	lastMonth        int
	lastCategoryType string
}

func (m *mockAnalyticsRepository) GetSummary(
	ctx context.Context,
	userID uint64,
	year, month int,
) (Summary, error) {
	m.called = true
	m.lastUserID = userID
	m.lastYear = year
	m.lastMonth = month
	return m.summary, nil
}

func (m *mockAnalyticsRepository) GetMonthlyReport(
	ctx context.Context,
	userID uint64,
	year int,
) ([]MonthlyReportItem, error) {
	m.called = true
	m.lastUserID = userID
	m.lastYear = year
	return m.monthlyItems, nil
}

func (m *mockAnalyticsRepository) GetCategoryStatistics(
	ctx context.Context,
	userID uint64,
	year, month int,
	categoryType string,
) ([]CategoryStatistic, error) {
	m.called = true
	m.lastUserID = userID
	m.lastYear = year
	m.lastMonth = month
	m.lastCategoryType = categoryType
	return m.categoryStats, nil
}

func TestGetSummary(t *testing.T) {
	repo := &mockAnalyticsRepository{
		summary: Summary{
			TotalIncome:       "15000000.00",
			TotalExpense:      "6500000.00",
			TotalTransactions: 35,
		},
	}

	service := NewService(repo)

	result, err := service.GetSummary(
		context.Background(),
		1,
		2026,
		12,
	)
	if err != nil {
		t.Fatalf("GetSummary returned error: %v", err)
	}

	if result.Balance != "8500000.00" {
		t.Errorf("expected balance 8500000.00, got %s", result.Balance)
	}

	if result.TotalIncome != "15000000.00" {
		t.Errorf("unexpected income: %s", result.TotalIncome)
	}

	if result.TotalExpense != "6500000.00" {
		t.Errorf("unexpected expense: %s", result.TotalExpense)
	}

	if result.TotalTransactions != 35 {
		t.Errorf("expected 35 transactions, got %d", result.TotalTransactions)
	}

	if !repo.called || repo.lastUserID != 1 {
		t.Error("repository was not called with the expected user ID")
	}
}

func TestGetMonthlyReportFillsMissingMonths(t *testing.T) {
	repo := &mockAnalyticsRepository{
		monthlyItems: []MonthlyReportItem{
			{
				Month:        1,
				Income:       "1000000.00",
				Expense:      "250000.00",
				Transactions: 5,
			},
			{
				Month:        12,
				Income:       "2000000.00",
				Expense:      "500000.00",
				Transactions: 8,
			},
		},
	}

	service := NewService(repo)

	result, err := service.GetMonthlyReport(
		context.Background(),
		1,
		2026,
	)
	if err != nil {
		t.Fatalf("GetMonthlyReport returned error: %v", err)
	}

	if len(result.Months) != 12 {
		t.Fatalf("expected 12 months, got %d", len(result.Months))
	}

	if result.Months[0].Month != 1 {
		t.Errorf("expected first month to be January")
	}

	if result.Months[1].Month != 2 {
		t.Errorf("expected second month to be February")
	}

	if result.Months[1].Income != "0.00" ||
		result.Months[1].Expense != "0.00" {
		t.Errorf("missing month should have zero amounts: %+v", result.Months[1])
	}

	if result.Months[11].Income != "2000000.00" {
		t.Errorf("unexpected December income: %s", result.Months[11].Income)
	}

	if result.Year != 2026 {
		t.Errorf("expected year 2026, got %d", result.Year)
	}
}

func TestGetCategoryStatistics(t *testing.T) {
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

	service := NewService(repo)

	result, err := service.GetCategoryStatistics(
		context.Background(),
		1,
		2026,
		12,
		"expense",
	)
	if err != nil {
		t.Fatalf("GetCategoryStatistics returned error: %v", err)
	}

	if len(result) != 1 {
		t.Fatalf("expected 1 category, got %d", len(result))
	}

	if result[0].CategoryName != "Food" {
		t.Errorf("unexpected category: %s", result[0].CategoryName)
	}

	if repo.lastCategoryType != "expense" {
		t.Errorf("expected expense filter, got %s", repo.lastCategoryType)
	}
}

func TestServiceRejectsInvalidInput(t *testing.T) {
	testCases := []struct {
		name   string
		userID uint64
		year   int
		month  int
	}{
		{
			name:   "zero user ID",
			userID: 0,
			year:   2026,
			month:  12,
		},
		{
			name:   "invalid year",
			userID: 1,
			year:   1999,
			month:  12,
		},
		{
			name:   "invalid month",
			userID: 1,
			year:   2026,
			month:  13,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mockAnalyticsRepository{}
			service := NewService(repo)

			_, err := service.GetSummary(
				context.Background(),
				tc.userID,
				tc.year,
				tc.month,
			)

			if err == nil {
				t.Fatal("expected validation error, got nil")
			}

			if repo.called {
				t.Error("repository should not be called for invalid input")
			}
		})
	}
}

func TestGetCategoryStatisticsRejectsInvalidType(t *testing.T) {
	repo := &mockAnalyticsRepository{}
	service := NewService(repo)

	_, err := service.GetCategoryStatistics(
		context.Background(),
		1,
		2026,
		12,
		"transfer",
	)

	if err != ErrInvalidType {
		t.Errorf("expected ErrInvalidType, got %v", err)
	}

	if repo.called {
		t.Error("repository should not be called for invalid category type")
	}
}
