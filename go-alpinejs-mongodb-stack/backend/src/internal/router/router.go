package router

import (
	"backend/src/internal/date"
	"backend/src/internal/db"
	"backend/src/internal/docsviewer"
	"backend/src/internal/health"
	"backend/src/internal/history"
	"backend/src/internal/login"
	"backend/src/internal/logout"
	"backend/src/internal/management/user"
	"backend/src/internal/management/role"
	"backend/src/internal/middleware"
	"backend/src/internal/register"
	"backend/src/internal/session"
	"net/http"
)

func SetupRoutes() http.Handler {
	mux := http.NewServeMux()

	// Public routes
	mux.HandleFunc("/health", health.HealthHandler)
	mux.HandleFunc("/date", date.DateHandler)
	mux.HandleFunc("/db", db.StatusHandler)
	mux.HandleFunc("/docs", docsviewer.DocsViewer)
	mux.HandleFunc("/register", register.RegisterHandler)
	mux.HandleFunc("/login", login.LoginHandler)
	mux.HandleFunc("/logout", logout.LogoutHandler)

	// Protected subrouter
	protected := http.NewServeMux()
	protected.HandleFunc("/role", session.RoleCheckHandler)
	protected.HandleFunc("/session", session.SessionStatus)
	protected.HandleFunc("/sessions/list", session.ListSessionsHandler)
	protected.HandleFunc("/sessions/revoke", session.RevokeSessionHandler)
	protected.HandleFunc("/history", history.LoginHistoryHandler)
	protected.HandleFunc("/profile/update/general", user.UpdateUserHandler)
	protected.HandleFunc("/profile/update/password", user.UpdateUserPasswordHandler)
	protected.HandleFunc("/profile/update/history", user.GetCurrentUserHistoryChangeHandler)
	protected.HandleFunc("/profile", user.GetCurrentUserHandler)
	protected.HandleFunc("/users", user.ListUsersHandler)
	protected.HandleFunc("/user", user.ShowFullProfileUserHandler)
	protected.HandleFunc("/user/general", user.FetchUserInfoHandler)
	protected.HandleFunc("/user/roles", user.FetchUserInfoHandler)
	protected.HandleFunc("/user/update/general", user.AdminUpdateUserHandler)
	protected.HandleFunc("/user/update/password", user.AdminUpdateUserPasswordHandler)

	protected.HandleFunc("/roles", role.GetAllRoles)
	protectedHandler := middleware.IsUserLoggedInMiddleware(protected)
	mux.Handle("/", protectedHandler)

	// Global middleware
	chain := []middleware.Middleware{
		middleware.WithJSONHeaders,
		middleware.WithMetricsAndLogging(),
		middleware.UserContext,
	}

	return middleware.Chain(mux, chain...)
}
