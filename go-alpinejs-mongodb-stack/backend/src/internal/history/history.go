package history

import (
	"net/http"
	"strconv"
	"time"

	"backend/src/internal/db"
	"backend/src/internal/middleware"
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
		respond.MethodNotAllowedWithText(w)
		return
	}

	user := middleware.GetCurrentUser(r.Context())
	if user == nil {
		respond.UnauthorizedWithText(w)
		return
	}

	// parse pagination
	afterStr := r.URL.Query().Get("after")
	limit := int64(20)
	if s := r.URL.Query().Get("limit"); s != "" {
		if l, err := strconv.ParseInt(s, 10, 64); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	filter := bson.M{"userId": user.ID}
	if afterStr != "" {
		t, err := time.Parse(time.RFC3339, afterStr)
		if err != nil {
			respond.InvalidAfterParam(w)
			return
		}
		filter["timestamp"] = bson.M{"$gt": t}
	}

	opts := options.Find().
		SetSort(bson.D{{Key: "timestamp", Value: -1}}).
		SetLimit(limit)

	// Use FindManyDecodedIn to get the LoginAttempts
	attempts, err := db.FindManyDecodedIn[models.LoginAttempt]("logins", filter, opts)
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	records := make([]models.PublicLoginAttempt, len(attempts))
	for i, a := range attempts {
		records[i] = models.PublicLoginAttempt{
			ID:        a.ID,
			Success:   a.Success,
			IP:        a.IP,
			UserAgent: a.UserAgent,
			Timestamp: a.Timestamp,
		}
	}

	respond.JSON(w, http.StatusOK, map[string]interface{}{
		"lang_code": "LoginHistory_Success",
		"records":   records,
	})
}
