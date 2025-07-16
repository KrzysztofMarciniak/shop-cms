package models

import "go.mongodb.org/mongo-driver/bson/primitive"

// Role represents a user role stored in MongoDB.
// 'roles'
type Role struct {
	ID          primitive.ObjectID `bson:"_id,omitempty"`
	Name        string             `bson:"name"`
	Permissions []string           `bson:"permissions"`
}
