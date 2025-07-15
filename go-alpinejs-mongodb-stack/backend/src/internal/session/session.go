package session

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"backend/src/internal/db"
	"backend/src/internal/middleware"
	"backend/src/internal/models"
	"backend/src/internal/respond"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func SessionStatus(w http.ResponseWriter, r *http.Request) {
	respond.OK(w, "SessionStatus_Success")
}
func RoleCheckHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Role string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "", http.StatusBadRequest)
		return
	}
	if !middleware.UserHasRole(r.Context(), req.Role) {
		http.Error(w, "", http.StatusUnauthorized)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// ListSessionsHandler handles listing user sessions
//
// @Summary      List user sessions
// @Description  Lists all sessions for the current user
// @Tags         session
// @Accept       json
// @Produce      json
// @Success      200      {object}  map[string]interface{}  "Response with session list"
// @Failure      401      {object}  map[string]string  "Generic_Error_Unauthorized"
// @Failure      405      {object}  map[string]string  "Generic_MethodNotAllowed"
// @Failure      500      {object}  map[string]string  "Generic_Error_Server"
// @Router       /sessions [get]
func ListSessionsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respond.MethodNotAllowed(w, "Generic_MethodNotAllowed")
		return
	}

	user := middleware.GetCurrentUser(r.Context())
	cookie, err := r.Cookie("session_token")
	var currentToken string
	if err == nil && cookie != nil && cookie.Value != "" {
		currentToken = cookie.Value
	}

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
			respond.BadRequest(w, "Generic_Error_InvalidAfterParam")
			return
		}
		filter["issuedAt"] = bson.M{"$gt": t}
	}

	opts := options.Find().
		SetSort(bson.D{{Key: "issuedAt", Value: -1}}).
		SetLimit(limit)

	sessions, err := db.FindManyDecodedIn[models.Session]("sessions", filter, opts)
	if err != nil {
		respond.ServerError(w, "Generic_Error_Server")
		return
	}

	type sessionPublic struct {
		ID        primitive.ObjectID `json:"id"`
		IssuedAt  time.Time          `json:"issuedAt"`
		ExpiresAt time.Time          `json:"expiresAt"`
		Valid     bool               `json:"valid"`
		IsCurrent bool               `json:"isCurrent"`
	}

	out := make([]sessionPublic, len(sessions))
	for i, s := range sessions {
		out[i] = sessionPublic{
			ID:        s.ID,
			IssuedAt:  s.IssuedAt,
			ExpiresAt: s.ExpiresAt,
			Valid:     s.Valid,
			IsCurrent: s.Token == currentToken,
		}
	}

	respond.JSON(w, http.StatusOK, map[string]interface{}{
		"lang_code": "SessionList_Success",
		"records":   out,
	})
}

type revokeRequest struct {
	IDs []string `json:"ids"`
}

// RevokeSessionHandler revokes one or more sessions
//
// @Summary      Revoke session(s)
// @Description  Invalidates one or more user sessions by ID
// @Tags         session
// @Accept       json
// @Produce      json
// @Param        payload  body      revokeRequest  true  "Session IDs to revoke"
// @Success      200      {object}  map[string]string  "SessionRevoke_Success"
// @Failure      400      {object}  map[string]string  "Generic_Error_InvalidID, Generic_Error_MissingIDs, Generic_Error_InvalidJSON"
// @Failure      401      {object}  map[string]string  "Generic_Error_Unauthorized"
// @Failure      405      {object}  map[string]string  "Generic_MethodNotAllowed"
// @Failure      500      {object}  map[string]string  "Generic_Error_Server"
// @Router       /session/revoke [post]
func RevokeSessionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond.MethodNotAllowed(w, "Generic_MethodNotAllowed")
		return
	}

	// Get current user from context using middleware
	user := middleware.GetCurrentUser(r.Context())
	var req revokeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidJSON")
		return
	}

	if len(req.IDs) == 0 {
		respond.BadRequest(w, "Generic_Error_MissingIDs")
		return
	}

	var objectIDs []primitive.ObjectID
	for _, idStr := range req.IDs {
		idStr = strings.TrimSpace(idStr)
		if idStr == "" {
			continue
		}
		oid, err := primitive.ObjectIDFromHex(idStr)
		if err != nil {
			respond.BadRequest(w, "Generic_Error_InvalidID")
			return
		}
		objectIDs = append(objectIDs, oid)
	}
	if len(objectIDs) == 0 {
		respond.BadRequest(w, "Generic_Error_MissingIDs")
		return
	}

	filter := bson.M{
		"_id":    bson.M{"$in": objectIDs},
		"userId": user.ID, // Use user.ID directly
	}
	update := bson.M{"$set": bson.M{"valid": false}}

	// Use UpdateManyIn to update the sessions and invalidate the cache.
	if _, err := db.UpdateManyIn("sessions", filter, update); err != nil {
		respond.ServerError(w, "Generic_Error_Server")
		return
	}

	respond.OK(w, "SessionRevoke_Success")
}
