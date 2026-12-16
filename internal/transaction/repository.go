package transaction

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// ErrTransactionNotFound indicates that no transaction matched the ID.
var ErrTransactionNotFound = errors.New("transaction not found")

// Repository defines persistence operations for transactions.
type Repository interface {
	ListByUser(ctx context.Context, userID uint64, filter ListFilter) ([]Transaction, error)
	FindByID(ctx context.Context, id uint64) (Transaction, error)
	Create(ctx context.Context, tx Transaction) (Transaction, error)
	Update(ctx context.Context, tx Transaction) (Transaction, error)
	Delete(ctx context.Context, id uint64) error
}

// MySQLRepository implements Repository using database/sql and MySQL.
type MySQLRepository struct {
	db *sql.DB
}

// NewMySQLRepository creates a new MySQL-backed transaction Repository.
func NewMySQLRepository(db *sql.DB) *MySQLRepository {
	return &MySQLRepository{db: db}
}

// ListByUser returns transactions belonging to userID matching the optional filters.
func (r *MySQLRepository) ListByUser(ctx context.Context, userID uint64, filter ListFilter) ([]Transaction, error) {
	query := `
		SELECT
			t.id,
			t.user_id,
			t.category_id,
			c.name AS category_name,
			t.type,
			t.amount,
			t.description,
			t.transaction_date,
			t.created_at,
			t.updated_at
		FROM transactions t
		INNER JOIN categories c ON c.id = t.category_id
		WHERE t.user_id = ?
	`
	args := []any{userID}

	if filter.Type != "" {
		query += " AND t.type = ?"
		args = append(args, filter.Type)
	}
	if filter.CategoryID > 0 {
		query += " AND t.category_id = ?"
		args = append(args, filter.CategoryID)
	}
	if filter.StartDate != "" {
		query += " AND t.transaction_date >= ?"
		args = append(args, filter.StartDate)
	}
	if filter.EndDate != "" {
		query += " AND t.transaction_date <= ?"
		args = append(args, filter.EndDate)
	}

	query += " ORDER BY t.transaction_date DESC, t.id DESC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list transactions: %w", err)
	}
	defer rows.Close()

	transactions := make([]Transaction, 0)
	for rows.Next() {
		item, err := scanTransaction(rows)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed iterating transactions: %w", err)
	}

	return transactions, nil
}

// FindByID retrieves a single transaction by ID.
func (r *MySQLRepository) FindByID(ctx context.Context, id uint64) (Transaction, error) {
	const query = `
		SELECT
			t.id,
			t.user_id,
			t.category_id,
			c.name AS category_name,
			t.type,
			t.amount,
			t.description,
			t.transaction_date,
			t.created_at,
			t.updated_at
		FROM transactions t
		INNER JOIN categories c ON c.id = t.category_id
		WHERE t.id = ?
		LIMIT 1
	`

	item, err := scanTransaction(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Transaction{}, ErrTransactionNotFound
		}
		return Transaction{}, err
	}

	return item, nil
}

// Create inserts a new transaction and returns the stored record.
func (r *MySQLRepository) Create(ctx context.Context, tx Transaction) (Transaction, error) {
	const query = `
		INSERT INTO transactions (user_id, category_id, type, amount, description, transaction_date)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		tx.UserID,
		tx.CategoryID,
		tx.Type,
		tx.Amount.StringFixed(2),
		toNullString(tx.Description),
		tx.TransactionDate,
	)
	if err != nil {
		return Transaction{}, fmt.Errorf("failed to insert transaction: %w", err)
	}

	insertedID, err := result.LastInsertId()
	if err != nil {
		return Transaction{}, fmt.Errorf("failed to get inserted transaction ID: %w", err)
	}

	return r.FindByID(ctx, uint64(insertedID))
}

// Update modifies an existing transaction owned by userID and returns the updated record.
func (r *MySQLRepository) Update(ctx context.Context, tx Transaction) (Transaction, error) {
	const query = `
		UPDATE transactions
		SET category_id = ?, type = ?, amount = ?, description = ?, transaction_date = ?
		WHERE id = ? AND user_id = ?
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		tx.CategoryID,
		tx.Type,
		tx.Amount.StringFixed(2),
		toNullString(tx.Description),
		tx.TransactionDate,
		tx.ID,
		tx.UserID,
	)
	if err != nil {
		return Transaction{}, fmt.Errorf("failed to update transaction: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return Transaction{}, fmt.Errorf("failed checking updated transaction rows: %w", err)
	}
	if rowsAffected == 0 {
		return Transaction{}, ErrTransactionNotFound
	}

	return r.FindByID(ctx, tx.ID)
}

// Delete removes a transaction by ID.
func (r *MySQLRepository) Delete(ctx context.Context, id uint64) error {
	const query = `DELETE FROM transactions WHERE id = ?`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete transaction: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed checking deleted transaction rows: %w", err)
	}
	if rowsAffected == 0 {
		return ErrTransactionNotFound
	}

	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanTransaction(row rowScanner) (Transaction, error) {
	var item Transaction
	var description sql.NullString
	var txDate time.Time

	err := row.Scan(
		&item.ID,
		&item.UserID,
		&item.CategoryID,
		&item.CategoryName,
		&item.Type,
		&item.Amount,
		&description,
		&txDate,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return Transaction{}, err
	}

	if description.Valid {
		item.Description = description.String
	}
	item.TransactionDate = txDate.Format(time.DateOnly)

	return item, nil
}

func toNullString(value string) sql.NullString {
	if value == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: value, Valid: true}
}