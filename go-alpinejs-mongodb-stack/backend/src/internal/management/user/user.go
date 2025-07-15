package user

import (
	"backend/src/internal/db"
	"backend/src/internal/middleware"
	"backend/src/internal/models"
	"backend/src/internal/respond"
	"encoding/json"
	"fmt"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"strings"
	"time"
)

type AdminUpdateUserRequest struct {
	ID        string    `json:"id"`
	FirstName *string   `json:"firstName,omitempty"`
	Surname   *string   `json:"surname,omitempty"`
	Email     *string   `json:"email,omitempty"`
	Roles     *[]string `json:"roles,omitempty"`
}
type UpdateUserRequest struct {
	FirstName *string `json:"firstName,omitempty"`
	Surname   *string `json:"surname,omitempty"`
	Email     *string `json:"email,omitempty"`
}
type PasswordUpdateRequest struct {
	Password    string `json:"password"`
	NewPassword string `json:"newPassword"`
}
type AdminPasswordUpdateRequest struct {
	NewPassword string `json:"newPassword"`
}
type FetchOneUserRequest struct {
	ID string `json:"id"`
}
type FetchGeneralInfoAboutUser struct {
	ID        string  `json:"id"`
	FirstName *string `json:"firstName,omitempty"`
	Surname   *string `json:"surname,omitempty"`
}

// UpdateUserPasswordHandler changes the user's password.
func AdminUpdateUserPasswordHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond.MethodNotAllowedWithText(w)
		return
	}
	user := middleware.GetCurrentUser(r.Context())
	if !middleware.UserHasPermission(r.Context(), "user:password:reset") {
		respond.UnauthorizedWithText(w)
		return
	}
	var req AdminPasswordUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidJSON")
		return
	}
	forceUpdateUserPassword(w, user.ID, req.NewPassword)
}

// UpdateUserPasswordHandler changes the user's password.
func UpdateUserPasswordHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond.MethodNotAllowedWithText(w)
		return
	}
	user := middleware.GetCurrentUser(r.Context())
	var req PasswordUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidJSON")
		return
	}
	changeUserPasswordWithCheck(w, user.ID, req.Password, req.NewPassword)
}
func changeUserPasswordWithCheck(w http.ResponseWriter, userID primitive.ObjectID, current, new string) {
	user, err := db.FindOneDecodedIn[models.User]("users", bson.M{"_id": userID})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(current)); err != nil {
		respond.Unauthorized(w, "UserUpdate_Error_InvalidCurrentPassword")
		return
	}
	forceUpdateUserPassword(w, userID, new)
}

func forceUpdateUserPassword(w http.ResponseWriter, userID primitive.ObjectID, new string) {
	if len(new) < 8 {
		respond.BadRequest(w, "Register_Error_WeakPassword")
		return
	}
	newHash, err := bcrypt.GenerateFromPassword([]byte(new), bcrypt.DefaultCost)
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}
	if err := updateField(
		"users",
		userID,
		"passwordHash",
		"*******",
		"*******",
		userID.Hex(),
	); err != nil {
		respond.ServerErrorWithText(w)
		return
	}
	if _, err := db.UpdateOneIn(
		"users",
		bson.M{"_id": userID},
		bson.M{"$set": bson.M{"passwordHash": string(newHash)}},
	); err != nil {
		respond.ServerErrorWithText(w)
		return
	}
	respond.OK(w, "UserUpdate_Success")
}

// GetCurrentUserHandler returns the current logged-in user's public info.
func GetCurrentUserHandler(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetCurrentUser(r.Context())
	publicUser := struct {
		ID            primitive.ObjectID `json:"id"`
		FirstName     string             `json:"firstName"`
		Surname       string             `json:"surname"`
		Email         string             `json:"email"`
		EmailVerified bool               `json:"emailVerified"`
		CreatedAt     time.Time          `json:"createdAt"`
		Roles         []string           `bson:"roles"` // e.g. ["admin", "verified_email"]
	}{
		ID:            user.ID,
		FirstName:     user.FirstName,
		Surname:       user.Surname,
		Email:         user.Email,
		EmailVerified: user.EmailVerified,
		CreatedAt:     user.CreatedAt,
		Roles:         user.Roles,
	}

	respond.JSON(w, http.StatusOK, publicUser)
}
func FetchUserInfoHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond.MethodNotAllowedWithText(w)
		return
	}

	if !middleware.UserHasPermission(r.Context(), "user:view:basic") {
		respond.UnauthorizedWithText(w)
		return
	}

	var req FetchOneUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidJSON")
		return
	}

	userID, err := primitive.ObjectIDFromHex(req.ID)
	if err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidID")
		return
	}

	user, err := db.FindOneDecodedIn[models.User](
		"users",
		bson.M{"_id": userID},
	)

	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	resp := FetchGeneralInfoAboutUser{
		ID:        user.ID.Hex(),
		FirstName: &user.FirstName,
		Surname:   &user.Surname,
	}

	respond.JSON(w, http.StatusOK, resp)
}

func GetCurrentUserHistoryChangeHandler(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetCurrentUser(r.Context())
	cutoff := time.Now().AddDate(0, 0, -30)
	filter := bson.M{
		"userID":    user.ID,
		"changedAt": bson.M{"$gte": cutoff},
	}
	opts := options.Find().
		SetSort(bson.D{{Key: "changedAt", Value: -1}}).
		SetLimit(100)
	history, err := db.FindManyDecodedIn[models.UserChangeHistory]("user_change_history", filter, opts)
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}
	respond.JSON(w, http.StatusOK, history)
}
func ListUsersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond.MethodNotAllowedWithText(w)
		return
	}

	if !middleware.UserHasPermission(r.Context(), "user:view:basic") {
		respond.UnauthorizedWithText(w)
		return
	}

	type PageRequest struct {
		Page int `json:"page"`
	}

	page := 1
	var req PageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err == nil && req.Page > 0 {
		page = req.Page
	}

	limit := int64(50)
	skip := int64((page - 1) * int(limit))

	filter := bson.M{}
	opts := options.Find().
		SetLimit(limit).
		SetSkip(skip).
		SetSort(bson.D{{Key: "createdAt", Value: -1}})

	users, err := db.FindManyDecodedIn[models.User]("users", filter, opts)
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	type basicUser struct {
		ID        primitive.ObjectID `json:"id"`
		FirstName string             `json:"firstName"`
		Surname   string             `json:"surname"`
	}

	resp := make([]basicUser, len(users))
	for i, u := range users {
		resp[i] = basicUser{
			ID:        u.ID,
			FirstName: u.FirstName,
			Surname:   u.Surname,
		}
	}

	respond.JSON(w, http.StatusOK, resp)
}

func ShowFullProfileUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond.MethodNotAllowedWithText(w)
		return
	}

	if !middleware.UserHasPermission(r.Context(), "user:view:full") {
		respond.UnauthorizedWithText(w)
		return
	}

	type Req struct {
		ID string `json:"id"`
	}
	var req Req
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidJSON")
		return
	}

	userID, err := primitive.ObjectIDFromHex(req.ID)
	if err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidID")
		return
	}

	user, err := db.FindOneDecodedIn[models.User]("users", bson.M{"_id": userID})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	sessions, err := db.FindManyDecodedIn[models.Session](
		"sessions",
		bson.M{"userId": userID},
		options.Find().SetSort(bson.D{{Key: "issuedAt", Value: -1}}),
	)
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	loginAttempts, err := db.FindManyDecodedIn[models.LoginAttempt](
		"logins",
		bson.M{"userId": userID},
		options.Find().SetSort(bson.D{{Key: "timestamp", Value: -1}}).SetLimit(100),
	)
	if err != nil {
		respond.ServerError(w, "Generic_Error_Server")
		return
	}

	type fullUser struct {
		ID            primitive.ObjectID    `json:"id"`
		FirstName     string                `json:"firstName"`
		Surname       string                `json:"surname"`
		Email         string                `json:"email"`
		EmailVerified bool                  `json:"emailVerified"`
		CreatedAt     time.Time             `json:"createdAt"`
		Roles         []string              `json:"roles"`
		Sessions      []models.Session      `json:"sessions,omitempty"`
		LoginAttempts []models.LoginAttempt `json:"loginAttempts,omitempty"`
	}

	resp := fullUser{
		ID:            user.ID,
		FirstName:     user.FirstName,
		Surname:       user.Surname,
		Email:         user.Email,
		EmailVerified: user.EmailVerified,
		CreatedAt:     user.CreatedAt,
		Roles:         user.Roles,
		Sessions:      sessions,
		LoginAttempts: loginAttempts,
	}

	respond.JSON(w, http.StatusOK, resp)
}

func UpdateUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond.MethodNotAllowedWithText(w)
		return
	}
	user := middleware.GetCurrentUser(r.Context())
	if !middleware.UserHasPermission(r.Context(), "user:edit:self") {
		respond.UnauthorizedWithText(w)
		return
	}
	var req UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidJSON")
		return
	}
	updateUserFields(w, user.ID, req)
}

func updateUserFields(w http.ResponseWriter, userID primitive.ObjectID, req UpdateUserRequest) {
	user, err := db.FindOneDecodedIn[models.User]("users", bson.M{"_id": userID})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	if req.FirstName != nil {
		if len(*req.FirstName) < 1 {
			respond.BadRequest(w, "UserUpdate_Error_InvalidFirstName")
			return
		}
		if err := updateField("users", userID, "firstName", user.FirstName, *req.FirstName, "user"); err != nil {
			respond.ServerErrorWithText(w)
			return
		}
	}
	if req.Surname != nil {
		if len(*req.Surname) < 1 {
			respond.BadRequest(w, "UserUpdate_Error_InvalidSurname")
			return
		}
		if err := updateField("users", userID, "surname", user.Surname, *req.Surname, "user"); err != nil {
			respond.ServerErrorWithText(w)
			return
		}
	}
	if req.Email != nil {
		email := strings.ToLower(*req.Email)
		count, err := db.CountInCached("users", bson.M{"email": email, "_id": bson.M{"$ne": userID}})
		if err != nil {
			respond.ServerErrorWithText(w)
			return
		}
		if count > 0 {
			respond.Conflict(w, "Register_Error_EmailTaken")
			return
		}
		if err := updateField("users", userID, "email", user.Email, email, "user"); err != nil {
			respond.ServerErrorWithText(w)
			return
		}
	}
	respond.OK(w, "UserUpdate_Success")
}

func updateField(col string, userID primitive.ObjectID, field string, oldValue, newValue interface{}, changedBy string) error {
	if fmt.Sprintf("%v", oldValue) == fmt.Sprintf("%v", newValue) && field != "passwordHash" {
		return nil
	}

	history := models.UserChangeHistory{
		UserID:    userID,
		Field:     field,
		OldValue:  oldValue,
		NewValue:  newValue,
		ChangedAt: time.Now(),
		ChangedBy: changedBy,
	}
	if _, err := db.InsertOneInto("user_change_history", history, nil); err != nil {
		return err
	}
	_, err := db.UpdateOneIn(col, bson.M{"_id": userID}, bson.M{"$set": bson.M{field: newValue}})
	return err
}

func AdminUpdateUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond.MethodNotAllowedWithText(w)
		return
	}
	if !middleware.UserHasPermission(r.Context(), "user:manage") {
		respond.UnauthorizedWithText(w)
		return
	}

	var req AdminUpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidJSON")
		return
	}

	userID, err := primitive.ObjectIDFromHex(req.ID)
	if err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidID")
		return
	}

	updateUserFields(w, userID, UpdateUserRequest{
		FirstName: req.FirstName,
		Surname:   req.Surname,
		Email:     req.Email,
	})

	if req.Roles != nil {
		user, err := db.FindOneDecodedIn[models.User]("users", bson.M{"_id": userID})
		if err != nil {
			respond.ServerErrorWithText(w)
			return
		}
		admin := middleware.GetCurrentUser(r.Context())
		if err := updateField("users", userID, "roles", user.Roles, *req.Roles, admin.ID.Hex()); err != nil {
			respond.ServerError(w, "Generic_Error_Server")
			return
		}
	}
}
