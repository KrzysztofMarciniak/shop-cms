package main

import (
	"backend/src/internal/db"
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

	if err := db.ConnectMongo(); err != nil {
		log.Fatalf("MongoDB connection failed: %v", err)
	}
	startup.ExecuteStartup()  
	mux := router.SetupRoutes()

	log.Println("Go API starting on :8080")
	http.ListenAndServe(":8080", mux)
}
