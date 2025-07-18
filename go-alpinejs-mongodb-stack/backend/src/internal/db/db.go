package db

import (
	"backend/src/internal/cachekeys"
	"backend/src/internal/models"
	"backend/src/internal/startup"
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Package db provides simplified and cache-aware helpers for interacting with MongoDB.

var collectionKeys = make(map[string][]string)

func collection(name string) *mongo.Collection {
	return startup.Cfg.Client.Database(startup.Cfg.DBName).Collection(name)
}

func FindOneDecodedIn[T any](collectionName string, filter interface{}) (*T, error) {
	key := fmt.Sprintf("findone:%s:%x", collectionName, cachekeys.HashFilter(filter))
	if val, ok := startup.Cfg.Cache.Get(key); ok {
		return val.(*T), nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var result T
	err := collection(collectionName).FindOne(ctx, filter).Decode(&result)
	if err != nil {
		return nil, err
	}
	startup.Cfg.Cache.SetWithTTL(key, &result, 1, 10*time.Minute)
	collectionKeys[collectionName] = append(collectionKeys[collectionName], key)
	return &result, nil
}

func FindOneDecodedInSession(filter interface{}) (*models.Session, error) {
	return FindOneDecodedIn[models.Session]("sessions", filter)
}

func FindManyDecodedIn[T any](collectionName string, filter interface{}, opts ...*options.FindOptions) ([]T, error) {
	key := fmt.Sprintf("findmany:%s:%x", collectionName, cachekeys.HashFilter(filter))
	if val, ok := startup.Cfg.Cache.Get(key); ok {
		return val.([]T), nil
	}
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
	collectionKeys[collectionName] = append(collectionKeys[collectionName], key)
	return results, nil
}

func CountInCached(collectionName string, filter interface{}) (int64, error) {
	key := fmt.Sprintf("count:%s:%x", collectionName, cachekeys.HashFilter(filter))
	if val, ok := startup.Cfg.Cache.Get(key); ok {
		return val.(int64), nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	count, err := collection(collectionName).CountDocuments(ctx, filter)
	if err != nil {
		return 0, err
	}
	startup.Cfg.Cache.SetWithTTL(key, count, 1, 5*time.Minute)
	collectionKeys[collectionName] = append(collectionKeys[collectionName], key)
	return count, nil
}

// invalidateCache removes all cached entries for a collection across FindOne, FindMany, and Count.
func invalidateCache(collectionName string) {
	for _, key := range collectionKeys[collectionName] {
		startup.Cfg.Cache.Del(key)
	}
	delete(collectionKeys, collectionName)
}

func InsertOneInto(collectionName string, doc interface{}, _ interface{}) (*mongo.InsertOneResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := collection(collectionName).InsertOne(ctx, doc)
	if err == nil {
		invalidateCache(collectionName)
	}
	return res, err
}

func InsertManyInto(collectionName string, docs []interface{}, _ interface{}) (*mongo.InsertManyResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := collection(collectionName).InsertMany(ctx, docs)
	if err == nil {
		invalidateCache(collectionName)
	}
	return res, err
}

func UpdateOneIn(collectionName string, filter, update interface{}) (*mongo.UpdateResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := collection(collectionName).UpdateOne(ctx, filter, update)
	if err == nil {
		invalidateCache(collectionName)
	}
	return res, err
}

func UpdateManyIn(collectionName string, filter interface{}, update interface{}) (*mongo.UpdateResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := collection(collectionName).UpdateMany(ctx, filter, update)
	if err == nil {
		invalidateCache(collectionName)
	}
	return res, err
}

func DeleteOneFrom(collectionName string, filter interface{}) (*mongo.DeleteResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := collection(collectionName).DeleteOne(ctx, filter)
	if err == nil {
		invalidateCache(collectionName)
	}
	return res, err
}

func DeleteManyFrom(collectionName string, filter interface{}) (*mongo.DeleteResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := collection(collectionName).DeleteMany(ctx, filter)
	if err == nil {
		invalidateCache(collectionName)
	}
	return res, err
}

func QueryPage(r *http.Request) int {
	p, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if p < 1 {
		return 1
	}
	return p
}
