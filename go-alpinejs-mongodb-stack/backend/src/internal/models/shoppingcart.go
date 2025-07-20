package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

// ShoppingCartItem represents a single product entry in a user's shopping cart.
type ShoppingCartItem struct {
	ID        primitive.ObjectID `bson:"itemID"`
	Quantity  int                `bson:"quantity"` // Quantity of the product added
	AddedAt   time.Time          `bson:"addedAt"`  // Timestamp when the item was added
	ProductID primitive.ObjectID `bson:"productID"`
	Active    bool               `bson:"active"` // Whether the item is still active in the cart
}

// ShoppingCart holds the current active cart for a specific user.
// 'shoping_carts'
type ShoppingCart struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"` // Unique ID for the cart document
	UserID    primitive.ObjectID `bson:"userID"`        // ID of the user who owns the cart
	Items     []ShoppingCartItem `bson:"items"`         // List of items currently in the cart
	UpdatedAt time.Time          `bson:"updatedAt"`     // Last update timestamp for the cart
	TotalCost float64            `bson:"totalCost"`
}

// CartActionType defines the type of action taken on a cart.
type CartActionType string

const (
	CartActionAdd    CartActionType = "add"    // A new item was added
	CartActionUpdate CartActionType = "update" // Quantity or details were changed
	CartActionRemove CartActionType = "remove" // Item was removed from cart
	CartActionClear  CartActionType = "clear"  // Entire cart was cleared
)

// ShoppingCartHistory logs every change made to a user's cart.
type ShoppingCartHistory struct {
	ID          primitive.ObjectID  `bson:"_id,omitempty"`         // Unique ID for the history entry
	CartID      primitive.ObjectID  `bson:"cartID"`                // Cart to which this change applies
	UserID      primitive.ObjectID  `bson:"userID"`                // User who made the change
	Action      CartActionType      `bson:"action"`                // Type of change
	ItemID      *primitive.ObjectID `bson:"itemID,omitempty"`      // Item affected (nil for 'clear' action)
	OldQuantity *int                `bson:"oldQuantity,omitempty"` // Quantity before the change
	NewQuantity *int                `bson:"newQuantity,omitempty"` // Quantity after the change
	Price       *float64            `bson:"price,omitempty"`       // Unit price snapshot (if applicable)
	OccurredAt  time.Time           `bson:"occurredAt"`            // When the change occurred
	ChangedBy   string              `bson:"changedBy,omitempty"`   // Who made the change: "user", "system", etc.
}
