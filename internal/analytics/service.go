package analytics

import (
	"context"
	"errors"
	"fmt"

	"github.com/shopspring/decimal"
)

var (
	ErrInvalidPeriod = errors.New("invalid reporting period")
	ErrInvalidType   = errors.New("invalid transaction type")
	ErrInvalidUser   = errors.New("invalid user ID")
)

// ValidationError represents invalid client input.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// Service handles analytics business logic.
type Service struct {
	repo Repository
}

// NewService creates a new analytics service.
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// GetSummary retrieves financial summary for a specific month.
func (s *Service) GetSummary(
	ctx context.Context,
	userID uint64,
	year, month int,
) (Summary, error) {
	if userID == 0 {
		return Summary{}, ErrInvalidUser
	}

	if err := validatePeriod(year, month); err != nil {
		return Summary{}, err
	}

	result, err := s.repo.GetSummary(ctx, userID, year, month)
	if err != nil {
		return Summary{}, fmt.Errorf("get analytics summary: %w", err)
	}

	income, err := decimal.NewFromString(result.TotalIncome)
	if err != nil {
		return Summary{}, fmt.Errorf("invalid total income from repository: %w", err)
	}

	expense, err := decimal.NewFromString(result.TotalExpense)
	if err != nil {
		return Summary{}, fmt.Errorf("invalid total expense from repository: %w", err)
	}

	result.Balance = income.Sub(expense).StringFixed(2)

	return result, nil
}

// GetMonthlyReport retrieves a complete 12-month financial report.
func (s *Service) GetMonthlyReport(
	ctx context.Context,
	userID uint64,
	year int,
) (MonthlyReport, error) {
	if userID == 0 {
		return MonthlyReport{}, ErrInvalidUser
	}

	if err := validateYear(year); err != nil {
		return MonthlyReport{}, err
	}

	items, err := s.repo.GetMonthlyReport(ctx, userID, year)
	if err != nil {
		return MonthlyReport{}, fmt.Errorf("get monthly analytics: %w", err)
	}

	// Index repository results by month.
	monthlyData := make(map[int]MonthlyReportItem, len(items))

	for _, item := range items {
		if item.Month < 1 || item.Month > 12 {
			return MonthlyReport{}, fmt.Errorf(
				"repository returned invalid month: %d",
				item.Month,
			)
		}

		monthlyData[item.Month] = item
	}

	// Fill missing months with zero values.
	result := MonthlyReport{
		Year:   year,
		Months: make([]MonthlyReportItem, 12),
	}

	for month := 1; month <= 12; month++ {
		item, exists := monthlyData[month]

		if !exists {
			item = MonthlyReportItem{
				Month:        month,
				Income:       "0.00",
				Expense:      "0.00",
				Transactions: 0,
			}
		}

		item.Month = month
		result.Months[month-1] = item
	}

	return result, nil
}

// GetCategoryStatistics retrieves statistics grouped by category.
func (s *Service) GetCategoryStatistics(
	ctx context.Context,
	userID uint64,
	year, month int,
	categoryType string,
) ([]CategoryStatistic, error) {
	if userID == 0 {
		return nil, ErrInvalidUser
	}

	if err := validatePeriod(year, month); err != nil {
		return nil, err
	}

	if categoryType != "" &&
		categoryType != "income" &&
		categoryType != "expense" {
		return nil, ErrInvalidType
	}

	result, err := s.repo.GetCategoryStatistics(
		ctx,
		userID,
		year,
		month,
		categoryType,
	)
	if err != nil {
		return nil, fmt.Errorf("get category statistics: %w", err)
	}

	return result, nil
}

func validatePeriod(year, month int) error {
	if err := validateYear(year); err != nil {
		return err
	}

	if month < 1 || month > 12 {
		return &ValidationError{
			Message: "Month must be between 1 and 12.",
		}
	}

	return nil
}

func validateYear(year int) error {
	if year < 2000 || year > 9999 {
		return &ValidationError{
			Message: "Year must be between 2000 and 9999.",
		}
	}

	return nil
}
