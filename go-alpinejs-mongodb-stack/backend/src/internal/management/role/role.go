package role

import (
	"backend/src/internal/db"
	"backend/src/internal/middleware"
	"backend/src/internal/models"
	"backend/src/internal/respond"
	"context"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"encoding/json"
	"go.mongodb.org/mongo-driver/mongo/options"
	"net/http"
)

func GetAllRolesHandler(w http.ResponseWriter, r *http.Request) {
	if !middleware.UserHasPermission(r.Context(), "user:view:basic") {
		respond.UnauthorizedWithText(w)
		return
	}

	roles, err := getAllRoles(r.Context())
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.JSON(w, http.StatusOK, roles)
}

func getAllRoles(ctx context.Context) ([]models.Role, error) {
	filter := bson.M{}
	opts := options.Find()

	opts.SetProjection(bson.M{
		"_id":  1,
		"name": 1,
	})

	return db.FindManyDecodedIn[models.Role]("roles", filter, opts)
}

func GetAllRolesWithPermissionsHandler(w http.ResponseWriter, r *http.Request) {
	if !middleware.UserHasPermission(r.Context(), "roles:manage") {
		respond.UnauthorizedWithText(w)
		return
	}

	filter := bson.M{}
	opts := options.Find()

	roles, err := db.FindManyDecodedIn[models.Role]("roles", filter, opts)
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.JSON(w, http.StatusOK, roles)
}

// AddRoleHandler handles the creation of a new role.
func AddRoleHandler(w http.ResponseWriter, r *http.Request) {
	if !middleware.UserHasPermission(r.Context(), "roles:manage") {
		respond.UnauthorizedWithText(w)
		return
	}

	var newRole models.Role
	if err := json.NewDecoder(r.Body).Decode(&newRole); err != nil {
		respond.BadRequest(w, "Generic_Error_InvalidJSON")
		return
	}

	if err := addRole(r.Context(), newRole); err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.Created(w)
}

func addRole(ctx context.Context, role models.Role) error {
	_, err := db.InsertOneInto("roles", role, nil) 
	return err
}


func updateRole(ctx context.Context, roleID primitive.ObjectID, updatedRole models.Role) error {
	filter := bson.M{"_id": roleID}

	update := bson.M{"$set": updatedRole}

	_, err := db.UpdateOneIn("roles", filter, update)
	return err
}
func DeleteRoleHandler(w http.ResponseWriter, r *http.Request) {
	if !middleware.UserHasPermission(r.Context(), "roles:manage") {
		respond.UnauthorizedWithText(w)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		respond.BadRequest(w, "Role_Error_MissingID")
		return
	}

	roleID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		respond.BadRequest(w, "Role_Error_InvalidRoleID")
		return
	}

	userCount, err := db.CountInCached("users", bson.M{"role_ids": roleID})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}
	if userCount > 0 {
		respond.BadRequest(w, "Role_Error_UserHasRole")
		return
	}

	if _, err := db.DeleteOneFrom("roles", bson.M{"_id": roleID}); err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.OK(w)
}
func UpdateRoleHandler(w http.ResponseWriter, r *http.Request) {
	if !middleware.UserHasPermission(r.Context(), "roles:manage") {
		respond.UnauthorizedWithText(w)
		return
	}
	id := r.URL.Query().Get("id")
	if id == "" {
		respond.BadRequest(w, "Role_Error_MissingID")
		return
	}
	roleID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		respond.BadRequest(w, "Role_Error_InvalidRoleID")
		return
	}
	var updatedRole models.Role
	if err := json.NewDecoder(r.Body).Decode(&updatedRole); err != nil {
		respond.BadRequest(w, "Invalid request body")
		return
	}
	if err := updateRole(r.Context(), roleID, updatedRole); err != nil {
		respond.ServerErrorWithText(w)
		return
	}
	respond.OK(w)
}
