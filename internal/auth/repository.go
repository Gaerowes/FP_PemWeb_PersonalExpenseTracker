package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/go-sql-driver/mysql"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrEmailAlreadyExists = errors.New("email already registered")
)

type UserRepository interface {
	Create(ctx context.Context, user User) (User, error)
	FindByEmail(ctx context.Context, email string) (User, error)
	FindByID(ctx context.Context, id uint64) (User, error)
}

type MySQLUserRepository struct {
	db *sql.DB
}

func NewMySQLUserRepository(db *sql.DB) *MySQLUserRepository {
	return &MySQLUserRepository{db: db}
}

func (r *MySQLUserRepository) Create(ctx context.Context, user User) (User, error) {
	const query = `
		INSERT INTO users (full_name, email, password_hash, role, status)
		VALUES (?, ?, ?, ?, ?)
	`

	result, err := r.db.ExecContext(ctx, query, user.FullName, user.Email, user.PasswordHash, user.Role, user.Status)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return User{}, ErrEmailAlreadyExists
		}
		return User{}, fmt.Errorf("failed to insert user: %w", err)
	}

	insertedID, err := result.LastInsertId()
	if err != nil {
		return User{}, fmt.Errorf("failed to retrieve inserted user ID: %w", err)
	}

	return r.FindByID(ctx, uint64(insertedID))
}

func (r *MySQLUserRepository) FindByEmail(ctx context.Context, email string) (User, error) {
	const query = `
		SELECT id, full_name, email, password_hash, role, status, created_at, updated_at
		FROM users
		WHERE email = ?
		LIMIT 1
	`
	return r.scanUser(r.db.QueryRowContext(ctx, query, email))
}

func (r *MySQLUserRepository) FindByID(ctx context.Context, id uint64) (User, error) {
	const query = `
		SELECT id, full_name, email, password_hash, role, status, created_at, updated_at
		FROM users
		WHERE id = ?
		LIMIT 1
	`
	return r.scanUser(r.db.QueryRowContext(ctx, query, id))
}

func (r *MySQLUserRepository) scanUser(row *sql.Row) (User, error) {
	var user User
	err := row.Scan(
		&user.ID,
		&user.FullName,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.Status,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, ErrUserNotFound
		}
		return User{}, fmt.Errorf("failed to scan user: %w", err)
	}

	return user, nil
}