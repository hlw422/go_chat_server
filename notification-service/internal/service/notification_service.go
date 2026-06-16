package service

import (
	"context"
	"errors"

	"github.com/yourusername/chatserver/notification-service/internal/model"
	"github.com/yourusername/chatserver/notification-service/internal/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type NotificationService struct {
	repo *repository.NotificationRepository
}

func NewNotificationService(repo *repository.NotificationRepository) *NotificationService {
	return &NotificationService{repo: repo}
}

func (s *NotificationService) CreateNotification(ctx context.Context, userID, notificationType, title, body, data string) (*model.Notification, error) {
	userObjID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, errors.New("invalid user id")
	}

	notification := &model.Notification{
		UserID: userObjID,
		Type:   notificationType,
		Title:  title,
		Body:   body,
		Data:   data,
	}

	if err := s.repo.Create(ctx, notification); err != nil {
		return nil, err
	}

	return notification, nil
}

func (s *NotificationService) GetNotifications(ctx context.Context, userID string, limit, offset int32, unreadOnly bool) ([]model.Notification, int32, error) {
	userObjID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, 0, errors.New("invalid user id")
	}

	if limit <= 0 {
		limit = 20
	}

	return s.repo.FindByUser(ctx, userObjID, limit, offset, unreadOnly)
}

func (s *NotificationService) MarkAsRead(ctx context.Context, notificationID, userID string) error {
	notifObjID, err := primitive.ObjectIDFromHex(notificationID)
	if err != nil {
		return errors.New("invalid notification id")
	}

	userObjID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return errors.New("invalid user id")
	}

	return s.repo.MarkAsRead(ctx, notifObjID, userObjID)
}

func (s *NotificationService) MarkAllAsRead(ctx context.Context, userID string) error {
	userObjID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return errors.New("invalid user id")
	}

	return s.repo.MarkAllAsRead(ctx, userObjID)
}

func (s *NotificationService) GetUnreadCount(ctx context.Context, userID string) (int32, error) {
	userObjID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return 0, errors.New("invalid user id")
	}

	return s.repo.CountUnread(ctx, userObjID)
}
