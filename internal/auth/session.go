package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/middleware"
)

const (
	DefaultSessionTTL = 30 * time.Minute
	tokenByteLength   = 32
)

var _ middleware.SessionStore = (*SessionManager)(nil)

type sessionEntry struct {
	userID    uint64
	csrfToken string
	expiresAt time.Time
}

type SessionManager struct {
	mu       sync.RWMutex
	sessions map[string]sessionEntry
	ttl      time.Duration
	now      func() time.Time
}

func NewSessionManager() *SessionManager {
	return &SessionManager{
		sessions: make(map[string]sessionEntry),
		ttl:      DefaultSessionTTL,
		now:      time.Now,
	}
}

func (m *SessionManager) CreateSession(userID uint64) (sessionID, csrfToken string, expiresAt time.Time, err error) {
	if userID == 0 {
		return "", "", time.Time{}, fmt.Errorf("invalid user ID")
	}

	sessionID, err = generateRandomToken(tokenByteLength)
	if err != nil {
		return "", "", time.Time{}, fmt.Errorf("failed to generate session ID: %w", err)
	}

	csrfToken, err = generateRandomToken(tokenByteLength)
	if err != nil {
		return "", "", time.Time{}, fmt.Errorf("failed to generate CSRF token: %w", err)
	}

	now := m.now()
	expiresAt = now.Add(m.ttl)

	m.mu.Lock()
	m.purgeExpiredLocked(now)
	m.sessions[sessionID] = sessionEntry{
		userID:    userID,
		csrfToken: csrfToken,
		expiresAt: expiresAt,
	}
	m.mu.Unlock()

	return sessionID, csrfToken, expiresAt, nil
}

func (m *SessionManager) GetSession(sessionID string) (uint64, string, bool) {
	if sessionID == "" {
		return 0, "", false
	}

	now := m.now()

	m.mu.RLock()
	entry, exists := m.sessions[sessionID]
	m.mu.RUnlock()

	if !exists {
		return 0, "", false
	}

	if !now.Before(entry.expiresAt) {
		m.mu.Lock()
		if current, ok := m.sessions[sessionID]; ok && !now.Before(current.expiresAt) {
			delete(m.sessions, sessionID)
		}
		m.mu.Unlock()
		return 0, "", false
	}

	return entry.userID, entry.csrfToken, true
}

func (m *SessionManager) DeleteSession(sessionID string) {
	if sessionID == "" {
		return
	}

	m.mu.Lock()
	delete(m.sessions, sessionID)
	m.mu.Unlock()
}

func (m *SessionManager) SetSessionCookie(w http.ResponseWriter, r *http.Request, sessionID string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    sessionID,
		Path:     "/",
		Expires:  expiresAt,
		MaxAge:   int(m.ttl.Seconds()),
		HttpOnly: true,
		Secure:   isHTTPS(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func (m *SessionManager) ClearSessionCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   isHTTPS(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func (m *SessionManager) purgeExpiredLocked(now time.Time) {
	for id, entry := range m.sessions {
		if !now.Before(entry.expiresAt) {
			delete(m.sessions, id)
		}
	}
}

func generateRandomToken(byteLen int) (string, error) {
	buf := make([]byte, byteLen)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func isHTTPS(r *http.Request) bool {
	if r == nil {
		return false
	}
	if r.TLS != nil {
		return true
	}
	return strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https")
}