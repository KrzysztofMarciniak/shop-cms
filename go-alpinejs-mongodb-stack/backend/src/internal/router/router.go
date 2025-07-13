package router

import (
	"backend/src/internal/date"
	"backend/src/internal/db"
	"backend/src/internal/docsviewer"
	"backend/src/internal/health"
	"backend/src/internal/history"
	"backend/src/internal/login"
	"backend/src/internal/logout"
	"backend/src/internal/middleware"
	"backend/src/internal/register"
	"backend/src/internal/session"
	"net/http"
)

func SetupRoutes() http.Handler {

	mux := http.NewServeMux()
	mux.HandleFunc("/health", health.HealthHandler)
	mux.HandleFunc("/date", date.DateHandler)
	mux.HandleFunc("/db", db.StatusHandler)
	mux.HandleFunc("/docs", docsviewer.DocsViewer)
	mux.HandleFunc("/register", register.RegisterHandler)
	mux.HandleFunc("/login", login.LoginHandler)
	mux.HandleFunc("/logout", logout.LogoutHandler)
	mux.HandleFunc("/session", session.SessionStatus)
	mux.HandleFunc("/sessions/list", session.ListSessionsHandler)
	mux.HandleFunc("/sessions/revoke", session.RevokeSessionHandler)
	mux.HandleFunc("/history", history.LoginHistoryHandler)

	chain := []middleware.Middleware{
		middleware.WithJSONHeaders,
		middleware.WithMetricsAndLogging(),
		middleware.UserContext,
	}

	return middleware.Chain(mux, chain...)
}
