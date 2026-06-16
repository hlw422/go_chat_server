package repository

import (
	"context"
	"time"

	"github.com/yourusername/chatserver/message-service/internal/model"
	"github.com/yourusername/chatserver/shared/database"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MessageRepository struct {
	collection *mongo.Collection
}

func NewMessageRepository(db *database.MongoDB) *MessageRepository {
	repo := &MessageRepository{
		collection: db.Collection("messages"),
	}
	repo.ensureIndexes(context.Background())
	return repo
}

func (r *MessageRepository) ensureIndexes(ctx context.Context) {
	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "conversation_id", Value: 1},
				{Key: "created_at", Value: -1},
			},
		},
		{
			Keys: bson.D{
				{Key: "conversation_id", Value: 1},
				{Key: "_id", Value: -1},
			},
		},
	}
	r.collection.Indexes().CreateMany(ctx, indexes)
}

func (r *MessageRepository) Create(ctx context.Context, msg *model.Message) (*model.Message, error) {
	msg.ID = primitive.NewObjectID()
	msg.CreatedAt = time.Now()
	if msg.Status == "" {
		msg.Status = "sent"
	}

	_, err := r.collection.InsertOne(ctx, msg)
	if err != nil {
		return nil, err
	}

	return msg, nil
}

func (r *MessageRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*model.Message, error) {
	var msg model.Message
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&msg)
	if err != nil {
		return nil, err
	}
	return &msg, nil
}

func (r *MessageRepository) FindByConversation(ctx context.Context, conversationID primitive.ObjectID, limit, offset int32, beforeID *primitive.ObjectID) ([]model.Message, int32, bool, error) {
	filter := bson.M{"conversation_id": conversationID}

	if beforeID != nil {
		filter["_id"] = bson.M{"$lt": *beforeID}
	}

	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, false, err
	}

	opts := options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}, {Key: "_id", Value: -1}}).
		SetLimit(int64(limit)).
		SetSkip(int64(offset))

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, false, err
	}
	defer cursor.Close(ctx)

	var messages []model.Message
	if err := cursor.All(ctx, &messages); err != nil {
		return nil, 0, false, err
	}

	hasMore := int32(total) > offset+limit

	return messages, int32(total), hasMore, nil
}

func (r *MessageRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (r *MessageRepository) UpdateStatus(ctx context.Context, id primitive.ObjectID, status string) (*model.Message, error) {
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var msg model.Message
	err := r.collection.FindOneAndUpdate(
		ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"status": status}},
		opts,
	).Decode(&msg)
	if err != nil {
		return nil, err
	}
	return &msg, nil
}
