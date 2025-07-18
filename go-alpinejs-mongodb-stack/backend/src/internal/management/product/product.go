package product

import (
	"backend/src/internal/db"
	"backend/src/internal/middleware"
	"backend/src/internal/models"
	"backend/src/internal/respond"
	"encoding/json"
	"net/http"
	"time"
	"go.mongodb.org/mongo-driver/mongo/options"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/bson"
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
		respond.BadRequest(w, "invalid id")
		return
	}

	product, err := db.FindOneDecodedIn[models.Product]("products", bson.M{"_id": oid})
	if err != nil {
		respond.OK(w)
		return
	}

	respond.JSON(w, http.StatusOK, product)
}
func GetAllProductsBasicInfo(w http.ResponseWriter, r *http.Request) {
	page := db.QueryPage(r)
	limit := 20
	skip := (page - 1) * limit

	projection := bson.M{
		"_id":      1,
		"name":     1,
		"price":    1,
		"currency": 1,
		"inStock":  1,
		"active":   1,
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
//GetAllProductsByPrice
//GetAllProductsByAge
//GetAllProductsByBought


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
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil || p.SKU == "" {
		respond.BadRequest(w, "invalid input")
		return
	}
	p.UpdatedAt = time.Now()
	update := bson.M{
		"$set": bson.M{
			"name":        p.Name,
			"description": p.Description,
			"category":    p.Category,
			"price":       p.Price,
			"currency":    p.Currency,
			"inStock":     p.InStock,
			"active":      p.Active,
			"updatedAt":   p.UpdatedAt,
		},
	}
	_, err := db.UpdateOneIn("products", bson.M{"sku": p.SKU}, update)
	if err != nil {
		respond.ServerErrorWithText(w)
		return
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

	projection := bson.M{
		"_id":      1,
		"name":     1,
		"price":    1,
		"currency": 1,
		"inStock":  1,
		"active":   1,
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
		SetSort(bson.D{{"price", -1}})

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

	projection := bson.M{
		"_id":      1,
		"name":     1,
		"price":    1,
		"currency": 1,
		"inStock":  1,
		"active":   1,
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
		SetSort(bson.D{{"createdAt", -1}})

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

	projection := bson.M{
		"_id":      1,
		"name":     1,
		"price":    1,
		"currency": 1,
		"inStock":  1,
		"active":   1,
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
		SetSort(bson.D{{"timesBought", -1}})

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
