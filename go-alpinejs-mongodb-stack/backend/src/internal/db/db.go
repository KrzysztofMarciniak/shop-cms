package db

import (
	"backend/src/internal/cachekeys"
	"backend/src/internal/models"
	"backend/src/internal/startup"
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Package db provides simplified and cache-aware helpers for interacting with MongoDB.
//
// ─────────────────────────────────────────────────────────────────────────────
// COLLECTION ACCESS
//
// collection(name string) *mongo.Collection
// → Gets a handle to a named collection.
// Example:
//     col := collection("users")
//
// ─────────────────────────────────────────────────────────────────────────────
// FIND ONE (CACHED)
//
// FindOneDecodedIn[T any](collectionName string, filter interface{}) (*T, error)
// → Finds one document and caches the decoded result.
// Example:
//     user, err := FindOneDecodedIn[models.User]("users", bson.M{"email": "john@example.com"})
//
// ─────────────────────────────────────────────────────────────────────────────
// FIND ONE SESSION (CACHED)
//
// FindOneDecodedInSession(filter interface{}) (*models.Session, error)
// → Finds one session document and caches the decoded result.
// Example:
//     session, err := FindOneDecodedInSession(bson.M{"session_id": "some_session_id"})
// ─────────────────────────────────────────────────────────────────────────────
// FIND MANY (CACHED)
//
// FindManyDecodedIn[T any](collectionName string, filter interface{}, opts...) ([]T, error)
// → Finds multiple documents and caches the decoded slice.
// Example:
//     users, err := FindManyDecodedIn[models.User]("users", bson.M{"active": true})
//
// ─────────────────────────────────────────────────────────────────────────────
// COUNT (CACHED)
//
// CountInCached(collectionName string, filter interface{}) (int64, error)
// → Counts documents matching a filter and caches the result.
// Example:
//     count, err := CountInCached("users", bson.M{"active": true})
//
// ─────────────────────────────────────────────────────────────────────────────
// CACHE INVALIDATION
//
// InvalidateFindOneCache(collectionName, filter interface{})
// → Manually deletes cache for a single document lookup.
// Example:
//     invalidateFindOneCache("users", bson.M{"email": "john@example.com"})
//
// InvalidateFindManyCache(collectionName, filter interface{})
// → Manually deletes cache for a multi-document lookup.
// Example:
//     invalidateFindManyCache("users", bson.M{"active": true})
//
// ─────────────────────────────────────────────────────────────────────────────
// INSERT ONE (WITH CACHE INVALIDATION)
//
// InsertOneInto(collectionName string, doc interface{}, filterForCache interface{}) (*mongo.InsertOneResult, error)
// → Inserts one document and optionally invalidates cache for that filter.
// Example:
//     user := models.User{Name: "John"}
//     res, err := InsertOneInto("users", user, bson.M{"email": "john@example.com"})
//
// ─────────────────────────────────────────────────────────────────────────────
// INSERT MANY (WITH CACHE INVALIDATION)
//
// InsertManyInto(collectionName string, docs []interface{}, filterForCache interface{}) (*mongo.InsertManyResult, error)
// → Inserts multiple documents and invalidates cache for that filter.
// Example:
//     users := []interface{}{user1, user2}
//     res, err := InsertManyInto("users", users, bson.M{"active": true})
//
// ─────────────────────────────────────────────────────────────────────────────
// UPDATE ONE (WITH CACHE INVALIDATION)
//
// UpdateOneIn(collectionName string, filter interface{}, update interface{}) (*mongo.UpdateResult, error)
// → Updates one document and invalidates cache for that filter.
// Example:
//     res, err := UpdateOneIn("users", bson.M{"_id": id}, bson.M{"$set": bson.M{"active": true}})
//
// ─────────────────────────────────────────────────────────────────────────────
// UPDATE MANY (WITH CACHE INVALIDATION)
//
// UpdateManyIn(collectionName string, filter interface{}, update interface{}) (*mongo.UpdateResult, error)
// → Updates multiple documents and invalidates cache for that filter.
// Example:
//     res, err := UpdateManyIn("users", bson.M{"role": "guest"}, bson.M{"$set": bson.M{"active": false}})
//
// ─────────────────────────────────────────────────────────────────────────────
// DELETE ONE (WITH CACHE INVALIDATION)
//
// DeleteOneFrom(collectionName string, filter interface{}) (*mongo.DeleteResult, error)
// → Deletes one document and invalidates cache for that filter.
// Example:
//     res, err := DeleteOneFrom("users", bson.M{"_id": id})
//
// ─────────────────────────────────────────────────────────────────────────────
// DELETE MANY (WITH CACHE INVALIDATION)
//
// DeleteManyFrom(collectionName string, filter interface{}) (*mongo.DeleteResult, error)
// → Deletes multiple documents and invalidates cache for that filter.
// Example:
//     res, err := DeleteManyFrom("users", bson.M{"role": "banned"})

// collection returns a reference to a collection by name.
func collection(name string) *mongo.Collection {
	return startup.Cfg.Client.Database(startup.Cfg.DBName).Collection(name)
}

// FindOneDecodedIn retrieves one document, decodes into type T, and caches it.
func FindOneDecodedIn[T any](collectionName string, filter interface{}) (*T, error) {
	key := fmt.Sprintf("findone:%s:%x", collectionName, cachekeys.HashFilter(filter))
	if val, ok := startup.Cfg.Cache.Get(key); ok {
		fmt.Printf("CACHE HIT: FindOne, Collection: %s, Key: %s\n", collectionName, key)
		return val.(*T), nil
	}

	fmt.Printf("CACHE MISS: FindOne, Collection: %s, Key: %s\n", collectionName, key)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var result T
	err := collection(collectionName).FindOne(ctx, filter).Decode(&result)
	if err != nil {
		return nil, err
	}

	startup.Cfg.Cache.SetWithTTL(key, &result, 1, 10*time.Minute)
	return &result, nil
}

func FindOneDecodedInSession(filter interface{}) (*models.Session, error) {
	var collectionName = "sessions"
	key := fmt.Sprintf("findone:%s:%x", collectionName, cachekeys.HashFilter(filter))
	if val, ok := startup.Cfg.Cache.Get(key); ok {
		fmt.Printf("CACHE HIT: FindOneSession, Collection: %s, Key: %s\n", collectionName, key)
		return val.(*models.Session), nil
	}
	fmt.Printf("CACHE MISS: FindOneSession, Collection: %s, Key: %s\n", collectionName, key)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var result models.Session
	err := collection(collectionName).FindOne(ctx, filter).Decode(&result)
	if err != nil {
		return nil, err
	}
	startup.Cfg.Cache.SetWithTTL(key, &result, 1, 24*time.Hour)
	return &result, nil
}

func FindManyDecodedIn[T any](collectionName string, filter interface{}, opts ...*options.FindOptions) ([]T, error) {
	key := fmt.Sprintf("findmany:%s:%x", collectionName, cachekeys.HashFilter(filter))
	if val, ok := startup.Cfg.Cache.Get(key); ok {
		fmt.Printf("CACHE HIT: FindMany, Collection: %s, Key: %s\n", collectionName, key)
		return val.([]T), nil
	}
	fmt.Printf("CACHE MISS: FindMany, Collection: %s, Key: %s\n", collectionName, key)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cur, err := collection(collectionName).Find(ctx, filter, opts...)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var results []T
	if err := cur.All(ctx, &results); err != nil {
		return nil, err
	}

	startup.Cfg.Cache.SetWithTTL(key, results, 1, 10*time.Minute)
	return results, nil
}

func CountInCached(collectionName string, filter interface{}) (int64, error) {
	key := fmt.Sprintf("count:%s:%x", collectionName, cachekeys.HashFilter(filter))
	if val, ok := startup.Cfg.Cache.Get(key); ok {
		fmt.Printf("CACHE HIT: Count, Collection: %s, Key: %s\n", collectionName, key)
		return val.(int64), nil
	}
	fmt.Printf("CACHE MISS: Count, Collection: %s, Key: %s\n", collectionName, key)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	count, err := collection(collectionName).CountDocuments(ctx, filter)
	if err != nil {
		return 0, err
	}

	startup.Cfg.Cache.SetWithTTL(key, count, 1, 5*time.Minute)
	return count, nil
}
func invalidateFindOneCache(collectionName string, filter interface{}) {
	key := fmt.Sprintf("findone:%s:%x", collectionName, cachekeys.HashFilter(filter))
	startup.Cfg.Cache.Del(key)
}
func invalidateFindManyCache(collectionName string, filter interface{}) {
	key := fmt.Sprintf("findmany:%s:%x", collectionName, cachekeys.HashFilter(filter))
	startup.Cfg.Cache.Del(key)
}
func InsertOneInto(collectionName string, doc interface{}, filterForCache interface{}) (*mongo.InsertOneResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := collection(collectionName).InsertOne(ctx, doc)
	if err == nil && filterForCache != nil {
		invalidateFindOneCache(collectionName, filterForCache)
		invalidateFindManyCache(collectionName, filterForCache)
	}
	return res, err
}
func UpdateOneIn(collectionName string, filter, update interface{}) (*mongo.UpdateResult, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    res, err := collection(collectionName).UpdateOne(ctx, filter, update)
    if err == nil {
        invalidateFindOneCache(collectionName, filter)
        invalidateFindManyCache(collectionName, bson.M{}) 
    }
    return res, err
}
func DeleteOneFrom(collectionName string, filter interface{}) (*mongo.DeleteResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := collection(collectionName).DeleteOne(ctx, filter)
	if err == nil {
		invalidateFindOneCache(collectionName, bson.M{})  
		invalidateFindManyCache(collectionName, bson.M{})
	}
	return res, err
}
func InsertManyInto(collectionName string, docs []interface{}, filterForCache interface{}) (*mongo.InsertManyResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := collection(collectionName).InsertMany(ctx, docs)
	if err == nil && filterForCache != nil {
		invalidateFindOneCache(collectionName, filterForCache)
		invalidateFindManyCache(collectionName, filterForCache)
	}
	return res, err
}
func UpdateManyIn(collectionName string, filter interface{}, update interface{}) (*mongo.UpdateResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := collection(collectionName).UpdateMany(ctx, filter, update)
	if err == nil {
		invalidateFindOneCache(collectionName, bson.M{})  
		invalidateFindManyCache(collectionName, bson.M{})
	}
	return res, err
}
func DeleteManyFrom(collectionName string, filter interface{}) (*mongo.DeleteResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := collection(collectionName).DeleteMany(ctx, filter)
	if err == nil {
		invalidateFindOneCache(collectionName, bson.M{})  
		invalidateFindManyCache(collectionName, bson.M{})
	}
	return res, err
}
