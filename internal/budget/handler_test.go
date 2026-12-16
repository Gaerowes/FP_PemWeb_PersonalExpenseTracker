package budget_test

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
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/budget"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/category"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/middleware"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/routes"
	"github.com/shopspring/decimal"
)

type memoryCategoryLookup struct {
	categories map[uint64]category.Category
}

func (m *memoryCategoryLookup) FindByID(_ context.Context, id uint64) (category.Category, error) {
	cat, ok := m.categories[id]
	if !ok {
		return category.Category{}, category.ErrCategoryNotFound
	}
	return cat, nil
}

type memoryBudgetRepo struct {
	mu         sync.Mutex
	nextID     uint64
	budgets    map[uint64]budget.Budget
	spentByKey map[string]decimal.Decimal
	categories *memoryCategoryLookup
}

func spendingKey(userID, categoryID uint64, month uint8, year uint16) string {
	return decimal.NewFromInt(int64(userID)).String() + ":" +
		decimal.NewFromInt(int64(categoryID)).String() + ":" +
		decimal.NewFromInt(int64(month)).String() + ":" +
		decimal.NewFromInt(int64(year)).String()
}

func newMemoryBudgetRepo(catLookup *memoryCategoryLookup) *memoryBudgetRepo {
	user2Budget := budget.Budget{
		ID:           1,
		UserID:       2,
		CategoryID:   2,
		CategoryName: "Food & Dining",
		AmountLimit:  decimal.NewFromInt(1000000),
		Month:        12,
		Year:         2026,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	return &memoryBudgetRepo{
		nextID:     10,
		categories: catLookup,
		budgets:    map[uint64]budget.Budget{1: user2Budget},
		spentByKey: make(map[string]decimal.Decimal),
	}
}

func (r *memoryBudgetRepo) withSpent(b budget.Budget) budget.Budget {
	b.Spent = r.spentByKey[spendingKey(b.UserID, b.CategoryID, b.Month, b.Year)]
	if cat, ok := r.categories.categories[b.CategoryID]; ok {
		b.CategoryName = cat.Name
	}
	return b
}

func (r *memoryBudgetRepo) ListByUser(_ context.Context, userID uint64, filter budget.ListFilter) ([]budget.Budget, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	out := make([]budget.Budget, 0)
	for _, b := range r.budgets {
		if b.UserID != userID {
			continue
		}
		if filter.Month > 0 && b.Month != filter.Month {
			continue
		}
		if filter.Year > 0 && b.Year != filter.Year {
			continue
		}
		if filter.CategoryID > 0 && b.CategoryID != filter.CategoryID {
			continue
		}
		out = append(out, r.withSpent(b))
	}
	return out, nil
}

func (r *memoryBudgetRepo) FindByID(_ context.Context, id uint64) (budget.Budget, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	b, ok := r.budgets[id]
	if !ok {
		return budget.Budget{}, budget.ErrBudgetNotFound
	}
	return r.withSpent(b), nil
}

func (r *memoryBudgetRepo) Create(_ context.Context, b budget.Budget) (budget.Budget, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, existing := range r.budgets {
		if existing.UserID == b.UserID && existing.CategoryID == b.CategoryID && existing.Month == b.Month && existing.Year == b.Year {
			return budget.Budget{}, budget.ErrBudgetAlreadyExists
		}
	}

	now := time.Now()
	b.ID = r.nextID
	r.nextID++
	b.CreatedAt = now
	b.UpdatedAt = now
	r.budgets[b.ID] = b
	return r.withSpent(b), nil
}

func (r *memoryBudgetRepo) Update(_ context.Context, b budget.Budget) (budget.Budget, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.budgets[b.ID]; !ok {
		return budget.Budget{}, budget.ErrBudgetNotFound
	}
	for _, existing := range r.budgets {
		if existing.ID != b.ID && existing.UserID == b.UserID && existing.CategoryID == b.CategoryID && existing.Month == b.Month && existing.Year == b.Year {
			return budget.Budget{}, budget.ErrBudgetAlreadyExists
		}
	}

	b.UpdatedAt = time.Now()
	r.budgets[b.ID] = b
	return r.withSpent(b), nil
}

func (r *memoryBudgetRepo) Delete(_ context.Context, id uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.budgets[id]; !ok {
		return budget.ErrBudgetNotFound
	}
	delete(r.budgets, id)
	return nil
}

func setupBudgetTestServer(t *testing.T) (http.Handler, *memoryBudgetRepo, string, string) {
	t.Helper()

	sessions := auth.NewSessionManager()
	sessionID, csrfToken, _, err := sessions.CreateSession(1)
	if err != nil {
		t.Fatalf("failed creating session: %v", err)
	}

	user2 := uint64(2)
	catLookup := &memoryCategoryLookup{
		categories: map[uint64]category.Category{
			1: {ID: 1, UserID: nil, Name: "Salary", Type: category.TypeIncome, IsDefault: true},
			2: {ID: 2, UserID: nil, Name: "Food & Dining", Type: category.TypeExpense, IsDefault: true},
			3: {ID: 3, UserID: nil, Name: "Transportation", Type: category.TypeExpense, IsDefault: true},
			4: {ID: 4, UserID: &user2, Name: "User 2 Expense", Type: category.TypeExpense, IsDefault: false},
		},
	}

	repo := newMemoryBudgetRepo(catLookup)
	service := budget.NewService(repo, catLookup)
	handler := budget.NewHandler(service)

	mux := http.NewServeMux()
	routes.Register(mux, sessions, nil, nil, nil, nil, handler, nil)

	return mux, repo, sessionID, csrfToken
}

func TestBudgetCRUDAndMonitoring(t *testing.T) {
	server, repo, sessionID, csrfToken := setupBudgetTestServer(t)
	cookie := &http.Cookie{Name: middleware.SessionCookieName, Value: sessionID}

	// 1. Unauthenticated request returns 401
	unauthReq := httptest.NewRequest(http.MethodGet, "/api/budgets", nil)
	unauthRec := httptest.NewRecorder()
	server.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized, got %d", unauthRec.Code)
	}

	// 2. Reject budget on income category (id=1) -> 400
	incomeReq := httptest.NewRequest(http.MethodPost, "/api/budgets", bytes.NewReader([]byte(`{"category_id":1,"amount_limit":100000,"month":12,"year":2026}`)))
	incomeReq.AddCookie(cookie)
	incomeReq.Header.Set(middleware.CSRFHeaderName, csrfToken)
	incomeRec := httptest.NewRecorder()
	server.ServeHTTP(incomeRec, incomeReq)
	if incomeRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when setting budget on income category, got %d", incomeRec.Code)
	}

	// 3. Reject budget on another user's custom category (id=4) -> 403
	otherCatReq := httptest.NewRequest(http.MethodPost, "/api/budgets", bytes.NewReader([]byte(`{"category_id":4,"amount_limit":100000,"month":12,"year":2026}`)))
	otherCatReq.AddCookie(cookie)
	otherCatReq.Header.Set(middleware.CSRFHeaderName, csrfToken)
	otherCatRec := httptest.NewRecorder()
	server.ServeHTTP(otherCatRec, otherCatReq)
	if otherCatRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when using another user's category, got %d", otherCatRec.Code)
	}

	// 4. Create budget for Food & Dining (id=2) with 425,000 spent out of 500,000 (85% -> warning)
	repo.spentByKey[spendingKey(1, 2, 12, 2026)] = decimal.NewFromInt(425000)

	createReq := httptest.NewRequest(http.MethodPost, "/api/budgets", bytes.NewReader([]byte(`{"category_id":2,"amount_limit":"500000","month":12,"year":2026}`)))
	createReq.AddCookie(cookie)
	createReq.Header.Set(middleware.CSRFHeaderName, csrfToken)
	createRec := httptest.NewRecorder()
	server.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", createRec.Code, createRec.Body.String())
	}

	var createResp struct {
		Data budget.BudgetPayload `json:"data"`
	}
	if err := json.NewDecoder(createRec.Body).Decode(&createResp); err != nil {
		t.Fatalf("failed decoding create response: %v", err)
	}
	b := createResp.Data.Budget
	if b.Status != budget.StatusWarning || b.UsagePercentage != 85 || !b.Remaining.Equal(decimal.NewFromInt(75000)) {
		t.Fatalf("unexpected warning monitoring stats: %+v", b)
	}

	// 5. Duplicate budget for same category and period returns 409 Conflict
	dupReq := httptest.NewRequest(http.MethodPost, "/api/budgets", bytes.NewReader([]byte(`{"category_id":2,"amount_limit":600000,"month":12,"year":2026}`)))
	dupReq.AddCookie(cookie)
	dupReq.Header.Set(middleware.CSRFHeaderName, csrfToken)
	dupRec := httptest.NewRecorder()
	server.ServeHTTP(dupRec, dupReq)
	if dupRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict on duplicate budget, got %d", dupRec.Code)
	}

	// 6. Create second budget (Transportation, id=3) that is exceeded (300,000 spent / 200,000 limit -> 150%)
	repo.spentByKey[spendingKey(1, 3, 12, 2026)] = decimal.NewFromInt(300000)
	create2Req := httptest.NewRequest(http.MethodPost, "/api/budgets", bytes.NewReader([]byte(`{"category_id":3,"amount_limit":200000,"month":12,"year":2026}`)))
	create2Req.AddCookie(cookie)
	create2Req.Header.Set(middleware.CSRFHeaderName, csrfToken)
	create2Rec := httptest.NewRecorder()
	server.ServeHTTP(create2Rec, create2Req)
	if create2Rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created for second budget, got %d", create2Rec.Code)
	}

	// 7. List budgets with period filter returns summary counts & totals
	listReq := httptest.NewRequest(http.MethodGet, "/api/budgets?month=12&year=2026", nil)
	listReq.AddCookie(cookie)
	listRec := httptest.NewRecorder()
	server.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on list, got %d", listRec.Code)
	}

	var listResp struct {
		Data budget.BudgetsPayload `json:"data"`
	}
	if err := json.NewDecoder(listRec.Body).Decode(&listResp); err != nil {
		t.Fatalf("failed decoding list response: %v", err)
	}
	if len(listResp.Data.Budgets) != 2 {
		t.Fatalf("expected 2 budgets, got %d", len(listResp.Data.Budgets))
	}
	if listResp.Data.Summary.WarningCount != 1 || listResp.Data.Summary.ExceededCount != 1 {
		t.Fatalf("unexpected summary counts: %+v", listResp.Data.Summary)
	}

	// 8. User 1 cannot access User 2's budget (id=1) -> 403
	otherReq := httptest.NewRequest(http.MethodGet, "/api/budgets/1", nil)
	otherReq.AddCookie(cookie)
	otherRec := httptest.NewRecorder()
	server.ServeHTTP(otherRec, otherReq)
	if otherRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for another user's budget, got %d", otherRec.Code)
	}

	// User 1 cannot update User 2's budget (id=1) -> 403
	otherUpdateReq := httptest.NewRequest(
		http.MethodPut,
		"/api/budgets/1",
		bytes.NewReader([]byte(`{"category_id":2,"amount_limit":1000000,"month":12,"year":2026}`)),
	)
	otherUpdateReq.AddCookie(cookie)
	otherUpdateReq.Header.Set(middleware.CSRFHeaderName, csrfToken)

	otherUpdateRec := httptest.NewRecorder()
	server.ServeHTTP(otherUpdateRec, otherUpdateReq)

	if otherUpdateRec.Code != http.StatusForbidden {
		t.Fatalf(
			"expected 403 Forbidden when updating another user's budget, got %d: %s",
			otherUpdateRec.Code,
			otherUpdateRec.Body.String(),
		)
	}

	// User 1 cannot delete User 2's budget (id=1) -> 403
	otherDeleteReq := httptest.NewRequest(
		http.MethodDelete,
		"/api/budgets/1",
		nil,
	)
	otherDeleteReq.AddCookie(cookie)
	otherDeleteReq.Header.Set(middleware.CSRFHeaderName, csrfToken)

	otherDeleteRec := httptest.NewRecorder()
	server.ServeHTTP(otherDeleteRec, otherDeleteReq)

	if otherDeleteRec.Code != http.StatusForbidden {
		t.Fatalf(
			"expected 403 Forbidden when deleting another user's budget, got %d: %s",
			otherDeleteRec.Code,
			otherDeleteRec.Body.String(),
		)
	}

	// 9. Update budget limit (id=10) from 500,000 to 1,000,000 -> status becomes on_track
	updateReq := httptest.NewRequest(http.MethodPut, "/api/budgets/10", bytes.NewReader([]byte(`{"category_id":2,"amount_limit":1000000,"month":12,"year":2026}`)))
	updateReq.AddCookie(cookie)
	updateReq.Header.Set(middleware.CSRFHeaderName, csrfToken)
	updateRec := httptest.NewRecorder()
	server.ServeHTTP(updateRec, updateReq)
	if updateRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on update, got %d: %s", updateRec.Code, updateRec.Body.String())
	}

	var updateResp struct {
		Data budget.BudgetPayload `json:"data"`
	}
	if err := json.NewDecoder(updateRec.Body).Decode(&updateResp); err != nil {
		t.Fatalf("failed decoding update response: %v", err)
	}
	if updateResp.Data.Budget.Status != budget.StatusOnTrack {
		t.Fatalf("expected status on_track after increasing limit, got %s", updateResp.Data.Budget.Status)
	}

	// 10. Delete own budget (id=10) -> 200
	delReq := httptest.NewRequest(http.MethodDelete, "/api/budgets/10", nil)
	delReq.AddCookie(cookie)
	delReq.Header.Set(middleware.CSRFHeaderName, csrfToken)
	delRec := httptest.NewRecorder()
	server.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on delete, got %d: %s", delRec.Code, delRec.Body.String())
	}
}
