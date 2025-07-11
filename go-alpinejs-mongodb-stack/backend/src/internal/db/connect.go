package db

import (
	"context"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// ConnectDB connects to MongoDB and sets up the client.
func ConnectDB() {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		log.Fatal("MONGO_URI is required")
	}

	log.Println("Connecting to MongoDB...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	opts := options.Client().ApplyURI(uri)
	client, err := mongo.Connect(ctx, opts)
	if err != nil {
		log.Fatalf("MongoDB connection failed: %v", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		log.Fatalf("MongoDB ping failed: %v", err)
	}

	MongoClient = client
	log.Println("MongoDB connected")
}

// collection returns a reference to a collection by name.
func collection(name string) *mongo.Collection {
	dbName := os.Getenv("DB_NAME")
	return MongoClient.Database(dbName).Collection(name)
}

// InsertOneInto inserts a single document into the given collection.
func InsertOneInto(collectionName string, doc interface{}) (*mongo.InsertOneResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return collection(collectionName).InsertOne(ctx, doc)
}

// FindOneIn finds a single document matching a filter.
func FindOneIn(collectionName string, filter interface{}) *mongo.SingleResult {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return collection(collectionName).FindOne(ctx, filter)
}

// FindManyIn finds multiple documents matching a filter.
func FindManyIn(collectionName string, filter interface{}, opts ...*options.FindOptions) (*mongo.Cursor, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return collection(collectionName).Find(ctx, filter, opts...)
}

// UpdateOneIn updates a single document matching the filter.
func UpdateOneIn(collectionName string, filter interface{}, update interface{}) (*mongo.UpdateResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return collection(collectionName).UpdateOne(ctx, filter, update)
}

// DeleteOneFrom deletes a single document matching the filter.
func DeleteOneFrom(collectionName string, filter interface{}) (*mongo.DeleteResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return collection(collectionName).DeleteOne(ctx, filter)
}

// CountIn returns the count of documents matching a filter.
func CountIn(collectionName string, filter interface{}) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return collection(collectionName).CountDocuments(ctx, filter)
}
// UpdateManyIn updates multiple documents matching the filter.
func UpdateManyIn(collectionName string, filter interface{}, update interface{}) (*mongo.UpdateResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return collection(collectionName).UpdateMany(ctx, filter, update)
}
