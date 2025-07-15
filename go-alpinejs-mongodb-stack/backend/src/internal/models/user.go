package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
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
	Roles         []string           `bson:"roles"` // e.g. ["admin", "verified_email"]
}

// UserChangeHistory represents a history record for a user
// swagger:model UserChangeHistory
type UserChangeHistory struct {
	UserID    primitive.ObjectID `bson:"userID"`
	Field     string             `bson:"field"` // e.g., "email", "firstName"
	OldValue  interface{}        `bson:"oldValue,omitempty"`
	NewValue  interface{}        `bson:"newValue,omitempty"`
	ChangedAt time.Time          `bson:"changedAt"`
	ChangedBy string             `bson:"changedBy,omitempty"` // e.g., "system", "user_id"
}
