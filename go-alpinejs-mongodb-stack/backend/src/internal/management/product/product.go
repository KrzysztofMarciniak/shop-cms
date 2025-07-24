package product

import (
	"backend/src/internal/db"
	"backend/src/internal/middleware"
	"backend/src/internal/models"
	"backend/src/internal/respond"
	"encoding/json"
	"go.mongodb.org/mongo-driver/mongo/options"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/stripe/stripe-go/v82"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"strconv"
)

// GetAllProducts retrieves a paginated list of products with flexible sorting and filtering options
// @Summary Fetch products with pagination, sorting, and filtering
// @Description Retrieves a paginated list of products, allowing sorting by price, timesBought, or createdAt in ascending or descending order, and filtering by category and active status
// @Tags Products
// @Accept json
// @Produce json
// @Param page query int false "Page number, starting from 1 (default: 1)"
// @Param limit query int false "Items per page, range 1-100 (default: 20)"
// @Param sortBy query string false "Sort field: price, timesBought, createdAt (default: createdAt)"
// @Param sort query string false "Sort order: asc, desc (default: desc)"
// @Param category query string false "Filter by category"
// @Param active query int false "Filter by active status: 1 (active), 0 (inactive)"
// @Success 200 {object} map[string]interface{} "Paginated product list with metadata (items, page, limit, total)"
// @Failure 500 {string} string "Internal server error"
// @Router /products [get]
func GetAllProducts(w http.ResponseWriter, r *http.Request) {
	page := db.QueryPage(r)
	limitStr := r.URL.Query().Get("limit")
	sortBy := r.URL.Query().Get("sortBy")
	sortOrder := r.URL.Query().Get("sort")
	category := r.URL.Query().Get("category")
	activeStr := r.URL.Query().Get("active")

	// Set default limit and validate
	limit := 20
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}
	skip := (page - 1) * limit

	// Set sort order
	order := -1
	if strings.ToLower(sortOrder) == "asc" {
		order = 1
	}

	// Define sort field
	sortField := "createdAt" // Default sort field
	if sortBy == "price" || sortBy == "timesBought" {
		sortField = sortBy
	}

	// Build filter
	filter := bson.M{}
	if category != "" {
		filter["category"] = category
	}
	if activeStr == "1" {
		filter["active"] = true
	} else if activeStr == "0" {
		filter["active"] = false
	}

	projection := bson.M{
		"_id":               1,
		"name":              1,
		"price":             1,
		"currency":          1,
		"inStock":           1,
		"category":          1,
		"active":            1,
		"lowestPrice30Days": 1,
	}

	total, err := db.CountInCached("products", filter)
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	opts := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(limit)).
		SetProjection(projection)

	if sortBy != "" {
		opts = opts.SetSort(bson.D{{Key: sortField, Value: order}})
	}

	products, err := db.FindManyDecodedIn[models.Product]("products", filter, opts)
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	respond.JSON(w, http.StatusOK, map[string]interface{}{
		"items": products,
		"page":  page,
		"limit": limit,
		"total": total,
	})
}

func GetNumberOfActiveProductsInStore(w http.ResponseWriter, r *http.Request) {
	total, err := db.CountInCached("products", bson.M{"active": true})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}
	respond.JSON(w, http.StatusOK, map[string]int64{"count": total})
}

func GetInfoAboutProductByID(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		respond.BadRequest(w, "Product_InvalidID")
		return
	}
	product, err := db.FindOneDecodedIn[models.Product]("products", bson.M{"_id": oid})
	if err != nil {
		respond.OK(w)
		return
	}

	respond.JSON(w, http.StatusOK, product)
}

func GetHistoryByID(w http.ResponseWriter, r *http.Request) {
	if !middleware.UserHasPermission(r.Context(), "product:history:view") {
		respond.UnauthorizedWithText(w)
		return
	}

	id := r.URL.Query().Get("id")
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		respond.BadRequest(w, "Product_InvalidID")
		return
	}

	count, err := db.CountInCached("products", bson.M{"_id": oid})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}
	if count == 0 {
		respond.BadRequest(w, "Product_GetHistory_NotExists")
		return
	}

	opts := options.Find().SetSort(bson.D{
		{Key: "changedAt", Value: -1},
	})

	history, err := db.FindManyDecodedIn[models.ProductChangeHistory]("product_change_history", bson.M{"productID": oid}, opts)
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	if history == nil {
		history = []models.ProductChangeHistory{}
	}

	respond.JSON(w, http.StatusOK, history)
}

func AddProduct(w http.ResponseWriter, r *http.Request) {
	if !middleware.UserHasPermission(r.Context(), "product:add") {
		respond.UnauthorizedWithText(w)
		return
	}
	var p models.Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil || p.SKU == "" || p.Name == "" {
		respond.BadRequest(w, "Generic_Error_InvalidJSON")
		return
	}
	if p.SKU == "" {
		respond.BadRequest(w, "Product_SKU_REQUIRED")
		return
	}
	if p.Name == "" {
		respond.BadRequest(w, "Product_NAME_REQUIRED")
		return
	}
	if p.Currency == "" {
		respond.BadRequest(w, "Product_CURRENCY_REQUIRED")
		return
	}
	if len(p.Currency) != 3 || p.Currency != stripe.Currency(strings.ToLower(string(p.Currency))) {
		respond.BadRequest(w, "Products_Incorrect_Currency")
		return
	}
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()
	p.Active = true
	p.LowestPrice30Days = p.Price
	_, err := db.InsertOneInto("products", p, bson.M{"sku": p.SKU})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}
	respond.Created(w)
}

func UpdateProduct(w http.ResponseWriter, r *http.Request) {
	if !middleware.UserHasPermission(r.Context(), "product:edit") {
		respond.UnauthorizedWithText(w)
		return
	}

	var p models.Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil || p.ID.IsZero() {
		respond.BadRequest(w, "Product_InvalidUpate")
		return
	}

	existing, err := db.FindOneDecodedIn[models.Product]("products", bson.M{"_id": p.ID})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}
	if len(p.Currency) != 3 || p.Currency != stripe.Currency(strings.ToLower(string(p.Currency))) {
		respond.BadRequest(w, "Products_Incorrect_Currency")
		return
	}

	now := time.Now()
	p.UpdatedAt = now

	// Calculate lowest price in last 30 days
	thirtyDaysAgo := now.AddDate(0, 0, -30)
	historyFilter := bson.M{
		"productID": existing.ID,
		"field":     models.ProductHistoryPrice,
		"changedAt": bson.M{"$gte": thirtyDaysAgo},
	}
	opts := options.Find().SetSort(bson.D{
		{Key: "newValue", Value: 1},
	}).SetLimit(1)

	history, err := db.FindManyDecodedIn[models.ProductChangeHistory]("product_change_history", historyFilter, opts)
	lowestPrice := p.Price // Default to current price
	if err == nil && len(history) > 0 {
		if price, ok := history[0].NewValue.(float64); ok {
			lowestPrice = math.Min(lowestPrice, price)
		}
	}

	update := bson.M{
		"$set": bson.M{
			"name":              p.Name,
			"description":       p.Description,
			"category":          p.Category,
			"price":             p.Price,
			"currency":          p.Currency,
			"inStock":           p.InStock,
			"active":            p.Active,
			"updatedAt":         p.UpdatedAt,
			"lowestPrice30Days": lowestPrice,
		},
	}

	_, err = db.UpdateOneIn("products", bson.M{"sku": p.SKU}, update)
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	user := middleware.GetCurrentUser(r.Context())
	uid := ""
	if user != nil {
		uid = user.ID.Hex()
	}

	track := func(field models.ProductHistoryType, oldVal, newVal interface{}) *models.ProductChangeHistory {
		if oldVal != newVal {
			return &models.ProductChangeHistory{
				ProductID: existing.ID,
				Field:     field,
				OldValue:  oldVal,
				NewValue:  newVal,
				ChangedAt: now,
				ChangedBy: uid,
			}
		}
		return nil
	}

	changes := []*models.ProductChangeHistory{
		track(models.ProductHistoryName, existing.Name, p.Name),
		track(models.ProductHistoryDescription, existing.Description, p.Description),
		track(models.ProductHistoryCategory, existing.Category, p.Category),
		track(models.ProductHistoryPrice, existing.Price, p.Price),
		track(models.ProductHistoryStock, existing.InStock, p.InStock),
		track(models.ProductHistoryActive, existing.Active, p.Active),
	}

	historyChanges := make([]interface{}, 0, len(changes))
	for _, ch := range changes {
		if ch != nil {
			historyChanges = append(historyChanges, ch)
		}
	}

	for _, h := range historyChanges {
		_, _ = db.InsertOneInto("product_change_history", h, bson.M{"productID": h.(*models.ProductChangeHistory).ProductID})
	}

	respond.OK(w)
}

func DeleteProduct(w http.ResponseWriter, r *http.Request) {
	if !middleware.UserHasPermission(r.Context(), "product:delete") {
		respond.UnauthorizedWithText(w)
		return
	}
	var req struct {
		SKU string `json:"sku"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.SKU == "" {
		respond.BadRequest(w, "sku required")
		return
	}
	_, err := db.DeleteOneFrom("products", bson.M{"sku": req.SKU})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}
	respond.OK(w)
}

func UpdateLowestPrices() error {
	products, err := db.FindManyDecodedIn[models.Product]("products", bson.M{}, nil)
	if err != nil {
		return err
	}

	now := time.Now()
	thirtyDaysAgo := now.AddDate(0, 0, -30)

	for _, p := range products {
		historyFilter := bson.M{
			"productID": p.ID,
			"field":     models.ProductHistoryPrice,
			"changedAt": bson.M{"$gte": thirtyDaysAgo},
		}
		opts := options.Find().SetSort(bson.D{
			{Key: "newValue", Value: 1},
		}).SetLimit(1)

		history, err := db.FindManyDecodedIn[models.ProductChangeHistory]("product_change_history", historyFilter, opts)
		lowestPrice := p.Price
		if err == nil && len(history) > 0 {
			if price, ok := history[0].NewValue.(float64); ok {
				lowestPrice = math.Min(lowestPrice, price)
			}
		}

		update := bson.M{
			"$set": bson.M{
				"lowestPrice30Days": lowestPrice,
			},
		}
		_, err = db.UpdateOneIn("products", bson.M{"_id": p.ID}, update)
		if err != nil {
			return err
		}
	}
	return nil
}
