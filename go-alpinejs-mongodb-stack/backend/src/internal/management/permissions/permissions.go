package permissions

import (
	"backend/src/internal/db"
	"backend/src/internal/middleware"
	"backend/src/internal/models"
	"backend/src/internal/respond"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"

	"encoding/json"
	"net/http"
)

func GetAllPermissionsHandler(w http.ResponseWriter, r *http.Request) {
	if !middleware.UserHasPermission(r.Context(), "permissions:manage") {
		respond.UnauthorizedWithText(w)
		return
	}

	filter := bson.M{}
	opts := options.Find()

	roles, err := db.FindManyDecodedIn[models.Permission]("permissions", filter, opts)
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.JSON(w, http.StatusOK, roles)
}

func AddPermissionHandler(w http.ResponseWriter, r *http.Request) {
	if !middleware.UserHasPermission(r.Context(), "permissions:manage") {
		respond.UnauthorizedWithText(w)
		return
	}
	var perm models.Permission
	if err := json.NewDecoder(r.Body).Decode(&perm); err != nil {
		respond.BadRequest(w, "invalid json")
		return
	}
	if perm.Name == "" {
		respond.BadRequest(w, "name required")
		return
	}
	_, err := db.InsertOneInto("permissions", perm, bson.M{})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}
	respond.Created(w)
}

func RemovePermissionHandler(w http.ResponseWriter, r *http.Request) {
	if !middleware.UserHasPermission(r.Context(), "permissions:manage") {
		respond.UnauthorizedWithText(w)
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		respond.BadRequest(w, "PermissionsErrorNameRequired")
		return
	}

	// 1) check if any role still has this permission
	count, err := db.CountInCached("roles", bson.M{"permissions": req.Name})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}
	if count > 0 {
		respond.BadRequest(w, "")
		return
	}

	// 2) safe to delete
	_, err = db.DeleteOneFrom("permissions", bson.M{"name": req.Name})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}
	respond.OK(w)
}

func UpdatePermissionHandler(w http.ResponseWriter, r *http.Request) {
	if !middleware.UserHasPermission(r.Context(), "permissions:manage") {
		respond.UnauthorizedWithText(w)
		return
	}
	var req models.Permission
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		respond.BadRequest(w, "invalid input")
		return
	}
	update := bson.M{"$set": bson.M{
		"description": req.Description,
	}}
	_, err := db.UpdateOneIn("permissions", bson.M{"name": req.Name}, update)
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}
	respond.OK(w, "")
}
