package routes

import (
	"net/http"

	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/analytics"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/auth"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/budget"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/category"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/middleware"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/transaction"
)

// Register attaches application HTTP routes to the provided ServeMux.
func Register(
	mux *http.ServeMux,
	sessionStore middleware.SessionStore,
	authHandler *auth.Handler,
	categoryHandler *category.Handler,
	analyticsHandler *analytics.Handler,
	transactionHandler *transaction.Handler,
	budgetHandler *budget.Handler,
	statusChecker middleware.UserStatusChecker,
) {
	authProtected := func(h http.HandlerFunc) http.Handler {
		return middleware.Authenticate(sessionStore, statusChecker)(
			middleware.CSRFProtection(h),
		)
	}

	if authHandler != nil {
		mux.HandleFunc("POST /api/auth/register", authHandler.Register)
		mux.HandleFunc("POST /api/auth/login", authHandler.Login)
		mux.Handle("POST /api/auth/logout", authProtected(authHandler.Logout))
		mux.Handle("GET /api/auth/me", authProtected(authHandler.Me))
	}

	if categoryHandler != nil {
		mux.Handle("GET /api/categories", authProtected(categoryHandler.List))
		mux.Handle("GET /api/categories/{id}", authProtected(categoryHandler.GetByID))
		mux.Handle("POST /api/categories", authProtected(categoryHandler.Create))
		mux.Handle("PUT /api/categories/{id}", authProtected(categoryHandler.Update))
		mux.Handle("DELETE /api/categories/{id}", authProtected(categoryHandler.Delete))
	}

	if analyticsHandler != nil {
		mux.Handle(
			"GET /api/analytics/summary",
			authProtected(analyticsHandler.Summary),
		)
		mux.Handle(
			"GET /api/analytics/monthly",
			authProtected(analyticsHandler.Monthly),
		)
		mux.Handle(
			"GET /api/analytics/categories",
			authProtected(analyticsHandler.Categories),
		)
	}

	if transactionHandler != nil {
		mux.Handle("GET /api/transactions", authProtected(transactionHandler.List))
		mux.Handle("GET /api/transactions/{id}", authProtected(transactionHandler.GetByID))
		mux.Handle("POST /api/transactions", authProtected(transactionHandler.Create))
		mux.Handle("PUT /api/transactions/{id}", authProtected(transactionHandler.Update))
		mux.Handle("DELETE /api/transactions/{id}", authProtected(transactionHandler.Delete))
	}

	if budgetHandler != nil {
		mux.Handle("GET /api/budgets", authProtected(budgetHandler.List))
		mux.Handle("GET /api/budgets/{id}", authProtected(budgetHandler.GetByID))
		mux.Handle("POST /api/budgets", authProtected(budgetHandler.Create))
		mux.Handle("PUT /api/budgets/{id}", authProtected(budgetHandler.Update))
		mux.Handle("DELETE /api/budgets/{id}", authProtected(budgetHandler.Delete))
	}
}
