package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type mockSession struct {
	userID    uint64
	csrfToken string
}

type mockSessionStore struct {
	sessions map[string]mockSession
}

func (m mockSessionStore) GetSession(sessionID string) (
	uint64,
	string,
	bool,
) {
	session, ok := m.sessions[sessionID]
	if !ok {
		return 0, "", false
	}

	return session.userID, session.csrfToken, true
}

func TestAuthenticateWithoutCookie(t *testing.T) {
	store := mockSessionStore{
		sessions: map[string]mockSession{},
	}

	nextCalled := false

	handler := Authenticate(store)(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			nextCalled = true
		},
	))

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", rec.Code)
	}

	if nextCalled {
		t.Error("handler should not execute without authentication")
	}
}

func TestAuthenticateInvalidSession(t *testing.T) {
	store := mockSessionStore{
		sessions: map[string]mockSession{},
	}

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{
		Name:  SessionCookieName,
		Value: "invalid-session",
	})

	rec := httptest.NewRecorder()

	handler := Authenticate(store)(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			t.Error("handler should not execute with invalid session")
		},
	))

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", rec.Code)
	}
}

func TestAuthenticateValidSession(t *testing.T) {
	store := mockSessionStore{
		sessions: map[string]mockSession{
			"valid-session": {
				userID:    42,
				csrfToken: "test-csrf-token",
			},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{
		Name:  SessionCookieName,
		Value: "valid-session",
	})

	rec := httptest.NewRecorder()

	handler := Authenticate(store)(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			userID, ok := UserIDFromContext(r.Context())

			if !ok || userID != 42 {
				t.Errorf("expected user ID 42, got %d", userID)
			}

			w.WriteHeader(http.StatusNoContent)
		},
	))

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Errorf("expected status 204, got %d", rec.Code)
	}
}
