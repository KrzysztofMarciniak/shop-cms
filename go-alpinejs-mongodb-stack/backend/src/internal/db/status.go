package db

import (
	"encoding/json"
	"net/http"

	log "github.com/sirupsen/logrus"
	"backend/src/internal/prometheus"
)

func StatusHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	status, message, err := CheckConnection()
	code := http.StatusOK
	if err != nil {
		code = http.StatusInternalServerError
	}
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  string(status),
		"message": string(message),
	})
	prometheus.RequestCounter.WithLabelValues("/api/db").Inc()
	log.WithFields(log.Fields{
		"path":    "/api/db",
		"method":  r.Method,
		"status":  status,
		"message": message,
		"error":   err,
	}).Info("Served /api/db")
}
