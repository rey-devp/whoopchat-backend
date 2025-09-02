package repository

import (
	"context"
	"time"

	"backend-server/internal/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ChatRepository struct {
	chatColl    *mongo.Collection
	messageColl *mongo.Collection
}

func NewChatRepository(db *mongo.Database) *ChatRepository {
	return &ChatRepository{
		chatColl:    db.Collection("chats"),
		messageColl: db.Collection("messages"),
	}
}

func (r *ChatRepository) CreateChat(participants []string) (*model.Chat, error) {
	ctx := context.Background()

	// Check if chat already exists between these participants
	filter := bson.M{
		"participants": bson.M{
			"$all": participants,
			"$size": len(participants),
		},
	}

	var existingChat model.Chat
	err := r.chatColl.FindOne(ctx, filter).Decode(&existingChat)
	if err == nil {
		return &existingChat, nil
	} else if err != mongo.ErrNoDocuments {
		return nil, err
	}

	chat := &model.Chat{
		ID:           primitive.NewObjectID().Hex(),
		Participants: participants,
		CreatedAt:    time.Now().Unix(),
	}

	_, err = r.chatColl.InsertOne(ctx, chat)
	if err != nil {
		return nil, err
	}

	return chat, nil
}

func (r *ChatRepository) GetUserChats(userID string) ([]model.Chat, error) {
	ctx := context.Background()

	filter := bson.M{"participants": userID}
	cursor, err := r.chatColl.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var chats []model.Chat
	if err = cursor.All(ctx, &chats); err != nil {
		return nil, err
	}

	return chats, nil
}

func (r *ChatRepository) AddMessage(msg *model.Message) error {
	ctx := context.Background()

	if msg.ID == "" {
		msg.ID = primitive.NewObjectID().Hex()
	}
	if msg.Timestamp == 0 {
		msg.Timestamp = time.Now().Unix()
	}

	_, err := r.messageColl.InsertOne(ctx, msg)
	return err
}

func (r *ChatRepository) GetMessages(chatID string, limit int64) ([]model.Message, error) {
	ctx := context.Background()

	opts := options.Find().
		SetSort(bson.D{{Key: "timestamp", Value: -1}}).
		SetLimit(limit)

	cursor, err := r.messageColl.Find(ctx, bson.M{"chat_id": chatID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var messages []model.Message
	if err = cursor.All(ctx, &messages); err != nil {
		return nil, err
	}

	return messages, nil
}
