package models

import (
	"time"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Purchase records a completed checkout transaction
type Purchase struct {
	ID              primitive.ObjectID   `bson:"_id,omitempty"`
	UserID          primitive.ObjectID   `bson:"userID"`
	Products        []PurchasedItem      `bson:"products"`
	TotalAmount     float64              `bson:"totalAmount"`
	Currency        string               `bson:"currency"`
	StripeSessionID string               `bson:"stripeSessionID"`
	StripePaymentID string               `bson:"stripePaymentID,omitempty"`
	Status          string               `bson:"status"` // "pending", "paid", "failed", "refunded"
	CreatedAt       time.Time            `bson:"createdAt"`
	UpdatedAt       time.Time            `bson:"updatedAt"`
}

// PurchasedItem stores product details at time of purchase
type PurchasedItem struct {
	ProductID primitive.ObjectID `bson:"productID"`
	Name      string             `bson:"name"`
	Quantity  int                `bson:"quantity"`
	UnitPrice float64            `bson:"unitPrice"`
	Currency  string             `bson:"currency"`
}
