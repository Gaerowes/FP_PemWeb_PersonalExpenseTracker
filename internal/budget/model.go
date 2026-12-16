package budget

import (
	"time"

	"github.com/shopspring/decimal"
)

const (
	StatusOnTrack  = "on_track"
	StatusWarning  = "warning"
	StatusExceeded = "exceeded"

	warningThresholdPercent = 80.0
)

// Budget represents a monthly spending limit for a category along with live usage monitoring.
type Budget struct {
	ID              uint64          `json:"id"`
	UserID          uint64          `json:"user_id"`
	CategoryID      uint64          `json:"category_id"`
	CategoryName    string          `json:"category_name,omitempty"`
	AmountLimit     decimal.Decimal `json:"amount_limit"`
	Spent           decimal.Decimal `json:"spent"`
	Remaining       decimal.Decimal `json:"remaining"`
	UsagePercentage float64         `json:"usage_percentage"`
	Status          string          `json:"status"`
	Month           uint8           `json:"month"`
	Year            uint16          `json:"year"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

// ListFilter defines optional filters for querying user budgets.
type ListFilter struct {
	Month      uint8
	Year       uint16
	CategoryID uint64
}

// BudgetSummary aggregates spending limit and usage across returned budgets.
type BudgetSummary struct {
	TotalLimit     decimal.Decimal `json:"total_limit"`
	TotalSpent     decimal.Decimal `json:"total_spent"`
	TotalRemaining decimal.Decimal `json:"total_remaining"`
	ExceededCount  int             `json:"exceeded_count"`
	WarningCount   int             `json:"warning_count"`
}

// CreateBudgetRequest holds input for creating a monthly budget.
type CreateBudgetRequest struct {
	CategoryID  uint64          `json:"category_id"`
	AmountLimit decimal.Decimal `json:"amount_limit"`
	Month       uint8           `json:"month"`
	Year        uint16          `json:"year"`
}

// UpdateBudgetRequest holds input for updating a monthly budget.
type UpdateBudgetRequest struct {
	CategoryID  uint64          `json:"category_id"`
	AmountLimit decimal.Decimal `json:"amount_limit"`
	Month       uint8           `json:"month"`
	Year        uint16          `json:"year"`
}

// BudgetPayload wraps a single budget response.
type BudgetPayload struct {
	Budget Budget `json:"budget"`
}

// BudgetsPayload wraps a list of budgets and their overall summary.
type BudgetsPayload struct {
	Budgets []Budget      `json:"budgets"`
	Summary BudgetSummary `json:"summary"`
}