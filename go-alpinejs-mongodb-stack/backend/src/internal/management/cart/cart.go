package cart

import (
	"backend/src/internal/db"
	"backend/src/internal/management/stripe_keys"
	"backend/src/internal/management/stripe_webhook"
	"backend/src/internal/middleware"
	"backend/src/internal/models"
	"backend/src/internal/respond"
	"encoding/json"
	"fmt"
	"github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/checkout/session"
	"github.com/stripe/stripe-go/v82/webhook"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"io"
	"math"
	"net/http"
	"time"

	"log"
)

// updateCartTotal recalculates and updates the TotalCost field based on active items
// It relies on the productMap to get the current prices of products from the 'products' collection.
func updateCartTotal(cart *models.ShoppingCart, products map[primitive.ObjectID]*models.Product) {
	total := 0.0
	for _, item := range cart.Items {
		if item.Active {
			if product, ok := products[item.ProductID]; ok {
				total += product.Price * float64(item.Quantity)
			}
		}
	}
	cart.TotalCost = total
}

func findOrCreateCart(userID primitive.ObjectID) (*models.ShoppingCart, error) {
	cart, err := db.FindOneDecodedIn[models.ShoppingCart]("shopping_carts", bson.M{"userID": userID})
	if err == nil {
		return cart, nil
	}
	if err != mongo.ErrNoDocuments {
		return nil, err
	}

	cart = &models.ShoppingCart{
		ID:        primitive.NewObjectID(),
		UserID:    userID,
		Items:     []models.ShoppingCartItem{},
		UpdatedAt: time.Now(),
		TotalCost: 0.0,
	}
	_, err = db.InsertOneInto("shopping_carts", cart, nil)
	if err != nil {
		return nil, err
	}
	return cart, nil
}

func GetCart(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetCurrentUser(r.Context())
	if user == nil {
		respond.UnauthorizedWithText(w)
		return
	}

	cart, err := findOrCreateCart(user.ID)
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	if len(cart.Items) == 0 {
		respond.JSON(w, http.StatusOK, map[string]interface{}{
			"items":       []interface{}{},
			"totalCost":   0.0,
			"itemCount":   0,
			"activeCount": 0,
		})
		return
	}

	// Fetch product details
	productIDs := make([]primitive.ObjectID, 0, len(cart.Items))
	for _, item := range cart.Items {
		productIDs = append(productIDs, item.ProductID)
	}

	products, err := db.FindManyDecodedIn[models.Product]("products", bson.M{"_id": bson.M{"$in": productIDs}})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	productMap := make(map[primitive.ObjectID]*models.Product)
	for i := range products {
		productMap[products[i].ID] = &products[i]
	}

	type CartItemResponse struct {
		ProductID     primitive.ObjectID `json:"productID"`
		Name          string             `json:"name"`
		Price         float64            `json:"price"`
		Quantity      int                `json:"quantity"`
		AddedAt       time.Time          `json:"addedAt"`
		Active        bool               `json:"active"`
		ProductActive bool               `json:"productActive"`
	}

	var (
		responseItems []CartItemResponse
		validItems    []models.ShoppingCartItem
		activeCount   int
	)

	for _, item := range cart.Items {
		product, exists := productMap[item.ProductID]
		isProductActive := exists && product.Active
		inStock := 0
		if exists {
			inStock = product.InStock
		}

		itemResponse := CartItemResponse{
			ProductID:     item.ProductID,
			Name:          "Unavailable Product",
			Price:         0.0,
			Quantity:      item.Quantity,
			AddedAt:       item.AddedAt,
			Active:        item.Active,
			ProductActive: isProductActive,
		}

		switch {
		case !isProductActive || inStock == 0:
			// Remove completely
			history := models.ShoppingCartHistory{
				ID:          primitive.NewObjectID(),
				CartID:      cart.ID,
				UserID:      user.ID,
				Action:      models.CartActionRemove,
				ItemID:      &item.ID,
				OldQuantity: &item.Quantity,
				NewQuantity: nil,
				Price:       nil,
				OccurredAt:  time.Now(),
				ChangedBy:   "system",
			}
			_, err := db.InsertOneInto("shopping_cart_history", history, nil)
			if err != nil {
				respond.ServerErrorWithText(w)
				return
			}
			// Skip adding to cart or response
			continue

		case item.Quantity > inStock:
			// Adjust quantity down to available stock
			oldQty := item.Quantity
			item.Quantity = inStock
			history := models.ShoppingCartHistory{
				ID:          primitive.NewObjectID(),
				CartID:      cart.ID,
				UserID:      user.ID,
				Action:      models.CartActionUpdate,
				ItemID:      &item.ID,
				OldQuantity: &oldQty,
				NewQuantity: &inStock,
				Price:       &product.Price,
				OccurredAt:  time.Now(),
				ChangedBy:   "system",
			}
			_, err := db.InsertOneInto("shopping_cart_history", history, nil)
			if err != nil {
				respond.ServerErrorWithText(w)
				return
			}
		}

		if isProductActive {
			itemResponse.Name = product.Name
			itemResponse.Price = product.Price
		}

		if item.Active {
			activeCount++
		}

		responseItems = append(responseItems, itemResponse)
		validItems = append(validItems, item)
	}

	// Update cart with valid, adjusted items
	cart.Items = validItems
	updateCartTotal(cart, productMap)
	_, err = db.UpdateOneIn("shopping_carts", bson.M{"_id": cart.ID},
		bson.M{"$set": bson.M{"items": validItems, "totalCost": cart.TotalCost, "updatedAt": time.Now()}})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.JSON(w, http.StatusOK, map[string]interface{}{
		"items":       responseItems,
		"totalCost":   cart.TotalCost,
		"itemCount":   len(validItems),
		"activeCount": activeCount,
	})
}

// UpdateItemInCart updates the quantity of a product in the user's cart
// @Summary Update an item in the cart
// @Description Updates the quantity of a specified product in the user's cart; removes item if quantity is 0
// @Tags ShoppingCart
// @Accept json
// @Produce json
// @Param body body object true "Product ID and new quantity {productID: string, quantity: int}"
// @Success 200 {string} string "OK"
// @Failure 400 {string} string "Invalid input or item not in cart"
// @Failure 401 {string} string "Unauthorized"
// @Failure 500 {string} string "Internal server error"
// @Router /cart/update [put]
func UpdateItemInCart(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetCurrentUser(r.Context())
	if user == nil {
		respond.UnauthorizedWithText(w)
		return
	}

	var req struct {
		ProductID string `json:"productID"`
		Quantity  int    `json:"quantity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ProductID == "" || req.Quantity < 0 {
		respond.BadRequest(w, "Invalid input")
		return
	}

	productOID, err := primitive.ObjectIDFromHex(req.ProductID)
	if err != nil {
		respond.BadRequest(w, "Invalid product ID")
		return
	}

	cart, err := db.FindOneDecodedIn[models.ShoppingCart]("shopping_carts", bson.M{"userID": user.ID})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	if cart == nil {
		respond.BadRequest(w, "Cart not found")
		return
	}

	// Fetch current product price for history logging
	product, err := db.FindOneDecodedIn[models.Product]("products", bson.M{"_id": productOID})
	var currentProductPrice float64
	if err != nil || product == nil {
		currentProductPrice = 0.0 // Default to 0 if product can't be fetched (e.g., deleted product)
	} else {
		currentProductPrice = product.Price
	}

	found := false
	for i, item := range cart.Items {
		if item.ProductID == productOID {
			found = true
			oldQty := item.Quantity
			if req.Quantity == 0 {
				cart.Items = append(cart.Items[:i], cart.Items[i+1:]...) // Remove item
				history := models.ShoppingCartHistory{
					ID:          primitive.NewObjectID(),
					CartID:      cart.ID,
					UserID:      user.ID,
					Action:      models.CartActionRemove,
					ItemID:      &productOID,
					OldQuantity: &oldQty,
					NewQuantity: nil,
					Price:       &currentProductPrice, // Use current product price for history
					OccurredAt:  time.Now(),
					ChangedBy:   "user",
				}
				_, _ = db.InsertOneInto("shopping_cart_history", history, nil) // *** FIX: Added nil argument ***
			} else {
				cart.Items[i].Quantity = req.Quantity // Update quantity
				newQty := req.Quantity
				history := models.ShoppingCartHistory{
					ID:          primitive.NewObjectID(),
					CartID:      cart.ID,
					UserID:      user.ID,
					Action:      models.CartActionUpdate,
					ItemID:      &productOID,
					OldQuantity: &oldQty,
					NewQuantity: &newQty,
					Price:       &currentProductPrice, // Use current product price for history
					OccurredAt:  time.Now(),
					ChangedBy:   "user",
				}
				_, _ = db.InsertOneInto("shopping_cart_history", history, nil) // *** FIX: Added nil argument ***
			}
			break
		}
	}

	if !found {
		respond.BadRequest(w, "Item not in cart")
		return
	}

	// Fetch all necessary product details for total calculation
	productIDs := make([]primitive.ObjectID, 0, len(cart.Items))
	for _, item := range cart.Items {
		productIDs = append(productIDs, item.ProductID)
	}
	productsList, err := db.FindManyDecodedIn[models.Product]("products", bson.M{"_id": bson.M{"$in": productIDs}})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}
	productMap := make(map[primitive.ObjectID]*models.Product)
	for i := range productsList {
		productMap[productsList[i].ID] = &productsList[i]
	}

	updateCartTotal(cart, productMap) // Update total based on latest product prices
	cart.UpdatedAt = time.Now()
	_, err = db.UpdateOneIn("shopping_carts", bson.M{"_id": cart.ID}, bson.M{"$set": cart})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.OK(w)
}

// RemoveItemFromCart removes a product from the user's cart
// @Summary Remove an item from the cart
// @Description Removes a specified product from the user's cart
// @Tags ShoppingCart
// @Accept json
// @Produce json
// @Param body body object true "Product ID {productID: string}"
// @Success 200 {string} string "OK"
// @Failure 400 {string} string "Invalid input or item not in cart"
// @Failure 401 {string} string "Unauthorized"
// @Failure 500 {string} string "Internal server error"
// @Router /cart/remove [delete]
func RemoveItemFromCart(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetCurrentUser(r.Context())
	if user == nil {
		respond.UnauthorizedWithText(w)
		return
	}

	var req struct {
		ProductID string `json:"productID"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ProductID == "" {
		respond.BadRequest(w, "Invalid input")
		return
	}

	productOID, err := primitive.ObjectIDFromHex(req.ProductID)
	if err != nil {
		respond.BadRequest(w, "Invalid product ID")
		return
	}

	cart, err := db.FindOneDecodedIn[models.ShoppingCart]("shopping_carts", bson.M{"userID": user.ID})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	if cart == nil {
		respond.BadRequest(w, "Cart not found")
		return
	}

	// Fetch current product price for history logging
	product, err := db.FindOneDecodedIn[models.Product]("products", bson.M{"_id": productOID})
	var currentProductPrice float64
	if err != nil || product == nil {
		currentProductPrice = 0.0 // Default to 0 if product can't be fetched
	} else {
		currentProductPrice = product.Price
	}

	found := false
	for i, item := range cart.Items {
		if item.ProductID == productOID {
			found = true
			oldQty := item.Quantity                                  // Capture old quantity before removal
			cart.Items = append(cart.Items[:i], cart.Items[i+1:]...) // Remove item
			history := models.ShoppingCartHistory{
				ID:          primitive.NewObjectID(),
				CartID:      cart.ID,
				UserID:      user.ID,
				Action:      models.CartActionRemove,
				ItemID:      &productOID,
				OldQuantity: &oldQty,
				NewQuantity: nil,
				Price:       &currentProductPrice, // Use current product price for history
				OccurredAt:  time.Now(),
				ChangedBy:   "user",
			}
			_, _ = db.InsertOneInto("shopping_cart_history", history, nil) // *** FIX: Added nil argument ***
			break
		}
	}

	if !found {
		respond.BadRequest(w, "Item not in cart")
		return
	}

	// Fetch all necessary product details for total calculation
	productIDs := make([]primitive.ObjectID, 0, len(cart.Items))
	for _, item := range cart.Items {
		productIDs = append(productIDs, item.ProductID)
	}
	productsList, err := db.FindManyDecodedIn[models.Product]("products", bson.M{"_id": bson.M{"$in": productIDs}})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}
	productMap := make(map[primitive.ObjectID]*models.Product)
	for i := range productsList {
		productMap[productsList[i].ID] = &productsList[i]
	}

	updateCartTotal(cart, productMap) // Update total based on latest product prices
	cart.UpdatedAt = time.Now()
	_, err = db.UpdateOneIn("shopping_carts", bson.M{"_id": cart.ID}, bson.M{"$set": cart})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.OK(w)
}

// ToggleCartItemActive toggles the active status of a cart item
// @Summary Toggle a cart item's active status
// @Description Toggles the active status of a specified product in the user's cart to include/exclude it from purchase
// @Tags ShoppingCart
// @Accept json
// @Produce json
// @Param body body object true "Product ID {productID: string}"
// @Success 200 {string} string "OK"
// @Failure 400 {string} string "Invalid input or item not in cart"
// @Failure 401 {string} string "Unauthorized"
// @Failure 500 {string} string "Internal server error"
// @Router /api/cart/toggle [patch]
func ToggleCartItemActive(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetCurrentUser(r.Context())
	if user == nil {
		respond.UnauthorizedWithText(w)
		return
	}

	var req struct {
		ProductID string `json:"productID"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ProductID == "" {
		respond.BadRequest(w, "Invalid input")
		return
	}

	productOID, err := primitive.ObjectIDFromHex(req.ProductID)
	if err != nil {
		respond.BadRequest(w, "Invalid product ID")
		return
	}

	cart, err := db.FindOneDecodedIn[models.ShoppingCart]("shopping_carts", bson.M{"userID": user.ID})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	if cart == nil {
		respond.BadRequest(w, "Cart not found")
		return
	}

	// Fetch current product price for history logging
	product, err := db.FindOneDecodedIn[models.Product]("products", bson.M{"_id": productOID})
	var currentProductPrice float64
	if err != nil || product == nil {
		currentProductPrice = 0.0 // Default to 0 if product can't be fetched
	} else {
		currentProductPrice = product.Price
	}

	found := false
	for i, item := range cart.Items {
		if item.ProductID == productOID {
			found = true
			cart.Items[i].Active = !item.Active // Toggle active status

			// Using string literal "toggle" for Action field as models.CartActionToggle is not defined
			history := models.ShoppingCartHistory{
				ID:          primitive.NewObjectID(),
				CartID:      cart.ID,
				UserID:      user.ID,
				Action:      "toggle", // Using string literal as per "no model change"
				ItemID:      &productOID,
				OldQuantity: &item.Quantity, // Old and New quantity are the same for toggle
				NewQuantity: &item.Quantity,
				Price:       &currentProductPrice, // Use current product price for history
				OccurredAt:  time.Now(),
				ChangedBy:   "user",
			}
			_, _ = db.InsertOneInto("shopping_cart_history", history, nil) // *** FIX: Added nil argument ***
			break
		}
	}

	if !found {
		respond.BadRequest(w, "Item not in cart")
		return
	}

	// Fetch all necessary product details for total calculation
	productIDs := make([]primitive.ObjectID, 0, len(cart.Items))
	for _, item := range cart.Items {
		productIDs = append(productIDs, item.ProductID)
	}
	productsList, err := db.FindManyDecodedIn[models.Product]("products", bson.M{"_id": bson.M{"$in": productIDs}})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}
	productMap := make(map[primitive.ObjectID]*models.Product)
	for i := range productsList {
		productMap[productsList[i].ID] = &productsList[i]
	}

	updateCartTotal(cart, productMap) // Update total based on latest product prices
	cart.UpdatedAt = time.Now()
	_, err = db.UpdateOneIn("shopping_carts", bson.M{"_id": cart.ID}, bson.M{"$set": cart})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.OK(w)
}

// ClearCart empties the user's cart
// @Summary Clear the cart
// @Description Removes all items from the user's cart
// @Tags ShoppingCart
// @Accept json
// @Produce json
// @Success 200 {string} string "OK"
// @Failure 401 {string} string "Unauthorized"
// @Failure 500 {string} string "Internal server error"
// @Router /cart/clear [delete]
func ClearCart(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetCurrentUser(r.Context())
	if user == nil {
		respond.UnauthorizedWithText(w)
		return
	}

	cart, err := db.FindOneDecodedIn[models.ShoppingCart]("shopping_carts", bson.M{"userID": user.ID})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	if cart == nil {
		respond.OK(w) // Cart already empty or doesn't exist for user
		return
	}

	// Log individual item removals before clearing the cart
	// This ensures that the quantity and price at removal time are logged
	for _, item := range cart.Items {
		product, err := db.FindOneDecodedIn[models.Product]("products", bson.M{"_id": item.ProductID})
		var currentProductPrice float64
		if err != nil || product == nil {
			currentProductPrice = 0.0 // Default to 0 if product can't be fetched
		} else {
			currentProductPrice = product.Price
		}

		history := models.ShoppingCartHistory{
			ID:          primitive.NewObjectID(),
			CartID:      cart.ID,
			UserID:      user.ID,
			Action:      models.CartActionRemove, // Log as individual removals
			ItemID:      &item.ProductID,
			OldQuantity: &item.Quantity,
			NewQuantity: nil,
			Price:       &currentProductPrice, // Use current product price for history
			OccurredAt:  time.Now(),
			ChangedBy:   "user",
		}
		_, _ = db.InsertOneInto("shopping_cart_history", history, nil) // *** FIX: Added nil argument ***
	}

	// Log the "clear" action for the entire cart
	history := models.ShoppingCartHistory{
		ID:          primitive.NewObjectID(),
		CartID:      cart.ID,
		UserID:      user.ID,
		Action:      models.CartActionClear,
		ItemID:      nil,
		OldQuantity: nil,
		NewQuantity: nil,
		Price:       nil, // Price is irrelevant for a whole cart clear
		OccurredAt:  time.Now(),
		ChangedBy:   "user",
	}
	_, _ = db.InsertOneInto("shopping_cart_history", history, nil) // *** FIX: Added nil argument ***

	// Clear items and reset total cost
	cart.Items = []models.ShoppingCartItem{}
	cart.TotalCost = 0.0
	cart.UpdatedAt = time.Now()
	_, err = db.UpdateOneIn("shopping_carts", bson.M{"_id": cart.ID}, bson.M{"$set": cart})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.OK(w)
}

// GetCartHistory retrieves the history of changes to the user's cart
// @Summary Fetch cart history
// @Description Retrieves the history of changes made to the user's cart, sorted by most recent
// @Tags ShoppingCart
// @Accept json
// @Produce json
// @Success 200 {array} models.ShoppingCartHistory "List of cart history entries"
// @Failure 401 {string} string "Unauthorized"
// @Failure 500 {string} string "Internal server error"
// @Router /cart/history [get]
func GetCartHistory(w http.ResponseWriter, r *http.Request) {

	user := middleware.GetCurrentUser(r.Context())
	if user == nil {
		respond.UnauthorizedWithText(w)
		return
	}

	cart, err := db.FindOneDecodedIn[models.ShoppingCart]("shopping_carts", bson.M{"userID": user.ID})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	if cart == nil {
		respond.JSON(w, http.StatusOK, []models.ShoppingCartHistory{})
		return
	}

	opts := options.Find().SetSort(bson.D{{Key: "occurredAt", Value: -1}})
	history, err := db.FindManyDecodedIn[models.ShoppingCartHistory]("shopping_cart_history", bson.M{"cartID": cart.ID}, opts)
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.JSON(w, http.StatusOK, history)
}
func AddItemToCart(w http.ResponseWriter, r *http.Request) {
	log.Printf("entered additemtocart")

	user := middleware.GetCurrentUser(r.Context())
	if user == nil {
		respond.UnauthorizedWithText(w)
		return
	}

	var req struct {
		ProductID string `json:"productID"`
		Quantity  int    `json:"quantity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ProductID == "" || req.Quantity <= 0 {
		respond.BadRequest(w, "Invalid input")
		return
	}

	productOID, err := primitive.ObjectIDFromHex(req.ProductID)
	if err != nil {
		respond.BadRequest(w, "Generic_Invalid_ProductID")
		return
	}

	product, err := db.FindOneDecodedIn[models.Product]("products", bson.M{"_id": productOID, "active": true})
	if err != nil || product == nil {
		respond.BadRequest(w, "Cart_NotFound_Or_Inactive_Product")
		return
	}
	currentProductPrice := product.Price

	if product.InStock <= 0 {
		respond.BadRequest(w, "Out_Of_Stock")
		return
	}

	cart, err := db.FindOneDecodedIn[models.ShoppingCart]("shopping_carts", bson.M{"userID": user.ID})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	if cart == nil {
		cart = &models.ShoppingCart{
			ID:        primitive.NewObjectID(),
			UserID:    user.ID,
			Items:     []models.ShoppingCartItem{},
			UpdatedAt: time.Now(),
			TotalCost: 0.0,
		}
		if _, err := db.InsertOneInto("shopping_carts", cart, nil); err != nil {
			log.Printf("INSERTING SHOPPING CART")
			respond.ServerErrorWithText(w)
			return
		}
	}

	found := false
	for i := range cart.Items {
		item := &cart.Items[i]
		if item.ProductID == productOID && item.Active {
			found = true
			oldQty := item.Quantity
			totalRequested := oldQty + req.Quantity

			if totalRequested > product.InStock {
				item.Quantity = product.InStock
			} else {
				item.Quantity = totalRequested
			}
			newQty := item.Quantity

			history := models.ShoppingCartHistory{
				ID:          primitive.NewObjectID(),
				CartID:      cart.ID,
				UserID:      user.ID,
				Action:      models.CartActionUpdate,
				ItemID:      &productOID,
				OldQuantity: &oldQty,
				NewQuantity: &newQty,
				Price:       &currentProductPrice,
				OccurredAt:  time.Now(),
				ChangedBy:   "user",
			}
			_, _ = db.InsertOneInto("shopping_cart_history", history, nil)
			break
		}
	}

	if !found {
		qtyToAdd := req.Quantity
		if qtyToAdd > product.InStock {
			qtyToAdd = product.InStock
		}
		newItem := models.ShoppingCartItem{
			ID:        primitive.NewObjectID(),
			ProductID: productOID,
			Quantity:  qtyToAdd,
			AddedAt:   time.Now(),
			Active:    true,
		}
		cart.Items = append(cart.Items, newItem)

		history := models.ShoppingCartHistory{
			ID:          primitive.NewObjectID(),
			CartID:      cart.ID,
			UserID:      user.ID,
			Action:      models.CartActionAdd,
			ItemID:      &productOID,
			OldQuantity: nil,
			NewQuantity: &qtyToAdd,
			Price:       &currentProductPrice,
			OccurredAt:  time.Now(),
			ChangedBy:   "user",
		}
		_, _ = db.InsertOneInto("shopping_cart_history", history, nil)
	}

	// Only include products that still exist and are active
	allProductIDs := make([]primitive.ObjectID, 0, len(cart.Items))
	for _, item := range cart.Items {
		allProductIDs = append(allProductIDs, item.ProductID)
	}
	filter := bson.M{"_id": bson.M{"$in": allProductIDs}, "active": true}
	allProducts, err := db.FindManyDecodedIn[models.Product]("products", filter)
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}
	allProductMap := make(map[primitive.ObjectID]*models.Product)
	for i := range allProducts {
		allProductMap[allProducts[i].ID] = &allProducts[i]
	}

	updateCartTotal(cart, allProductMap)
	cart.UpdatedAt = time.Now()

	if _, err = db.UpdateOneIn("shopping_carts", bson.M{"_id": cart.ID}, bson.M{"$set": cart}); err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.OK(w)
}

func CheckoutProducts(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetCurrentUser(r.Context())
	if user == nil {
		respond.UnauthorizedWithText(w)
		return
	}

	// Load cart
	cart, err := db.FindOneDecodedIn[models.ShoppingCart]("shopping_carts", bson.M{"userID": user.ID})
	if err != nil || cart == nil {
		respond.BadRequest(w, "Cart not found")
		return
	}

	// Only include active items
	activeItems := []models.ShoppingCartItem{}
	productIDs := []primitive.ObjectID{}
	for _, item := range cart.Items {
		if item.Active {
			activeItems = append(activeItems, item)
			productIDs = append(productIDs, item.ProductID)
		}
	}
	if len(activeItems) == 0 {
		respond.BadRequest(w, "No active items in cart")
		return
	}

	// Fetch product details
	products, err := db.FindManyDecodedIn[models.Product]("products", bson.M{"_id": bson.M{"$in": productIDs}})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}
	productMap := make(map[primitive.ObjectID]*models.Product)
	for i := range products {
		productMap[products[i].ID] = &products[i]
	}

	// Set Stripe secret
	stripeKey, err := stripe_keys.GetActivePrivateStripeKey()
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}
	stripe.Key = stripeKey

	// Build line items & purchase snapshot
	lineItems := []*stripe.CheckoutSessionLineItemParams{}
	var purchased []models.PurchasedItem
	var total float64
	var currency string

	for _, item := range activeItems {
		prod := productMap[item.ProductID]
		if prod == nil || prod.InStock < item.Quantity {
			continue
		}

		if currency == "" {
			currency = string(prod.Currency)
		} else if currency != string(prod.Currency) {
			respond.BadRequest(w, "Multiple currencies not supported")
			return
		}

		unitCents := int64(math.Round(prod.Price * 100))
		if unitCents <= 0 {
			respond.BadRequest(w, "Invalid product price")
			return
		}

		lineItems = append(lineItems, &stripe.CheckoutSessionLineItemParams{
			PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
				Currency: stripe.String(string(prod.Currency)),
				ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
					Name: stripe.String(prod.Name),
					Metadata: map[string]string{
						"productID": prod.ID.Hex(),
						"sku":       prod.SKU,
					},
				},
				UnitAmount: stripe.Int64(unitCents),
			},
			Quantity: stripe.Int64(int64(item.Quantity)),
		})

		purchased = append(purchased, models.PurchasedItem{
			ProductID: prod.ID,
			Name:      prod.Name,
			Quantity:  item.Quantity,
			UnitPrice: prod.Price,
			Currency:  string(prod.Currency),
		})
		total += prod.Price * float64(item.Quantity)
	}

	if len(lineItems) == 0 {
		respond.BadRequest(w, "No valid items to checkout")
		return
	}

	// Create Stripe checkout session
	params := &stripe.CheckoutSessionParams{
		PaymentMethodTypes: stripe.StringSlice([]string{"card"}),
		Mode:               stripe.String(string(stripe.CheckoutSessionModePayment)),
		LineItems:          lineItems,
		SuccessURL:         stripe.String("http://localhost/api/cart/success?session_id={CHECKOUT_SESSION_ID}"),
		CancelURL:          stripe.String("http://localhost/cancel"),
		Metadata:           map[string]string{"userID": user.ID.Hex()},
	}

	s, err := session.New(params)
	if err != nil {
		log.Printf("stripe session create error: %v", err)
		respond.BadRequest(w, fmt.Sprintf("Stripe session creation failed: %v", err))
		return
	}

	// Insert pending purchase record (store session id)
	now := time.Now()
	purchase := models.Purchase{
		ID:              primitive.NewObjectID(),
		UserID:          user.ID,
		Products:        purchased,
		TotalAmount:     total,
		Currency:        currency,
		StripeSessionID: s.ID,
		Status:          "pending",
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if _, err := db.InsertOneInto("purchases", purchase, bson.M{"stripeSessionID": purchase.StripeSessionID}); err != nil {
		log.Printf("failed to insert pending purchase: %v", err)
		respond.ServerErrorWithText(w)
		return
	}

	respond.JSON(w, http.StatusOK, map[string]string{
		"sessionId":  s.ID,
		"purchaseId": purchase.ID.Hex(),
	})
}

// StripeWebhook receives Stripe events and processes checkout.session.completed.
// Behavior:
// - verifies signature using active webhook secret from DB
// - idempotent: checks stripe_processed_sessions (sessionId) and skips if processed
// - reads user's cart, attempts atomic stock decrement per item
//   - if full qty available, decrement by qty
//   - if partial available, decrement by available and mark partial
//   - if none available, skip that item
//
// - creates a Purchase containing only actually purchased quantities
// - updates cart to subtract purchased quantities (leaves remaining items if any)
// - inserts processed session record
func StripeWebhook(w http.ResponseWriter, r *http.Request) {
	const MaxBodyBytes = int64(1 << 20) // 1MB
	r.Body = http.MaxBytesReader(w, r.Body, MaxBodyBytes)
	payload, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Request body too large", http.StatusRequestEntityTooLarge)
		return
	}

	secret, err := stripe_webhook.GetActiveWebhook()
	if err != nil {
		log.Printf("failed to get webhook secret: %v", err)
		respond.ServerErrorWithText(w)
		return
	}

	event, err := webhook.ConstructEvent(payload, r.Header.Get("Stripe-Signature"), secret)
	if err != nil {
		log.Printf("invalid stripe webhook signature: %v", err)
		http.Error(w, "Invalid webhook signature", http.StatusBadRequest)
		return
	}

	// Only handle completed sessions here
	if event.Type != "checkout.session.completed" {
		w.WriteHeader(http.StatusOK)
		return
	}

	var sess stripe.CheckoutSession
	if err := json.Unmarshal(event.Data.Raw, &sess); err != nil {
		log.Printf("unmarshal session failed: %v", err)
		http.Error(w, "Invalid session data", http.StatusBadRequest)
		return
	}

	sessionID := sess.ID
	if sessionID == "" {
		http.Error(w, "Missing session ID", http.StatusBadRequest)
		return
	}

	// idempotency: skip if we've already processed this session
	cnt, err := db.CountInCached("stripe_processed_sessions", bson.M{"sessionId": sessionID})
	if err == nil && cnt > 0 {
		w.WriteHeader(http.StatusOK)
		return
	}

	// parse user id from session metadata
	userHex := sess.Metadata["userID"]
	userOID, err := primitive.ObjectIDFromHex(userHex)
	if err != nil {
		log.Printf("invalid user id in session metadata: %v", err)
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// load cart
	cart, err := db.FindOneDecodedIn[models.ShoppingCart]("shopping_carts", bson.M{"userID": userOID})
	if err != nil || cart == nil {
		log.Printf("cart not found for user %s", userHex)
		http.Error(w, "Cart not found", http.StatusBadRequest)
		return
	}

	// build product list for active items
	type workItem struct {
		Item       models.ShoppingCartItem
		Product    *models.Product
		PurchasedQ int
		RemainingQ int
	}
	work := make([]*workItem, 0, len(cart.Items))
	productIDs := make([]primitive.ObjectID, 0, len(cart.Items))
	for _, it := range cart.Items {
		if it.Active {
			productIDs = append(productIDs, it.ProductID)
		}
	}

	// fetch products
	products, err := db.FindManyDecodedIn[models.Product]("products", bson.M{"_id": bson.M{"$in": productIDs}})
	if err != nil {
		log.Printf("failed to fetch products: %v", err)
		respond.ServerErrorWithText(w)
		return
	}
	productMap := make(map[primitive.ObjectID]*models.Product)
	for i := range products {
		productMap[products[i].ID] = &products[i]
	}

	// prepare work items
	for _, it := range cart.Items {
		if !it.Active {
			continue
		}
		work = append(work, &workItem{
			Item:       it,
			Product:    productMap[it.ProductID],
			PurchasedQ: 0,
			RemainingQ: it.Quantity,
		})
	}

	var purchasedItems []models.PurchasedItem
	totalAmount := 0.0
	currency := ""

	// process each item: atomic update for full quantity, else attempt partial decrement
	for _, wi := range work {
		if wi.Product == nil {
			// product disappeared; skip
			continue
		}
		want := wi.Item.Quantity
		prodID := wi.Product.ID

		// try full decrement
		filter := bson.M{"_id": prodID, "inStock": bson.M{"$gte": want}}
		update := bson.M{"$inc": bson.M{"inStock": -want, "timesBought": want}}
		res, err := db.UpdateOneIn("products", filter, update)
		if err != nil {
			log.Printf("product update error for %s: %v", prodID.Hex(), err)
			continue
		}
		if res.ModifiedCount > 0 {
			// full quantity sold
			wi.PurchasedQ = want
			wi.RemainingQ = 0
		} else {
			// full not possible -> try read current stock
			curProd, err := db.FindOneDecodedIn[models.Product]("products", bson.M{"_id": prodID})
			if err != nil || curProd == nil {
				log.Printf("product lookup failed for partial: %s", prodID.Hex())
				continue
			}
			avail := curProd.InStock
			if avail <= 0 {
				// nothing available
				wi.PurchasedQ = 0
				wi.RemainingQ = want
				continue
			}

			// decrement by available (partial)
			filterPartial := bson.M{"_id": prodID, "inStock": bson.M{"$gte": avail}}
			updatePartial := bson.M{"$inc": bson.M{"inStock": -avail, "timesBought": avail}}
			res2, err := db.UpdateOneIn("products", filterPartial, updatePartial)
			if err != nil || res2.ModifiedCount == 0 {
				log.Printf("partial decrement failed for %s", prodID.Hex())
				continue
			}
			wi.PurchasedQ = avail
			wi.RemainingQ = want - avail
		}

		// record purchased quantity >0
		if wi.PurchasedQ > 0 {
			unitPrice := wi.Product.Price
			if currency == "" {
				currency = string(wi.Product.Currency)
			}
			purchasedItems = append(purchasedItems, models.PurchasedItem{
				ProductID: wi.Product.ID,
				Name:      wi.Product.Name,
				Quantity:  wi.PurchasedQ,
				UnitPrice: unitPrice,
				Currency:  currency,
			})
			totalAmount += unitPrice * float64(wi.PurchasedQ)
		}
	}

	// if nothing bought, skip inserting purchase but still mark session processed to avoid retries
	if len(purchasedItems) == 0 {
		_, _ = db.InsertOneInto("stripe_processed_sessions", bson.M{
			"sessionId":   sessionID,
			"processedAt": time.Now(),
			"note":        "no items available/processed",
		}, bson.M{"sessionId": sessionID})

		w.WriteHeader(http.StatusOK)
		return
	}

	// create Purchase record
	purchase := models.Purchase{
		ID:              primitive.NewObjectID(),
		UserID:          userOID,
		Products:        purchasedItems,
		TotalAmount:     totalAmount,
		Currency:        currency,
		StripeSessionID: sessionID,
		StripePaymentID: "",
		Status:          "paid",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	if sess.PaymentIntent != nil {
		purchase.StripePaymentID = sess.PaymentIntent.ID
	}

	if _, err := db.InsertOneInto("purchases", purchase, bson.M{"stripeSessionId": sessionID}); err != nil {
		log.Printf("failed to insert purchase: %v", err)
		respond.ServerErrorWithText(w)
		return
	}

	// mark processed session (idempotency)
	_, _ = db.InsertOneInto("stripe_processed_sessions", bson.M{
		"sessionId":   sessionID,
		"processedAt": time.Now(),
	}, bson.M{"sessionId": sessionID})

	// update cart: subtract purchased quantities (keep remaining items)
	remainingItems := make([]models.ShoppingCartItem, 0, len(cart.Items))
	for _, ci := range cart.Items {
		remaining := ci.Quantity
		// find matched workItem
		for _, wi := range work {
			if wi.Item.ID == ci.ID {
				remaining = wi.RemainingQ
				break
			}
		}
		if remaining > 0 {
			ci.Quantity = remaining
			remainingItems = append(remainingItems, ci)
		}
	}
	cart.Items = remainingItems
	cart.TotalCost = 0.0
	// recalc total cost from remaining items
	if len(cart.Items) > 0 {
		// fetch product prices for remaining items
		remIDs := make([]primitive.ObjectID, 0, len(cart.Items))
		for _, it := range cart.Items {
			remIDs = append(remIDs, it.ProductID)
		}
		prods, _ := db.FindManyDecodedIn[models.Product]("products", bson.M{"_id": bson.M{"$in": remIDs}})
		pm := make(map[primitive.ObjectID]*models.Product)
		for i := range prods {
			pm[prods[i].ID] = &prods[i]
		}
		for _, it := range cart.Items {
			if p := pm[it.ProductID]; p != nil {
				cart.TotalCost += p.Price * float64(it.Quantity)
			}
		}
	}
	cart.UpdatedAt = time.Now()
	_, _ = db.UpdateOneIn("shopping_carts", bson.M{"_id": cart.ID}, bson.M{"$set": cart})

	w.WriteHeader(http.StatusOK)
}

func CheckoutSuccessHandler(w http.ResponseWriter, r *http.Request) {
	sessionID := r.URL.Query().Get("session_id")
	if sessionID == "" {
		http.Redirect(w, r, "/profile", http.StatusSeeOther)
		return
	}

	// Find purchase by session id
	purchase, err := db.FindOneDecodedIn[models.Purchase]("purchases", bson.M{"stripeSessionID": sessionID})
	if err != nil || purchase == nil {
		http.Redirect(w, r, "/profile?error=purchase_not_found", http.StatusSeeOther)
		return
	}

	// If already paid, just redirect
	if purchase.Status == "paid" {
		http.Redirect(w, r, "/profile", http.StatusSeeOther)
		return
	}

	// Validate with Stripe (ensure private key loaded)
	stripeKey, err := stripe_keys.GetActivePrivateStripeKey()
	if err != nil {
		log.Printf("no stripe key: %v", err)
		http.Redirect(w, r, "/profile?error=stripe_key", http.StatusSeeOther)
		return
	}
	stripe.Key = stripeKey

	s, err := session.Get(sessionID, nil)
	if err != nil {
		log.Printf("stripe session get error: %v", err)
		http.Redirect(w, r, "/profile?error=session_lookup", http.StatusSeeOther)
		return
	}

	// Check payment status
	// Checkout Session uses PaymentStatus or PaymentIntent to determine finality
	if s.PaymentStatus != "paid" {
		// Not paid
		http.Redirect(w, r, "/profile?error=not_paid", http.StatusSeeOther)
		return
	}

	// Get payment intent id if available
	var paymentID string
	if s.PaymentIntent != nil {
		paymentID = s.PaymentIntent.ID
	}

	// Update purchase to paid
	purchase.Status = "paid"
	purchase.StripePaymentID = paymentID
	purchase.UpdatedAt = time.Now()
	if _, err := db.UpdateOneIn("purchases", bson.M{"_id": purchase.ID}, bson.M{"$set": purchase}); err != nil {
		log.Printf("failed to update purchase: %v", err)
		http.Redirect(w, r, "/profile?error=update_failed", http.StatusSeeOther)
		return
	}

	// Adjust inventory and timesBought
	for _, it := range purchase.Products {
		// decrement inStock and increment timesBought
		_, _ = db.UpdateOneIn("products", bson.M{"_id": it.ProductID}, bson.M{
			"$inc": bson.M{"inStock": -it.Quantity, "timesBought": it.Quantity},
			"$set": bson.M{"updatedAt": time.Now()},
		})
	}

	// Clear user's cart
	_, _ = db.UpdateOneIn("shopping_carts", bson.M{"userID": purchase.UserID}, bson.M{
		"$set": bson.M{
			"items":     []models.ShoppingCartItem{},
			"totalCost": 0,
			"updatedAt": time.Now(),
		},
	})

	// Redirect to profile
	http.Redirect(w, r, "/profile?success=true", http.StatusSeeOther)
}
