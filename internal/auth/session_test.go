package auth

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/middleware"
)

func TestSessionManagerLifecycleAndExpiration(t *testing.T) {
	currentTime := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)

	sm := NewSessionManager()
	sm.now = func() time.Time { return currentTime }

	sessionID1, csrf1, expiresAt, err := sm.CreateSession(10)
	if err != nil {
		t.Fatalf("CreateSession returned unexpected error: %v", err)
	}
	if sessionID1 == "" || csrf1 == "" {
		t.Fatal("expected non-empty session ID and CSRF token")
	}
	if len(sessionID1) != tokenByteLength*2 || len(csrf1) != tokenByteLength*2 {
		t.Errorf("unexpected token length: session=%d, csrf=%d", len(sessionID1), len(csrf1))
	}
	if sessionID1 == csrf1 {
		t.Error("session ID and CSRF token should be independently generated")
	}
	if !expiresAt.Equal(currentTime.Add(30 * time.Minute)) {
		t.Errorf("expected 30m expiration, got %v", expiresAt)
	}

	sessionID2, csrf2, _, err := sm.CreateSession(10)
	if err != nil {
		t.Fatalf("second CreateSession failed: %v", err)
	}
	if sessionID1 == sessionID2 || csrf1 == csrf2 {
		t.Error("subsequent sessions must generate unique random tokens")
	}

	userID, gotCSRF, ok := sm.GetSession(sessionID1)
	if !ok || userID != 10 || gotCSRF != csrf1 {
		t.Fatalf("expected active session (10, %q, true), got (%d, %q, %v)", csrf1, userID, gotCSRF, ok)
	}

	// Just before 30 minutes: still valid.
	currentTime = currentTime.Add(29*time.Minute + 59*time.Second)
	if _, _, ok := sm.GetSession(sessionID1); !ok {
		t.Fatal("expected session to still be valid before 30 minutes")
	}

	// At 30 minutes: expired.
	currentTime = currentTime.Add(1 * time.Second)
	if _, _, ok := sm.GetSession(sessionID1); ok {
		t.Fatal("expected session to be expired after 30 minutes")
	}

	// DeleteSession removes an active session immediately.
	sm.DeleteSession(sessionID2)
	if _, _, ok := sm.GetSession(sessionID2); ok {
		t.Fatal("expected deleted session to be removed")
	}
}

func TestSessionCookieAttributes(t *testing.T) {
	sm := NewSessionManager()
	expiresAt := time.Now().Add(30 * time.Minute)

	t.Run("HTTP sets HttpOnly and SameSite=Lax without Secure", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "http://localhost:8080/api/auth/login", nil)
		rec := httptest.NewRecorder()

		sm.SetSessionCookie(rec, req, "abc123", expiresAt)

		cookies := rec.Result().Cookies()
		if len(cookies) != 1 {
			t.Fatalf("expected 1 cookie, got %d", len(cookies))
		}
		c := cookies[0]
		if c.Name != middleware.SessionCookieName || c.Value != "abc123" {
			t.Errorf("unexpected cookie name/value: %s=%s", c.Name, c.Value)
		}
		if !c.HttpOnly {
			t.Error("expected HttpOnly=true")
		}
		if c.SameSite != http.SameSiteLaxMode {
			t.Errorf("expected SameSite=Lax, got %v", c.SameSite)
		}
		if c.Secure {
			t.Error("expected Secure=false on plain HTTP")
		}
		if c.MaxAge != 1800 {
			t.Errorf("expected MaxAge=1800, got %d", c.MaxAge)
		}
	})

	t.Run("HTTPS TLS sets Secure=true", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "https://example.com/api/auth/login", nil)
		req.TLS = &tls.ConnectionState{}
		rec := httptest.NewRecorder()

		sm.SetSessionCookie(rec, req, "abc123", expiresAt)

		cookies := rec.Result().Cookies()
		if len(cookies) != 1 || !cookies[0].Secure {
			t.Error("expected Secure=true on TLS request")
		}
	})

	t.Run("X-Forwarded-Proto=https sets Secure=true", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "http://example.com/api/auth/login", nil)
		req.Header.Set("X-Forwarded-Proto", "https")
		rec := httptest.NewRecorder()

		sm.SetSessionCookie(rec, req, "abc123", expiresAt)

		cookies := rec.Result().Cookies()
		if len(cookies) != 1 || !cookies[0].Secure {
			t.Error("expected Secure=true when X-Forwarded-Proto is https")
		}
	})

	t.Run("ClearSessionCookie expires cookie", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "https://example.com/api/auth/logout", nil)
		req.TLS = &tls.ConnectionState{}
		rec := httptest.NewRecorder()

		sm.ClearSessionCookie(rec, req)

		cookies := rec.Result().Cookies()
		if len(cookies) != 1 {
			t.Fatalf("expected 1 cookie, got %d", len(cookies))
		}
		c := cookies[0]
		if c.Name != middleware.SessionCookieName || c.Value != "" || c.MaxAge >= 0 || !c.HttpOnly || !c.Secure {
			t.Errorf("unexpected cleared cookie attributes: %+v", c)
		}
	})
}
