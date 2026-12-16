package category_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/auth"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/category"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/middleware"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/routes"
)

type memoryCategoryRepo struct {
	mu         sync.Mutex
	nextID     uint64
	categories map[uint64]category.Category
	inUseIDs   map[uint64]bool
}

func newMemoryCategoryRepo() *memoryCategoryRepo {
	user2 := uint64(2)
	now := time.Now()

	return &memoryCategoryRepo{
		nextID:   10,
		inUseIDs: map[uint64]bool{},
		categories: map[uint64]category.Category{
			1: {
				ID:        1,
				UserID:    nil,
				Name:      "Salary",
				Type:      category.TypeIncome,
				IsDefault: true,
				CreatedAt: now,
				UpdatedAt: now,
			},
			2: {
				ID:        2,
				UserID:    nil,
				Name:      "Food & Dining",
				Type:      category.TypeExpense,
				IsDefault: true,
				CreatedAt: now,
				UpdatedAt: now,
			},
			3: {
				ID:        3,
				UserID:    &user2,
				Name:      "User 2 Secret Category",
				Type:      category.TypeExpense,
				IsDefault: false,
				CreatedAt: now,
				UpdatedAt: now,
			},
		},
	}
}

func (r *memoryCategoryRepo) ListByUser(_ context.Context, userID uint64, categoryType string) ([]category.Category, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	var out []category.Category
	for _, cat := range r.categories {
		if !cat.IsDefault && (cat.UserID == nil || *cat.UserID != userID) {
			continue
		}
		if categoryType != "" && cat.Type != categoryType {
			continue
		}
		out = append(out, cat)
	}
	return out, nil
}

func (r *memoryCategoryRepo) FindByID(_ context.Context, id uint64) (category.Category, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	cat, ok := r.categories[id]
	if !ok {
		return category.Category{}, category.ErrCategoryNotFound
	}
	return cat, nil
}

func (r *memoryCategoryRepo) ExistsByNameAndType(_ context.Context, userID uint64, name, categoryType string, excludeID uint64) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, cat := range r.categories {
		if cat.ID == excludeID {
			continue
		}
		if !cat.IsDefault && (cat.UserID == nil || *cat.UserID != userID) {
			continue
		}
		if strings.EqualFold(cat.Name, name) && cat.Type == categoryType {
			return true, nil
		}
	}
	return false, nil
}

func (r *memoryCategoryRepo) Create(_ context.Context, cat category.Category) (category.Category, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	cat.ID = r.nextID
	r.nextID++
	cat.CreatedAt = now
	cat.UpdatedAt = now
	r.categories[cat.ID] = cat
	return cat, nil
}

func (r *memoryCategoryRepo) Update(_ context.Context, cat category.Category) (category.Category, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.categories[cat.ID]; !ok {
		return category.Category{}, category.ErrCategoryNotFound
	}
	cat.UpdatedAt = time.Now()
	r.categories[cat.ID] = cat
	return cat, nil
}

func (r *memoryCategoryRepo) IsInUse(_ context.Context, categoryID uint64) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.inUseIDs[categoryID], nil
}

func (r *memoryCategoryRepo) Delete(_ context.Context, id uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.categories[id]; !ok {
		return category.ErrCategoryNotFound
	}
	if r.inUseIDs[id] {
		return category.ErrCategoryInUse
	}
	delete(r.categories, id)
	return nil
}

func setupCategoryTestServer(t *testing.T) (http.Handler, *memoryCategoryRepo, string, string) {
	t.Helper()

	sessions := auth.NewSessionManager()
	sessionID, csrfToken, _, err := sessions.CreateSession(1)
	if err != nil {
		t.Fatalf("failed creating session: %v", err)
	}

	repo := newMemoryCategoryRepo()
	catService := category.NewService(repo)
	catHandler := category.NewHandler(catService)

	mux := http.NewServeMux()
	// authHandler nil is fine here because these tests only hit /api/categories*.
	routes.Register(mux, sessions, nil, catHandler, nil, nil, nil, nil)

	return mux, repo, sessionID, csrfToken
}

func TestCategoryCRUDAndAuthorization(t *testing.T) {
	server, repo, sessionID, csrfToken := setupCategoryTestServer(t)
	cookie := &http.Cookie{Name: middleware.SessionCookieName, Value: sessionID}

	// 1. Unauthenticated request returns 401
	unauthReq := httptest.NewRequest(http.MethodGet, "/api/categories", nil)
	unauthRec := httptest.NewRecorder()
	server.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized, got %d", unauthRec.Code)
	}

	// 2. List categories for user 1 includes defaults only (not user 2's category)
	listReq := httptest.NewRequest(http.MethodGet, "/api/categories", nil)
	listReq.AddCookie(cookie)
	listRec := httptest.NewRecorder()
	server.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", listRec.Code, listRec.Body.String())
	}

	var listResp struct {
		Data category.CategoriesPayload `json:"data"`
	}
	if err := json.NewDecoder(listRec.Body).Decode(&listResp); err != nil {
		t.Fatalf("failed decoding list response: %v", err)
	}
	if len(listResp.Data.Categories) != 2 {
		t.Fatalf("expected 2 default categories, got %d", len(listResp.Data.Categories))
	}

	// 3. Create without CSRF token returns 403
	createBody := []byte(`{"name":"Side Hustle","type":"income"}`)
	noCSRFReq := httptest.NewRequest(http.MethodPost, "/api/categories", bytes.NewReader(createBody))
	noCSRFReq.AddCookie(cookie)
	noCSRFRec := httptest.NewRecorder()
	server.ServeHTTP(noCSRFRec, noCSRFReq)
	if noCSRFRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without CSRF token, got %d", noCSRFRec.Code)
	}

	// 4. Create custom category with CSRF token returns 201
	createReq := httptest.NewRequest(http.MethodPost, "/api/categories", bytes.NewReader(createBody))
	createReq.AddCookie(cookie)
	createReq.Header.Set(middleware.CSRFHeaderName, csrfToken)
	createRec := httptest.NewRecorder()
	server.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", createRec.Code, createRec.Body.String())
	}

	var createResp struct {
		Data category.CategoryPayload `json:"data"`
	}
	if err := json.NewDecoder(createRec.Body).Decode(&createResp); err != nil {
		t.Fatalf("failed decoding create response: %v", err)
	}
	createdID := createResp.Data.Category.ID
	if createResp.Data.Category.UserID == nil || *createResp.Data.Category.UserID != 1 || createResp.Data.Category.IsDefault {
		t.Fatalf("unexpected created category ownership: %+v", createResp.Data.Category)
	}

	// 5. Duplicate name & type returns 409 Conflict
	dupReq := httptest.NewRequest(http.MethodPost, "/api/categories", bytes.NewReader([]byte(`{"name":"side hustle","type":"income"}`)))
	dupReq.AddCookie(cookie)
	dupReq.Header.Set(middleware.CSRFHeaderName, csrfToken)
	dupRec := httptest.NewRecorder()
	server.ServeHTTP(dupRec, dupReq)
	if dupRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict for duplicate category, got %d", dupRec.Code)
	}

	// 6. User 1 cannot access or modify User 2's category (id=3) -> 403
	otherReq := httptest.NewRequest(http.MethodGet, "/api/categories/3", nil)
	otherReq.AddCookie(cookie)
	otherRec := httptest.NewRecorder()
	server.ServeHTTP(otherRec, otherReq)
	if otherRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for another user's category, got %d", otherRec.Code)
	}

	// User 1 cannot update User 2's category (id=3) -> 403
	otherUpdateReq := httptest.NewRequest(
		http.MethodPut,
		"/api/categories/3",
		bytes.NewReader([]byte(`{"name":"Stolen Category","type":"expense"}`)),
	)
	otherUpdateReq.AddCookie(cookie)
	otherUpdateReq.Header.Set(middleware.CSRFHeaderName, csrfToken)

	otherUpdateRec := httptest.NewRecorder()
	server.ServeHTTP(otherUpdateRec, otherUpdateReq)

	if otherUpdateRec.Code != http.StatusForbidden {
		t.Fatalf(
			"expected 403 Forbidden when updating another user's category, got %d: %s",
			otherUpdateRec.Code,
			otherUpdateRec.Body.String(),
		)
	}

	// User 1 cannot delete User 2's category (id=3) -> 403
	otherDeleteReq := httptest.NewRequest(
		http.MethodDelete,
		"/api/categories/3",
		nil,
	)
	otherDeleteReq.AddCookie(cookie)
	otherDeleteReq.Header.Set(middleware.CSRFHeaderName, csrfToken)

	otherDeleteRec := httptest.NewRecorder()
	server.ServeHTTP(otherDeleteRec, otherDeleteReq)

	if otherDeleteRec.Code != http.StatusForbidden {
		t.Fatalf(
			"expected 403 Forbidden when deleting another user's category, got %d: %s",
			otherDeleteRec.Code,
			otherDeleteRec.Body.String(),
		)
	}

	// 7. User 1 cannot edit or delete system default category (id=1) -> 403
	editDefaultReq := httptest.NewRequest(http.MethodPut, "/api/categories/1", bytes.NewReader([]byte(`{"name":"Hacked","type":"income"}`)))
	editDefaultReq.AddCookie(cookie)
	editDefaultReq.Header.Set(middleware.CSRFHeaderName, csrfToken)
	editDefaultRec := httptest.NewRecorder()
	server.ServeHTTP(editDefaultRec, editDefaultReq)
	if editDefaultRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden when modifying default category, got %d", editDefaultRec.Code)
	}

	// 8. Update own custom category returns 200
	updateReq := httptest.NewRequest(http.MethodPut, "/api/categories/10", bytes.NewReader([]byte(`{"name":"Consulting","type":"income"}`)))
	updateReq.AddCookie(cookie)
	updateReq.Header.Set(middleware.CSRFHeaderName, csrfToken)
	updateRec := httptest.NewRecorder()
	server.ServeHTTP(updateRec, updateReq)
	if updateRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on update, got %d: %s", updateRec.Code, updateRec.Body.String())
	}

	// 9. Cannot delete category that is in use -> 409 Conflict
	repo.inUseIDs[createdID] = true
	delInUseReq := httptest.NewRequest(http.MethodDelete, "/api/categories/10", nil)
	delInUseReq.AddCookie(cookie)
	delInUseReq.Header.Set(middleware.CSRFHeaderName, csrfToken)
	delInUseRec := httptest.NewRecorder()
	server.ServeHTTP(delInUseRec, delInUseReq)
	if delInUseRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict when deleting in-use category, got %d", delInUseRec.Code)
	}

	// 10. Delete unused custom category returns 200
	repo.inUseIDs[createdID] = false
	delReq := httptest.NewRequest(http.MethodDelete, "/api/categories/10", nil)
	delReq.AddCookie(cookie)
	delReq.Header.Set(middleware.CSRFHeaderName, csrfToken)
	delRec := httptest.NewRecorder()
	server.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on delete, got %d: %s", delRec.Code, delRec.Body.String())
	}
}
