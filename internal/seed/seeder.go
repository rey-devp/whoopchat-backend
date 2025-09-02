package seed

import (
	"context"
	"fmt"
	"log"
	"time"

	"backend-server/internal/model"
	"backend-server/pkg/utils"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// CreateIndexes membuat indeks yang diperlukan untuk setiap koleksi
func createIndexes(db *mongo.Database) error {
	ctx := context.Background()

	// Index untuk users collection
	_, err := db.Collection("users").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return err
	}

	// Index untuk messages collection
	_, err = db.Collection("messages").Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "chat_id", Value: 1},
				{Key: "timestamp", Value: -1},
			},
		},
		{
			Keys: bson.D{{Key: "sender_id", Value: 1}},
		},
	})
	if err != nil {
		return err
	}

	// Index untuk group_messages collection
	_, err = db.Collection("group_messages").Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "group_id", Value: 1},
				{Key: "timestamp", Value: -1},
			},
		},
		{
			Keys: bson.D{{Key: "sender_id", Value: 1}},
		},
	})
	if err != nil {
		return err
	}

	// Index untuk chats collection
	_, err = db.Collection("chats").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "participants", Value: 1}},
	})
	if err != nil {
		return err
	}

	// Index untuk groups collection
	_, err = db.Collection("groups").Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "members", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "name", Value: "text"}},
		},
	})
	if err != nil {
		return err
	}

	return nil
}

// Seed data untuk users
var users = []model.User{
	{
		ID:       "user1",
		Username: "john_doe",
		Email:    "john@example.com",
		Password: "password123", // akan di-hash
	},
	{
		ID:       "user2",
		Username: "jane_doe",
		Email:    "jane@example.com",
		Password: "password123", // akan di-hash
	},
	{
		ID:       "user3",
		Username: "bob_smith",
		Email:    "bob@example.com",
		Password: "password123", // akan di-hash
	},
	{
		ID:       "user4",
		Username: "alice_wonder",
		Email:    "alice@example.com",
		Password: "password123", // akan di-hash
	},
}

// Seed data untuk chats
var chats = []model.Chat{
	{
		ID:           "chat1",
		Participants: []string{"user1", "user2"},
		CreatedAt:    time.Now().Unix(),
	},
	{
		ID:           "chat2",
		Participants: []string{"user1", "user3"},
		CreatedAt:    time.Now().Unix(),
	},
}

// Seed data untuk messages
var messages = []model.Message{
	{
		ID:        "msg1",
		ChatID:    "chat1",
		SenderID:  "user1",
		Content:   "Hey Jane! How are you?",
		Timestamp: time.Now().Unix(),
	},
	{
		ID:        "msg2",
		ChatID:    "chat1",
		SenderID:  "user2",
		Content:   "Hi John! I'm good, thanks!",
		Timestamp: time.Now().Unix() + 60,
	},
	{
		ID:        "msg3",
		ChatID:    "chat2",
		SenderID:  "user1",
		Content:   "Hi Bob, got a minute?",
		Timestamp: time.Now().Unix(),
	},
}

// Seed data untuk groups
var groups = []model.Group{
	{
		ID:        "group1",
		Name:      "Project Team",
		Members:   []string{"user1", "user2", "user3"},
		CreatedAt: time.Now().Unix(),
	},
	{
		ID:        "group2",
		Name:      "Friends Group",
		Members:   []string{"user1", "user2", "user3", "user4"},
		CreatedAt: time.Now().Unix(),
	},
}

// Seed data untuk group messages
var groupMessages = []model.GroupMessage{
	{
		ID:        "gmsg1",
		GroupID:   "group1",
		SenderID:  "user1",
		Content:   "Welcome to the project team!",
		Timestamp: time.Now().Unix(),
	},
	{
		ID:        "gmsg2",
		GroupID:   "group1",
		SenderID:  "user2",
		Content:   "Thanks! Excited to work with everyone!",
		Timestamp: time.Now().Unix() + 60,
	},
	{
		ID:        "gmsg3",
		GroupID:   "group2",
		SenderID:  "user1",
		Content:   "Hey everyone! Welcome to our group!",
		Timestamp: time.Now().Unix(),
	},
}

// SeedDB melakukan seeding data ke database
func SeedDB(db *mongo.Database) error {
	log.Println("Starting database seeding process...")

	// Verify database connection
	ctx := context.Background()
	if err := db.Client().Ping(ctx, nil); err != nil {
		return fmt.Errorf("failed to connect to database: %v", err)
	}
	log.Println("Database connection verified")

	// Hash passwords untuk users
	log.Println("Hashing user passwords...")
	for i := range users {
		hashedPassword, err := utils.HashPassword(users[i].Password)
		if err != nil {
			return fmt.Errorf("failed to hash password for user %s: %v", users[i].Username, err)
		}
		users[i].Password = hashedPassword
	}

	// Collections yang akan di-seed
	collections := []struct {
		name string
		data interface{}
	}{
		{"users", users},
		{"chats", chats},
		{"messages", messages},
		{"groups", groups},
		{"group_messages", groupMessages},
	}

	// Drop dan insert data ke collections
	for _, coll := range collections {
		log.Printf("Processing collection: %s", coll.name)
		
		// Drop collection yang ada
		if err := db.Collection(coll.name).Drop(ctx); err != nil {
			log.Printf("Warning: Failed to drop collection %s: %v", coll.name, err)
		}

		// Convert data to interface slice
		dataSlice := toInterfaceSlice(coll.data)
		if len(dataSlice) > 0 {
			log.Printf("Inserting %d documents into %s", len(dataSlice), coll.name)
			
			result, err := db.Collection(coll.name).InsertMany(ctx, dataSlice)
			if err != nil {
				return fmt.Errorf("failed to insert data into %s: %v", coll.name, err)
			}
			
			log.Printf("Successfully inserted %d documents into %s", len(result.InsertedIDs), coll.name)
		} else {
			log.Printf("No data to insert for collection: %s", coll.name)
		}
	}

	// Create indexes after data insertion
	log.Println("Creating indexes...")
	if err := createIndexes(db); err != nil {
		return fmt.Errorf("failed to create indexes: %v", err)
	}

	// Verify data insertion
	log.Println("Verifying data insertion...")
	for _, coll := range collections {
		count, err := db.Collection(coll.name).CountDocuments(ctx, bson.M{})
		if err != nil {
			log.Printf("Warning: Failed to count documents in %s: %v", coll.name, err)
			continue
		}
		log.Printf("Collection %s has %d documents", coll.name, count)
	}

	log.Println("Database seeding completed successfully")
	return nil
}

// toInterfaceSlice mengkonversi slice apapun ke []interface{}
func toInterfaceSlice(slice interface{}) []interface{} {
	switch s := slice.(type) {
	case []model.User:
		result := make([]interface{}, len(s))
		for i, v := range s {
			result[i] = v
		}
		return result
	case []model.Chat:
		result := make([]interface{}, len(s))
		for i, v := range s {
			result[i] = v
		}
		return result
	case []model.Message:
		result := make([]interface{}, len(s))
		for i, v := range s {
			result[i] = v
		}
		return result
	case []model.Group:
		result := make([]interface{}, len(s))
		for i, v := range s {
			result[i] = v
		}
		return result
	case []model.GroupMessage:
		result := make([]interface{}, len(s))
		for i, v := range s {
			result[i] = v
		}
		return result
	default:
		return nil
	}
}
