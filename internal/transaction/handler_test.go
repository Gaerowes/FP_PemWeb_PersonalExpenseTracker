package transaction_test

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
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/category"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/middleware"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/transaction"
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

type memoryTransactionRepo struct {
	mu           sync.Mutex
	nextID       uint64
	transactions map[uint64]transaction.Transaction
	categories   *memoryCategoryLookup
}

func newMemoryTransactionRepo(catLookup *memoryCategoryLookup) *memoryTransactionRepo {
	user2Tx := transaction.Transaction{
		ID:              1,
		UserID:          2,
		CategoryID:      2,
		CategoryName:    "Food & Dining",
		Type:            transaction.TypeExpense,
		Amount:          decimal.NewFromInt(25000),
		Description:     "User 2 lunch",
		TransactionDate: "2026-12-10",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	return &memoryTransactionRepo{
		nextID:       10,
		categories:   catLookup,
		transactions: map[uint64]transaction.Transaction{1: user2Tx},
	}
}

func (r *memoryTransactionRepo) ListByUser(_ context.Context, userID uint64, filter transaction.ListFilter) ([]transaction.Transaction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	out := make([]transaction.Transaction, 0)
	for _, tx := range r.transactions {
		if tx.UserID != userID {
			continue
		}
		if filter.Type != "" && tx.Type != filter.Type {
			continue
		}
		if filter.CategoryID > 0 && tx.CategoryID != filter.CategoryID {
			continue
		}
		if filter.StartDate != "" && tx.TransactionDate < filter.StartDate {
			continue
		}
		if filter.EndDate != "" && tx.TransactionDate > filter.EndDate {
			continue
		}
		out = append(out, tx)
	}
	return out, nil
}

func (r *memoryTransactionRepo) FindByID(_ context.Context, id uint64) (transaction.Transaction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	tx, ok := r.transactions[id]
	if !ok {
		return transaction.Transaction{}, transaction.ErrTransactionNotFound
	}
	return tx, nil
}

func (r *memoryTransactionRepo) Create(_ context.Context, tx transaction.Transaction) (transaction.Transaction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	tx.ID = r.nextID
	r.nextID++
	tx.CreatedAt = now
	tx.UpdatedAt = now
	if cat, ok := r.categories.categories[tx.CategoryID]; ok {
		tx.CategoryName = cat.Name
	}
	r.transactions[tx.ID] = tx
	return tx, nil
}

func (r *memoryTransactionRepo) Update(_ context.Context, tx transaction.Transaction) (transaction.Transaction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.transactions[tx.ID]; !ok {
		return transaction.Transaction{}, transaction.ErrTransactionNotFound
	}
	tx.UpdatedAt = time.Now()
	if cat, ok := r.categories.categories[tx.CategoryID]; ok {
		tx.CategoryName = cat.Name
	}
	r.transactions[tx.ID] = tx
	return tx, nil
}

func (r *memoryTransactionRepo) Delete(_ context.Context, id uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.transactions[id]; !ok {
		return transaction.ErrTransactionNotFound
	}
	delete(r.transactions, id)
	return nil
}

func setupTransactionTestServer(t *testing.T) (http.Handler, string, string) {
	t.Helper()

	sessions := auth.NewSessionManager()
	sessionID, csrfToken, _, err := sessions.CreateSession(1)
	if err != nil {
		t.Fatalf("failed creating session: %v", err)
	}

	user1 := uint64(1)
	user2 := uint64(2)
	catLookup := &memoryCategoryLookup{
		categories: map[uint64]category.Category{
			1: {ID: 1, UserID: nil, Name: "Salary", Type: category.TypeIncome, IsDefault: true},
			2: {ID: 2, UserID: nil, Name: "Food & Dining", Type: category.TypeExpense, IsDefault: true},
			3: {ID: 3, UserID: &user1, Name: "Freelance Bonus", Type: category.TypeIncome, IsDefault: false},
			4: {ID: 4, UserID: &user2, Name: "User 2 Custom", Type: category.TypeExpense, IsDefault: false},
		},
	}

	repo := newMemoryTransactionRepo(catLookup)
	service := transaction.NewService(repo, catLookup)
	handler := transaction.NewHandler(service)

	mux := http.NewServeMux()
	routes.Register(mux, sessions, nil, nil, nil, handler, nil, nil)

	return mux, sessionID, csrfToken
}

func TestTransactionCRUDAndRelations(t *testing.T) {
	server, sessionID, csrfToken := setupTransactionTestServer(t)
	cookie := &http.Cookie{Name: middleware.SessionCookieName, Value: sessionID}

	// 1. Unauthenticated request returns 401
	unauthReq := httptest.NewRequest(http.MethodGet, "/api/transactions", nil)
	unauthRec := httptest.NewRecorder()
	server.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized, got %d", unauthRec.Code)
	}

	// 2. Create without CSRF token returns 403
	createBody := []byte(`{"category_id":2,"type":"expense","amount":"45000.50","description":"Dinner","transaction_date":"2026-12-16"}`)
	noCSRFReq := httptest.NewRequest(http.MethodPost, "/api/transactions", bytes.NewReader(createBody))
	noCSRFReq.AddCookie(cookie)
	noCSRFRec := httptest.NewRecorder()
	server.ServeHTTP(noCSRFRec, noCSRFReq)
	if noCSRFRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without CSRF token, got %d", noCSRFRec.Code)
	}

	// 3. Create using another user's custom category (id=4) returns 403
	otherCatBody := []byte(`{"category_id":4,"type":"expense","amount":10000,"description":"Test","transaction_date":"2026-12-16"}`)
	otherCatReq := httptest.NewRequest(http.MethodPost, "/api/transactions", bytes.NewReader(otherCatBody))
	otherCatReq.AddCookie(cookie)
	otherCatReq.Header.Set(middleware.CSRFHeaderName, csrfToken)
	otherCatRec := httptest.NewRecorder()
	server.ServeHTTP(otherCatRec, otherCatReq)
	if otherCatRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when using another user's category, got %d", otherCatRec.Code)
	}

	// 4. Create with mismatched category type (category 2 is expense, tx is income) returns 400
	mismatchBody := []byte(`{"category_id":2,"type":"income","amount":10000,"description":"Bad","transaction_date":"2026-12-16"}`)
	mismatchReq := httptest.NewRequest(http.MethodPost, "/api/transactions", bytes.NewReader(mismatchBody))
	mismatchReq.AddCookie(cookie)
	mismatchReq.Header.Set(middleware.CSRFHeaderName, csrfToken)
	mismatchRec := httptest.NewRecorder()
	server.ServeHTTP(mismatchRec, mismatchReq)
	if mismatchRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on category type mismatch, got %d", mismatchRec.Code)
	}

	// 5. Create with non-existent category returns 404
	missingCatBody := []byte(`{"category_id":999,"type":"expense","amount":10000,"description":"Bad","transaction_date":"2026-12-16"}`)
	missingCatReq := httptest.NewRequest(http.MethodPost, "/api/transactions", bytes.NewReader(missingCatBody))
	missingCatReq.AddCookie(cookie)
	missingCatReq.Header.Set(middleware.CSRFHeaderName, csrfToken)
	missingCatRec := httptest.NewRecorder()
	server.ServeHTTP(missingCatRec, missingCatReq)
	if missingCatRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on unknown category, got %d", missingCatRec.Code)
	}

	// 6. Create valid expense transaction returns 201
	createReq := httptest.NewRequest(http.MethodPost, "/api/transactions", bytes.NewReader(createBody))
	createReq.AddCookie(cookie)
	createReq.Header.Set(middleware.CSRFHeaderName, csrfToken)
	createRec := httptest.NewRecorder()
	server.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", createRec.Code, createRec.Body.String())
	}

	var createResp struct {
		Data transaction.TransactionPayload `json:"data"`
	}
	if err := json.NewDecoder(createRec.Body).Decode(&createResp); err != nil {
		t.Fatalf("failed decoding create response: %v", err)
	}
	if createResp.Data.Transaction.CategoryName != "Food & Dining" || createResp.Data.Transaction.UserID != 1 {
		t.Fatalf("unexpected created transaction: %+v", createResp.Data.Transaction)
	}

	// 7. Create valid income transaction with user's custom category (id=3)
	incomeBody := []byte(`{"category_id":3,"type":"income","amount":500000,"description":"Side project","transaction_date":"2026-12-15"}`)
	incomeReq := httptest.NewRequest(http.MethodPost, "/api/transactions", bytes.NewReader(incomeBody))
	incomeReq.AddCookie(cookie)
	incomeReq.Header.Set(middleware.CSRFHeaderName, csrfToken)
	incomeRec := httptest.NewRecorder()
	server.ServeHTTP(incomeRec, incomeReq)
	if incomeRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created for income, got %d: %s", incomeRec.Code, incomeRec.Body.String())
	}

	// 8. List user 1 transactions filtered by type=income (must not expose user 2's tx)
	listReq := httptest.NewRequest(http.MethodGet, "/api/transactions?type=income", nil)
	listReq.AddCookie(cookie)
	listRec := httptest.NewRecorder()
	server.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on list, got %d", listRec.Code)
	}

	var listResp struct {
		Data transaction.TransactionsPayload `json:"data"`
	}
	if err := json.NewDecoder(listRec.Body).Decode(&listResp); err != nil {
		t.Fatalf("failed decoding list response: %v", err)
	}
	if len(listResp.Data.Transactions) != 1 || listResp.Data.Transactions[0].Type != transaction.TypeIncome {
		t.Fatalf("expected 1 income transaction, got %+v", listResp.Data.Transactions)
	}

	// 9. User 1 cannot access, update, or delete User 2's transaction (id=1) -> 403
	getOtherReq := httptest.NewRequest(http.MethodGet, "/api/transactions/1", nil)
	getOtherReq.AddCookie(cookie)
	getOtherRec := httptest.NewRecorder()
	server.ServeHTTP(getOtherRec, getOtherReq)
	if getOtherRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for another user's transaction, got %d", getOtherRec.Code)
	}

	// User 1 cannot update User 2's transaction (id=1) -> 403
	otherUpdateReq := httptest.NewRequest(
		http.MethodPut,
		"/api/transactions/1",
		bytes.NewReader([]byte(`{"category_id":2,"type":"expense","amount":30000,"description":"Unauthorized update","transaction_date":"2026-12-16"}`)),
	)
	otherUpdateReq.AddCookie(cookie)
	otherUpdateReq.Header.Set(middleware.CSRFHeaderName, csrfToken)

	otherUpdateRec := httptest.NewRecorder()
	server.ServeHTTP(otherUpdateRec, otherUpdateReq)

	if otherUpdateRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden when updating another user's transaction, got %d: %s",
			otherUpdateRec.Code, otherUpdateRec.Body.String())
	}

	// User 1 cannot delete User 2's transaction (id=1) -> 403
	otherDeleteReq := httptest.NewRequest(
		http.MethodDelete,
		"/api/transactions/1",
		nil,
	)
	otherDeleteReq.AddCookie(cookie)
	otherDeleteReq.Header.Set(middleware.CSRFHeaderName, csrfToken)

	otherDeleteRec := httptest.NewRecorder()
	server.ServeHTTP(otherDeleteRec, otherDeleteReq)

	if otherDeleteRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden when deleting another user's transaction, got %d: %s",
			otherDeleteRec.Code, otherDeleteRec.Body.String())
	}

	// 10. Update own transaction (id=10) returns 200
	updateBody := []byte(`{"category_id":2,"type":"expense","amount":55000,"description":"Updated dinner","transaction_date":"2026-12-16"}`)
	updateReq := httptest.NewRequest(http.MethodPut, "/api/transactions/10", bytes.NewReader(updateBody))
	updateReq.AddCookie(cookie)
	updateReq.Header.Set(middleware.CSRFHeaderName, csrfToken)
	updateRec := httptest.NewRecorder()
	server.ServeHTTP(updateRec, updateReq)
	if updateRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on update, got %d: %s", updateRec.Code, updateRec.Body.String())
	}

	// 11. Delete own transaction (id=10) returns 200
	delReq := httptest.NewRequest(http.MethodDelete, "/api/transactions/10", nil)
	delReq.AddCookie(cookie)
	delReq.Header.Set(middleware.CSRFHeaderName, csrfToken)
	delRec := httptest.NewRecorder()
	server.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on delete, got %d: %s", delRec.Code, delRec.Body.String())
	}
}
