package admin

import (
	"net/http"

	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/middleware"
)

func RegisterRoutes(
	mux *http.ServeMux,
	handler *Handler,
	sessionStore middleware.SessionStore,
	statusChecker middleware.UserStatusChecker,
	roleChecker middleware.RoleChecker,
) {
	adminOnly := func(next http.Handler) http.Handler {
		return middleware.Authenticate(
			sessionStore,
			statusChecker,
		)(
			middleware.RequireRole(
				"admin",
				roleChecker,
			)(
				middleware.CSRFProtection(next),
			),
		)
	}

	mux.Handle(
		"GET /api/admin/users",
		adminOnly(http.HandlerFunc(handler.ListUsers)),
	)

	mux.Handle(
		"PATCH /api/admin/users/{id}",
		adminOnly(http.HandlerFunc(handler.UpdateUser)),
	)
}
