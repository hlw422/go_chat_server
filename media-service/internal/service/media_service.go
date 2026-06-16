package service

import (
	"bytes"
	"context"
	"errors"
	"time"

	"github.com/yourusername/chatserver/media-service/internal/model"
	"github.com/yourusername/chatserver/media-service/internal/storage"
	"github.com/yourusername/chatserver/shared/database"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type MediaService struct {
	collection *mongo.Collection
	storage    storage.Storage
}

func NewMediaService(db *database.MongoDB, storage storage.Storage) *MediaService {
	return &MediaService{
		collection: db.Collection("media"),
		storage:    storage,
	}
}

func (s *MediaService) Upload(ctx context.Context, userID, filename, contentType string, data []byte) (*model.Media, error) {
	if userID == "" || filename == "" {
		return nil, errors.New("user_id and filename are required")
	}

	id := primitive.NewObjectID()
	key := id.Hex() + "/" + filename

	url, err := s.storage.Upload(ctx, key, bytes.NewReader(data), contentType)
	if err != nil {
		return nil, err
	}

	media := &model.Media{
		ID:          id,
		UserID:      userID,
		Filename:    filename,
		ContentType: contentType,
		Key:         key,
		Size:        int64(len(data)),
		CreatedAt:   time.Now(),
	}

	_, err = s.collection.InsertOne(ctx, media)
	if err != nil {
		_ = s.storage.Delete(ctx, key)
		return nil, err
	}

	_ = url
	return media, nil
}

func (s *MediaService) GetMedia(ctx context.Context, mediaID string) (*model.Media, error) {
	objID, err := primitive.ObjectIDFromHex(mediaID)
	if err != nil {
		return nil, errors.New("invalid media id")
	}

	var media model.Media
	err = s.collection.FindOne(ctx, bson.M{"_id": objID}).Decode(&media)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("media not found")
		}
		return nil, err
	}

	return &media, nil
}

func (s *MediaService) DeleteMedia(ctx context.Context, mediaID, userID string) error {
	objID, err := primitive.ObjectIDFromHex(mediaID)
	if err != nil {
		return errors.New("invalid media id")
	}

	var media model.Media
	err = s.collection.FindOne(ctx, bson.M{"_id": objID, "user_id": userID}).Decode(&media)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return errors.New("media not found or unauthorized")
		}
		return err
	}

	if err := s.storage.Delete(ctx, media.Key); err != nil {
		return err
	}

	_, err = s.collection.DeleteOne(ctx, bson.M{"_id": objID})
	return err
}
