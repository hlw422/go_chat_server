package repository

import (
	"context"
	"time"

	"github.com/yourusername/chatserver/chat-service/internal/model"
	"github.com/yourusername/chatserver/shared/database"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ConversationRepository struct {
	collection *mongo.Collection
}

func NewConversationRepository(db *database.MongoDB) *ConversationRepository {
	return &ConversationRepository{
		collection: db.Collection("conversations"),
	}
}

func (r *ConversationRepository) Create(ctx context.Context, conv *model.Conversation) (*model.Conversation, error) {
	conv.ID = primitive.NewObjectID()
	conv.CreatedAt = time.Now()

	_, err := r.collection.InsertOne(ctx, conv)
	if err != nil {
		return nil, err
	}

	return conv, nil
}

func (r *ConversationRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*model.Conversation, error) {
	var conv model.Conversation
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&conv)
	if err != nil {
		return nil, err
	}
	return &conv, nil
}

func (r *ConversationRepository) FindByParticipants(ctx context.Context, participantIDs []primitive.ObjectID) (*model.Conversation, error) {
	var conv model.Conversation
	err := r.collection.FindOne(ctx, bson.M{
		"type":            "single",
		"participant_ids": bson.M{"$all": participantIDs},
	}).Decode(&conv)
	if err != nil {
		return nil, err
	}
	return &conv, nil
}

func (r *ConversationRepository) ListByUser(ctx context.Context, userID primitive.ObjectID, limit, offset int32) ([]model.Conversation, int32, error) {
	filter := bson.M{"participant_ids": userID}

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

	var conversations []model.Conversation
	if err := cursor.All(ctx, &conversations); err != nil {
		return nil, 0, err
	}

	return conversations, int32(total), nil
}

func (r *ConversationRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (r *ConversationRepository) AddParticipant(ctx context.Context, id, userID primitive.ObjectID) (*model.Conversation, error) {
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var conv model.Conversation
	err := r.collection.FindOneAndUpdate(
		ctx,
		bson.M{"_id": id},
		bson.M{"$addToSet": bson.M{"participant_ids": userID}},
		opts,
	).Decode(&conv)
	if err != nil {
		return nil, err
	}
	return &conv, nil
}

func (r *ConversationRepository) RemoveParticipant(ctx context.Context, id, userID primitive.ObjectID) (*model.Conversation, error) {
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var conv model.Conversation
	err := r.collection.FindOneAndUpdate(
		ctx,
		bson.M{"_id": id},
		bson.M{"$pull": bson.M{"participant_ids": userID}},
		opts,
	).Decode(&conv)
	if err != nil {
		return nil, err
	}
	return &conv, nil
}
