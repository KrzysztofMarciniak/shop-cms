package login

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"

	"backend/src/internal/db"
	"backend/src/internal/respond"

	"golang.org/x/crypto/bcrypt"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Session struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	UserID    primitive.ObjectID `bson:"userId"`
	Token     string             `bson:"token"`
	IssuedAt  time.Time          `bson:"issuedAt"`
	ExpiresAt time.Time          `bson:"expiresAt"`
	Valid     bool               `bson:"valid"`
}

type LoginAttempt struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	UserID    primitive.ObjectID `bson:"userId,omitempty"`
	Email     string             `bson:"email"`
	Success   bool               `bson:"success"`
	IP        string             `bson:"ip,omitempty"`
	UserAgent string             `bson:"userAgent,omitempty"`
	Timestamp time.Time          `bson:"timestamp"`
}

func generateToken(n int) (string, error) {
	b := make([]byte, n)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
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
func LoginHandler(w http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		respond.Respond(w, http.StatusMethodNotAllowed, "Generic_MethodNotAllowed")
		return
	}

	var requestData LoginRequest
	if err := json.NewDecoder(request.Body).Decode(&requestData); err != nil {
		respond.Respond(w, http.StatusBadRequest, "Generic_Error_InvalidJSON")
		return
	}

	email := strings.ToLower(strings.TrimSpace(requestData.Email))
	password := requestData.Password

	dbConn := db.MongoClient.Database(os.Getenv("DB_NAME"))
	usersCol := dbConn.Collection("users")
	loginsCol := dbConn.Collection("logins")

	attempt := LoginAttempt{
		Email:     email,
		IP:        request.RemoteAddr,
		UserAgent: request.UserAgent(),
		Timestamp: time.Now(),
	}

	if email == "" || password == "" {
		attempt.Success = false
		loginsCol.InsertOne(context.Background(), attempt)
		respond.Respond(w, http.StatusBadRequest, "Login_Error_Failed")
		return
	}

	var dbUser struct {
		ID       primitive.ObjectID `bson:"_id"`
		Password string             `bson:"passwordHash"`
	}

	err := usersCol.FindOne(context.Background(), bson.M{"email": email}).Decode(&dbUser)
	if err != nil {
		attempt.Success = false
		loginsCol.InsertOne(context.Background(), attempt)
		respond.Respond(w, http.StatusUnauthorized, "Login_Error_Failed")
		return
	}

	attempt.UserID = dbUser.ID

	if bcrypt.CompareHashAndPassword([]byte(dbUser.Password), []byte(password)) != nil {
		attempt.Success = false
		loginsCol.InsertOne(context.Background(), attempt)
		respond.Respond(w, http.StatusUnauthorized, "Login_Error_Failed")
		return
	}

	attempt.Success = true
	loginsCol.InsertOne(context.Background(), attempt)

	token, err := generateToken(32) // 256 bits secure token
	if err != nil {
		respond.Respond(w, http.StatusInternalServerError, "Generic_Error_Server")
		return
	}

	session := Session{
		ID:        primitive.NewObjectID(),
		UserID:    dbUser.ID,
		Token:     token,
		IssuedAt:  time.Now(),
		ExpiresAt: time.Now().Add(365 * 24 * time.Hour),
		Valid:     true,
	}

	sessionsCol := dbConn.Collection("sessions")
	if _, err := sessionsCol.InsertOne(context.Background(), session); err != nil {
		respond.Respond(w, http.StatusInternalServerError, "Generic_Error_Server")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    token,
		Path:     "/",
		MaxAge:   365 * 24 * 60 * 60,
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})

	respond.Respond(w, http.StatusOK, "Login_Success")
}
