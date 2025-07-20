package cart

import (
	"backend/src/internal/db"
	"backend/src/internal/middleware"
	"backend/src/internal/models"
	"backend/src/internal/respond"
	"encoding/json"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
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

// GetCart retrieves the current active cart for the authenticated user
// @Summary Fetch the user's shopping cart
// @Description Retrieves the active shopping cart, including item details and total cost of selected (active) items
// @Tags ShoppingCart
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "Cart items with product details and total cost"
// @Failure 401 {string} string "Unauthorized"
// @Failure 500 {string} string "Internal server error"
// @Router /cart [get]
func GetCart(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetCurrentUser(r.Context())
	if user == nil {
		respond.UnauthorizedWithText(w)
		return
	}

	// Get or create cart
	cart, err := findOrCreateCart(user.ID)
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	// If cart has no items, return empty cart
	if len(cart.Items) == 0 {
		respond.JSON(w, http.StatusOK, map[string]interface{}{
			"items":       []interface{}{},
			"totalCost":   0.0,
			"itemCount":   0,
			"activeCount": 0,
		})
		return
	}

	// Collect all ProductIDs to fetch their details efficiently
	productIDs := make([]primitive.ObjectID, 0, len(cart.Items))
	for _, item := range cart.Items {
		productIDs = append(productIDs, item.ProductID)
	}

	// Fetch all relevant product details
	products, err := db.FindManyDecodedIn[models.Product]("products", bson.M{"_id": bson.M{"$in": productIDs}})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	// Create a map for quick lookup of product details by ID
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
		Active        bool               `json:"active"`        // Cart item active status
		ProductActive bool               `json:"productActive"` // Product active status
	}

	responseItems := make([]CartItemResponse, 0, len(cart.Items))
	validItems := make([]models.ShoppingCartItem, 0, len(cart.Items))
	activeCount := 0
	for _, item := range cart.Items {
		product, ok := productMap[item.ProductID]
		isProductActive := ok && product.Active
		itemResponse := CartItemResponse{
			ProductID:     item.ProductID,
			Name:          "Unavailable Product",
			Price:         0.0,
			Quantity:      item.Quantity,
			AddedAt:       item.AddedAt,
			Active:        item.Active,
			ProductActive: isProductActive,
		}
		if isProductActive {
			itemResponse.Name = product.Name
			itemResponse.Price = product.Price
			validItems = append(validItems, item)
			if item.Active {
				activeCount++
			}
		} else {
			// Log removal of inactive product to ShoppingCartHistory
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
		}
		responseItems = append(responseItems, itemResponse)
	}

	// Update cart to remove invalid items
	if len(validItems) < len(cart.Items) {
		cart.Items = validItems
		_, err = db.UpdateOneIn("shopping_carts", bson.M{"_id": cart.ID}, bson.M{"$set": bson.M{"items": cart.Items, "updatedAt": time.Now()}})
		if err != nil {
			respond.ServerErrorWithText(w)
			return
		}
	}

	updateCartTotal(cart, productMap)
	_, err = db.UpdateOneIn("shopping_carts", bson.M{"_id": cart.ID}, bson.M{"$set": bson.M{"totalCost": cart.TotalCost, "updatedAt": time.Now()}})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.JSON(w, http.StatusOK, map[string]interface{}{
		"items":       responseItems,
		"totalCost":   cart.TotalCost,
		"itemCount":   len(cart.Items),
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
// @Router /cart/toggle [patch]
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
	if product.InStock < req.Quantity {
		respond.BadRequest(w, "Insufficient_Stock")
		return
	}
	currentProductPrice := product.Price

	log.Printf("trying to find shoppingcart")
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
			item.Quantity += req.Quantity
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
		newItem := models.ShoppingCartItem{
			ID:        primitive.NewObjectID(),
			ProductID: productOID,
			Quantity:  req.Quantity,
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
			NewQuantity: &req.Quantity,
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
