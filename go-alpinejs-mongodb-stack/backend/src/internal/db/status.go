package db

import (
	"encoding/json"
	"net/http"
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
}
