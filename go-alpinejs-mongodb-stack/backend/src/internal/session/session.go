package session

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"backend/src/internal/db"
	"backend/src/internal/models"
	"backend/src/internal/respond"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// SessionStatus returns 200 if session_token exists and is non-empty
func SessionStatus(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_token")
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		respond.Unauthorized(w, "Generic_Error_Unauthorized")
		return
	}
	respond.OK(w, "SessionStatus_Success")
}

// ListSessionsHandler returns current user’s sessions with pagination support
func ListSessionsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respond.MethodNotAllowed(w, "Generic_MethodNotAllowed")
		return
	}
	cookie, err := r.Cookie("session_token")
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		respond.Unauthorized(w, "Generic_Error_Unauthorized")
		return
	}

	var session models.Session
	err = db.FindOneIn("sessions", bson.M{
		"token":     cookie.Value,
		"valid":     true,
		"expiresAt": bson.M{"$gt": time.Now()},
	}).Decode(&session)

	if err != nil {
		respond.Unauthorized(w, "Generic_Error_Unauthorized")
		return
	}

	userID := session.UserID
	afterStr := r.URL.Query().Get("after")
	limit := int64(20)
	if s := r.URL.Query().Get("limit"); s != "" {
		if l, err := strconv.ParseInt(s, 10, 64); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	filter := bson.M{"userId": userID}
	if afterStr != "" {
		if t, err := time.Parse(time.RFC3339, afterStr); err == nil {
			filter["issuedAt"] = bson.M{"$gt": t}
		} else {
			respond.BadRequest(w, "Generic_Error_InvalidAfterParam")
			return
		}
	}

	opts := options.Find().SetSort(bson.D{{Key: "issuedAt", Value: -1}}).SetLimit(limit)
	cur, err := db.FindManyIn("sessions", filter, opts)
	if err != nil {
		respond.ServerError(w, "Generic_Error_Server")
		return
	}
	defer cur.Close(context.Background())

	var all []models.Session
	if err := cur.All(context.Background(), &all); err != nil {
		respond.ServerError(w, "Generic_Error_Server")
		return
	}

	type sessionPublic struct {
		ID        primitive.ObjectID `json:"id"`
		IssuedAt  time.Time          `json:"issuedAt"`
		ExpiresAt time.Time          `json:"expiresAt"`
		Valid     bool               `json:"valid"`
		IsCurrent     bool               `json:"isCurrent"`
	}

	currentToken := cookie.Value

	out := make([]sessionPublic, len(all))
	for i, s := range all {
		out[i] = sessionPublic{
			ID: s.ID, IssuedAt: s.IssuedAt, ExpiresAt: s.ExpiresAt,
			Valid:     s.Valid,
			IsCurrent: s.Token == currentToken,
		}
	}

	respond.JSON(w, http.StatusOK, map[string]interface{}{
		"lang_code": "SessionList_Success",
		"records":   out,
	})
}

// revokeRequest holds IDs for revoking sessions
type revokeRequest struct {
	IDs []string `json:"ids"`
}

// RevokeSessionHandler revokes one or more sessions by their IDs
func RevokeSessionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond.MethodNotAllowed(w, "Generic_MethodNotAllowed")
		return
	}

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
	cookie, err := r.Cookie("session_token")
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		respond.Unauthorized(w, "Generic_Error_Unauthorized")
		return
	}

	var session models.Session
	err = db.FindOneIn("sessions", bson.M{
		"token":     cookie.Value,
		"valid":     true,
		"expiresAt": bson.M{"$gt": time.Now()},
	}).Decode(&session)

	if err != nil {
		respond.Unauthorized(w, "Generic_Error_Unauthorized")
		return
	}

	userID := session.UserID

	filter := bson.M{
		"_id":    bson.M{"$in": objectIDs},
		"userId": userID,
	}
	update := bson.M{"$set": bson.M{"valid": false}}

	if _, err := db.UpdateManyIn("sessions", filter, update); err != nil {
		respond.ServerError(w, "Generic_Error_Server")
		return
	}

	respond.OK(w, "SessionRevoke_Success")
}
