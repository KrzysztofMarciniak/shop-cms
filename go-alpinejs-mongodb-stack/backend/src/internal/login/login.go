package login

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"backend/src/internal/db"
	"backend/src/internal/models"
	"backend/src/internal/respond"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

type LoginRequest struct {
	Email      string `json:"email"`
	Password   string `json:"password"`
	RememberMe bool   `json:"rememberme"`
}

func generateToken(n int) (string, error) {
	b := make([]byte, n)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
func calculateMaxAge(rememberMe bool) int {
	if rememberMe {
		return Year
	}
	return OneDay
}

const (
	OneDay = 24
	Year   = 365 * 24
)

// LoginHandler handles user login
//
// @Summary      Login user
// @Description  Authenticates user and creates a secure session cookie
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        payload  body      LoginRequest  true  "Login payload"
// @Success      200      {object}  map[string]string  "lang_code: Login_Success"
// @Failure      400      {object}  map[string]string  "lang_code: Login_Error_Failed"
// @Failure      401      {object}  map[string]string  "lang_code: Login_Error_Failed"
// @Failure      405      {object}  map[string]string  "lang_code: Generic_MethodNotAllowed"
// @Failure      500      {object}  map[string]string  "lang_code: Generic_Error_Server"
// @Router       /login [post]
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond.MethodNotAllowed(w, "Generic_MethodNotAllowed")
		return
	}

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidJSON")
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	password := req.Password
	rememberMe := req.RememberMe

	attempt := models.LoginAttempt{
		Email:     email,
		IP:        r.RemoteAddr,
		UserAgent: r.UserAgent(),
		Timestamp: time.Now(),
	}

	if email == "" || password == "" {
		attempt.Success = false
		db.InsertOneInto("logins", attempt, bson.M{"email": email}) // Added cache invalidation for logins
		respond.BadRequest(w, "Login_Error_Failed")
		return
	}

	dbUser, err := db.FindOneDecodedIn[models.User]("users", bson.M{"email": email})
	if err != nil {
		attempt.Success = false
		db.InsertOneInto("logins", attempt, bson.M{"email": email})
		respond.ServerError(w, "Generic_Error_Server") // Or a more specific error if appropriate
		return
	}
	attempt.UserID = dbUser.ID

	if bcrypt.CompareHashAndPassword([]byte(dbUser.PasswordHash), []byte(password)) != nil {
		attempt.Success = false
		db.InsertOneInto("logins", attempt, bson.M{"email": email}) // Added cache invalidation for logins
		respond.Unauthorized(w, "Login_Error_Failed")
		return
	}

	attempt.Success = true
	db.InsertOneInto("logins", attempt, bson.M{"email": email}) // Added cache invalidation for logins

	token, err := generateToken(32)
	if err != nil {
		respond.ServerError(w, "Generic_Error_Server")
		return
	}
	timeRememberMe := calculateMaxAge(rememberMe)
	session := models.Session{
		ID:        primitive.NewObjectID(),
		UserID:    dbUser.ID,
		Token:     token,
		IssuedAt:  time.Now(),
		ExpiresAt: time.Now().Add(time.Duration(timeRememberMe) * time.Hour),
		Valid:     true,
	}

	if _, err := db.InsertOneInto("sessions", session, bson.M{"userID": dbUser.ID}); err != nil {
		respond.ServerError(w, "Generic_Error_Server")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    token,
		Path:     "/",
		MaxAge:   timeRememberMe * 60 * 60,
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})

	respond.OK(w, "Login_Success")
}
