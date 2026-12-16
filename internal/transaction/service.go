package transaction

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/category"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/middleware"
	"github.com/shopspring/decimal"
)

const maxDescriptionLength = 255

var maxTransactionAmount = decimal.RequireFromString("9999999999999.99")

var (
	// ErrForbidden indicates the user does not own the transaction or selected category.
	ErrForbidden = errors.New("forbidden")
	// ErrCategoryNotFound indicates the referenced category does not exist.
	ErrCategoryNotFound = errors.New("category not found")
	// ErrCategoryTypeMismatch indicates transaction type differs from category type.
	ErrCategoryTypeMismatch = errors.New("transaction type must match the selected category type")
)

// CategoryLookup abstracts category lookup for transaction validation.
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

// Service implements transaction business rules and ownership checks.
type Service struct {
	repo       Repository
	categories CategoryLookup
}

// NewService creates a new transaction Service.
func NewService(repo Repository, categories CategoryLookup) *Service {
	return &Service{
		repo:       repo,
		categories: categories,
	}
}

// List returns transactions belonging to userID with optional filters.
func (s *Service) List(ctx context.Context, userID uint64, filter ListFilter) ([]Transaction, error) {
	normalizedType := strings.ToLower(strings.TrimSpace(filter.Type))
	if normalizedType != "" && !isValidType(normalizedType) {
		return nil, &ValidationError{Message: "Transaction type must be either 'income' or 'expense'."}
	}
	filter.Type = normalizedType

	if filter.StartDate != "" {
		if _, err := time.Parse(time.DateOnly, filter.StartDate); err != nil {
			return nil, &ValidationError{Message: "start_date must be in YYYY-MM-DD format."}
		}
	}
	if filter.EndDate != "" {
		if _, err := time.Parse(time.DateOnly, filter.EndDate); err != nil {
			return nil, &ValidationError{Message: "end_date must be in YYYY-MM-DD format."}
		}
	}
	if filter.StartDate != "" && filter.EndDate != "" && filter.StartDate > filter.EndDate {
		return nil, &ValidationError{Message: "start_date must not be after end_date."}
	}

	return s.repo.ListByUser(ctx, userID, filter)
}

// GetByID retrieves a transaction if owned by the authenticated user.
func (s *Service) GetByID(ctx context.Context, id uint64) (Transaction, error) {
	item, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return Transaction{}, err
	}

	if !middleware.IsResourceOwner(ctx, item.UserID) {
		return Transaction{}, ErrForbidden
	}

	return item, nil
}

// Create validates input and category relation, then stores a new transaction.
func (s *Service) Create(ctx context.Context, userID uint64, req CreateTransactionRequest) (Transaction, error) {
	txType, amount, desc, txDate, err := validateTransactionInput(
		req.CategoryID,
		req.Type,
		req.Amount,
		req.Description,
		req.TransactionDate,
	)
	if err != nil {
		return Transaction{}, err
	}

	if err := s.validateCategoryAccess(ctx, req.CategoryID, txType); err != nil {
		return Transaction{}, err
	}

	return s.repo.Create(ctx, Transaction{
		UserID:          userID,
		CategoryID:      req.CategoryID,
		Type:            txType,
		Amount:          amount,
		Description:     desc,
		TransactionDate: txDate,
	})
}

// Update validates ownership, category relation, and updates an existing transaction.
func (s *Service) Update(ctx context.Context, id uint64, req UpdateTransactionRequest) (Transaction, error) {
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return Transaction{}, err
	}

	if !middleware.IsResourceOwner(ctx, existing.UserID) {
		return Transaction{}, ErrForbidden
	}

	txType, amount, desc, txDate, err := validateTransactionInput(
		req.CategoryID,
		req.Type,
		req.Amount,
		req.Description,
		req.TransactionDate,
	)
	if err != nil {
		return Transaction{}, err
	}

	if err := s.validateCategoryAccess(ctx, req.CategoryID, txType); err != nil {
		return Transaction{}, err
	}

	existing.CategoryID = req.CategoryID
	existing.Type = txType
	existing.Amount = amount
	existing.Description = desc
	existing.TransactionDate = txDate

	return s.repo.Update(ctx, existing)
}

// Delete removes a transaction if owned by the authenticated user.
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

func (s *Service) validateCategoryAccess(ctx context.Context, categoryID uint64, expectedType string) error {
	cat, err := s.categories.FindByID(ctx, categoryID)
	if err != nil {
		if errors.Is(err, category.ErrCategoryNotFound) {
			return ErrCategoryNotFound
		}
		return err
	}

	// User can use system default categories or their own custom categories.
	if !cat.IsDefault {
		if cat.UserID == nil || !middleware.IsResourceOwner(ctx, *cat.UserID) {
			return ErrForbidden
		}
	}

	if cat.Type != expectedType {
		return ErrCategoryTypeMismatch
	}

	return nil
}

func validateTransactionInput(
	categoryID uint64,
	rawType string,
	amount decimal.Decimal,
	rawDescription string,
	rawDate string,
) (string, decimal.Decimal, string, string, error) {
	if categoryID == 0 {
		return "", decimal.Zero, "", "", &ValidationError{Message: "category_id is required."}
	}

	txType := strings.ToLower(strings.TrimSpace(rawType))
	if !isValidType(txType) {
		return "", decimal.Zero, "", "", &ValidationError{Message: "Transaction type must be either 'income' or 'expense'."}
	}

	if !amount.GreaterThan(decimal.Zero) {
		return "", decimal.Zero, "", "", &ValidationError{Message: "Amount must be greater than zero."}
	}
	if amount.GreaterThan(maxTransactionAmount) {
		return "", decimal.Zero, "", "", &ValidationError{Message: "Amount exceeds maximum allowed value."}
	}
	if !amount.Equal(amount.Round(2)) {
		return "", decimal.Zero, "", "", &ValidationError{Message: "Amount must have at most 2 decimal places."}
	}

	description := strings.TrimSpace(rawDescription)
	if utf8.RuneCountInString(description) > maxDescriptionLength {
		return "", decimal.Zero, "", "", &ValidationError{Message: "Description must not exceed 255 characters."}
	}

	txDate := strings.TrimSpace(rawDate)
	if txDate == "" {
		return "", decimal.Zero, "", "", &ValidationError{Message: "transaction_date is required."}
	}
	if _, err := time.Parse(time.DateOnly, txDate); err != nil {
		return "", decimal.Zero, "", "", &ValidationError{Message: "transaction_date must be in YYYY-MM-DD format."}
	}

	return txType, amount.Round(2), description, txDate, nil
}

func isValidType(txType string) bool {
	return txType == TypeIncome || txType == TypeExpense
}