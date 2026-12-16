package budget

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/go-sql-driver/mysql"
	"github.com/shopspring/decimal"
)

var (
	// ErrBudgetNotFound indicates that no budget matched the ID.
	ErrBudgetNotFound = errors.New("budget not found")
	// ErrBudgetAlreadyExists indicates a duplicate budget for the same user, category, month, and year.
	ErrBudgetAlreadyExists = errors.New("budget already exists for this category and period")
)

// Repository defines persistence operations for budgets and spending monitoring.
type Repository interface {
	ListByUser(ctx context.Context, userID uint64, filter ListFilter) ([]Budget, error)
	FindByID(ctx context.Context, id uint64) (Budget, error)
	Create(ctx context.Context, b Budget) (Budget, error)
	Update(ctx context.Context, b Budget) (Budget, error)
	Delete(ctx context.Context, id uint64) error
}

// MySQLRepository implements Repository using database/sql and MySQL.
type MySQLRepository struct {
	db *sql.DB
}

// NewMySQLRepository creates a new MySQL-backed budget Repository.
func NewMySQLRepository(db *sql.DB) *MySQLRepository {
	return &MySQLRepository{db: db}
}

const budgetSelectColumns = `
	SELECT
		b.id,
		b.user_id,
		b.category_id,
		c.name AS category_name,
		b.amount_limit,
		COALESCE((
			SELECT SUM(t.amount)
			FROM transactions t
			WHERE t.user_id = b.user_id
			  AND t.category_id = b.category_id
			  AND t.type = 'expense'
			  AND t.transaction_date >= MAKEDATE(b.year, 1) + INTERVAL (b.month - 1) MONTH
			  AND t.transaction_date < MAKEDATE(b.year, 1) + INTERVAL b.month MONTH
		), 0) AS spent,
		b.month,
		b.year,
		b.created_at,
		b.updated_at
	FROM budgets b
	INNER JOIN categories c ON c.id = b.category_id
`

// ListByUser returns budgets owned by userID with calculated spending totals.
func (r *MySQLRepository) ListByUser(ctx context.Context, userID uint64, filter ListFilter) ([]Budget, error) {
	query := budgetSelectColumns + " WHERE b.user_id = ?"
	args := []any{userID}

	if filter.Year > 0 {
		query += " AND b.year = ?"
		args = append(args, filter.Year)
	}
	if filter.Month > 0 {
		query += " AND b.month = ?"
		args = append(args, filter.Month)
	}
	if filter.CategoryID > 0 {
		query += " AND b.category_id = ?"
		args = append(args, filter.CategoryID)
	}

	query += " ORDER BY b.year DESC, b.month DESC, c.name ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list budgets: %w", err)
	}
	defer rows.Close()

	budgets := make([]Budget, 0)
	for rows.Next() {
		item, err := scanBudget(rows)
		if err != nil {
			return nil, err
		}
		budgets = append(budgets, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed iterating budgets: %w", err)
	}

	return budgets, nil
}

// FindByID retrieves a single budget by ID with calculated spending total.
func (r *MySQLRepository) FindByID(ctx context.Context, id uint64) (Budget, error) {
	query := budgetSelectColumns + " WHERE b.id = ? LIMIT 1"

	item, err := scanBudget(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Budget{}, ErrBudgetNotFound
		}
		return Budget{}, err
	}

	return item, nil
}

// Create inserts a new budget and returns the stored record with usage info.
func (r *MySQLRepository) Create(ctx context.Context, b Budget) (Budget, error) {
	const query = `
		INSERT INTO budgets (user_id, category_id, amount_limit, month, year)
		VALUES (?, ?, ?, ?, ?)
	`

	result, err := r.db.ExecContext(ctx, query, b.UserID, b.CategoryID, b.AmountLimit.StringFixed(2), b.Month, b.Year)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return Budget{}, ErrBudgetAlreadyExists
		}
		return Budget{}, fmt.Errorf("failed to insert budget: %w", err)
	}

	insertedID, err := result.LastInsertId()
	if err != nil {
		return Budget{}, fmt.Errorf("failed to get inserted budget ID: %w", err)
	}

	return r.FindByID(ctx, uint64(insertedID))
}

// Update modifies an existing budget owned by userID and returns the updated record.
func (r *MySQLRepository) Update(ctx context.Context, b Budget) (Budget, error) {
	const query = `
		UPDATE budgets
		SET category_id = ?, amount_limit = ?, month = ?, year = ?
		WHERE id = ? AND user_id = ?
	`

	result, err := r.db.ExecContext(ctx, query, b.CategoryID, b.AmountLimit.StringFixed(2), b.Month, b.Year, b.ID, b.UserID)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return Budget{}, ErrBudgetAlreadyExists
		}
		return Budget{}, fmt.Errorf("failed to update budget: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return Budget{}, fmt.Errorf("failed checking updated budget rows: %w", err)
	}
	if rowsAffected == 0 {
		return Budget{}, ErrBudgetNotFound
	}

	return r.FindByID(ctx, b.ID)
}

// Delete removes a budget by ID.
func (r *MySQLRepository) Delete(ctx context.Context, id uint64) error {
	const query = `DELETE FROM budgets WHERE id = ?`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete budget: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed checking deleted budget rows: %w", err)
	}
	if rowsAffected == 0 {
		return ErrBudgetNotFound
	}

	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanBudget(row rowScanner) (Budget, error) {
	var item Budget
	var spent decimal.Decimal

	err := row.Scan(
		&item.ID,
		&item.UserID,
		&item.CategoryID,
		&item.CategoryName,
		&item.AmountLimit,
		&spent,
		&item.Month,
		&item.Year,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return Budget{}, err
	}

	item.Spent = spent.Round(2)
	return item, nil
}