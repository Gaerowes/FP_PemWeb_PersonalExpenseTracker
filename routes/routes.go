package routes

import (
	"net/http"

	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/auth"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/middleware"
)

func Register(
	mux *http.ServeMux,
	sessionStore middleware.SessionStore,
	authHandler *auth.Handler,
) {
	authProtected := func(h http.HandlerFunc) http.Handler {
		return middleware.Authenticate(sessionStore)(
			middleware.CSRFProtection(h),
		)
	}

	mux.HandleFunc("POST /api/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/auth/login", authHandler.Login)
	mux.Handle("POST /api/auth/logout", authProtected(authHandler.Logout))
	mux.Handle("GET /api/auth/me", authProtected(authHandler.Me))
}