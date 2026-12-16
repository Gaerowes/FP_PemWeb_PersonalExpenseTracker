package admin

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var (
	ErrUserNotFound    = errors.New("user not found")
	ErrLastActiveAdmin = errors.New("cannot remove or suspend the last active admin")
)

type Repository interface {
	ListUsers(ctx context.Context) ([]User, error)
	UpdateUser(ctx context.Context, id uint64, role, status *string) (User, error)
}

type MySQLRepository struct {
	db *sql.DB
}

func NewMySQLRepository(db *sql.DB) *MySQLRepository {
	return &MySQLRepository{db: db}
}

func (r *MySQLRepository) ListUsers(ctx context.Context) ([]User, error) {
	const query = `
		SELECT id, full_name, email, role, status, created_at, updated_at
		FROM users
		ORDER BY created_at DESC, id DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	defer rows.Close()

	users := make([]User, 0)

	for rows.Next() {
		var user User

		if err := rows.Scan(
			&user.ID,
			&user.FullName,
			&user.Email,
			&user.Role,
			&user.Status,
			&user.CreatedAt,
			&user.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed iterating users: %w", err)
	}

	return users, nil
}

func (r *MySQLRepository) UpdateUser(
	ctx context.Context,
	id uint64,
	role, status *string,
) (User, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	// Lock administrator rows in a consistent order.
	// This helps prevent concurrent changes from removing
	// every active administrator.
	rows, err := tx.QueryContext(ctx, `
		SELECT id, status
		FROM users
		WHERE role = 'admin'
		ORDER BY id
		FOR UPDATE
	`)
	if err != nil {
		return User{}, fmt.Errorf("failed to lock admin accounts: %w", err)
	}

	activeAdminCount := 0

	for rows.Next() {
		var adminID uint64
		var adminStatus string

		if err := rows.Scan(&adminID, &adminStatus); err != nil {
			rows.Close()
			return User{}, fmt.Errorf("failed to scan admin account: %w", err)
		}

		if adminStatus == "active" {
			activeAdminCount++
		}
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return User{}, fmt.Errorf("failed iterating admin accounts: %w", err)
	}

	if err := rows.Close(); err != nil {
		return User{}, fmt.Errorf("failed closing admin rows: %w", err)
	}

	var currentRole, currentStatus string

	err = tx.QueryRowContext(ctx, `
		SELECT role, status
		FROM users
		WHERE id = ?
		FOR UPDATE
	`, id).Scan(&currentRole, &currentStatus)

	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("failed to retrieve user: %w", err)
	}

	newRole := currentRole
	newStatus := currentStatus

	if role != nil {
		newRole = *role
	}
	if status != nil {
		newStatus = *status
	}

	removingActiveAdmin :=
		currentRole == "admin" &&
			currentStatus == "active" &&
			(newRole != "admin" || newStatus != "active")

	if removingActiveAdmin && activeAdminCount <= 1 {
		return User{}, ErrLastActiveAdmin
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE users
		SET role = ?, status = ?
		WHERE id = ?
	`, newRole, newStatus, id)

	if err != nil {
		return User{}, fmt.Errorf("failed to update user: %w", err)
	}

	var updated User

	err = tx.QueryRowContext(ctx, `
		SELECT id, full_name, email, role, status, created_at, updated_at
		FROM users
		WHERE id = ?
	`, id).Scan(
		&updated.ID,
		&updated.FullName,
		&updated.Email,
		&updated.Role,
		&updated.Status,
		&updated.CreatedAt,
		&updated.UpdatedAt,
	)
	if err != nil {
		return User{}, fmt.Errorf("failed to retrieve updated user: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return User{}, fmt.Errorf("failed to commit user update: %w", err)
	}

	return updated, nil
}
