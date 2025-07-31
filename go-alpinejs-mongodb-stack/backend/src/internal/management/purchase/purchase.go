package purchase

import (
	"backend/src/internal/db"
	"backend/src/internal/middleware"
	"backend/src/internal/models"
	"backend/src/internal/respond"
	"net/http"
	"strconv"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// -------------------------
// Admin: List users with purchases
// -------------------------
func PaginatedUsersWithPurchasesHandler(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetCurrentUser(r.Context())
	if user == nil {
		respond.UnauthorizedWithText(w)
		return
	}
	if !middleware.UserHasPermission(r.Context(), "purchase:manage") {
		respond.UnauthorizedWithText(w)
		return
	}
	page := db.QueryPage(r)
	limit := 20
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = v
		}
	}
	skip := (page - 1) * limit

	// Find distinct userIDs with latest purchase
	purchases, err := db.FindManyDecodedIn[models.Purchase]("purchases", bson.M{}, nil)
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	userMap := map[primitive.ObjectID]models.Purchase{}
	for _, p := range purchases {
		if existing, ok := userMap[p.UserID]; !ok || p.CreatedAt.After(existing.CreatedAt) {
			userMap[p.UserID] = p
		}
	}

	users := []map[string]interface{}{}
	count := 0
	for uid, p := range userMap {
		if count >= skip && count < skip+limit {
			users = append(users, map[string]interface{}{
				"userID":         uid.Hex(),
				"latestPurchase": p.CreatedAt,
			})
		}
		count++
	}

	respond.JSON(w, http.StatusOK, map[string]interface{}{
		"page":  page,
		"limit": limit,
		"users": users,
	})
}

// -------------------------
// Admin: Paginated purchases for a specific user
// -------------------------
func PaginatedPurchasesHandler(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetCurrentUser(r.Context())
	if user == nil {
		respond.UnauthorizedWithText(w)
		return
	}
	if !middleware.UserHasPermission(r.Context(), "purchase:manage") {
		respond.UnauthorizedWithText(w)
		return
	}
	userIDHex := r.URL.Query().Get("id")
	if userIDHex == "" {
		respond.BadRequest(w, "userID required")
		return
	}
	userID, err := primitive.ObjectIDFromHex(userIDHex)
	if err != nil {
		respond.BadRequest(w, "invalid userID")
		return
	}

	page := db.QueryPage(r)
	limit := 20
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = v
		}
	}
	skip := (page - 1) * limit

	filter := bson.M{"userID": userID}
	allPurchases, err := db.FindManyDecodedIn[models.Purchase]("purchases", filter)
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	// Sort descending by CreatedAt
	for i := 0; i < len(allPurchases)-1; i++ {
		for j := 0; j < len(allPurchases)-i-1; j++ {
			if allPurchases[j].CreatedAt.Before(allPurchases[j+1].CreatedAt) {
				allPurchases[j], allPurchases[j+1] = allPurchases[j+1], allPurchases[j]
			}
		}
	}

	end := skip + limit
	if end > len(allPurchases) {
		end = len(allPurchases)
	}
	purchases := allPurchases
	if skip < len(allPurchases) {
		purchases = allPurchases[skip:end]
	} else {
		purchases = []models.Purchase{}
	}

	respond.JSON(w, http.StatusOK, map[string]interface{}{
		"page":      page,
		"limit":     limit,
		"purchases": purchases,
	})
}

// -------------------------
// User: Paginated purchases for current user
// -------------------------
func PaginatedUsersPurchasesHandler(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetCurrentUser(r.Context())
	if user == nil {
		respond.UnauthorizedWithText(w)
		return
	}

	page := db.QueryPage(r)
	limit := 20
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = v
		}
	}
	skip := (page - 1) * limit

	filter := bson.M{"userID": user.ID}
	allPurchases, err := db.FindManyDecodedIn[models.Purchase]("purchases", filter)
	if err != nil {
		respond.ServerErrorWithText(w)
		return
	}

	// Sort descending by CreatedAt
	for i := 0; i < len(allPurchases)-1; i++ {
		for j := 0; j < len(allPurchases)-i-1; j++ {
			if allPurchases[j].CreatedAt.Before(allPurchases[j+1].CreatedAt) {
				allPurchases[j], allPurchases[j+1] = allPurchases[j+1], allPurchases[j]
			}
		}
	}

	end := skip + limit
	if end > len(allPurchases) {
		end = len(allPurchases)
	}
	purchases := allPurchases
	if skip < len(allPurchases) {
		purchases = allPurchases[skip:end]
	} else {
		purchases = []models.Purchase{}
	}

	respond.JSON(w, http.StatusOK, map[string]interface{}{
		"page":      page,
		"limit":     limit,
		"purchases": purchases,
	})
}
