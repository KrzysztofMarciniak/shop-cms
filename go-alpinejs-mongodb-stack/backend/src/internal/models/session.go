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

// 'logins'
type LoginAttempt struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	UserID    primitive.ObjectID `bson:"userId,omitempty"`
	Email     string             `bson:"email"`
	Success   bool               `bson:"success"`
	IP        string             `bson:"ip,omitempty"`
	UserAgent string             `bson:"userAgent,omitempty"`
	Timestamp time.Time          `bson:"timestamp"`
}

// truncated version for history.go
type PublicLoginAttempt struct {
	ID        primitive.ObjectID `json:"ID"`
	Success   bool               `json:"Success"`
	IP        string             `json:"IP"`
	UserAgent string             `json:"UserAgent"`
	Timestamp time.Time          `json:"Timestamp"`
}
