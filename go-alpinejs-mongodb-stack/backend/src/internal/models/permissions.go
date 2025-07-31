package models

import "go.mongodb.org/mongo-driver/bson/primitive"

// 'permissions'
type Permission struct {
	ID          primitive.ObjectID `bson:"_id,omitempty"`
	Name        string             `bson:"name"`        // e.g. "product:add"
	Description string             `bson:"description"` //
}

var AllPermissions = []Permission{
	{ID: primitive.NewObjectID(), Name: "roles:manage", Description: "Manage roles"},
	{ID: primitive.NewObjectID(), Name: "permissions:manage", Description: "Manage permissions"},

	{ID: primitive.NewObjectID(), Name: "product:add", Description: "Add products"},
	{ID: primitive.NewObjectID(), Name: "product:edit", Description: "Edit products"},
	{ID: primitive.NewObjectID(), Name: "product:delete", Description: "Delete products"},

	{ID: primitive.NewObjectID(), Name: "review:add", Description: "Add reviews"},
	{ID: primitive.NewObjectID(), Name: "review:edit", Description: "Edit reviews"},
	{ID: primitive.NewObjectID(), Name: "review:delete", Description: "Delete reviews"},

	{ID: primitive.NewObjectID(), Name: "image:upload", Description: "Upload an image"},

	{ID: primitive.NewObjectID(), Name: "user:view:basic", Description: "View basic user profiles"},
	{ID: primitive.NewObjectID(), Name: "user:view:full", Description: "View full user profiles"},
	{ID: primitive.NewObjectID(), Name: "user:manage", Description: "Manage user account"},
	{ID: primitive.NewObjectID(), Name: "user:password:reset", Description: "Reset user passwords"},
	{ID: primitive.NewObjectID(), Name: "user:ban", Description: "Ban users"},

	{ID: primitive.NewObjectID(), Name: "user:edit:self", Description: "Edit own profile"},
	{ID: primitive.NewObjectID(), Name: "api:view", Description: "Able to view api docs"},
	{ID: primitive.NewObjectID(), Name: "product:history:view", Description: "Able to view products history changes"},
	{ID: primitive.NewObjectID(), Name: "stripe:keys:manage", Description: "delete, add, activate and deactivate stripe keys."},
	{ID: primitive.NewObjectID(), Name: "stripe:webhook:manage", Description: "delete, add, activate and deactivate stripe webhooks."},
	{ID: primitive.NewObjectID(), Name: "purchase:manage", Description: "admin manage purchases."},
}
