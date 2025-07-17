package role

import (
	"backend/src/internal/db"
	"backend/src/internal/middleware"
	"backend/src/internal/models"
	"backend/src/internal/respond"
	"context"
	"go.mongodb.org/mongo-driver/bson"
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
