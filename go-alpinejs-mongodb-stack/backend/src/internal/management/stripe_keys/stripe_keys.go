package stripe_keys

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
	"go.mongodb.org/mongo-driver/mongo/options"
)

// --- KeyType enum ---
type keyType bool

const (
	publicKey  keyType = false
	privateKey keyType = true
)

// --- Internal core functions (private) ---

func addKey(keyT keyType, key string) error {
	newKey := models.STRIPE_KEYS{
		ID:        primitive.NewObjectID(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		IsActive:  false,
		Metadata:  map[string]string{},
	}

	if keyT == privateKey {
		newKey.PRIVATE_KEY = key
	} else {
		newKey.PUBLIC_KEY = key
	}

	_, err := db.InsertOneInto("stripe_keys", newKey, nil)
	return err
}

func deleteKey(id primitive.ObjectID) error {
	_, err := db.DeleteOneFrom("stripe_keys", bson.M{"_id": id})
	return err
}

func activateKey(id primitive.ObjectID, keyT keyType) error {
	_, err := db.FindOneDecodedIn[models.STRIPE_KEYS]("stripe_keys", bson.M{"_id": id})
	if err != nil {
		return err
	}

	// Deactivate others of same type
	filter := bson.M{"is_active": true}
	if keyT == privateKey {
		filter["private_key"] = bson.M{"$ne": ""}
	} else {
		filter["public_key"] = bson.M{"$ne": ""}
	}

	_, err = db.UpdateManyIn("stripe_keys", filter, bson.M{"$set": bson.M{"is_active": false, "updated_at": time.Now()}})
	if err != nil {
		return err
	}

	// Activate this one
	_, err = db.UpdateOneIn("stripe_keys", bson.M{"_id": id}, bson.M{"$set": bson.M{"is_active": true, "updated_at": time.Now()}})
	return err
}

func deactivateKey(id primitive.ObjectID) error {
	_, err := db.UpdateOneIn("stripe_keys", bson.M{"_id": id}, bson.M{"$set": bson.M{"is_active": false, "updated_at": time.Now()}})
	return err
}

// --- Request structs ---
type addKeyRequest struct {
	Key string `json:"key"`
}

type idRequest struct {
	ID string `json:"id"`
}

// --- Exported HTTP Handlers ---

func AddPublicKeyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond.MethodNotAllowedWithText(w)
		return
	}
	if !middleware.UserHasPermission(r.Context(), "stripe:keys:manage") {
		respond.UnauthorizedWithText(w)
		return
	}

	defer r.Body.Close()
	var req addKeyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidJSON")
		return
	}

	if err := addKey(publicKey, req.Key); err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.OK(w, "StripeKey_Success")
}

func AddPrivateKeyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond.MethodNotAllowedWithText(w)
		return
	}
	if !middleware.UserHasPermission(r.Context(), "stripe:keys:manage") {
		respond.UnauthorizedWithText(w)
		return
	}

	defer r.Body.Close()
	var req addKeyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidJSON")
		return
	}

	if err := addKey(privateKey, req.Key); err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.OK(w, "StripeKey_Success")
}

func DeletePublicKeyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond.MethodNotAllowedWithText(w)
		return
	}
	if !middleware.UserHasPermission(r.Context(), "stripe:keys:manage") {
		respond.UnauthorizedWithText(w)
		return
	}

	defer r.Body.Close()
	var req idRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidJSON")
		return
	}

	id, err := primitive.ObjectIDFromHex(req.ID)
	if err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidID")
		return
	}

	if err := deleteKey(id); err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.OK(w, "StripeKey_Success")
}

func DeletePrivateKeyHandler(w http.ResponseWriter, r *http.Request) {
	DeletePublicKeyHandler(w, r) // same logic
}

func ActivatePublicKeyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond.MethodNotAllowedWithText(w)
		return
	}
	if !middleware.UserHasPermission(r.Context(), "stripe:keys:manage") {
		respond.UnauthorizedWithText(w)
		return
	}

	defer r.Body.Close()
	var req idRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidJSON")
		return
	}

	id, err := primitive.ObjectIDFromHex(req.ID)
	if err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidID")
		return
	}

	if err := activateKey(id, publicKey); err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.OK(w, "StripeKey_Success")
}

func ActivatePrivateKeyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond.MethodNotAllowedWithText(w)
		return
	}
	if !middleware.UserHasPermission(r.Context(), "stripe:keys:manage") {
		respond.UnauthorizedWithText(w)
		return
	}

	defer r.Body.Close()
	var req idRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidJSON")
		return
	}

	id, err := primitive.ObjectIDFromHex(req.ID)
	if err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidID")
		return
	}

	if err := activateKey(id, privateKey); err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.OK(w, "StripeKey_Success")
}

func DeactivatePublicKeyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond.MethodNotAllowedWithText(w)
		return
	}
	if !middleware.UserHasPermission(r.Context(), "stripe:keys:manage") {
		respond.UnauthorizedWithText(w)
		return
	}

	defer r.Body.Close()
	var req idRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidJSON")
		return
	}

	id, err := primitive.ObjectIDFromHex(req.ID)
	if err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidID")
		return
	}

	if err := deactivateKey(id); err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.OK(w, "StripeKey_Success")
}

func DeactivatePrivateKeyHandler(w http.ResponseWriter, r *http.Request) {
	DeactivatePublicKeyHandler(w, r)
}

type showKeyResponse struct {
	ID       string `json:"id"`
	Type     string `json:"type"`     // "private" | "public" | "unknown"
	Key      string `json:"key"`      // full key value (admin-only endpoint)
	IsActive bool   `json:"isActive"` // active state
}

func ShowKeysHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respond.MethodNotAllowedWithText(w)
		return
	}

	if !middleware.UserHasPermission(r.Context(), "stripe:keys:manage") {
		respond.UnauthorizedWithText(w)
		return
	}

	keys, err := db.FindManyDecodedIn[models.STRIPE_KEYS]("stripe_keys", bson.M{})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	resp := make([]showKeyResponse, 0, len(keys))
	for _, k := range keys {
		var t, val string
		switch {
		case k.PRIVATE_KEY != "":
			t = "private"
			val = k.PRIVATE_KEY
		case k.PUBLIC_KEY != "":
			t = "public"
			val = k.PUBLIC_KEY
		default:
			t = "unknown"
			val = ""
		}

		resp = append(resp, showKeyResponse{
			ID:       k.ID.Hex(),
			Type:     t,
			Key:      val,
			IsActive: k.IsActive,
		})
	}

	respond.JSON(w, http.StatusOK, resp)
}

// --- Helpers for fetching newest active keys ---

func getNewestActivePrivateKey() (*models.STRIPE_KEYS, error) {
	filter := bson.M{
		"is_active":   true,
		"private_key": bson.M{"$ne": ""},
	}
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}).SetLimit(1)

	keys, err := db.FindManyDecodedIn[models.STRIPE_KEYS]("stripe_keys", filter, opts)
	if err != nil || len(keys) == 0 {
		return nil, err
	}
	return &keys[0], nil
}

func getNewestActivePublicKey() (*models.STRIPE_KEYS, error) {
	filter := bson.M{
		"is_active":  true,
		"public_key": bson.M{"$ne": ""},
	}
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}).SetLimit(1)

	keys, err := db.FindManyDecodedIn[models.STRIPE_KEYS]("stripe_keys", filter, opts)
	if err != nil || len(keys) == 0 {
		return nil, err
	}
	return &keys[0], nil
}

// Returns the newest active private key string
func GetActivePrivateStripeKey() (string, error) {
	keyModel, err := getNewestActivePrivateKey()
	if err != nil {
		return "", err
	}
	if keyModel == nil || keyModel.PRIVATE_KEY == "" {
		return "", errors.New("no active stripe key found")
	}
	return keyModel.PRIVATE_KEY, nil
}

// Returns the newest active public key string
func GetActivePublicStripeKey() (string, error) {
	keyModel, err := getNewestActivePublicKey()
	if err != nil {
		return "", err
	}
	if keyModel == nil || keyModel.PUBLIC_KEY == "" {
		return "", errors.New("no active public stripe key found")
	}
	return keyModel.PUBLIC_KEY, nil
}
func GetActivePublicKeyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respond.MethodNotAllowedWithText(w)
		return
	}

	key, err := GetActivePublicStripeKey()
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}

	resp := map[string]string{
		"public_key": key,
	}
	respond.JSON(w, http.StatusOK, resp)
}
