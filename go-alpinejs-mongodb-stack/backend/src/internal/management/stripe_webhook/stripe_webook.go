package stripe_webhook

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"backend/src/internal/db"
	"backend/src/internal/middleware"
	"backend/src/internal/models"
	"backend/src/internal/respond"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// --- Core functions ---

func addWebhook(secret string) error {
	webhook := models.STRIPE_WEBHOOK{
		ID:        primitive.NewObjectID(),
		Secret:    secret,
		IsActive:  false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	_, err := db.InsertOneInto("stripe_webhooks", webhook, nil)
	return err
}

func activateWebhook(id primitive.ObjectID) error {
	// deactivate all
	_, err := db.UpdateManyIn("stripe_webhooks", bson.M{"is_active": true}, bson.M{"$set": bson.M{"is_active": false}})
	if err != nil {
		return err
	}

	// activate selected
	_, err = db.UpdateOneIn("stripe_webhooks", bson.M{"_id": id}, bson.M{"$set": bson.M{"is_active": true, "updated_at": time.Now()}})
	return err
}

func getActiveWebhookSecret() (string, error) {
	webhooks, err := db.FindManyDecodedIn[models.STRIPE_WEBHOOK]("stripe_webhooks", bson.M{"is_active": true})
	if err != nil || len(webhooks) == 0 {
		return "", errors.New("no active webhook secret found")
	}
	return webhooks[0].Secret, nil
}

// --- HTTP handlers ---

type addWebhookRequest struct {
	Secret string `json:"secret"`
}

type idRequest struct {
	ID string `json:"id"`
}

func AddWebhookHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond.MethodNotAllowedWithText(w)
		return
	}
	if !middleware.UserHasPermission(r.Context(), "stripe:webhook:manage") {
		respond.UnauthorizedWithText(w)
		return
	}

	defer r.Body.Close()
	var req addWebhookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.BadRequest(w, "Invalid JSON")
		return
	}

	if err := addWebhook(req.Secret); err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.OK(w, "Webhook added")
}

func ActivateWebhookHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond.MethodNotAllowedWithText(w)
		return
	}
	if !middleware.UserHasPermission(r.Context(), "stripe:webhook:manage") {
		respond.UnauthorizedWithText(w)
		return
	}

	defer r.Body.Close()
	var req idRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.BadRequest(w, "Invalid JSON")
		return
	}

	id, err := primitive.ObjectIDFromHex(req.ID)
	if err != nil {
		respond.BadRequest(w, "Invalid ID")
		return
	}

	if err := activateWebhook(id); err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.OK(w, "Webhook activated")
}
func ListWebhooksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respond.MethodNotAllowedWithText(w)
		return
	}
	if !middleware.UserHasPermission(r.Context(), "stripe:webhook:manage") {
		respond.UnauthorizedWithText(w)
		return
	}

	webhooks, err := db.FindManyDecodedIn[models.STRIPE_WEBHOOK]("stripe_webhooks", bson.M{})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	type webhookResp struct {
		ID       string `json:"id"`
		Secret   string `json:"secret"`
		IsActive bool   `json:"isActive"`
	}

	resp := make([]webhookResp, len(webhooks))
	for i, wbh := range webhooks {
		resp[i] = webhookResp{
			ID:       wbh.ID.Hex(),
			Secret:   wbh.Secret,
			IsActive: wbh.IsActive,
		}
	}

	respond.JSON(w, http.StatusOK, resp)
}
func GetActiveWebhook() (string, error) {
	webhooks, err := db.FindManyDecodedIn[models.STRIPE_WEBHOOK]("stripe_webhooks", bson.M{"is_active": true})
	if err != nil || len(webhooks) == 0 {
		return "", errors.New("no active webhook secret found")
	}
	return webhooks[0].Secret, nil
}
