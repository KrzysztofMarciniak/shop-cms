package permissions

import (
	"backend/src/internal/middleware"
	"backend/src/internal/respond"
	"backend/src/internal/db"
	"backend/src/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"

	"net/http"
)

func GetAllPermissionsHandler(w http.ResponseWriter, r *http.Request) {
	if !middleware.UserHasPermission(r.Context(), "permissions:manage") {
		respond.UnauthorizedWithText(w)
		return
	}

	filter := bson.M{}
	opts := options.Find()

	roles, err := db.FindManyDecodedIn[models.Permission]("roles", filter, opts)
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.JSON(w, http.StatusOK, roles)
}
//func AddPermissionHandler
//func RemovePermissionHandler
//func UpdatePermissionHnadler
