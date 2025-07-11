package models 

import (
	"time"
	"go.mongodb.org/mongo-driver/bson/primitive"
)
// User represents the user document in MongoDB
//
// swagger:model User
type User struct {
	ID            primitive.ObjectID `bson:"_id,omitempty"`
	FirstName     string             `bson:"firstName"`
	Surname       string             `bson:"surname"`
	Email         string             `bson:"email"`
	PasswordHash  string             `bson:"passwordHash"`
	EmailVerified bool               `bson:"emailVerified"`
	CreatedAt     time.Time          `bson:"createdAt"`
}
