package role

import (
	"backend/src/internal/db"
	"backend/src/internal/middleware"
	"backend/src/internal/models"
	"backend/src/internal/respond"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
	"net/http"
)

func GetAllRoles(w http.ResponseWriter, r *http.Request) {
	if !middleware.UserHasPermission(r.Context(), "roles:manage") {
		respond.UnauthorizedWithText(w)
		return
	}

	filter := bson.M{}
	opts := options.Find()

	opts.SetProjection(bson.M{
		"_id":  1,
		"name": 1,
	})

	roles, err := db.FindManyDecodedIn[models.Role]("roles", filter, opts)
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.JSON(w, http.StatusOK, roles)
}
