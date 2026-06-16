package handler

import (
	"context"

	"github.com/yourusername/chatserver/notification-service/internal/model"
	"github.com/yourusername/chatserver/notification-service/internal/service"
	pb "github.com/yourusername/chatserver/notification-service/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type NotificationHandler struct {
	pb.UnimplementedNotificationServiceServer
	service *service.NotificationService
}

func NewNotificationHandler(service *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{service: service}
}

func (h *NotificationHandler) CreateNotification(ctx context.Context, req *pb.CreateNotificationRequest) (*pb.NotificationResponse, error) {
	notification, err := h.service.CreateNotification(ctx, req.UserId, req.Type, req.Title, req.Body, req.Data)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "create notification failed: %v", err)
	}

	return &pb.NotificationResponse{
		Notification: notificationToProto(notification),
	}, nil
}

func (h *NotificationHandler) GetNotifications(ctx context.Context, req *pb.GetNotificationsRequest) (*pb.GetNotificationsResponse, error) {
	notifications, total, err := h.service.GetNotifications(ctx, req.UserId, req.Limit, req.Offset, req.UnreadOnly)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "get notifications failed: %v", err)
	}

	pbNotifications := make([]*pb.Notification, len(notifications))
	for i, n := range notifications {
		pbNotifications[i] = notificationToProto(&n)
	}

	return &pb.GetNotificationsResponse{
		Notifications: pbNotifications,
		Total:         total,
	}, nil
}

func (h *NotificationHandler) MarkAsRead(ctx context.Context, req *pb.MarkAsReadRequest) (*pb.EmptyResponse, error) {
	err := h.service.MarkAsRead(ctx, req.NotificationId, req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "mark as read failed: %v", err)
	}

	return &pb.EmptyResponse{}, nil
}

func (h *NotificationHandler) MarkAllAsRead(ctx context.Context, req *pb.MarkAllAsReadRequest) (*pb.EmptyResponse, error) {
	err := h.service.MarkAllAsRead(ctx, req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "mark all as read failed: %v", err)
	}

	return &pb.EmptyResponse{}, nil
}

func (h *NotificationHandler) GetUnreadCount(ctx context.Context, req *pb.GetUnreadCountRequest) (*pb.UnreadCountResponse, error) {
	count, err := h.service.GetUnreadCount(ctx, req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "get unread count failed: %v", err)
	}

	return &pb.UnreadCountResponse{
		Count: count,
	}, nil
}

func notificationToProto(notification *model.Notification) *pb.Notification {
	return &pb.Notification{
		Id:        notification.ID.Hex(),
		UserId:    notification.UserID.Hex(),
		Type:      notification.Type,
		Title:     notification.Title,
		Body:      notification.Body,
		Data:      notification.Data,
		Read:      notification.Read,
		CreatedAt: notification.CreatedAt.Unix(),
	}
}
