package middleware

import (
	"context"
	"errors"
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

type mockUserStatusChecker struct {
	active        bool
	err           error
	checkedUserID uint64
}

func (m *mockUserStatusChecker) IsUserActive(
	_ context.Context,
	userID uint64,
) (bool, error) {
	m.checkedUserID = userID
	return m.active, m.err
}

func (m mockSessionStore) DeleteSession(sessionID string) {
	delete(m.sessions, sessionID)
}

func (m mockSessionStore) ClearSessionCookie(
	w http.ResponseWriter,
	_ *http.Request,
) {
	http.SetCookie(w, &http.Cookie{
		Name:   SessionCookieName,
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})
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

func TestAuthenticateActiveUser(t *testing.T) {
	store := mockSessionStore{
		sessions: map[string]mockSession{
			"active-session": {
				userID:    42,
				csrfToken: "csrf-token",
			},
		},
	}

	checker := &mockUserStatusChecker{active: true}

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{
		Name:  SessionCookieName,
		Value: "active-session",
	})

	rec := httptest.NewRecorder()

	handler := Authenticate(store, checker)(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		},
	))

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rec.Code)
	}

	if checker.checkedUserID != 42 {
		t.Errorf("expected user ID 42, got %d", checker.checkedUserID)
	}
}

func TestAuthenticateSuspendedUser(t *testing.T) {
	store := mockSessionStore{
		sessions: map[string]mockSession{
			"suspended-session": {
				userID:    42,
				csrfToken: "csrf-token",
			},
		},
	}

	checker := &mockUserStatusChecker{active: false}

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{
		Name:  SessionCookieName,
		Value: "suspended-session",
	})

	rec := httptest.NewRecorder()
	nextCalled := false

	handler := Authenticate(store, checker)(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			nextCalled = true
		},
	))

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rec.Code)
	}

	if nextCalled {
		t.Error("handler should not execute for suspended user")
	}

	if _, exists := store.sessions["suspended-session"]; exists {
		t.Error("suspended user's session should be revoked")
	}
	// Verify the browser session cookie is cleared.
	cookieCleared := false

	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == SessionCookieName &&
			cookie.Value == "" &&
			cookie.MaxAge == -1 {
			cookieCleared = true
			break
		}
	}

	if !cookieCleared {
		t.Error("session cookie should be cleared for suspended user")
	}
}

func TestAuthenticateStatusCheckError(t *testing.T) {
	store := mockSessionStore{
		sessions: map[string]mockSession{
			"valid-session": {
				userID:    42,
				csrfToken: "csrf-token",
			},
		},
	}

	checker := &mockUserStatusChecker{
		err: errors.New("database unavailable"),
	}

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{
		Name:  SessionCookieName,
		Value: "valid-session",
	})

	rec := httptest.NewRecorder()
	nextCalled := false

	handler := Authenticate(store, checker)(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			nextCalled = true
		},
	))

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}

	if nextCalled {
		t.Error("handler should not execute when status check fails")
	}

	if _, exists := store.sessions["valid-session"]; !exists {
		t.Error("session should remain when database status check fails")
	}
}
