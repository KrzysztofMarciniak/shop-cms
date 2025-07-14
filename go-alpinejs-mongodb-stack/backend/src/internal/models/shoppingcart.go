package models

import (
    "go.mongodb.org/mongo-driver/bson/primitive"
    "time"
)

// ShoppingCartItem represents one entry in a user's cart.
type ShoppingCartItem struct {
    ItemID    primitive.ObjectID `bson:"itemID"`           // reference to product
    Quantity  int                `bson:"quantity"`         // how many
    AddedAt   time.Time          `bson:"addedAt"`          // timestamp when added
    Price     float64            `bson:"price,omitempty"`  // snapshot unit price
}

// ShoppingCart holds the current cart for a user.
type ShoppingCart struct {
    ID        primitive.ObjectID   `bson:"_id,omitempty"`
    UserID    primitive.ObjectID   `bson:"userID"`
    Items     []ShoppingCartItem   `bson:"items"`
    UpdatedAt time.Time            `bson:"updatedAt"`
}

// CartActionType enumerates possible operations.
type CartActionType string

const (
    CartActionAdd    CartActionType = "add"
    CartActionUpdate CartActionType = "update"
    CartActionRemove CartActionType = "remove"
    CartActionClear  CartActionType = "clear"
)

// ShoppingCartHistory records each change to a cart.
type ShoppingCartHistory struct {
    ID           primitive.ObjectID `bson:"_id,omitempty"`
    CartID       primitive.ObjectID `bson:"cartID"`           // which cart
    UserID       primitive.ObjectID `bson:"userID"`           // actor
    Action       CartActionType     `bson:"action"`           // add/update/remove/clear
    ItemID       *primitive.ObjectID `bson:"itemID,omitempty"` // target item (nil for clear)
    OldQuantity  *int               `bson:"oldQuantity,omitempty"`
    NewQuantity  *int               `bson:"newQuantity,omitempty"`
    Price        *float64           `bson:"price,omitempty"`  // snapshot unit price
    OccurredAt   time.Time          `bson:"occurredAt"`
    ChangedBy    string             `bson:"changedBy,omitempty"` // e.g. "user", "system"
}
