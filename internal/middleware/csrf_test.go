package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCSRFProtection(t *testing.T) {
	const validToken = "test-csrf-token"

	tests := []struct {
		name         string
		method       string
		sessionToken string
		requestToken string
		expectedCode int
	}{
		{
			name:         "GET does not require token",
			method:       http.MethodGet,
			expectedCode: http.StatusNoContent,
		},
		{
			name:         "POST without token",
			method:       http.MethodPost,
			sessionToken: validToken,
			expectedCode: http.StatusForbidden,
		},
		{
			name:         "POST with invalid token",
			method:       http.MethodPost,
			sessionToken: validToken,
			requestToken: "wrong-token",
			expectedCode: http.StatusForbidden,
		},
		{
			name:         "POST with valid token",
			method:       http.MethodPost,
			sessionToken: validToken,
			requestToken: validToken,
			expectedCode: http.StatusNoContent,
		},
		{
			name:         "POST without authenticated session",
			method:       http.MethodPost,
			expectedCode: http.StatusForbidden,
		},
		{
			name:         "DELETE with valid token",
			method:       http.MethodDelete,
			sessionToken: validToken,
			requestToken: validToken,
			expectedCode: http.StatusNoContent,
		},
		{
			name:         "PUT without token",
			method:       http.MethodPut,
			sessionToken: validToken,
			expectedCode: http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nextCalled := false

			next := http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					nextCalled = true
					w.WriteHeader(http.StatusNoContent)
				},
			)

			handler := CSRFProtection(next)

			req := httptest.NewRequest(
				tt.method,
				"/protected",
				nil,
			)

			if tt.sessionToken != "" {
				ctx := context.WithValue(
					req.Context(),
					csrfTokenKey,
					tt.sessionToken,
				)

				req = req.WithContext(ctx)
			}

			if tt.requestToken != "" {
				req.Header.Set(
					CSRFHeaderName,
					tt.requestToken,
				)
			}

			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tt.expectedCode {
				t.Errorf(
					"expected status %d, got %d",
					tt.expectedCode,
					rec.Code,
				)
			}

			if tt.expectedCode == http.StatusNoContent && !nextCalled {
				t.Error("handler should execute")
			}

			if tt.expectedCode != http.StatusNoContent && nextCalled {
				t.Error("handler should not execute")
			}
		})
	}
}

func TestAuthenticatedCSRFMiddlewareChain(t *testing.T) {
	const (
		sessionID = "valid-session"
		csrfToken = "test-csrf-token"
	)

	store := mockSessionStore{
		sessions: map[string]mockSession{
			sessionID: {
				userID:    42,
				csrfToken: csrfToken,
			},
		},
	}

	tests := []struct {
		name         string
		addCookie    bool
		requestToken string
		expectedCode int
	}{
		{
			name:         "request without session",
			expectedCode: http.StatusUnauthorized,
		},
		{
			name:         "session without CSRF token",
			addCookie:    true,
			expectedCode: http.StatusForbidden,
		},
		{
			name:         "session with invalid CSRF token",
			addCookie:    true,
			requestToken: "wrong-token",
			expectedCode: http.StatusForbidden,
		},
		{
			name:         "valid authenticated request",
			addCookie:    true,
			requestToken: csrfToken,
			expectedCode: http.StatusNoContent,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nextCalled := false

			protectedHandler := http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					nextCalled = true

					userID, ok := UserIDFromContext(r.Context())
					if !ok || userID != 42 {
						t.Errorf("expected authenticated user ID 42")
					}

					w.WriteHeader(http.StatusNoContent)
				},
			)

			// Authentication runs before CSRF protection.
			handler := Authenticate(store)(
				CSRFProtection(protectedHandler),
			)

			req := httptest.NewRequest(
				http.MethodPost,
				"/api/transactions",
				nil,
			)

			if tt.addCookie {
				req.AddCookie(&http.Cookie{
					Name:  SessionCookieName,
					Value: sessionID,
				})
			}

			if tt.requestToken != "" {
				req.Header.Set(CSRFHeaderName, tt.requestToken)
			}

			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tt.expectedCode {
				t.Errorf(
					"expected status %d, got %d",
					tt.expectedCode,
					rec.Code,
				)
			}

			if tt.expectedCode == http.StatusNoContent && !nextCalled {
				t.Error("protected handler should execute")
			}

			if tt.expectedCode != http.StatusNoContent && nextCalled {
				t.Error("protected handler must not execute")
			}
		})
	}
}
