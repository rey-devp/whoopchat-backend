package main

import (
	"context"
	"log"

	"backend-server/internal/config"
	"backend-server/internal/seed"
)

func main() {
	// Load configuration
	config.LoadConfig()

	// Connect to MongoDB
	db := config.ConnectDB()
	defer func() {
		if err := db.Client().Disconnect(context.TODO()); err != nil {
			log.Printf("Error disconnecting from MongoDB: %v", err)
		}
	}()

	// Run seeder
	if err := seed.SeedDB(db); err != nil {
		log.Fatalf("Error seeding database: %v", err)
	}

	log.Println("Database seeding completed!")
}
