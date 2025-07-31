package models

import "go.mongodb.org/mongo-driver/bson/primitive"

// Role represents a user role stored in MongoDB.
// 'roles'
type Role struct {
	ID          primitive.ObjectID   `bson:"_id,omitempty"`
	Name        string               `bson:"name"`
	Permissions []primitive.ObjectID `bson:"permissions"`
}

var AllRoles = []Role{
	{ID: primitive.NewObjectID(), Name: "admin", Permissions: []primitive.ObjectID{
		AllPermissions[0].ID,  // roles:manage
		AllPermissions[1].ID,  // permissions:manage
		AllPermissions[2].ID,  // product:add
		AllPermissions[3].ID,  // product:edit
		AllPermissions[4].ID,  // product:delete
		AllPermissions[5].ID,  // review:add
		AllPermissions[6].ID,  // review:edit
		AllPermissions[7].ID,  // review:delete
		AllPermissions[8].ID,  // image:upload
		AllPermissions[9].ID,  // user:view:basic
		AllPermissions[10].ID, // user:view:full
		AllPermissions[11].ID, // user:manage
		AllPermissions[12].ID, // user:password:reset
		AllPermissions[13].ID, // user:ban
		AllPermissions[14].ID, // user:edit:self
		AllPermissions[15].ID, // api:view
		AllPermissions[16].ID, // product:history:view
		AllPermissions[17].ID, // stripe:keys:manage
		AllPermissions[18].ID, // stripe:webhook:manage
		AllPermissions[19].ID, // purchase:manage
	}},
	{ID: primitive.NewObjectID(), Name: "verified_email", Permissions: []primitive.ObjectID{
		AllPermissions[5].ID,  // review:add
		AllPermissions[8].ID,  // image:upload
		AllPermissions[14].ID, // user:edit:self
	}},
}
