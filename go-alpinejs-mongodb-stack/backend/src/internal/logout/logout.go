package logout

import (
	"context"
	"net/http"
	"os"
	"strings"

	"backend/src/internal/db"
	"backend/src/internal/respond"
	"go.mongodb.org/mongo-driver/bson"
)

// LogoutHandler invalidates user session and clears session cookie
//
// @Summary      Logout user
// @Description  Revokes session token and deletes session cookie
// @Tags         auth
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]string  "lang_code: Logout_Success"
// @Failure      400  {object}  map[string]string  "lang_code: Logout_Error_NoToken"
// @Failure      405  {object}  map[string]string  "lang_code: Generic_MethodNotAllowed"
// @Router       /logout [post]
func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond.MethodNotAllowed(w, "Generic_MethodNotAllowed")
		return
	}

	cookie, err := r.Cookie("session_token")
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		respond.BadRequest(w, "Logout_Error_NoToken")
		return
	}

	_, _ = db.UpdateOneIn("sessions",
		bson.M{"token": cookie.Value},
		bson.M{"$set": bson.M{"valid": false}},
	)

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})

	respond.OK(w, "Logout_Success")
}
