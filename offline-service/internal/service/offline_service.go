package service

import (
	"context"
	"errors"

	"github.com/yourusername/chatserver/offline-service/internal/model"
	"github.com/yourusername/chatserver/offline-service/internal/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type OfflineService struct {
	repo *repository.OfflineRepository
}

func NewOfflineService(repo *repository.OfflineRepository) *OfflineService {
	return &OfflineService{repo: repo}
}

func (s *OfflineService) StoreOfflineMessage(ctx context.Context, userID, messageID, conversationID string) error {
	userObjID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return errors.New("invalid user id")
	}

	msgObjID, err := primitive.ObjectIDFromHex(messageID)
	if err != nil {
		return errors.New("invalid message id")
	}

	convObjID, err := primitive.ObjectIDFromHex(conversationID)
	if err != nil {
		return errors.New("invalid conversation id")
	}

	msg := &model.OfflineMessage{
		UserID:         userObjID,
		MessageID:      msgObjID,
		ConversationID: convObjID,
	}

	return s.repo.Store(ctx, msg)
}

func (s *OfflineService) GetOfflineMessages(ctx context.Context, userID string, limit int32) ([]model.OfflineMessage, int32, error) {
	userObjID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, 0, errors.New("invalid user id")
	}

	if limit <= 0 {
		limit = 50
	}

	return s.repo.FindByUser(ctx, userObjID, limit)
}

func (s *OfflineService) MarkAsDelivered(ctx context.Context, userID string, messageIDs []string) error {
	userObjID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return errors.New("invalid user id")
	}

	msgObjIDs := make([]primitive.ObjectID, len(messageIDs))
	for i, id := range messageIDs {
		objID, err := primitive.ObjectIDFromHex(id)
		if err != nil {
			return errors.New("invalid message id")
		}
		msgObjIDs[i] = objID
	}

	return s.repo.MarkAsDelivered(ctx, userObjID, msgObjIDs)
}

func (s *OfflineService) DeleteOldMessages(ctx context.Context, daysOld int32) error {
	if daysOld <= 0 {
		return errors.New("days_old must be positive")
	}

	return s.repo.DeleteOldMessages(ctx, int(daysOld))
}
