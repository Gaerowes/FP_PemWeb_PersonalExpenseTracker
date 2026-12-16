package transaction

import (
	"time"

	"github.com/shopspring/decimal"
)

const (
	TypeIncome  = "income"
	TypeExpense = "expense"
)

// Transaction represents a row in the transactions table joined with its category name.
type Transaction struct {
	ID              uint64          `json:"id"`
	UserID          uint64          `json:"user_id"`
	CategoryID      uint64          `json:"category_id"`
	CategoryName    string          `json:"category_name,omitempty"`
	Type            string          `json:"type"`
	Amount          decimal.Decimal `json:"amount"`
	Description     string          `json:"description"`
	TransactionDate string          `json:"transaction_date"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

// ListFilter defines optional filters for querying user transactions.
type ListFilter struct {
	Type       string
	CategoryID uint64
	StartDate  string
	EndDate    string
}

// CreateTransactionRequest holds input for creating a transaction.
type CreateTransactionRequest struct {
	CategoryID      uint64          `json:"category_id"`
	Type            string          `json:"type"`
	Amount          decimal.Decimal `json:"amount"`
	Description     string          `json:"description"`
	TransactionDate string          `json:"transaction_date"`
}

// UpdateTransactionRequest holds input for updating a transaction.
type UpdateTransactionRequest struct {
	CategoryID      uint64          `json:"category_id"`
	Type            string          `json:"type"`
	Amount          decimal.Decimal `json:"amount"`
	Description     string          `json:"description"`
	TransactionDate string          `json:"transaction_date"`
}

// TransactionPayload wraps a single transaction response.
type TransactionPayload struct {
	Transaction Transaction `json:"transaction"`
}

// TransactionsPayload wraps a list of transactions.
type TransactionsPayload struct {
	Transactions []Transaction `json:"transactions"`
}