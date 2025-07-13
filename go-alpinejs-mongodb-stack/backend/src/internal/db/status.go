package db

import (
	"backend/src/internal/startup"
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// StatusHandler returns database connection status.
// @Summary      Database Status
// @Description  Checks if database connection is alive and returns status and message.
// @Tags         db
// @Produce      json
// @Success      200  {object}  map[string]string  "status and message"
// @Failure      500  {object}  map[string]string  "error message"
// @Router       /db [get]
func StatusHandler(w http.ResponseWriter, r *http.Request) {
	status, message, err := checkConnection()
	code := http.StatusOK
	if err != nil {
		code = http.StatusInternalServerError
	}
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  string(status),
		"message": string(message),
	})
}

func checkConnection() (string, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := startup.Cfg.Client.Ping(ctx, nil)
	if err != nil {
		return "error", "Database not reachable", err
	}
	return "ok", "Database connection alive", nil
}
