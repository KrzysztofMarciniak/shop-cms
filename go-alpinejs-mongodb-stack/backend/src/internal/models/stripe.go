package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

// `stripe_keys`
type STRIPE_KEYS struct {
	ID            primitive.ObjectID `bson:"_id,omitempty"`
	PUBLIC_KEY    string             `bson:"public_key"`     // Renamed for consistency
	PRIVATE_KEY   string             `bson:"private_key"`    // Renamed for consistency
	Environment   string             `bson:"environment"`    // e.g., "live", "test"
	AccountID     string             `bson:"account_id"`     // Stripe account ID
	WebhookSecret string             `bson:"webhook_secret"` // Secret for verifying Stripe webhooks
	CreatedAt     time.Time          `bson:"created_at"`     // Timestamp for record creation
	UpdatedAt     time.Time          `bson:"updated_at"`     // Timestamp for last update
	IsActive      bool               `bson:"is_active"`      // Flag to enable/disable key pair
	Metadata      map[string]string  `bson:"metadata"`       // Custom key-value pairs for flexibility
}
