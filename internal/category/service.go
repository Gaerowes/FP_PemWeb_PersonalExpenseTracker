package category

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/middleware"
)

const maxCategoryNameLength = 100

var (
	// ErrCategoryAlreadyExists indicates a duplicate category name and type.
	ErrCategoryAlreadyExists = errors.New("category already exists")
	// ErrForbidden indicates the user cannot view, modify, or delete the category.
	ErrForbidden = errors.New("forbidden")
	// ErrDefaultImmutable indicates system default categories cannot be edited or deleted.
	ErrDefaultImmutable = errors.New("system default categories cannot be modified or deleted")
)

// ValidationError represents invalid client input.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// Service implements category management business logic and ownership checks.
type Service struct {
	repo Repository
}

// NewService creates a new category Service.
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// List returns all system defaults and custom categories owned by the authenticated user.
func (s *Service) List(ctx context.Context, userID uint64, categoryType string) ([]Category, error) {
	normalizedType := strings.ToLower(strings.TrimSpace(categoryType))
	if normalizedType != "" && !isValidType(normalizedType) {
		return nil, &ValidationError{Message: "Category type must be either 'income' or 'expense'."}
	}

	return s.repo.ListByUser(ctx, userID, normalizedType)
}

// GetByID retrieves a single category if it is a system default or owned by the user.
func (s *Service) GetByID(ctx context.Context, categoryID uint64) (Category, error) {
	cat, err := s.repo.FindByID(ctx, categoryID)
	if err != nil {
		return Category{}, err
	}

	if cat.IsDefault || cat.UserID == nil {
		return cat, nil
	}

	if !middleware.IsResourceOwner(ctx, *cat.UserID) {
		return Category{}, ErrForbidden
	}

	return cat, nil
}

// Create creates a new custom category owned by userID.
func (s *Service) Create(ctx context.Context, userID uint64, req CreateCategoryRequest) (Category, error) {
	name, catType, err := validateCategoryInput(req.Name, req.Type)
	if err != nil {
		return Category{}, err
	}

	exists, err := s.repo.ExistsByNameAndType(ctx, userID, name, catType, 0)
	if err != nil {
		return Category{}, err
	}
	if exists {
		return Category{}, ErrCategoryAlreadyExists
	}

	uid := userID
	return s.repo.Create(ctx, Category{
		UserID:    &uid,
		Name:      name,
		Type:      catType,
		IsDefault: false,
	})
}

// Update modifies an existing custom category owned by the authenticated user.
func (s *Service) Update(ctx context.Context, userID, categoryID uint64, req UpdateCategoryRequest) (Category, error) {
	name, catType, err := validateCategoryInput(req.Name, req.Type)
	if err != nil {
		return Category{}, err
	}

	existing, err := s.repo.FindByID(ctx, categoryID)
	if err != nil {
		return Category{}, err
	}

	if existing.IsDefault || existing.UserID == nil {
		return Category{}, ErrDefaultImmutable
	}

	if !middleware.IsResourceOwner(ctx, *existing.UserID) {
		return Category{}, ErrForbidden
	}

	// Prevent changing type if historical transactions/budgets already reference this category.
	if existing.Type != catType {
		inUse, err := s.repo.IsInUse(ctx, categoryID)
		if err != nil {
			return Category{}, err
		}
		if inUse {
			return Category{}, ErrCategoryInUse
		}
	}

	exists, err := s.repo.ExistsByNameAndType(ctx, userID, name, catType, categoryID)
	if err != nil {
		return Category{}, err
	}
	if exists {
		return Category{}, ErrCategoryAlreadyExists
	}

	existing.Name = name
	existing.Type = catType
	return s.repo.Update(ctx, existing)
}

// Delete removes a custom category owned by the authenticated user if unused.
func (s *Service) Delete(ctx context.Context, categoryID uint64) error {
	existing, err := s.repo.FindByID(ctx, categoryID)
	if err != nil {
		return err
	}

	if existing.IsDefault || existing.UserID == nil {
		return ErrDefaultImmutable
	}

	if !middleware.IsResourceOwner(ctx, *existing.UserID) {
		return ErrForbidden
	}

	inUse, err := s.repo.IsInUse(ctx, categoryID)
	if err != nil {
		return err
	}
	if inUse {
		return ErrCategoryInUse
	}

	return s.repo.Delete(ctx, categoryID)
}

func validateCategoryInput(rawName, rawType string) (string, string, error) {
	name := strings.TrimSpace(rawName)
	if name == "" {
		return "", "", &ValidationError{Message: "Category name is required."}
	}
	if utf8.RuneCountInString(name) > maxCategoryNameLength {
		return "", "", &ValidationError{Message: "Category name must not exceed 100 characters."}
	}

	catType := strings.ToLower(strings.TrimSpace(rawType))
	if !isValidType(catType) {
		return "", "", &ValidationError{Message: "Category type must be either 'income' or 'expense'."}
	}

	return name, catType, nil
}

func isValidType(catType string) bool {
	return catType == TypeIncome || catType == TypeExpense
}