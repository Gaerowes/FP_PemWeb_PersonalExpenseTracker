package auth_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/auth"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/middleware"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/routes"
	"golang.org/x/crypto/bcrypt"
)

type memoryUserRepo struct {
	mu     sync.Mutex
	nextID uint64
	users  map[uint64]auth.User
	byMail map[string]uint64
}

func newMemoryUserRepo() *memoryUserRepo {
	return &memoryUserRepo{
		nextID: 1,
		users:  make(map[uint64]auth.User),
		byMail: make(map[string]uint64),
	}
}

func (r *memoryUserRepo) Create(_ context.Context, user auth.User) (auth.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.byMail[user.Email]; exists {
		return auth.User{}, auth.ErrEmailAlreadyExists
	}

	now := time.Now()
	user.ID = r.nextID
	r.nextID++
	user.CreatedAt = now
	user.UpdatedAt = now

	r.users[user.ID] = user
	r.byMail[user.Email] = user.ID
	return user, nil
}

func (r *memoryUserRepo) FindByEmail(_ context.Context, email string) (auth.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	id, exists := r.byMail[email]
	if !exists {
		return auth.User{}, auth.ErrUserNotFound
	}
	return r.users[id], nil
}

func (r *memoryUserRepo) FindByID(_ context.Context, id uint64) (auth.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	user, exists := r.users[id]
	if !exists {
		return auth.User{}, auth.ErrUserNotFound
	}
	return user, nil
}

func setupTestServer() (http.Handler, *memoryUserRepo, *auth.SessionManager) {
	repo := newMemoryUserRepo()
	sessions := auth.NewSessionManager()
	service := auth.NewService(repo, sessions)
	handler := auth.NewHandler(service, sessions)

	mux := http.NewServeMux()
	routes.Register(mux, sessions, handler, nil, nil, nil, nil, nil)
	return mux, repo, sessions
}

func TestAuthRegisterLoginMeLogoutFlow(t *testing.T) {
	server, repo, _ := setupTestServer()

	// 1. Register a new user
	registerBody := []byte(`{"full_name":"Naura Rizky","email":"Naura@Example.com","password":"secretpassword"}`)
	regReq := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(registerBody))
	regRec := httptest.NewRecorder()
	server.ServeHTTP(regRec, regReq)

	if regRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created on register, got %d: %s", regRec.Code, regRec.Body.String())
	}

	stored, err := repo.FindByEmail(context.Background(), "naura@example.com")
	if err != nil {
		t.Fatalf("expected user to be stored with normalized email: %v", err)
	}
	if stored.Role != auth.RoleUser || stored.Status != auth.StatusActive {
		t.Errorf("unexpected default role/status: %s/%s", stored.Role, stored.Status)
	}
	if stored.PasswordHash == "secretpassword" {
		t.Fatal("password must not be stored in plaintext")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte("secretpassword")); err != nil {
		t.Fatalf("stored hash does not match bcrypt password: %v", err)
	}

	// 2. Duplicate registration returns 409 Conflict
	dupReq := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(registerBody))
	dupRec := httptest.NewRecorder()
	server.ServeHTTP(dupRec, dupReq)
	if dupRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict on duplicate email, got %d", dupRec.Code)
	}

	// 3. Unauthenticated GET /api/auth/me returns 401
	unauthMeReq := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	unauthMeRec := httptest.NewRecorder()
	server.ServeHTTP(unauthMeRec, unauthMeReq)
	if unauthMeRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized for unauthenticated /api/auth/me, got %d", unauthMeRec.Code)
	}

	// 4. Wrong password login returns 401
	badLoginBody := []byte(`{"email":"naura@example.com","password":"wrongpassword"}`)
	badLoginReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(badLoginBody))
	badLoginRec := httptest.NewRecorder()
	server.ServeHTTP(badLoginRec, badLoginReq)
	if badLoginRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on wrong password, got %d", badLoginRec.Code)
	}

	// 5. Valid login returns 200 and sets session_id cookie
	loginBody := []byte(`{"email":"naura@example.com","password":"secretpassword"}`)
	loginReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(loginBody))
	loginRec := httptest.NewRecorder()
	server.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on login, got %d: %s", loginRec.Code, loginRec.Body.String())
	}

	cookies := loginRec.Result().Cookies()
	var sessionCookie *http.Cookie
	for _, c := range cookies {
		if c.Name == middleware.SessionCookieName {
			sessionCookie = c
			break
		}
	}
	if sessionCookie == nil || sessionCookie.Value == "" {
		t.Fatal("expected session_id cookie on login")
	}
	if !sessionCookie.HttpOnly || sessionCookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("unexpected cookie security attributes: HttpOnly=%v SameSite=%v", sessionCookie.HttpOnly, sessionCookie.SameSite)
	}

	// 6. Authenticated GET /api/auth/me returns user profile and csrf_token
	meReq := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	meReq.AddCookie(sessionCookie)
	meRec := httptest.NewRecorder()
	server.ServeHTTP(meRec, meReq)
	if meRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on /api/auth/me, got %d: %s", meRec.Code, meRec.Body.String())
	}

	var meResp struct {
		Data struct {
			User      auth.UserProfile `json:"user"`
			CSRFToken string           `json:"csrf_token"`
		} `json:"data"`
		Error *middleware.APIError `json:"error"`
	}
	if err := json.NewDecoder(meRec.Body).Decode(&meResp); err != nil {
		t.Fatalf("failed to decode /api/auth/me response: %v", err)
	}
	if meResp.Error != nil {
		t.Fatalf("unexpected API error: %+v", meResp.Error)
	}
	if meResp.Data.User.Email != "naura@example.com" || meResp.Data.User.FullName != "Naura Rizky" {
		t.Errorf("unexpected user profile: %+v", meResp.Data.User)
	}
	if meResp.Data.CSRFToken == "" {
		t.Fatal("expected csrf_token in /api/auth/me response")
	}

	// 7. POST /api/auth/logout without CSRF token is rejected with 403
	noCSRFLogoutReq := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	noCSRFLogoutReq.AddCookie(sessionCookie)
	noCSRFLogoutRec := httptest.NewRecorder()
	server.ServeHTTP(noCSRFLogoutRec, noCSRFLogoutReq)
	if noCSRFLogoutRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden on logout without CSRF token, got %d", noCSRFLogoutRec.Code)
	}

	// 8. POST /api/auth/logout with valid CSRF token succeeds and invalidates session
	logoutReq := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	logoutReq.AddCookie(sessionCookie)
	logoutReq.Header.Set(middleware.CSRFHeaderName, meResp.Data.CSRFToken)
	logoutRec := httptest.NewRecorder()
	server.ServeHTTP(logoutRec, logoutReq)
	if logoutRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on logout, got %d: %s", logoutRec.Code, logoutRec.Body.String())
	}

	clearedCookies := logoutRec.Result().Cookies()
	if len(clearedCookies) == 0 || clearedCookies[0].MaxAge >= 0 {
		t.Errorf("expected session_id cookie to be cleared on logout, got %+v", clearedCookies)
	}

	// 9. Re-using old session cookie on /api/auth/me fails with 401
	afterLogoutReq := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	afterLogoutReq.AddCookie(sessionCookie)
	afterLogoutRec := httptest.NewRecorder()
	server.ServeHTTP(afterLogoutRec, afterLogoutReq)
	if afterLogoutRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized after logout, got %d", afterLogoutRec.Code)
	}
}

func TestSuspendedUserCannotLogin(t *testing.T) {
	server, repo, _ := setupTestServer()

	hash, err := bcrypt.GenerateFromPassword([]byte("secretpassword"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("failed to generate hash: %v", err)
	}
	_, err = repo.Create(context.Background(), auth.User{
		FullName:     "Suspended User",
		Email:        "suspended@example.com",
		PasswordHash: string(hash),
		Role:         auth.RoleUser,
		Status:       auth.StatusSuspended,
	})
	if err != nil {
		t.Fatalf("failed to seed suspended user: %v", err)
	}

	loginBody := []byte(`{"email":"suspended@example.com","password":"secretpassword"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(loginBody))
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for suspended user login, got %d: %s", rec.Code, rec.Body.String())
	}
}
