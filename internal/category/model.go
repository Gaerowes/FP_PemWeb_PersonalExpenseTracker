package category

import "time"

const (
	TypeIncome  = "income"
	TypeExpense = "expense"
)

// Category represents a row in the categories table.
// System default categories have UserID == nil and IsDefault == true.
type Category struct {
	ID        uint64    `json:"id"`
	UserID    *uint64   `json:"user_id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	IsDefault bool      `json:"is_default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateCategoryRequest holds input for creating a custom category.
type CreateCategoryRequest struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// UpdateCategoryRequest holds input for updating a custom category.
type UpdateCategoryRequest struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// CategoryPayload wraps a single category response.
type CategoryPayload struct {
	Category Category `json:"category"`
}

// CategoriesPayload wraps a list of categories.
type CategoriesPayload struct {
	Categories []Category `json:"categories"`
}