package health

import (
	"backend/src/internal/messages"
	log "github.com/sirupsen/logrus"
	"net/http"
	"encoding/json"
)

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]string{
		"status": string(messages.StatusOK),
	})

	log.WithFields(log.Fields{
		"path":   "/health",
		"method": r.Method,
		"status": messages.StatusOK,
	}).Info("Served /health")
}
