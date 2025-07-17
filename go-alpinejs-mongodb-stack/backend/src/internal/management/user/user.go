package user

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"backend/src/internal/db"
	"backend/src/internal/middleware"
	"backend/src/internal/models"
	"backend/src/internal/respond"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

// Models (unchanged from original, assumed to be in models package)
type User = models.User

// UserChangeHistoryResponse extends UserChangeHistory with ChangedByName for the response
type UserChangeHistoryResponse struct {
	UserID        primitive.ObjectID `json:"userID"`
	Field         string             `json:"field"`
	OldValue      string             `json:"oldValue"`
	NewValue      string             `json:"newValue"`
	ChangedAt     time.Time          `json:"changedAt"`
	ChangedBy     primitive.ObjectID `json:"changedBy"`
	ChangedByName string             `json:"changedByName"`
}

// UserForName holds user details for mapping changedBy to names
type UserForName struct {
	ID        primitive.ObjectID `bson:"_id"`
	FirstName string             `bson:"firstName"`
	Surname   string             `bson:"surname"`
}

// Request structs
type UpdateUserRequest struct {
	FirstName *string `json:"firstName,omitempty"`
	Surname   *string `json:"surname,omitempty"`
	Email     *string `json:"email,omitempty"`
}

type AdminUpdateUserProfileRequest struct {
	FirstName *string `json:"firstName,omitempty"`
	Surname   *string `json:"surname,omitempty"`
	Email     *string `json:"email,omitempty"`
}

type AdminUpdateUserRolesRequest struct {
	Roles []string `json:"roles"`
}

type PasswordUpdateRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

type AdminPasswordResetRequest struct {
	NewPassword string `json:"newPassword"`
}

// Response structs
type PublicUserResponse struct {
	ID            primitive.ObjectID `json:"id"`
	FirstName     string             `json:"firstName"`
	Surname       string             `json:"surname"`
	Email         string             `json:"email"`
	EmailVerified bool               `json:"emailVerified"`
	CreatedAt     time.Time          `json:"createdAt"`
	Roles         []string           `json:"roles"`
}

type BasicUserResponse struct {
	ID        primitive.ObjectID `json:"id"`
	FirstName string             `json:"firstName"`
	Surname   string             `json:"surname"`
}

type FullUserResponse struct {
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

// Helper functions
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

func validateAndHashPassword(password string) (string, error) {
	if len(password) < 8 {
		return "", fmt.Errorf("password too short")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func updateUserFields(w http.ResponseWriter, userID primitive.ObjectID, req UpdateUserRequest, changedBy string) {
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
		if err := updateField("users", userID, "firstName", user.FirstName, *req.FirstName, changedBy); err != nil {
			respond.ServerErrorWithText(w)
			return
		}
	}
	if req.Surname != nil {
		if len(*req.Surname) < 1 {
			respond.BadRequest(w, "UserUpdate_Error_InvalidSurname")
			return
		}
		if err := updateField("users", userID, "surname", user.Surname, *req.Surname, changedBy); err != nil {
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
		if err := updateField("users", userID, "email", user.Email, email, changedBy); err != nil {
			respond.ServerErrorWithText(w)
			return
		}
	}
	respond.OK(w, "UserUpdate_Success")
}

// Handlers
// GetCurrentUserHandler returns the current logged-in user's public info.
//
// @Summary      Get current user
// @Description  Fetches public information about the authenticated user
// @Tags         user
// @Produce      json
// @Success      200  {object}  PublicUserResponse  "User info"
// @Failure      401  {object}  map[string]string  "lang_code: Generic_Unauthorized"
// @Router       /users/me [get]
func GetCurrentUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respond.MethodNotAllowedWithText(w)
		return
	}
	user := middleware.GetCurrentUser(r.Context())
	resp := PublicUserResponse{
		ID:            user.ID,
		FirstName:     user.FirstName,
		Surname:       user.Surname,
		Email:         user.Email,
		EmailVerified: user.EmailVerified,
		CreatedAt:     user.CreatedAt,
		Roles:         user.Roles,
	}
	respond.JSON(w, http.StatusOK, resp)
}

// UpdateCurrentUserHandler updates the current user's profile.
//
// @Summary      Update current user
// @Description  Updates the authenticated user's profile fields (firstName, surname, email)
// @Tags         user
// @Accept       json
// @Produce      json
// @Param        payload  body      UpdateUserRequest  true  "Update user payload"
// @Success      200      {object}  map[string]string  "lang_code: UserUpdate_Success"
// @Failure      400      {object}  map[string]string  "lang_code: Generic_Error_InvalidJSON"
// @Failure      401      {object}  map[string]string  "lang_code: Generic_Unauthorized"
// @Failure      409      {object}  map[string]string  "lang_code: Register_Error_EmailTaken"
// @Failure      500      {object}  map[string]string  "lang_code: Generic_Error_Server"
// @Router       /users/me [patch]
func UpdateCurrentUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		respond.MethodNotAllowedWithText(w)
		return
	}
	if !middleware.UserHasPermission(r.Context(), "user:edit:self") {
		respond.UnauthorizedWithText(w)
		return
	}

	defer r.Body.Close()
	var req UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidJSON")
		return
	}

	user := middleware.GetCurrentUser(r.Context())
	updateUserFields(w, user.ID, req, user.ID.Hex())
}

// UpdateUserPasswordHandler changes the current user's password.
//
// @Summary      Update user password
// @Description  Changes the authenticated user's password after verifying the current password
// @Tags         user
// @Accept       json
// @Produce      json
// @Param        payload  body      PasswordUpdateRequest  true  "Password update payload"
// @Success      200      {object}  map[string]string  "lang_code: UserUpdate_Success"
// @Failure      400      {object}  map[string]string  "lang_code: Generic_Error_InvalidJSON"
// @Failure      401      {object}  map[string]string  "lang_code: UserUpdate_Error_InvalidCurrentPassword"
// @Failure      500      {object}  map[string]string  "lang_code: Generic_Error_Server"
// @Router       /users/me/password [post]
func UpdateUserPasswordHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond.MethodNotAllowedWithText(w)
		return
	}

	defer r.Body.Close()
	var req PasswordUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidJSON")
		return
	}

	user := middleware.GetCurrentUser(r.Context())
	userData, err := db.FindOneDecodedIn[models.User]("users", bson.M{"_id": user.ID})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(userData.PasswordHash), []byte(req.CurrentPassword)); err != nil {
		respond.Unauthorized(w, "UserUpdate_Error_InvalidCurrentPassword")
		return
	}

	newHash, err := validateAndHashPassword(req.NewPassword)
	if err != nil {
		respond.BadRequest(w, "Register_Error_WeakPassword")
		return
	}
	history := models.UserChangeHistory{
		UserID:    user.ID,
		Field:     "passwordHash",
		OldValue:  "*******",
		NewValue:  "*******",
		ChangedAt: time.Now(),
		ChangedBy: user.ID.Hex(),
	}
	if _, err := db.InsertOneInto("user_change_history", history, nil); err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	if _, err := db.UpdateOneIn("users", bson.M{"_id": user.ID}, bson.M{"$set": bson.M{"passwordHash": newHash}}); err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.OK(w, "UserUpdate_Success")
}

// GetCurrentUserHistoryHandler fetches the current user's change history.
//
// @Summary      Get user change history
// @Description  Fetches the last 30 days of change history for the authenticated user
// @Tags         user
// @Produce      json
// @Success      200  {array}   models.UserChangeHistory  "Change history"
// @Failure      401  {object}  map[string]string  "lang_code: Generic_Unauthorized"
// @Failure      500  {object}  map[string]string  "lang_code: Generic_Error_Server"
// @Router       /users/me/history [get]
func GetCurrentUserHistoryHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respond.MethodNotAllowedWithText(w)
		return
	}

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

	if len(history) == 0 {
		respond.JSON(w, http.StatusOK, []models.UserChangeHistory{})
		return
	}

	respond.JSON(w, http.StatusOK, history)
}

// ListUsersHandler lists all users with pagination.
//
// @Summary      List users
// @Description  Fetches a paginated list of users with basic info
// @Tags         user
// @Produce      json
// @Param        page  query  int  false  "Page number (default: 1)"
// @Success      200   {array}  BasicUserResponse  "List of users"
// @Failure      401   {object}  map[string]string  "lang_code: Generic_Unauthorized"
// @Failure      500   {object}  map[string]string  "lang_code: Generic_Error_Server"
// @Router       /users [get]
func ListUsersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respond.MethodNotAllowedWithText(w)
		return
	}
	if !middleware.UserHasPermission(r.Context(), "user:view:basic") {
		respond.UnauthorizedWithText(w)
		return
	}

	page := 1
	if p := r.URL.Query().Get("page"); p != "" {
		if n, err := fmt.Sscanf(p, "%d", &page); err != nil || n != 1 || page < 1 {
			page = 1
		}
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

	resp := make([]BasicUserResponse, len(users))
	for i, u := range users {
		resp[i] = BasicUserResponse{
			ID:        u.ID,
			FirstName: u.FirstName,
			Surname:   u.Surname,
		}
	}
	respond.JSON(w, http.StatusOK, resp)
}

// GetUserHandler fetches basic info for a specific user.
//
// @Summary      Get user
// @Description  Fetches basic information for a specific user by ID
// @Tags         user
// @Produce      json
// @Param        id   path  string  true  "User ID"
// @Success      200  {object}  BasicUserResponse  "User info"
// @Failure      400  {object}  map[string]string  "lang_code: Generic_Error_InvalidID"
// @Failure      401  {object}  map[string]string  "lang_code: Generic_Unauthorized"
// @Failure      500  {object}  map[string]string  "lang_code: Generic_Error_Server"
// @Router       /users/{id} [get]
func GetUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respond.MethodNotAllowedWithText(w)
		return
	}
	if !middleware.UserHasPermission(r.Context(), "user:view:basic") {
		respond.UnauthorizedWithText(w)
		return
	}

	userID, err := primitive.ObjectIDFromHex(r.URL.Path[len("/users/"):])
	if err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidID")
		return
	}

	user, err := db.FindOneDecodedIn[models.User]("users", bson.M{"_id": userID})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	resp := BasicUserResponse{
		ID:        user.ID,
		FirstName: user.FirstName,
		Surname:   user.Surname,
	}
	respond.JSON(w, http.StatusOK, resp)
}

// GetUserFullProfileHandler fetches full profile for a specific user.
//
// @Summary      Get user full profile
// @Description  Fetches detailed user information including sessions and login attempts
// @Tags         user
// @Produce      json
// @Param        id   path  string  true  "User ID"
// @Success      200  {object}  FullUserResponse  "Full user profile"
// @Failure      400  {object}  map[string]string  "lang_code: Generic_Error_InvalidID"
// @Failure      401  {object}  map[string]string  "lang_code: Generic_Unauthorized"
// @Failure      500  {object}  map[string]string  "lang_code: Generic_Error_Server"
// @Router       /users/{id}/full [get]
func GetUserFullProfileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respond.MethodNotAllowedWithText(w)
		return
	}
	if !middleware.UserHasPermission(r.Context(), "user:view:full") {
		respond.UnauthorizedWithText(w)
		return
	}

	userID, err := primitive.ObjectIDFromHex(r.URL.Path[len("/users/") : len(r.URL.Path)-len("/full")])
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
		respond.ServerErrorWithText(w)
		return
	}

	resp := FullUserResponse{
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

// AdminUpdateUserProfileHandler updates a user's profile (admin only).
//
// @Summary      Admin update user profile
// @Description  Updates a user's profile fields (firstName, surname, email)
// @Tags         user
// @Accept       json
// @Produce      json
// @Param        id       path  string                     true  "User ID"
// @Param        payload  body  AdminUpdateUserProfileRequest  true  "Update user payload"
// @Success      200      {object}  map[string]string  "lang_code: UserUpdate_Success"
// @Failure      400      {object}  map[string]string  "lang_code: Generic_Error_InvalidJSON"
// @Failure      401      {object}  map[string]string  "lang_code: Generic_Unauthorized"
// @Failure      409      {object}  map[string]string  "lang_code: Register_Error_EmailTaken"
// @Failure      500      {object}  map[string]string  "lang_code: Generic_Error_Server"
// @Router       /users/{id} [patch]
func AdminUpdateUserProfileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		respond.MethodNotAllowedWithText(w)
		return
	}
	if !middleware.UserHasPermission(r.Context(), "user:manage") {
		respond.UnauthorizedWithText(w)
		return
	}

	defer r.Body.Close()
	var req AdminUpdateUserProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidJSON")
		return
	}

	userID, err := primitive.ObjectIDFromHex(r.URL.Path[len("/users/"):])
	if err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidID")
		return
	}

	admin := middleware.GetCurrentUser(r.Context())
	updateUserFields(w, userID, UpdateUserRequest{
		FirstName: req.FirstName,
		Surname:   req.Surname,
		Email:     req.Email,
	}, admin.ID.Hex())
}

// AdminUpdateUserRolesHandler updates a user's roles (admin only).
//
// @Summary      Admin update user roles
// @Description  Updates a user's roles
// @Tags         user
// @Accept       json
// @Produce      json
// @Param        id       path  string                     true  "User ID"
// @Param        payload  body  AdminUpdateUserRolesRequest  true  "Update roles payload"
// @Success      200      {object}  map[string]string  "lang_code: UserUpdate_Success"
// @Failure      400      {object}  map[string]string  "lang_code: Generic_Error_InvalidJSON"
// @Failure      401      {object}  map[string]string  "lang_code: Generic_Unauthorized"
// @Failure      500      {object}  map[string]string  "lang_code: Generic_Error_Server"
// @Router       /users/{id}/roles [patch]
func AdminUpdateUserRolesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		respond.MethodNotAllowedWithText(w)
		return
	}
	if !middleware.UserHasPermission(r.Context(), "user:manage") {
		respond.UnauthorizedWithText(w)
		return
	}

	defer r.Body.Close()
	var req AdminUpdateUserRolesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidJSON")
		return
	}

	userID, err := primitive.ObjectIDFromHex(r.URL.Path[len("/users/") : len(r.URL.Path)-len("/roles")])
	if err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidID")
		return
	}

	user, err := db.FindOneDecodedIn[models.User]("users", bson.M{"_id": userID})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	admin := middleware.GetCurrentUser(r.Context())
	if err := updateField("users", userID, "roles", user.Roles, req.Roles, admin.ID.Hex()); err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.OK(w, "UserUpdate_Success")
}

// AdminResetUserPasswordHandler resets a user's password (admin only).
//
// @Summary      Admin reset user password
// @Description  Resets a user's password without requiring the current password
// @Tags         user
// @Accept       json
// @Produce      json
// @Param        id       path  string                   true  "User ID"
// @Param        payload  body  AdminPasswordResetRequest  true  "Password reset payload"
// @Success      200      {object}  map[string]string  "lang_code: UserUpdate_Success"
// @Failure      400      {object}  map[string]string  "lang_code: Generic_Error_InvalidJSON"
// @Failure      401      {object}  map[string]string  "lang_code: Generic_Unauthorized"
// @Failure      500      {object}  map[string]string  "lang_code: Generic_Error_Server"
// @Router       /users/{id}/password/reset [post]
func AdminResetUserPasswordHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond.MethodNotAllowedWithText(w)
		return
	}
	if !middleware.UserHasPermission(r.Context(), "user:password:reset") {
		respond.UnauthorizedWithText(w)
		return
	}

	defer r.Body.Close()
	var req AdminPasswordResetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidJSON")
		return
	}

	userID, err := primitive.ObjectIDFromHex(r.URL.Path[len("/users/") : len(r.URL.Path)-len("/password/reset")])
	if err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidID")
		return
	}

	newHash, err := validateAndHashPassword(req.NewPassword)
	if err != nil {
		respond.BadRequest(w, "Register_Error_WeakPassword")
		return
	}

	admin := middleware.GetCurrentUser(r.Context())
	history := models.UserChangeHistory{
		UserID:    userID,
		Field:     "passwordHash",
		OldValue:  "*******",
		NewValue:  "*******",
		ChangedAt: time.Now(),
		ChangedBy: admin.ID.Hex(),
	}
	if _, err := db.InsertOneInto("user_change_history", history, nil); err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	if _, err := db.UpdateOneIn("users", bson.M{"_id": userID}, bson.M{"$set": bson.M{"passwordHash": newHash}}); err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.OK(w, "UserUpdate_Success")
}
