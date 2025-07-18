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

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetAllProducts(w http.ResponseWriter, r *http.Request) {
	page := db.QueryPage(r)
	limit := 20
	skip := (page - 1) * limit

	filter := bson.M{}
	total, err := db.CountInCached("products", filter)
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	opts := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(limit))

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

func GetNumberOfProductsInStore(w http.ResponseWriter, r *http.Request) {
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

func GetAllProductsBasicInfo(w http.ResponseWriter, r *http.Request) {
	page := db.QueryPage(r)
	limit := 20
	skip := (page - 1) * limit

	projection := bson.M{
		"_id":               1,
		"name":              1,
		"price":             1,
		"currency":          1,
		"inStock":           1,
		"active":            1,
		"lowestPrice30Days": 1,
	}

	total, err := db.CountInCached("products", bson.M{})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	opts := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(limit)).
		SetProjection(projection)

	products, err := db.FindManyDecodedIn[models.Product]("products", bson.M{}, opts)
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

func AddProduct(w http.ResponseWriter, r *http.Request) {
	if !middleware.UserHasPermission(r.Context(), "product:add") {
		respond.UnauthorizedWithText(w)
		return
	}
	var p models.Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil || p.SKU == "" || p.Name == "" {
		respond.BadRequest(w, "invalid input")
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

func GetAllProductsByPrice(w http.ResponseWriter, r *http.Request) {
	page := db.QueryPage(r)
	limit := 20
	skip := (page - 1) * limit

	sortOrder := r.URL.Query().Get("sort")
	order := -1
	if strings.ToLower(sortOrder) == "asc" {
		order = 1
	}

	projection := bson.M{
		"_id":               1,
		"name":              1,
		"price":             1,
		"currency":          1,
		"inStock":           1,
		"active":            1,
		"lowestPrice30Days": 1,
	}

	total, err := db.CountInCached("products", bson.M{})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	opts := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(limit)).
		SetProjection(projection).
		SetSort(bson.D{
			{Key: "price", Value: order},
		})

	products, err := db.FindManyDecodedIn[models.Product]("products", bson.M{}, opts)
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

func GetAllProductsByAge(w http.ResponseWriter, r *http.Request) {
	page := db.QueryPage(r)
	limit := 20
	skip := (page - 1) * limit

	sortOrder := r.URL.Query().Get("sort")
	order := -1
	if strings.ToLower(sortOrder) == "asc" {
		order = 1
	}

	projection := bson.M{
		"_id":               1,
		"name":              1,
		"price":             1,
		"currency":          1,
		"inStock":           1,
		"active":            1,
		"lowestPrice30Days": 1,
	}

	total, err := db.CountInCached("products", bson.M{})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	opts := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(limit)).
		SetProjection(projection).
		SetSort(bson.D{
			{Key: "createdAt", Value: order},
		})

	products, err := db.FindManyDecodedIn[models.Product]("products", bson.M{}, opts)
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

func GetAllProductsByBought(w http.ResponseWriter, r *http.Request) {
	page := db.QueryPage(r)
	limit := 20
	skip := (page - 1) * limit

	sortOrder := r.URL.Query().Get("sort")
	order := -1
	if strings.ToLower(sortOrder) == "asc" {
		order = 1
	}

	projection := bson.M{
		"_id":               1,
		"name":              1,
		"price":             1,
		"currency":          1,
		"inStock":           1,
		"active":            1,
		"lowestPrice30Days": 1,
	}

	total, err := db.CountInCached("products", bson.M{})
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	opts := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(limit)).
		SetProjection(projection).
		SetSort(bson.D{
			{Key: "timesBought", Value: order},
		})

	products, err := db.FindManyDecodedIn[models.Product]("products", bson.M{}, opts)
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
