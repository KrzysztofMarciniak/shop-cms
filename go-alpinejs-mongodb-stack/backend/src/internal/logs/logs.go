package logs

import (
	log "github.com/sirupsen/logrus"
	"net/http"
	"os"
)

func InitLogs() {
	if err := os.MkdirAll("/var/log/goapi", 0o755); err != nil {
		log.Fatalf("could not create log directory: %v", err)
	}

	f, err := os.OpenFile("/var/log/goapi/app.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		log.Fatalf("could not open log file: %v", err)
	}

	log.SetOutput(f)
	log.SetFormatter(&log.JSONFormatter{})
	log.SetLevel(log.InfoLevel)
}

func LogRequest(r *http.Request, path string, statusCode int, meta map[string]interface{}) {
	entry := log.WithFields(log.Fields{
		"path":   path,
		"method": r.Method,
		"status": statusCode,
	})

	for k, v := range meta {
		entry = entry.WithField(k, v)
	}

	entry.Info("Handled request")
}
