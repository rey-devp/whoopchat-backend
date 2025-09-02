package config

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Config menyimpan konfigurasi aplikasi
type Config struct {
	MongoURI  string
	DBName    string
	JWTSecret string
}

var AppConfig Config

// LoadConfig memuat konfigurasi dari file .env
func LoadConfig() {
	// Coba load dari root project
	if err := godotenv.Load(); err != nil {
		// Jika tidak ditemukan di root, coba load dari parent directory
		if err := godotenv.Load("../../.env"); err != nil {
			log.Println("Warning: .env file not found, using environment variables")
		}
	}

	AppConfig = Config{
		MongoURI:  os.Getenv("MONGO_URINE"),
		DBName:    os.Getenv("DB_NAME"),
		JWTSecret: os.Getenv("JWT_SECRET"),
	}

	// Validate required environment variables
	missingVars := []string{}
	if AppConfig.MongoURI == "" {
		missingVars = append(missingVars, "MONGO_URINE")
	}
	if AppConfig.DBName == "" {
		missingVars = append(missingVars, "DB_NAME")
	}
	if AppConfig.JWTSecret == "" {
		missingVars = append(missingVars, "JWT_SECRET")
	}

	if len(missingVars) > 0 {
		log.Printf("Missing required environment variables: %v\n", missingVars)
		log.Fatal("Please check your .env file or environment variables")
	}
}

// ConnectDB membuat koneksi ke MongoDB
func ConnectDB() *mongo.Database {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	log.Printf("Using database: %s", AppConfig.DBName)

	clientOptions := options.Client().ApplyURI(AppConfig.MongoURI)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Fatalf("Error connecting to MongoDB: %v", err)
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatalf("Error pinging MongoDB: %v", err)
	}

	log.Println("Successfully connected to MongoDB!")

	db := client.Database(AppConfig.DBName)
	return db
}
