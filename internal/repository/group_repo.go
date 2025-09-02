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

type GroupRepository struct {
	groupColl   *mongo.Collection
	messageColl *mongo.Collection
}

func NewGroupRepository(db *mongo.Database) *GroupRepository {
	return &GroupRepository{
		groupColl:   db.Collection("groups"),
		messageColl: db.Collection("group_messages"),
	}
}

// CreateGroup membuat grup baru
func (r *GroupRepository) CreateGroup(group *model.Group) error {
	ctx := context.Background()

	if group.ID == "" {
		group.ID = primitive.NewObjectID().Hex()
	}
	if group.CreatedAt == 0 {
		group.CreatedAt = time.Now().Unix()
	}

	_, err := r.groupColl.InsertOne(ctx, group)
	return err
}

// GetGroupByID mengambil grup berdasarkan ID
func (r *GroupRepository) GetGroupByID(groupID string) (*model.Group, error) {
	ctx := context.Background()

	var group model.Group
	err := r.groupColl.FindOne(ctx, bson.M{"_id": groupID}).Decode(&group)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}

	return &group, nil
}

// GetUserGroups mengambil semua grup yang dimiliki user
func (r *GroupRepository) GetUserGroups(userID string) ([]model.Group, error) {
	ctx := context.Background()

	cursor, err := r.groupColl.Find(ctx, bson.M{"members": userID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var groups []model.Group
	if err = cursor.All(ctx, &groups); err != nil {
		return nil, err
	}

	return groups, nil
}

// AddMember menambahkan anggota ke grup
func (r *GroupRepository) AddMember(groupID, userID string) error {
	ctx := context.Background()

	update := bson.M{
		"$addToSet": bson.M{
			"members": userID,
		},
	}

	_, err := r.groupColl.UpdateOne(ctx, bson.M{"_id": groupID}, update)
	return err
}

// RemoveMember menghapus anggota dari grup
func (r *GroupRepository) RemoveMember(groupID, userID string) error {
	ctx := context.Background()

	update := bson.M{
		"$pull": bson.M{
			"members": userID,
		},
	}

	_, err := r.groupColl.UpdateOne(ctx, bson.M{"_id": groupID}, update)
	return err
}

// AddGroupMessage menambahkan pesan ke grup
func (r *GroupRepository) AddGroupMessage(msg *model.GroupMessage) error {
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

// GetGroupMessages mengambil pesan-pesan dalam grup
func (r *GroupRepository) GetGroupMessages(groupID string, limit int64) ([]model.GroupMessage, error) {
	ctx := context.Background()

	opts := options.Find().
		SetSort(bson.D{{Key: "timestamp", Value: -1}}).
		SetLimit(limit)

	cursor, err := r.messageColl.Find(ctx, bson.M{"group_id": groupID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var messages []model.GroupMessage
	if err = cursor.All(ctx, &messages); err != nil {
		return nil, err
	}

	return messages, nil
}

// UpdateGroupName memperbarui nama grup
func (r *GroupRepository) UpdateGroupName(groupID, newName string) error {
	ctx := context.Background()

	update := bson.M{
		"$set": bson.M{
			"name": newName,
		},
	}

	_, err := r.groupColl.UpdateOne(ctx, bson.M{"_id": groupID}, update)
	return err
}
