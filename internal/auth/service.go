package auth

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const (
	minPasswordLength = 8
	maxPasswordBytes  = 72
	maxFullNameLength = 100
	maxEmailLength    = 150
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrAccountSuspended   = errors.New("account is suspended")
)

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

type Service struct {
	repo       UserRepository
	sessions   *SessionManager
	bcryptCost int
}

func NewService(repo UserRepository, sessions *SessionManager) *Service {
	return &Service{
		repo:       repo,
		sessions:   sessions,
		bcryptCost: bcrypt.DefaultCost,
	}
}

func (s *Service) Register(ctx context.Context, req RegisterRequest) (UserProfile, error) {
	fullName := strings.TrimSpace(req.FullName)
	email := normalizeEmail(req.Email)

	if fullName == "" {
		return UserProfile{}, &ValidationError{Message: "Full name is required."}
	}
	if utf8.RuneCountInString(fullName) > maxFullNameLength {
		return UserProfile{}, &ValidationError{Message: "Full name must not exceed 100 characters."}
	}

	if err := validateEmail(email); err != nil {
		return UserProfile{}, err
	}

	if len(req.Password) < minPasswordLength {
		return UserProfile{}, &ValidationError{Message: "Password must be at least 8 characters long."}
	}
	if len(req.Password) > maxPasswordBytes {
		return UserProfile{}, &ValidationError{Message: "Password must not exceed 72 bytes."}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), s.bcryptCost)
	if err != nil {
		return UserProfile{}, fmt.Errorf("failed to hash password: %w", err)
	}

	user, err := s.repo.Create(ctx, User{
		FullName:     fullName,
		Email:        email,
		PasswordHash: string(hash),
		Role:         RoleUser,
		Status:       StatusActive,
	})
	if err != nil {
		return UserProfile{}, err
	}

	return toUserProfile(user), nil
}

type LoginResult struct {
	User      UserProfile
	SessionID string
	CSRFToken string
	ExpiresAt time.Time
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (LoginResult, error) {
	email := normalizeEmail(req.Email)
	if email == "" || req.Password == "" {
		return LoginResult{}, &ValidationError{Message: "Email and password are required."}
	}

	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return LoginResult{}, ErrInvalidCredentials
		}
		return LoginResult{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return LoginResult{}, ErrInvalidCredentials
	}

	if user.Status != StatusActive {
		return LoginResult{}, ErrAccountSuspended
	}

	sessionID, csrfToken, expiresAt, err := s.sessions.CreateSession(user.ID)
	if err != nil {
		return LoginResult{}, fmt.Errorf("failed to create session: %w", err)
	}

	return LoginResult{
		User:      toUserProfile(user),
		SessionID: sessionID,
		CSRFToken: csrfToken,
		ExpiresAt: expiresAt,
	}, nil
}

func (s *Service) Logout(sessionID string) {
	s.sessions.DeleteSession(sessionID)
}

func (s *Service) GetProfile(ctx context.Context, userID uint64, csrfToken string) (AuthPayload, error) {
	user, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return AuthPayload{}, err
	}

	if user.Status != StatusActive {
		return AuthPayload{}, ErrAccountSuspended
	}

	return AuthPayload{
		User:      toUserProfile(user),
		CSRFToken: csrfToken,
	}, nil
}

// IsUserActive checks whether the authenticated user is still active.
func (s *Service) IsUserActive(ctx context.Context, userID uint64) (bool, error) {
	if userID == 0 {
		return false, nil
	}

	user, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return false, nil
		}

		return false, fmt.Errorf("failed to check user status: %w", err)
	}

	return user.Status == StatusActive, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validateEmail(email string) error {
	if email == "" {
		return &ValidationError{Message: "Email is required."}
	}
	if len(email) > maxEmailLength {
		return &ValidationError{Message: "Email must not exceed 150 characters."}
	}

	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return &ValidationError{Message: "Invalid email address."}
	}

	atIdx := strings.LastIndex(email, "@")
	if atIdx <= 0 || !strings.Contains(email[atIdx+1:], ".") {
		return &ValidationError{Message: "Invalid email address."}
	}

	return nil
}
