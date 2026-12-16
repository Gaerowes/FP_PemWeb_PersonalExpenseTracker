package middleware

import (
	"context"
	"encoding/json"
	"net/http"
)

// SessionCookieName identifies the authenticated user's session.
const SessionCookieName = "session_id"

// SessionStore defines the session lookup contract.
// The authentication module must implement this interface.
type SessionStore interface {
	GetSession(sessionID string) (
		userID uint64,
		csrfToken string,
		ok bool,
	)
}

// UserStatusChecker verifies whether an authenticated user is still active.
type UserStatusChecker interface {
	IsUserActive(ctx context.Context, userID uint64) (bool, error)
}

// contextKey stores authenticated user information.
type contextKey string

const (
	userIDKey    contextKey = "userID"
	csrfTokenKey contextKey = "csrfToken"
)

// APIError represents a standard API error.
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// APIResponse represents the standard API response.
type APIResponse struct {
	Data  any       `json:"data"`
	Error *APIError `json:"error"`
}

// writeError sends a JSON error response.
func writeError(
	w http.ResponseWriter,
	status int,
	code string,
	message string,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(APIResponse{
		Data: nil,
		Error: &APIError{
			Code:    code,
			Message: message,
		},
	})
}

// Authenticate verifies the session before allowing access.
func Authenticate(store SessionStore, statusCheckers ...UserStatusChecker) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			// Read the session cookie.
			cookie, err := r.Cookie(SessionCookieName)

			if err != nil || cookie.Value == "" {
				writeError(
					w,
					http.StatusUnauthorized,
					"UNAUTHORIZED",
					"Authentication required.",
				)
				return
			}

			// Validate session using the session store.
			userID, csrfToken, ok := store.GetSession(cookie.Value)

			if !ok || userID == 0 || csrfToken == "" {
				writeError(
					w,
					http.StatusUnauthorized,
					"INVALID_SESSION",
					"Session is invalid or expired.",
				)
				return
			}

			// Verify the user's current account status when a checker is provided.
			if len(statusCheckers) > 0 && statusCheckers[0] != nil {
				active, err := statusCheckers[0].IsUserActive(r.Context(), userID)
				if err != nil {
					writeError(
						w,
						http.StatusInternalServerError,
						"AUTHENTICATION_CHECK_FAILED",
						"Unable to verify account status.",
					)
					return
				}

				if !active {
					// Revoke the server-side session.
					if revoker, ok := store.(interface {
						DeleteSession(string)
					}); ok {
						revoker.DeleteSession(cookie.Value)
					}

					// Clear the session cookie in the browser.
					if clearer, ok := store.(interface {
						ClearSessionCookie(http.ResponseWriter, *http.Request)
					}); ok {
						clearer.ClearSessionCookie(w, r)
					}

					writeError(
						w,
						http.StatusForbidden,
						"ACCOUNT_INACTIVE",
						"Your account is inactive or unavailable.",
					)
					return
				}
			}

			// Attach authenticated user ID and CSRF token to request context.
			ctx := context.WithValue(
				r.Context(),
				userIDKey,
				userID,
			)
			ctx = context.WithValue(
				ctx,
				csrfTokenKey,
				csrfToken,
			)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// UserIDFromContext retrieves the authenticated user's ID.
func UserIDFromContext(ctx context.Context) (uint64, bool) {
	userID, ok := ctx.Value(userIDKey).(uint64)
	return userID, ok
}
