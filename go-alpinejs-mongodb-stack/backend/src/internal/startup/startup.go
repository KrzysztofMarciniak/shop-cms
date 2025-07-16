package startup

import (
	"backend/src/internal/models"
	"context"
	"github.com/dgraph-io/ristretto"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
	"log"
	"os"
	"time"

	"encoding/gob"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func ExecuteStartup() {
	tasks := []func(){
		gobRegister,
		cacheENV,
		connectDB,
		insertPredefinedRoles,
		initRistrettoCache,
		mongoDBEmailUniqueIndex,
		createAdminAccount,
	}

	for _, task := range tasks {
		task()
	}
}
func gobRegister() {
	gob.Register(primitive.M{})
	gob.Register(time.Time{})
	gob.Register(primitive.ObjectID{})
}

var Cfg Config

type Config struct {
	MongoURI      string
	AdminPassword string
	AdminMail     string
	DBName        string
	Client        *mongo.Client
	Cache         *ristretto.Cache
}

func initRistrettoCache() {
	cache, err := ristretto.NewCache(&ristretto.Config{
		NumCounters: 1e7,               // track frequency of 10 million keys
		MaxCost:     200 * 1024 * 1024, // 200 MB max cost
		BufferItems: 64,
	})
	if err != nil {
		log.Fatalf("Failed to initialize cache: %v", err)
	}
	Cfg.Cache = cache
	log.Println("Ristretto cache initialized with 200MB capacity")
}

func cacheENV() {
	envVars := []struct {
		key   string
		value *string
	}{
		{"MONGO_URI", &Cfg.MongoURI},
		{"ADMIN_PASSWORD", &Cfg.AdminPassword},
		{"ADMIN_MAIL", &Cfg.AdminMail},
		{"DB_NAME", &Cfg.DBName},
	}

	for _, env := range envVars {
		*env.value = os.Getenv(env.key)
		if *env.value == "" {
			log.Fatalf("Missing env: %s", env.key)
		}
		log.Printf("CACHE: %s", env.key)
	}
}

// ConnectDB connects to MongoDB and sets up the client.
func connectDB() {
	log.Println("Connecting to MongoDB...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	opts := options.Client().ApplyURI(Cfg.MongoURI)
	client, err := mongo.Connect(ctx, opts)
	if err != nil {
		log.Fatalf("MongoDB connection failed: %v", err)
	}
	if err := client.Ping(ctx, nil); err != nil {
		log.Fatalf("MongoDB ping failed: %v", err)
	}
	Cfg.Client = client
	log.Println("MongoDB connected")
}
func mongoDBEmailUniqueIndex() {
	coll := Cfg.Client.Database(Cfg.DBName).Collection("users")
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
func createAdminAccount() {
	email := Cfg.AdminMail
	password := Cfg.AdminPassword
	dbName := Cfg.DBName

	if email == "" || password == "" || dbName == "" {
		log.Println("Missing required env variables; skipping admin creation.")
		return
	}

	coll := Cfg.Client.Database(Cfg.DBName).Collection("users")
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
		Roles:         []string{"admin"},
	}

	_, err = coll.InsertOne(ctx, admin)
	if err != nil {
		log.Fatalf("Failed to create admin account: %v", err)
	}

	log.Println("Admin account created.")
}

// generates Role{Name, Permissions[]} from AllPermissions
func roleMapFromPermissions() map[string]*models.Role {
	roleMap := map[string]*models.Role{}

	for _, perm := range models.AllPermissions {
		for _, role := range perm.Roles {
			if _, ok := roleMap[role]; !ok {
				roleMap[role] = &models.Role{Name: role}
			}
			roleMap[role].Permissions = append(roleMap[role].Permissions, perm.Name)
		}
	}
	return roleMap
}

func insertPredefinedRoles() {
	rolesColl := Cfg.Client.Database(Cfg.DBName).Collection("roles")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	for _, role := range roleMapFromPermissions() {
		filter := bson.M{"name": role.Name}
		update := bson.M{"$set": role}
		opts := options.Update().SetUpsert(true)
		_, err := rolesColl.UpdateOne(ctx, filter, update, opts)
		if err != nil {
			log.Printf("Failed to upsert role %s: %v", role.Name, err)
		} else {
			log.Printf("Inserted/updated role: %s", role.Name)
		}
	}
}
