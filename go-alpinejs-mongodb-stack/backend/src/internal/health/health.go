package health

import (
	"backend/src/internal/messages"
	"net/http"
	"encoding/json"
)

// HealthResponse represents the JSON response from /health endpoint
type HealthResponse struct {
	Status string `json:"status" example:"ok"`
}

// @Summary      Health Check Endpoint
// @Description  Returns the health status of the service
// @Tags         health
// @Produce      json
// @Success      200  {object}  HealthResponse
// @Router       /health [get]
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": string(messages.StatusOK),
	})
}
