package register

import (
	"context"
	"encoding/json"
	"net/http"
	"net/mail"
	"os"
	"strings"
	"time"

	"backend/src/internal/db"
	"backend/src/internal/models"
	"backend/src/internal/respond"
	"go.mongodb.org/mongo-driver/bson" 
	"golang.org/x/crypto/bcrypt"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// RegisterRequest represents the incoming registration payload
//
// swagger:model RegisterRequest
type RegisterRequest struct {
	// First name of the user
	// required: true
	FirstName string `json:"firstName"`
	// Surname of the user
	// required: true
	Surname string `json:"surname"`
	// Email address
	// required: true
	Email string `json:"email"`
	// Password (min 8 characters)
	// required: true
	Password string `json:"password"`
}


// RegisterHandler handles user registration
//
// @Summary      Register a new user
// @Description  Registers a user with first name, surname, email, and password
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        payload  body      RegisterRequest  true  "Registration payload"
// @Success      201      {object}  map[string]string  "lang_code: Register_Success"
// @Failure      400      {object}  map[string]string  "lang_code: Register_Error_WeakPassword, etc."
// @Failure      405      {object}  map[string]string  "lang_code: Register_Error_Failed"
// @Failure      409      {object}  map[string]string  "lang_code: Register_Error_EmailTaken"
// @Router       /register [post]
func RegisterHandler(w http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		respond.MethodNotAllowed(w, "Register_Error_Failed")
		return
	}

	var req RegisterRequest
	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidJSON")
		return
	}

	if len(req.FirstName) < 1 || len(req.Surname) < 1 {
		respond.BadRequest(w, "Register_Error_InvalidFirstNameOrSurnameInput")
		return
	}
	if !isValidEmail(req.Email) {
		respond.BadRequest(w, "Generic_Error_InvalidEmail")
		return
	}
	if len(req.Password) < 8 {
		respond.BadRequest(w, "Register_Error_WeakPassword")
		return
	}

	db := db.MongoClient.Database(os.Getenv("DB_NAME"))
	usersCol := db.Collection("users")

	// Check for duplicate email
	count, err := usersCol.CountDocuments(context.Background(), bson.M{
		"email": strings.ToLower(req.Email),
	})
	if err != nil {
		respond.ServerError(w, "Generic_Error_Server")
		return
	}
	if count > 0 {
		respond.Conflict(w, "Register_Error_EmailTaken")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		respond.ServerError(w, "Generic_Error_Server")
		return
	}

	user := models.User{
		ID:            primitive.NewObjectID(),
		FirstName:     req.FirstName,
		Surname:       req.Surname,
		Email:         strings.ToLower(req.Email),
		PasswordHash:  string(hash),
		EmailVerified: false,
		CreatedAt:     time.Now(),
	}

	if _, err := usersCol.InsertOne(context.Background(), user); err != nil {
		respond.ServerError(w, "Generic_Error_Server")
		return
	}

	respond.Created(w, "Register_Success")
}

func isValidEmail(e string) bool {
	_, err := mail.ParseAddress(e)
	return err == nil
}
