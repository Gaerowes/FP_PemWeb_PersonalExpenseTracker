package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type mockRoleChecker struct {
	allowed bool
	err     error
	userID  uint64
	role    string
}

func (m *mockRoleChecker) HasRole(
	_ context.Context,
	userID uint64,
	role string,
) (bool, error) {
	m.userID = userID
	m.role = role
	return m.allowed, m.err
}

func TestRequireRoleAllowsAdmin(t *testing.T) {
	checker := &mockRoleChecker{allowed: true}
	handlerCalled := false

	handler := RequireRole("admin", checker)(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			handlerCalled = true
			w.WriteHeader(http.StatusOK)
		}),
	)

	ctx := context.WithValue(context.Background(), userIDKey, uint64(10))
	req := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", rec.Code)
	}

	if !handlerCalled {
		t.Fatal("expected admin handler to be called")
	}

	if checker.userID != 10 || checker.role != "admin" {
		t.Errorf("unexpected role check: userID=%d role=%s",
			checker.userID, checker.role)
	}
}

func TestRequireRoleRejectsRegularUser(t *testing.T) {
	checker := &mockRoleChecker{allowed: false}
	handlerCalled := false

	handler := RequireRole("admin", checker)(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			handlerCalled = true
		}),
	)

	ctx := context.WithValue(context.Background(), userIDKey, uint64(20))
	req := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden, got %d", rec.Code)
	}

	if handlerCalled {
		t.Fatal("regular user must not access admin handler")
	}
}

func TestRequireRoleRejectsUnauthenticatedRequest(t *testing.T) {
	checker := &mockRoleChecker{allowed: true}
	handlerCalled := false

	handler := RequireRole("admin", checker)(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			handlerCalled = true
		}),
	)

	req := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized, got %d", rec.Code)
	}

	if handlerCalled {
		t.Fatal("unauthenticated request must not access admin handler")
	}
}

func TestRequireRoleHandlesCheckerError(t *testing.T) {
	checker := &mockRoleChecker{
		err: errors.New("database connection failed"),
	}

	handler := RequireRole("admin", checker)(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Fatal("handler must not execute when role check fails")
		}),
	)

	ctx := context.WithValue(context.Background(), userIDKey, uint64(10))
	req := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 Internal Server Error, got %d", rec.Code)
	}
}
