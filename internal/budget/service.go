package budget

import (
	"context"
	"errors"

	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/category"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/middleware"
	"github.com/shopspring/decimal"
)

const (
	minBudgetMonth = 1
	maxBudgetMonth = 12
	minBudgetYear  = 2000
	maxBudgetYear  = 2100
)

var maxBudgetLimit = decimal.RequireFromString("9999999999999.99")

var (
	// ErrForbidden indicates the user does not own the budget or selected category.
	ErrForbidden = errors.New("forbidden")
	// ErrCategoryNotFound indicates the referenced category does not exist.
	ErrCategoryNotFound = errors.New("category not found")
	// ErrInvalidBudgetCategory indicates budgets can only target expense categories.
	ErrInvalidBudgetCategory = errors.New("budgets can only be set for expense categories")
)

// CategoryLookup abstracts category lookup for budget validation.
type CategoryLookup interface {
	FindByID(ctx context.Context, id uint64) (category.Category, error)
}

// ValidationError represents invalid client input.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// Service implements budget management and spending monitoring logic.
type Service struct {
	repo       Repository
	categories CategoryLookup
}

// NewService creates a new budget Service.
func NewService(repo Repository, categories CategoryLookup) *Service {
	return &Service{
		repo:       repo,
		categories: categories,
	}
}

// List returns budgets owned by userID with usage metrics and an overall summary.
func (s *Service) List(ctx context.Context, userID uint64, filter ListFilter) (BudgetsPayload, error) {
	if filter.Month != 0 && (filter.Month < minBudgetMonth || filter.Month > maxBudgetMonth) {
		return BudgetsPayload{}, &ValidationError{Message: "month must be between 1 and 12."}
	}
	if filter.Year != 0 && (filter.Year < minBudgetYear || filter.Year > maxBudgetYear) {
		return BudgetsPayload{}, &ValidationError{Message: "year must be between 2000 and 2100."}
	}

	items, err := s.repo.ListByUser(ctx, userID, filter)
	if err != nil {
		return BudgetsPayload{}, err
	}

	summary := BudgetSummary{
		TotalLimit:     decimal.Zero.Round(2),
		TotalSpent:     decimal.Zero.Round(2),
		TotalRemaining: decimal.Zero.Round(2),
	}

	for i := range items {
		items[i] = enrichBudgetUsage(items[i])
		summary.TotalLimit = summary.TotalLimit.Add(items[i].AmountLimit)
		summary.TotalSpent = summary.TotalSpent.Add(items[i].Spent)
		summary.TotalRemaining = summary.TotalRemaining.Add(items[i].Remaining)

		switch items[i].Status {
		case StatusExceeded:
			summary.ExceededCount++
		case StatusWarning:
			summary.WarningCount++
		}
	}

	return BudgetsPayload{
		Budgets: items,
		Summary: summary,
	}, nil
}

// GetByID retrieves a budget with usage monitoring if owned by the authenticated user.
func (s *Service) GetByID(ctx context.Context, id uint64) (Budget, error) {
	item, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return Budget{}, err
	}

	if !middleware.IsResourceOwner(ctx, item.UserID) {
		return Budget{}, ErrForbidden
	}

	return enrichBudgetUsage(item), nil
}

// Create validates input and expense category relation, then creates a monthly budget.
func (s *Service) Create(ctx context.Context, userID uint64, req CreateBudgetRequest) (Budget, error) {
	limit, err := validateBudgetInput(req.CategoryID, req.AmountLimit, req.Month, req.Year)
	if err != nil {
		return Budget{}, err
	}

	if err := s.validateExpenseCategory(ctx, req.CategoryID); err != nil {
		return Budget{}, err
	}

	created, err := s.repo.Create(ctx, Budget{
		UserID:      userID,
		CategoryID:  req.CategoryID,
		AmountLimit: limit,
		Month:       req.Month,
		Year:        req.Year,
	})
	if err != nil {
		return Budget{}, err
	}

	return enrichBudgetUsage(created), nil
}

// Update validates ownership and updates an existing budget's limit, category, or period.
func (s *Service) Update(ctx context.Context, id uint64, req UpdateBudgetRequest) (Budget, error) {
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return Budget{}, err
	}

	if !middleware.IsResourceOwner(ctx, existing.UserID) {
		return Budget{}, ErrForbidden
	}

	limit, err := validateBudgetInput(req.CategoryID, req.AmountLimit, req.Month, req.Year)
	if err != nil {
		return Budget{}, err
	}

	if err := s.validateExpenseCategory(ctx, req.CategoryID); err != nil {
		return Budget{}, err
	}

	existing.CategoryID = req.CategoryID
	existing.AmountLimit = limit
	existing.Month = req.Month
	existing.Year = req.Year

	updated, err := s.repo.Update(ctx, existing)
	if err != nil {
		return Budget{}, err
	}

	return enrichBudgetUsage(updated), nil
}

// Delete removes a budget if owned by the authenticated user.
func (s *Service) Delete(ctx context.Context, id uint64) error {
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if !middleware.IsResourceOwner(ctx, existing.UserID) {
		return ErrForbidden
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) validateExpenseCategory(ctx context.Context, categoryID uint64) error {
	cat, err := s.categories.FindByID(ctx, categoryID)
	if err != nil {
		if errors.Is(err, category.ErrCategoryNotFound) {
			return ErrCategoryNotFound
		}
		return err
	}

	if !cat.IsDefault {
		if cat.UserID == nil || !middleware.IsResourceOwner(ctx, *cat.UserID) {
			return ErrForbidden
		}
	}

	if cat.Type != category.TypeExpense {
		return ErrInvalidBudgetCategory
	}

	return nil
}

func validateBudgetInput(categoryID uint64, amountLimit decimal.Decimal, month uint8, year uint16) (decimal.Decimal, error) {
	if categoryID == 0 {
		return decimal.Zero, &ValidationError{Message: "category_id is required."}
	}

	if amountLimit.IsNegative() {
		return decimal.Zero, &ValidationError{Message: "amount_limit must be zero or positive."}
	}
	if amountLimit.GreaterThan(maxBudgetLimit) {
		return decimal.Zero, &ValidationError{Message: "amount_limit exceeds maximum allowed value."}
	}
	if !amountLimit.Equal(amountLimit.Round(2)) {
		return decimal.Zero, &ValidationError{Message: "amount_limit must have at most 2 decimal places."}
	}

	if month < minBudgetMonth || month > maxBudgetMonth {
		return decimal.Zero, &ValidationError{Message: "month must be between 1 and 12."}
	}

	if year < minBudgetYear || year > maxBudgetYear {
		return decimal.Zero, &ValidationError{Message: "year must be between 2000 and 2100."}
	}

	return amountLimit.Round(2), nil
}

func enrichBudgetUsage(b Budget) Budget {
	b.AmountLimit = b.AmountLimit.Round(2)
	b.Spent = b.Spent.Round(2)
	b.Remaining = b.AmountLimit.Sub(b.Spent).Round(2)

	if b.AmountLimit.IsZero() {
		if b.Spent.GreaterThan(decimal.Zero) {
			b.UsagePercentage = 100.0
			b.Status = StatusExceeded
		} else {
			b.UsagePercentage = 0.0
			b.Status = StatusOnTrack
		}
		return b
	}

	pct := b.Spent.Div(b.AmountLimit).Mul(decimal.NewFromInt(100)).Round(2)
	b.UsagePercentage, _ = pct.Float64()

	switch {
	case b.Spent.GreaterThan(b.AmountLimit):
		b.Status = StatusExceeded
	case b.UsagePercentage >= warningThresholdPercent:
		b.Status = StatusWarning
	default:
		b.Status = StatusOnTrack
	}

	return b
}