package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/mail"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/config"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/database"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	name := flag.String("name", "", "Full name of the administrator")
	email := flag.String("email", "", "Email address of the administrator")
	flag.Parse()

	fullName := strings.TrimSpace(*name)
	emailAddress := strings.ToLower(strings.TrimSpace(*email))

	if fullName == "" || utf8.RuneCountInString(fullName) > 100 {
		return errors.New("name is required and must not exceed 100 characters")
	}

	if err := validateEmail(emailAddress); err != nil {
		return err
	}

	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return errors.New("password input requires an interactive terminal")
	}

	fmt.Print("Admin password: ")
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return fmt.Errorf("failed to read password: %w", err)
	}

	fmt.Print("Confirm password: ")
	confirmation, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return fmt.Errorf("failed to confirm password: %w", err)
	}

	if string(password) != string(confirmation) {
		return errors.New("passwords do not match")
	}

	if len(password) < 8 || len(password) > 72 {
		return errors.New("password must be between 8 and 72 bytes")
	}

	passwordHash, err := bcrypt.GenerateFromPassword(
		password,
		bcrypt.DefaultCost,
	)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	db, err := database.Connect(cfg)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

	if err := database.RunMigrations(ctx, db); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	adminID, err := createFirstAdmin(
		ctx,
		db,
		fullName,
		emailAddress,
		string(passwordHash),
	)
	if err != nil {
		return err
	}

	fmt.Println("Administrator account created successfully.")
	fmt.Printf("Admin ID: %d\n", adminID)
	fmt.Printf("Name: %s\n", fullName)
	fmt.Printf("Email: %s\n", emailAddress)
	fmt.Println("Role: admin")
	fmt.Println("Status: active")

	return nil
}

func createFirstAdmin(
	ctx context.Context,
	db *sql.DB,
	fullName string,
	email string,
	passwordHash string,
) (int64, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	// Refuse bootstrap when an active administrator already exists.
	var existingAdminID uint64

	err = tx.QueryRowContext(ctx, `
		SELECT id
		FROM users
		WHERE role = 'admin' AND status = 'active'
		ORDER BY id
		LIMIT 1
		FOR UPDATE
	`).Scan(&existingAdminID)

	if err == nil {
		return 0, errors.New(
			"an active administrator already exists; use admin management instead",
		)
	}

	if !errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("failed to check existing administrators: %w", err)
	}

	result, err := tx.ExecContext(ctx, `
		INSERT INTO users (
			full_name,
			email,
			password_hash,
			role,
			status
		)
		VALUES (?, ?, ?, ?, ?)
	`,
		fullName,
		email,
		passwordHash,
		"admin",
		"active",
	)
	if err != nil {
		return 0, fmt.Errorf("failed to create administrator: %w", err)
	}

	adminID, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to retrieve administrator ID: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("failed to commit administrator creation: %w", err)
	}

	return adminID, nil
}

func validateEmail(email string) error {
	if email == "" || len(email) > 150 {
		return errors.New("a valid email address is required")
	}

	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return errors.New("invalid email address")
	}

	atIndex := strings.LastIndex(email, "@")
	if atIndex <= 0 || !strings.Contains(email[atIndex+1:], ".") {
		return errors.New("invalid email address")
	}

	return nil
}
