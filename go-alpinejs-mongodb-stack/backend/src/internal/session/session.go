package session
import (
	"net/http"
	"strings"
)

// SessionStatus returns 200 if session_token exists and is non-empty
//
// @Summary      Check session status
// @Description  Returns 200 if user is logged in (session_token present)
// @Tags         session
// @Produce      json
// @Success      200  {string}  string  "OK"
// @Failure      401  {string}  string  "Unauthorized"
// @Router       /api/session [get]
func SessionStatus(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_token")
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	w.WriteHeader(http.StatusOK)
}
