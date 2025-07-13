package m_user_history

import (
	"backend/src/internal/db"
	"backend/src/internal/middleware"
	"backend/src/internal/models"
	"backend/src/internal/respond"
	"encoding/json"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"strings"
	"time"
)

// UpdateUserRequest represents the incoming update user payload.
type UpdateUserRequest struct {
	FirstName   *string `json:"firstName,omitempty"`
	Surname     *string `json:"surname,omitempty"`
	Email       *string `json:"email,omitempty"`
	Password    *string `json:"password,omitempty"` // Current password
	NewPassword *string `json:"newPassword,omitempty"`
}

// UserUpdateError represents a user update error.
type UserUpdateError struct {
	LangCode string `json:"lang_code"`
}

// updateUserField performs the actual update and creates a history record.
func updateUserField(userID primitive.ObjectID, field string, oldValue interface{}, newValue interface{}, changedBy string) error {
	changeHistory := models.UserChangeHistory{
		UserID:    userID,
		Field:     field,
		OldValue:  oldValue,
		NewValue:  newValue,
		ChangedAt: time.Now(),
		ChangedBy: changedBy,
	}

	if _, err := db.InsertOneInto("user_change_history", changeHistory, nil); err != nil { // No cache invalidation needed here, usually.
		return err
	}
	return nil
}

// UpdateUserHandler handles user updates.
func UpdateUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond.MethodNotAllowed(w, "Generic_Error_MethodNotAllowed")
		return
	}

	// Authenticate the user using middleware
	user := middleware.GetCurrentUser(r.Context())
	if user == nil {
		respond.Unauthorized(w, "Generic_Error_Unauthorized")
		return
	}

	var req UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidJSON")
		return
	}

	userID := user.ID

	var updates bson.M = make(bson.M)

	// Fetch the user document
	user, err := db.FindOneDecodedIn[models.User]("users", bson.M{"_id": userID})
	if err != nil {
		respond.ServerError(w, "Generic_Error_Server") // Consider a more specific error, e.g., "User_Error_NotFound"
		return
	}

	// Update First Name
	if req.FirstName != nil {
		if len(*req.FirstName) < 1 {
			respond.BadRequest(w, "Update_Error_InvalidFirstName")
			return
		}
		oldValue := user.FirstName
		updates["firstName"] = *req.FirstName
		if err := updateUserField(userID, "firstName", oldValue, *req.FirstName, "user"); err != nil {
			respond.ServerError(w, "Generic_Error_Server")
			return
		}
	}

	// Update Surname
	if req.Surname != nil {
		if len(*req.Surname) < 1 {
			respond.BadRequest(w, "Update_Error_InvalidSurname")
			return
		}
		oldValue := user.Surname
		updates["surname"] = *req.Surname
		if err := updateUserField(userID, "surname", oldValue, *req.Surname, "user"); err != nil {
			respond.ServerError(w, "Generic_Error_Server")
			return
		}
	}

	// Update Email
	if req.Email != nil {
		email := strings.ToLower(*req.Email)
		count, err := db.CountInCached("users", bson.M{"email": email, "_id": bson.M{"$ne": userID}}) // Use CountInCached.
		if err != nil {
			respond.ServerError(w, "Generic_Error_Server")
			return
		}
		if count > 0 {
			respond.Conflict(w, "Register_Error_EmailTaken")
			return
		}
		oldValue := user.Email
		updates["email"] = email
		if err := updateUserField(userID, "email", oldValue, email, "user"); err != nil {
			respond.ServerError(w, "Generic_Error_Server")
			return
		}
	}

	// Update Password
	if req.Password != nil && req.NewPassword != nil {
		if len(*req.NewPassword) < 8 {
			respond.BadRequest(w, "Register_Error_WeakPassword")
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(*req.Password)); err != nil {
			respond.Unauthorized(w, "Update_Error_InvalidCurrentPassword")
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(*req.NewPassword), bcrypt.DefaultCost)
		if err != nil {
			respond.ServerError(w, "Generic_Error_Server")
			return
		}

		oldValue := "*******" // Masking the password
		newValue := "*******"
		updates["passwordHash"] = string(hash)
		if err := updateUserField(userID, "passwordHash", oldValue, newValue, "user"); err != nil {
			respond.ServerError(w, "Generic_Error_Server")
			return
		}
	}
	respond.OK(w, "Update_Success")
}
