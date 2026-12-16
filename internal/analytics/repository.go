package analytics

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Repository defines data access operations for analytics.
type Repository interface {
	GetSummary(
		ctx context.Context,
		userID uint64,
		year, month int,
	) (Summary, error)

	GetMonthlyReport(
		ctx context.Context,
		userID uint64,
		year int,
	) ([]MonthlyReportItem, error)

	GetCategoryStatistics(
		ctx context.Context,
		userID uint64,
		year, month int,
		categoryType string,
	) ([]CategoryStatistic, error)
}

// MySQLRepository implements Repository using MySQL.
type MySQLRepository struct {
	db *sql.DB
}

// NewMySQLRepository creates a new MySQL analytics repository.
func NewMySQLRepository(db *sql.DB) *MySQLRepository {
	return &MySQLRepository{db: db}
}

// GetSummary retrieves monthly income, expense, and transaction count.
func (r *MySQLRepository) GetSummary(
	ctx context.Context,
	userID uint64,
	year, month int,
) (Summary, error) {
	const query = `
		SELECT
			COALESCE(
				SUM(CASE WHEN type = 'income' THEN amount ELSE 0 END),
				0.00
			),
			COALESCE(
				SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END),
				0.00
			),
			COUNT(*)
		FROM transactions
		WHERE user_id = ?
            AND transaction_date BETWEEN ? AND ?
	`

	result := Summary{
		Year:  year,
		Month: month,
	}

	startDate, endDate := monthDateRange(year, month)

	err := r.db.QueryRowContext(
		ctx,
		query,
		userID,
		startDate,
		endDate,
	).Scan(
		&result.TotalIncome,
		&result.TotalExpense,
		&result.TotalTransactions,
	)
	if err != nil {
		return Summary{}, fmt.Errorf("failed to retrieve analytics summary: %w", err)
	}

	return result, nil
}

// GetMonthlyReport retrieves income and expense grouped by month.
func (r *MySQLRepository) GetMonthlyReport(
	ctx context.Context,
	userID uint64,
	year int,
) ([]MonthlyReportItem, error) {
	const query = `
		SELECT
			MONTH(transaction_date),
			COALESCE(
				SUM(CASE WHEN type = 'income' THEN amount ELSE 0 END),
				0.00
			),
			COALESCE(
				SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END),
				0.00
			),
			COUNT(*)
		FROM transactions
		WHERE user_id = ?
        AND transaction_date BETWEEN ? AND ?
		GROUP BY MONTH(transaction_date)
		ORDER BY MONTH(transaction_date)
	`

	startDate, endDate := yearDateRange(year)

	rows, err := r.db.QueryContext(
		ctx,
		query,
		userID,
		startDate,
		endDate,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve monthly analytics: %w", err)
	}
	defer rows.Close()

	result := make([]MonthlyReportItem, 0, 12)

	for rows.Next() {
		var item MonthlyReportItem

		if err := rows.Scan(
			&item.Month,
			&item.Income,
			&item.Expense,
			&item.Transactions,
		); err != nil {
			return nil, fmt.Errorf("failed to scan monthly analytics: %w", err)
		}

		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed iterating monthly analytics: %w", err)
	}

	return result, nil
}

// GetCategoryStatistics retrieves transaction statistics grouped by category.
func (r *MySQLRepository) GetCategoryStatistics(
	ctx context.Context,
	userID uint64,
	year, month int,
	categoryType string,
) ([]CategoryStatistic, error) {
	query := `
		SELECT
			c.id,
			c.name,
			t.type,
			COALESCE(SUM(t.amount), 0.00),
			COUNT(*)
		FROM transactions t
		INNER JOIN categories c ON c.id = t.category_id
		WHERE t.user_id = ?
		AND t.transaction_date BETWEEN ? AND ?
	`

	startDate, endDate := monthDateRange(year, month)
	args := []any{userID, startDate, endDate}

	if categoryType != "" {
		query += " AND t.type = ?"
		args = append(args, categoryType)
	}

	query += `
		GROUP BY c.id, c.name, t.type
		ORDER BY SUM(t.amount) DESC, c.name ASC
	`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve category statistics: %w", err)
	}
	defer rows.Close()

	result := make([]CategoryStatistic, 0)

	for rows.Next() {
		var item CategoryStatistic

		if err := rows.Scan(
			&item.CategoryID,
			&item.CategoryName,
			&item.Type,
			&item.TotalAmount,
			&item.TransactionCount,
		); err != nil {
			return nil, fmt.Errorf("failed to scan category statistics: %w", err)
		}

		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed iterating category statistics: %w", err)
	}

	return result, nil
}

func monthDateRange(year, month int) (string, string) {
	start := time.Date(
		year, time.Month(month), 1,
		0, 0, 0, 0, time.UTC,
	)

	end := start.AddDate(0, 1, -1)

	return start.Format("2006-01-02"), end.Format("2006-01-02")
}

func yearDateRange(year int) (string, string) {
	start := time.Date(
		year, time.January, 1,
		0, 0, 0, 0, time.UTC,
	)

	end := time.Date(
		year, time.December, 31,
		0, 0, 0, 0, time.UTC,
	)

	return start.Format("2006-01-02"), end.Format("2006-01-02")
}
