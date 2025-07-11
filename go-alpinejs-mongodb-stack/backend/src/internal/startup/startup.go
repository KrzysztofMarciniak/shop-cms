package startup

import (
	"backend/src/internal/db"
	"backend/src/internal/models"
	"context"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
	"log"
	"os"
	"time"
)

func ExecuteStartup() {
	tasks := []func(){
		MongoDBEmailUniqueIndex,
		CreateAdminAccount,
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

func CreateAdminAccount() {
	email := os.Getenv("ADMIN_MAIL")
	password := os.Getenv("ADMIN_PASSWORD")

	if email == "" || password == "" {
		log.Println("Admin credentials not provided; skipping admin creation.")
		return
	}

	dbName := os.Getenv("DB_NAME")
	coll := db.MongoClient.Database(dbName).Collection("users")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	count, err := coll.CountDocuments(ctx, bson.M{"email": email})
	if err != nil {
		log.Fatalf("Error checking for admin account: %v", err)
	}
	if count > 0 {
		log.Println("Admin account already exists.")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("Failed to hash admin password: %v", err)
	}

	admin := models.User{
		FirstName:     "Admin",
		Surname:       "User",
		Email:         email,
		PasswordHash:  string(hash),
		EmailVerified: true,
		CreatedAt:     time.Now(),
	}

	_, err = coll.InsertOne(ctx, admin)
	if err != nil {
		log.Fatalf("Failed to create admin account: %v", err)
	}

	log.Println("Admin account created.")
}
