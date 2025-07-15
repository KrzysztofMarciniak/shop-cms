package middleware

import (
	"backend/src/internal/db"
	"backend/src/internal/models"
	"backend/src/internal/respond"
	"context"
	"go.mongodb.org/mongo-driver/bson"
	"net/http"
)

type ctxKeyUser struct{}

func IsUserLoggedInMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_token")
		if err != nil || cookie.Value == "" {
			respond.UnauthorizedWithText(w)
			return
		}
		token := cookie.Value
		sess, err := db.FindOneDecodedIn[models.Session]("sessions", bson.M{
			"token": token,
			"valid": true,
		})
		if err != nil {
			respond.UnauthorizedWithText(w)
			return
		}
		user, err := db.FindOneDecodedIn[models.User]("users", bson.M{"_id": sess.UserID})
		if err != nil {
			respond.UnauthorizedWithText(w)
			return
		}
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
		if err != nil || cookie.Value == "" {
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKeyUser{}, nil)))
			return
		}
		session, err := db.FindOneDecodedInSession(bson.M{
			"token": cookie.Value,
			"valid": true,
		})
		if err != nil || session == nil {
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKeyUser{}, nil)))
			return
		}

		user, err := db.FindOneDecodedIn[models.User]("users", bson.M{"_id": session.UserID})
		ctx := context.WithValue(r.Context(), ctxKeyUser{}, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
func UserHasPermission(ctx context.Context, perm string) bool {
	user := GetCurrentUser(ctx)
	if user == nil {
		return false
	}
	roles, err := db.FindManyDecodedIn[models.Role]("roles", bson.M{"name": bson.M{"$in": user.Roles}})
	if err != nil {
		return false
	}
	for _, role := range roles {
		for _, p := range role.Permissions {
			if p == perm {
				return true
			}
		}
	}
	return false
}
func UserHasRole(ctx context.Context, roleName string) bool {
	user := GetCurrentUser(ctx)
	if user == nil {
		return false
	}
	for _, r := range user.Roles {
		if r == roleName {
			return true
		}
	}
	return false
}
