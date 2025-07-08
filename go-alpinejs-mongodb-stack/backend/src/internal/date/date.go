package date

import (
    "time"
    "net/http"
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
	now := time.Now().Format("2006-01-02 15:04:05")
	json.NewEncoder(w).Encode(DateResponse{Date: now})
}
