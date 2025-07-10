package startup

import (
	"backend/src/internal/db"
	"context"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo"
)

// ExecuteStartup runs startup tasks in order
func ExecuteStartup() {
	tasks := []func(){
		MongoDBEmailUniqueIndex,
	}

	for _, task := range tasks {
		task()
	}
}

func MongoDBEmailUniqueIndex() {
	dbName := os.Getenv("DB_NAME")
	coll := db.MongoClient.Database(dbName).Collection("users")
	mod := mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := coll.Indexes().CreateOne(ctx, mod)
	if err != nil {
		log.Fatalf("Failed to create unique index on email: %v", err)
	}
}
