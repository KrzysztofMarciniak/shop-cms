package db

import (
	"context"
	"log"
	"os"
	"time"

	"backend/src/internal/messages"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var MongoClient *mongo.Client

func ConnectMongo() error {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		return ErrMissingURI
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return err
	}

	// Test the connection
	if err := client.Ping(ctx, nil); err != nil {
		return err
	}

	log.Println("[mongo] Successfully connected to MongoDB")
	MongoClient = client
	return nil
}

// CheckConnection returns status, message, and error about MongoDB connection state
func CheckConnection() (messages.Status, messages.Message, error) {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		return messages.StatusUnknown, messages.MessageConfigFailed, ErrMissingURI
	}

	if MongoClient == nil {
		if err := ConnectMongo(); err != nil {
			return messages.StatusError, messages.MessageConnectionError, err
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := MongoClient.Ping(ctx, nil); err != nil {
		return messages.StatusError, messages.MessageConnectionError, err
	}

	return messages.StatusOK, messages.MessageConnected, nil
}

var ErrMissingURI = mongoConfigurationError("MONGO_URI environment variable not set")

type mongoConfigurationError string

func (e mongoConfigurationError) Error() string {
	return string(e)
}
