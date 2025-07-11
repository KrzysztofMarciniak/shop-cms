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

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond.Respond(w, http.StatusMethodNotAllowed, "Generic_MethodNotAllowed")
		return
	}

	cookie, err := r.Cookie("session_token")
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		respond.Respond(w, http.StatusBadRequest, "Logout_Error_NoToken")
		return
	}

	sessionsCol := db.MongoClient.Database(os.Getenv("DB_NAME")).Collection("sessions")
	_, _ = sessionsCol.UpdateOne(
		context.Background(),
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

	respond.Respond(w, http.StatusOK, "Logout_Success")
}
