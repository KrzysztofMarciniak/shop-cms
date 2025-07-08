package date

import (
    "time"
    "net/http"
    log "github.com/sirupsen/logrus"
    "backend/src/internal/prometheus"
    "encoding/json"
)

// DateResponse holds the JSON payload for /date
type DateResponse struct {
    Date string `json:"date"`
}

// DateHandler returns the current server date/time
// @Summary      Current Date
// @Description  Returns the server’s current date and time
// @Tags         date
// @Produce      json
// @Success      200  {object}  DateResponse
// @Router       /date [get]
func DateHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Access-Control-Allow-Origin", "*")
    w.Header().Set("Content-Type", "application/json")

    prometheus.RequestCounter.WithLabelValues("/api/date").Inc()

    now := time.Now().Format("2006-01-02 15:04:05")
    json.NewEncoder(w).Encode(DateResponse{Date: now})

    log.WithFields(log.Fields{
        "path":     "/api/date",
        "datetime": now,
        "method":   r.Method,
        "remote":   r.RemoteAddr,
    }).Info("Served /api/date")
}
