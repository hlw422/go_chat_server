package handler

import (
	"context"

	"github.com/yourusername/chatserver/message-service/internal/model"
	"github.com/yourusername/chatserver/message-service/internal/service"
	pb "github.com/yourusername/chatserver/message-service/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type MessageHandler struct {
	pb.UnimplementedMessageServiceServer
	service *service.MessageService
}

func NewMessageHandler(service *service.MessageService) *MessageHandler {
	return &MessageHandler{service: service}
}

func (h *MessageHandler) SendMessage(ctx context.Context, req *pb.SendMessageRequest) (*pb.MessageResponse, error) {
	msg, err := h.service.SendMessage(ctx, req.ConversationId, req.SenderId, req.Type, req.Content, req.MediaUrl)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "send message failed: %v", err)
	}

	return &pb.MessageResponse{
		Message: messageToProto(msg),
	}, nil
}

func (h *MessageHandler) GetMessages(ctx context.Context, req *pb.GetMessagesRequest) (*pb.GetMessagesResponse, error) {
	messages, total, hasMore, err := h.service.GetMessages(ctx, req.ConversationId, req.Limit, req.Offset, req.BeforeId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "get messages failed: %v", err)
	}

	pbMessages := make([]*pb.Message, len(messages))
	for i, m := range messages {
		pbMessages[i] = messageToProto(&m)
	}

	return &pb.GetMessagesResponse{
		Messages: pbMessages,
		Total:    total,
		HasMore:  hasMore,
	}, nil
}

func (h *MessageHandler) DeleteMessage(ctx context.Context, req *pb.DeleteMessageRequest) (*pb.EmptyResponse, error) {
	err := h.service.DeleteMessage(ctx, req.MessageId, req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "delete message failed: %v", err)
	}

	return &pb.EmptyResponse{}, nil
}

func (h *MessageHandler) UpdateMessageStatus(ctx context.Context, req *pb.UpdateMessageStatusRequest) (*pb.MessageResponse, error) {
	msg, err := h.service.UpdateMessageStatus(ctx, req.MessageId, req.Status)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "update message status failed: %v", err)
	}

	return &pb.MessageResponse{
		Message: messageToProto(msg),
	}, nil
}

func messageToProto(msg *model.Message) *pb.Message {
	return &pb.Message{
		Id:             msg.ID.Hex(),
		ConversationId: msg.ConversationID.Hex(),
		SenderId:       msg.SenderID.Hex(),
		Type:           msg.Type,
		Content:        msg.Content,
		MediaUrl:       msg.MediaURL,
		Status:         msg.Status,
		CreatedAt:      msg.CreatedAt.Unix(),
	}
}
