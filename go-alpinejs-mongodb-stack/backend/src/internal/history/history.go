package history

import (
	"context"
	"net/http"
	"os"
	"strconv"
	"time"

	"backend/src/internal/db"
	"backend/src/internal/models"
	"backend/src/internal/respond"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Query params:
// ?after=2025-07-10T15:00:00Z&limit=20

// LoginHistoryHandler returns user's login attempt history
//
// @Summary      Login history
// @Description  Retrieves recent login attempts for the authenticated user
// @Tags         history
// @Produce      json
// @Param        after  query     string  false  "Only return attempts after this RFC3339 datetime"
// @Param        limit  query     int     false  "Max number of records (1-100)"
// @Success      200    {object}  map[string]interface{}  "lang_code: LoginHistory_Success"
// @Failure      401    {object}  map[string]string        "lang_code: Generic_Error_Unauthorized"
// @Failure      405    {object}  map[string]string        "lang_code: Generic_Error_MethodNotAllowed"
// @Failure      500    {object}  map[string]string        "lang_code: Generic_Error_Server"
// @Router       /history [get]
func LoginHistoryHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respond.MethodNotAllowed(w, "Generic_Error_MethodNotAllowed")
		return
	}

	// Get session_token from cookie
	cookie, err := r.Cookie("session_token")
	if err != nil || cookie.Value == "" {
		respond.Unauthorized(w, "Generic_Error_Unauthorized")
		return
	}
	token := cookie.Value

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Check session validity
	sessionsCol := db.MongoClient.Database(os.Getenv("DB_NAME")).Collection("sessions")

	var session models.Session
	err = sessionsCol.FindOne(ctx, bson.M{
		"token":     token,
		"valid":     true,
		"expiresAt": bson.M{"$gt": time.Now()},
	}).Decode(&session)
	if err != nil {
		respond.Unauthorized(w, "Generic_Error_Unauthorized")
		return
	}

	userID := session.UserID

	afterStr := r.URL.Query().Get("after")
	limitStr := r.URL.Query().Get("limit")

	limit := int64(20)
	if limitStr != "" {
		if l, err := strconv.ParseInt(limitStr, 10, 64); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	filter := bson.M{"userId": userID}

	if afterStr != "" {
		afterTime, err := time.Parse(time.RFC3339, afterStr)
		if err != nil {
			respond.BadRequest(w, "Generic_Error_InvalidAfterParam")
			return
		}
		filter["timestamp"] = bson.M{"$gt": afterTime}
	}

	loginAttemptsCol := db.MongoClient.Database(os.Getenv("DB_NAME")).Collection("logins")

	opts := options.Find().
		SetSort(bson.D{{Key: "timestamp", Value: -1}}). // newest first
		SetLimit(limit)

	cursor, err := loginAttemptsCol.Find(ctx, filter, opts)
	if err != nil {
		respond.ServerError(w, "Generic_Error_Server")
		return
	}
	defer cursor.Close(ctx)

	var rawAttempts []models.LoginAttempt
	var attempts []models.PublicLoginAttempt

	if err := cursor.All(ctx, &rawAttempts); err != nil {
		respond.ServerError(w, "Generic_Error_Server")
		return
	}

	for _, a := range rawAttempts {
		attempts = append(attempts, models.PublicLoginAttempt{
			ID:        a.ID,
			Success:   a.Success,
			IP:        a.IP,
			UserAgent: a.UserAgent,
			Timestamp: a.Timestamp,
		})
	}
	resp := map[string]interface{}{
		"lang_code": "LoginHistory_Success",
		"records":   attempts,
	}

	respond.JSON(w, http.StatusOK, resp)
}
