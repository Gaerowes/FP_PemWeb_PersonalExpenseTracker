package category

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/go-sql-driver/mysql"
)

var (
	// ErrCategoryNotFound indicates that no category matched the ID.
	ErrCategoryNotFound = errors.New("category not found")
	// ErrCategoryInUse indicates the category is referenced by transactions or budgets.
	ErrCategoryInUse = errors.New("category is currently in use")
)

// Repository defines persistence operations for categories.
type Repository interface {
	ListByUser(ctx context.Context, userID uint64, categoryType string) ([]Category, error)
	FindByID(ctx context.Context, id uint64) (Category, error)
	ExistsByNameAndType(ctx context.Context, userID uint64, name, categoryType string, excludeID uint64) (bool, error)
	Create(ctx context.Context, cat Category) (Category, error)
	Update(ctx context.Context, cat Category) (Category, error)
	IsInUse(ctx context.Context, categoryID uint64) (bool, error)
	Delete(ctx context.Context, id uint64) error
}

// MySQLRepository implements Repository using database/sql and MySQL.
type MySQLRepository struct {
	db *sql.DB
}

// NewMySQLRepository creates a new MySQL-backed category Repository.
func NewMySQLRepository(db *sql.DB) *MySQLRepository {
	return &MySQLRepository{db: db}
}

// ListByUser returns system default categories and custom categories owned by userID.
func (r *MySQLRepository) ListByUser(ctx context.Context, userID uint64, categoryType string) ([]Category, error) {
	query := `
		SELECT id, user_id, name, type, is_default, created_at, updated_at
		FROM categories
		WHERE (is_default = TRUE OR user_id = ?)
	`
	args := []any{userID}

	if categoryType != "" {
		query += " AND type = ?"
		args = append(args, categoryType)
	}

	query += " ORDER BY is_default DESC, type ASC, name ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list categories: %w", err)
	}
	defer rows.Close()

	categories := make([]Category, 0)
	for rows.Next() {
		cat, err := scanCategory(rows)
		if err != nil {
			return nil, err
		}
		categories = append(categories, cat)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed iterating categories: %w", err)
	}

	return categories, nil
}

// FindByID retrieves a category by ID.
func (r *MySQLRepository) FindByID(ctx context.Context, id uint64) (Category, error) {
	const query = `
		SELECT id, user_id, name, type, is_default, created_at, updated_at
		FROM categories
		WHERE id = ?
		LIMIT 1
	`

	cat, err := scanCategory(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Category{}, ErrCategoryNotFound
		}
		return Category{}, err
	}
	return cat, nil
}

// ExistsByNameAndType checks if a visible category with the same name and type already exists for the user.
func (r *MySQLRepository) ExistsByNameAndType(ctx context.Context, userID uint64, name, categoryType string, excludeID uint64) (bool, error) {
	const query = `
		SELECT COUNT(*)
		FROM categories
		WHERE (is_default = TRUE OR user_id = ?)
		  AND LOWER(name) = LOWER(?)
		  AND type = ?
		  AND id <> ?
	`

	var count int
	if err := r.db.QueryRowContext(ctx, query, userID, name, categoryType, excludeID).Scan(&count); err != nil {
		return false, fmt.Errorf("failed checking duplicate category: %w", err)
	}

	return count > 0, nil
}

// Create inserts a new custom category and returns the stored record.
func (r *MySQLRepository) Create(ctx context.Context, cat Category) (Category, error) {
	const query = `
		INSERT INTO categories (user_id, name, type, is_default)
		VALUES (?, ?, ?, ?)
	`

	result, err := r.db.ExecContext(ctx, query, cat.UserID, cat.Name, cat.Type, cat.IsDefault)
	if err != nil {
		return Category{}, fmt.Errorf("failed to insert category: %w", err)
	}

	insertedID, err := result.LastInsertId()
	if err != nil {
		return Category{}, fmt.Errorf("failed to get inserted category ID: %w", err)
	}

	return r.FindByID(ctx, uint64(insertedID))
}

// Update modifies a custom category's name and type and returns the updated record.
func (r *MySQLRepository) Update(ctx context.Context, cat Category) (Category, error) {
	const query = `
		UPDATE categories
		SET name = ?, type = ?
		WHERE id = ? AND user_id = ? AND is_default = FALSE
	`

	result, err := r.db.ExecContext(ctx, query, cat.Name, cat.Type, cat.ID, cat.UserID)
	if err != nil {
		return Category{}, fmt.Errorf("failed to update category: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return Category{}, fmt.Errorf("failed checking updated category rows: %w", err)
	}
	if rowsAffected == 0 {
		return Category{}, ErrCategoryNotFound
	}

	return r.FindByID(ctx, cat.ID)
}

// IsInUse checks whether a category is referenced by any transaction or budget.
func (r *MySQLRepository) IsInUse(ctx context.Context, categoryID uint64) (bool, error) {
	const query = `
		SELECT
			EXISTS(SELECT 1 FROM transactions WHERE category_id = ?) OR
			EXISTS(SELECT 1 FROM budgets WHERE category_id = ?)
	`

	var inUse bool
	if err := r.db.QueryRowContext(ctx, query, categoryID, categoryID).Scan(&inUse); err != nil {
		return false, fmt.Errorf("failed checking category usage: %w", err)
	}
	return inUse, nil
}

// Delete removes a custom category owned by the user.
func (r *MySQLRepository) Delete(ctx context.Context, id uint64) error {
	const query = `
		DELETE FROM categories
		WHERE id = ? AND is_default = FALSE
	`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		// Error 1451: ON DELETE RESTRICT triggered by transactions/budgets.
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1451 {
			return ErrCategoryInUse
		}
		return fmt.Errorf("failed to delete category: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed checking deleted category rows: %w", err)
	}
	if rowsAffected == 0 {
		return ErrCategoryNotFound
	}

	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanCategory(row rowScanner) (Category, error) {
	var cat Category
	var rawUserID sql.NullInt64

	err := row.Scan(
		&cat.ID,
		&rawUserID,
		&cat.Name,
		&cat.Type,
		&cat.IsDefault,
		&cat.CreatedAt,
		&cat.UpdatedAt,
	)
	if err != nil {
		return Category{}, err
	}

	if rawUserID.Valid && rawUserID.Int64 > 0 {
		uid := uint64(rawUserID.Int64)
		cat.UserID = &uid
	}

	return cat, nil
}