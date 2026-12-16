package admin

import (
	"context"
	"errors"
	"strings"
)

var (
	ErrInvalidUpdate    = errors.New("invalid user update")
	ErrCannotModifySelf = errors.New("administrators cannot modify their own account")
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListUsers(ctx context.Context) ([]User, error) {
	return s.repo.ListUsers(ctx)
}

func (s *Service) UpdateUser(
	ctx context.Context,
	actorID uint64,
	targetID uint64,
	req UpdateUserRequest,
) (User, error) {
	if actorID == 0 || targetID == 0 {
		return User{}, ErrInvalidUpdate
	}

	// Prevent administrators from modifying their own role or status.
	if actorID == targetID {
		return User{}, ErrCannotModifySelf
	}

	if req.Role == nil && req.Status == nil {
		return User{}, ErrInvalidUpdate
	}

	var role, status *string

	if req.Role != nil {
		value := strings.ToLower(strings.TrimSpace(*req.Role))

		if value != "admin" && value != "user" {
			return User{}, ErrInvalidUpdate
		}

		role = &value
	}

	if req.Status != nil {
		value := strings.ToLower(strings.TrimSpace(*req.Status))

		if value != "active" && value != "suspended" {
			return User{}, ErrInvalidUpdate
		}

		status = &value
	}

	return s.repo.UpdateUser(ctx, targetID, role, status)
}
