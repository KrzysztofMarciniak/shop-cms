package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

// 'sessions'
type Session struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	UserID    primitive.ObjectID `bson:"userId"`
	Token     string             `bson:"token"`
	IssuedAt  time.Time          `bson:"issuedAt"`
	ExpiresAt time.Time          `bson:"expiresAt"`
	Valid     bool               `bson:"valid"`
}
