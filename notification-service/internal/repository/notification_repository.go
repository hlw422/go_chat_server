package repository

import (
	"context"
	"time"

	"github.com/yourusername/chatserver/notification-service/internal/model"
	"github.com/yourusername/chatserver/shared/database"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type NotificationRepository struct {
	collection *mongo.Collection
}

func NewNotificationRepository(db *database.MongoDB) *NotificationRepository {
	repo := &NotificationRepository{
		collection: db.Collection("notifications"),
	}
	repo.ensureIndexes(context.Background())
	return repo
}

func (r *NotificationRepository) ensureIndexes(ctx context.Context) {
	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "user_id", Value: 1},
				{Key: "read", Value: 1},
			},
		},
		{
			Keys: bson.D{
				{Key: "created_at", Value: -1},
			},
		},
	}
	r.collection.Indexes().CreateMany(ctx, indexes)
}

func (r *NotificationRepository) Create(ctx context.Context, notification *model.Notification) error {
	notification.ID = primitive.NewObjectID()
	notification.CreatedAt = time.Now()
	notification.Read = false

	_, err := r.collection.InsertOne(ctx, notification)
	return err
}

func (r *NotificationRepository) FindByUser(ctx context.Context, userID primitive.ObjectID, limit, offset int32, unreadOnly bool) ([]model.Notification, int32, error) {
	filter := bson.M{"user_id": userID}
	if unreadOnly {
		filter["read"] = false
	}

	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	opts := options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}}).
		SetLimit(int64(limit)).
		SetSkip(int64(offset))

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var notifications []model.Notification
	if err := cursor.All(ctx, &notifications); err != nil {
		return nil, 0, err
	}

	return notifications, int32(total), nil
}

func (r *NotificationRepository) MarkAsRead(ctx context.Context, notificationID, userID primitive.ObjectID) error {
	filter := bson.M{
		"_id":     notificationID,
		"user_id": userID,
	}

	update := bson.M{
		"$set": bson.M{"read": true},
	}

	_, err := r.collection.UpdateOne(ctx, filter, update)
	return err
}

func (r *NotificationRepository) MarkAllAsRead(ctx context.Context, userID primitive.ObjectID) error {
	filter := bson.M{
		"user_id": userID,
		"read":    false,
	}

	update := bson.M{
		"$set": bson.M{"read": true},
	}

	_, err := r.collection.UpdateMany(ctx, filter, update)
	return err
}

func (r *NotificationRepository) CountUnread(ctx context.Context, userID primitive.ObjectID) (int32, error) {
	filter := bson.M{
		"user_id": userID,
		"read":    false,
	}

	count, err := r.collection.CountDocuments(ctx, filter)
	return int32(count), err
}
