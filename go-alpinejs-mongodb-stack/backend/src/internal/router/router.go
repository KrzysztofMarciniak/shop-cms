package router

import (
	"backend/src/internal/db"
	"backend/src/internal/health"
	"backend/src/internal/date"
	"backend/src/internal/middleware"
	"backend/src/internal/docsviewer"
	"backend/src/internal/register"
	"backend/src/internal/login"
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

	chain := []middleware.Middleware{
		middleware.WithJSONHeaders,
		middleware.WithMetricsAndLogging(),
	}

	return middleware.Chain(mux, chain...)
}
