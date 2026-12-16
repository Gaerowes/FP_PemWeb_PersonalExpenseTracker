package middleware

import (
	"crypto/subtle"
	"net/http"
)

const CSRFHeaderName = "X-CSRF-Token"

// CSRFProtection validates CSRF tokens for state-changing requests.
func CSRFProtection(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// Safe HTTP methods do not require CSRF tokens.
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}

		// Get the expected token from the authenticated session context.
		expectedToken, ok := r.Context().Value(csrfTokenKey).(string)

		if !ok || expectedToken == "" {
			writeError(
				w,
				http.StatusForbidden,
				"CSRF_VALIDATION_FAILED",
				"CSRF token is missing from the session.",
			)
			return
		}

		// Get the token sent by the browser.
		providedToken := r.Header.Get(CSRFHeaderName)

		// Validate token using constant-time comparison.
		if providedToken == "" ||
			subtle.ConstantTimeCompare(
				[]byte(expectedToken),
				[]byte(providedToken),
			) != 1 {

			writeError(
				w,
				http.StatusForbidden,
				"CSRF_VALIDATION_FAILED",
				"Invalid or missing CSRF token.",
			)
			return
		}

		// CSRF validation passed.
		next.ServeHTTP(w, r)
	})
}
