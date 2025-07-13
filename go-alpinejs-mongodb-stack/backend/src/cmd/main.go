package main

import (
	"backend/src/internal/logs"
	"backend/src/internal/prometheus"
	"backend/src/internal/router"
	"backend/src/internal/startup"
	"log"
	"net/http"
)

func main() {
	logs.InitLogs()
	prometheus.InitPrometheus()
	startup.ExecuteStartup()
	mux := router.SetupRoutes()
	log.Println("Go API starting on :8080")
	http.ListenAndServe(":8080", mux)
}
