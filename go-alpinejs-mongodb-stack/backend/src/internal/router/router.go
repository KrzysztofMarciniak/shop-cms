package router

import (
	"backend/src/internal/db"
	"backend/src/internal/health"
	"backend/src/internal/date"
	"backend/src/internal/docsviewer"
	"net/http"
)

func SetupRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", health.HealthHandler)
	mux.HandleFunc("/date", date.DateHandler)
	mux.HandleFunc("/db", db.StatusHandler)
	mux.HandleFunc("/docs", docsviewer.DocsViewer)

	return mux
}
