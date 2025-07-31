package models

import (
	"github.com/stripe/stripe-go/v82"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

// Product represents an item for sale.
// 'products'
type Product struct {
	ID                primitive.ObjectID `bson:"_id,omitempty"`
	StripeID          string             `bson:"stripeID,omitempty"`
	SKU               string             `bson:"sku"` // unique stock keeping unit
	Name              string             `bson:"name"`
	Description       string             `bson:"description"`
	Category          string             `bson:"category,omitempty"`
	Price             float64            `bson:"price"`    // current price
	Currency          stripe.Currency    `bson:"currency"` // 3 letters, all lowercase.
	InStock           int                `bson:"inStock"`  // quantity available
	Active            bool               `bson:"active"`   // available for sale
	CreatedAt         time.Time          `bson:"createdAt"`
	UpdatedAt         time.Time          `bson:"updatedAt"`
	TimesBought       int                `bson:"timesBought"` // number of purchases
	LowestPrice30Days float64            `bson:"lowestPrice30Days"`
}

// ProductHistoryType enumerates fields that can change.
type ProductHistoryType string

const (
	ProductHistoryName        ProductHistoryType = "name"
	ProductHistoryDescription ProductHistoryType = "description"
	ProductHistoryPrice       ProductHistoryType = "price"
	ProductHistoryStock       ProductHistoryType = "stock"
	ProductHistoryCategory    ProductHistoryType = "category"
	ProductHistoryActive      ProductHistoryType = "active"
)

// ProductChangeHistory records changes for products.
// 'product_change_history'
type ProductChangeHistory struct {
	ID          primitive.ObjectID `bson:"_id,omitempty"`
	ProductID   primitive.ObjectID `bson:"productID"`
	Field       ProductHistoryType `bson:"field"`
	OldValue    interface{}        `bson:"oldValue,omitempty"`
	NewValue    interface{}        `bson:"newValue,omitempty"`
	ChangedAt   time.Time          `bson:"changedAt"`
	ChangedBy   string             `bson:"changedBy,omitempty"`   // user/system/admin ID
	ChangeNotes string             `bson:"changeNotes,omitempty"` // optional description of reason
}
