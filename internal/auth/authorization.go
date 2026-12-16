package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// HasRole checks a user's current role directly from the database.
// Suspended or nonexistent users are never authorized.
func (s *Service) HasRole(
	ctx context.Context,
	userID uint64,
	role string,
) (bool, error) {
	if userID == 0 || strings.TrimSpace(role) == "" {
		return false, nil
	}

	user, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return false, nil
		}

		return false, fmt.Errorf("failed to verify user role: %w", err)
	}

	if user.Status != StatusActive {
		return false, nil
	}

	return user.Role == role, nil
}
