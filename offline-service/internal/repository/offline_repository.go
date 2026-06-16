package repository

import (
	"context"
	"time"

	"github.com/yourusername/chatserver/offline-service/internal/model"
	"github.com/yourusername/chatserver/shared/database"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type OfflineRepository struct {
	collection *mongo.Collection
}

func NewOfflineRepository(db *database.MongoDB) *OfflineRepository {
	repo := &OfflineRepository{
		collection: db.Collection("offline_messages"),
	}
	repo.ensureIndexes(context.Background())
	return repo
}

func (r *OfflineRepository) ensureIndexes(ctx context.Context) {
	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "user_id", Value: 1},
				{Key: "delivered", Value: 1},
			},
		},
		{
			Keys: bson.D{
				{Key: "created_at", Value: 1},
			},
		},
	}
	r.collection.Indexes().CreateMany(ctx, indexes)
}

func (r *OfflineRepository) Store(ctx context.Context, msg *model.OfflineMessage) error {
	msg.ID = primitive.NewObjectID()
	msg.CreatedAt = time.Now()
	msg.Delivered = false

	_, err := r.collection.InsertOne(ctx, msg)
	return err
}

func (r *OfflineRepository) FindByUser(ctx context.Context, userID primitive.ObjectID, limit int32) ([]model.OfflineMessage, int32, error) {
	filter := bson.M{
		"user_id":    userID,
		"delivered":  false,
	}

	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	opts := options.Find().
		SetSort(bson.D{{Key: "created_at", Value: 1}}).
		SetLimit(int64(limit))

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var messages []model.OfflineMessage
	if err := cursor.All(ctx, &messages); err != nil {
		return nil, 0, err
	}

	return messages, int32(total), nil
}

func (r *OfflineRepository) MarkAsDelivered(ctx context.Context, userID primitive.ObjectID, messageIDs []primitive.ObjectID) error {
	filter := bson.M{
		"user_id":    userID,
		"message_id": bson.M{"$in": messageIDs},
	}

	update := bson.M{
		"$set": bson.M{"delivered": true},
	}

	_, err := r.collection.UpdateMany(ctx, filter, update)
	return err
}

func (r *OfflineRepository) DeleteOldMessages(ctx context.Context, daysOld int) error {
	cutoff := time.Now().AddDate(0, 0, -daysOld)
	filter := bson.M{
		"created_at": bson.M{"$lt": cutoff},
	}

	_, err := r.collection.DeleteMany(ctx, filter)
	return err
}
