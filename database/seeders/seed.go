package seeders

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type defaultCategory struct {
	Name string
	Type string
}

var systemCategories = []defaultCategory{
	// Income
	{Name: "Salary", Type: "income"},
	{Name: "Freelance", Type: "income"},
	{Name: "Bonus", Type: "income"},
	{Name: "Investment", Type: "income"},
	{Name: "Gift", Type: "income"},
	{Name: "Other Income", Type: "income"},

	// Expense
	{Name: "Food & Dining", Type: "expense"},
	{Name: "Transportation", Type: "expense"},
	{Name: "Housing & Utilities", Type: "expense"},
	{Name: "Shopping", Type: "expense"},
	{Name: "Entertainment", Type: "expense"},
	{Name: "Health", Type: "expense"},
	{Name: "Education", Type: "expense"},
	{Name: "Bills & Subscriptions", Type: "expense"},
	{Name: "Other Expense", Type: "expense"},
}

func SeedDefaultCategories(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin seeder transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	const checkQuery = `
		SELECT id FROM categories
		WHERE user_id IS NULL AND name = ? AND type = ? AND is_default = TRUE
		LIMIT 1
	`
	const insertQuery = `
		INSERT INTO categories (user_id, name, type, is_default)
		VALUES (NULL, ?, ?, TRUE)
	`

	for _, cat := range systemCategories {
		var existingID uint64
		err := tx.QueryRowContext(ctx, checkQuery, cat.Name, cat.Type).Scan(&existingID)
		if err == nil {
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("failed checking default category %q (%s): %w", cat.Name, cat.Type, err)
		}

		if _, err := tx.ExecContext(ctx, insertQuery, cat.Name, cat.Type); err != nil {
			return fmt.Errorf("failed inserting default category %q (%s): %w", cat.Name, cat.Type, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit seeder transaction: %w", err)
	}

	return nil
}