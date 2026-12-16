package middleware

import (
	"context"
	"net/http"
	"strings"
)

// RoleChecker verifies whether an authenticated user has a required role.
type RoleChecker interface {
	HasRole(ctx context.Context, userID uint64, role string) (bool, error)
}

// RequireRole restricts access to users with the specified role.
// It must be placed after Authenticate middleware.
func RequireRole(role string, checker RoleChecker) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, ok := UserIDFromContext(r.Context())
			if !ok || userID == 0 {
				writeError(
					w,
					http.StatusUnauthorized,
					"UNAUTHORIZED",
					"Authentication required.",
				)
				return
			}

			if strings.TrimSpace(role) == "" || checker == nil {
				writeError(
					w,
					http.StatusInternalServerError,
					"AUTHORIZATION_NOT_CONFIGURED",
					"Role authorization is not configured.",
				)
				return
			}

			allowed, err := checker.HasRole(r.Context(), userID, role)
			if err != nil {
				writeError(
					w,
					http.StatusInternalServerError,
					"ROLE_CHECK_FAILED",
					"Unable to verify user permissions.",
				)
				return
			}

			if !allowed {
				writeError(
					w,
					http.StatusForbidden,
					"FORBIDDEN",
					"You do not have permission to access this resource.",
				)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// IsResourceOwner checks whether the authenticated user
// owns the requested resource.
func IsResourceOwner(ctx context.Context, resourceOwnerID uint64) bool {
	userID, ok := UserIDFromContext(ctx)
	if !ok || resourceOwnerID == 0 {
		return false
	}

	return userID == resourceOwnerID
}
