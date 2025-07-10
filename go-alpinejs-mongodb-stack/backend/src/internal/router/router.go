package router

import (
	"backend/src/internal/db"
	"backend/src/internal/health"
	"backend/src/internal/date"
	"backend/src/internal/middleware"
	"backend/src/internal/docsviewer"
	"backend/src/internal/register"
	"net/http"
)

func SetupRoutes() http.Handler {

	mux := http.NewServeMux()
	mux.HandleFunc("/health", health.HealthHandler)
	mux.HandleFunc("/date", date.DateHandler)
	mux.HandleFunc("/db", db.StatusHandler)
	mux.HandleFunc("/docs", docsviewer.DocsViewer)
	mux.HandleFunc("/register", register.RegisterHandler)

	chain := []middleware.Middleware{
		middleware.WithJSONHeaders,
		middleware.WithMetricsAndLogging(),
	}

	return middleware.Chain(mux, chain...)
}
