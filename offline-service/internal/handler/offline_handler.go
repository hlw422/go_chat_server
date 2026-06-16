package handler

import (
	"context"

	"github.com/yourusername/chatserver/offline-service/internal/model"
	"github.com/yourusername/chatserver/offline-service/internal/service"
	pb "github.com/yourusername/chatserver/offline-service/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type OfflineHandler struct {
	pb.UnimplementedOfflineServiceServer
	service *service.OfflineService
}

func NewOfflineHandler(service *service.OfflineService) *OfflineHandler {
	return &OfflineHandler{service: service}
}

func (h *OfflineHandler) StoreOfflineMessage(ctx context.Context, req *pb.StoreOfflineMessageRequest) (*pb.EmptyResponse, error) {
	err := h.service.StoreOfflineMessage(ctx, req.UserId, req.MessageId, req.ConversationId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "store offline message failed: %v", err)
	}

	return &pb.EmptyResponse{}, nil
}

func (h *OfflineHandler) GetOfflineMessages(ctx context.Context, req *pb.GetOfflineMessagesRequest) (*pb.GetOfflineMessagesResponse, error) {
	messages, total, err := h.service.GetOfflineMessages(ctx, req.UserId, req.Limit)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "get offline messages failed: %v", err)
	}

	pbMessages := make([]*pb.OfflineMessage, len(messages))
	for i, m := range messages {
		pbMessages[i] = offlineMessageToProto(&m)
	}

	return &pb.GetOfflineMessagesResponse{
		Messages: pbMessages,
		Total:    total,
	}, nil
}

func (h *OfflineHandler) MarkAsDelivered(ctx context.Context, req *pb.MarkAsDeliveredRequest) (*pb.EmptyResponse, error) {
	err := h.service.MarkAsDelivered(ctx, req.UserId, req.MessageIds)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "mark as delivered failed: %v", err)
	}

	return &pb.EmptyResponse{}, nil
}

func (h *OfflineHandler) DeleteOldMessages(ctx context.Context, req *pb.DeleteOldMessagesRequest) (*pb.EmptyResponse, error) {
	err := h.service.DeleteOldMessages(ctx, req.DaysOld)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "delete old messages failed: %v", err)
	}

	return &pb.EmptyResponse{}, nil
}

func offlineMessageToProto(msg *model.OfflineMessage) *pb.OfflineMessage {
	return &pb.OfflineMessage{
		Id:             msg.ID.Hex(),
		UserId:         msg.UserID.Hex(),
		MessageId:      msg.MessageID.Hex(),
		ConversationId: msg.ConversationID.Hex(),
		Delivered:      msg.Delivered,
		CreatedAt:      msg.CreatedAt.Unix(),
	}
}
