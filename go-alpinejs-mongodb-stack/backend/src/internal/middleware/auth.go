package middleware

import (
	"context"
	"net/http"
	"time"

	"backend/src/internal/db"
	"backend/src/internal/models"
	"backend/src/internal/respond"
	"go.mongodb.org/mongo-driver/bson"
)

type ctxKeyUser struct{}

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Get session token
		cookie, err := r.Cookie("session_token")
		if err != nil || cookie.Value == "" {
			respond.UnauthorizedWithText(w)
			return
		}
		token := cookie.Value

		// 2. Validate session (uncached)
		sess, err := db.FindOneDecodedIn[models.Session]("sessions", bson.M{
			"token":     token,
			"valid":     true,
			"expiresAt": bson.M{"$gt": time.Now()},
		})
		if err != nil {
			respond.UnauthorizedWithText(w)
			return
		}

		// 3. Load & cache user
		user, err := db.FindOneDecodedIn[models.User]("users", bson.M{"_id": sess.UserID})
		if err != nil {
			respond.UnauthorizedWithText(w)
			return
		}

		// 4. Attach to context
		ctx := context.WithValue(r.Context(), ctxKeyUser{}, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetCurrentUser(ctx context.Context) *models.User {
	u := ctx.Value(ctxKeyUser{})
	if user, ok := u.(*models.User); ok {
		return user
	}
	return nil
}
func UserContext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_token")
		if err == nil && cookie.Value != "" {
			token := cookie.Value
			sess, err := db.FindOneDecodedIn[models.Session]("sessions", bson.M{
				"token":     token,
				"valid":     true,
				"expiresAt": bson.M{"$gt": time.Now()},
			})
			if err == nil {
				user, err := db.FindOneDecodedIn[models.User]("users", bson.M{"_id": sess.UserID})
				if err == nil {
					ctx := context.WithValue(r.Context(), ctxKeyUser{}, user)
					r = r.WithContext(ctx)
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}
