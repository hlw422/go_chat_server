package handler

import (
	"context"

	"github.com/yourusername/chatserver/chat-service/internal/model"
	"github.com/yourusername/chatserver/chat-service/internal/service"
	pb "github.com/yourusername/chatserver/chat-service/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ChatHandler struct {
	pb.UnimplementedChatServiceServer
	service *service.ChatService
}

func NewChatHandler(service *service.ChatService) *ChatHandler {
	return &ChatHandler{service: service}
}

func (h *ChatHandler) CreateConversation(ctx context.Context, req *pb.CreateConversationRequest) (*pb.ConversationResponse, error) {
	conv, err := h.service.CreateConversation(ctx, req.Type, req.ParticipantIds, req.GroupName, req.GroupAvatar)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "create conversation failed: %v", err)
	}

	return &pb.ConversationResponse{
		Conversation: conversationToProto(conv),
	}, nil
}

func (h *ChatHandler) GetConversation(ctx context.Context, req *pb.GetConversationRequest) (*pb.ConversationResponse, error) {
	conv, err := h.service.GetConversation(ctx, req.ConversationId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "get conversation failed: %v", err)
	}

	return &pb.ConversationResponse{
		Conversation: conversationToProto(conv),
	}, nil
}

func (h *ChatHandler) ListConversations(ctx context.Context, req *pb.ListConversationsRequest) (*pb.ListConversationsResponse, error) {
	conversations, total, err := h.service.ListConversations(ctx, req.UserId, req.Limit, req.Offset)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list conversations failed: %v", err)
	}

	pbConversations := make([]*pb.Conversation, len(conversations))
	for i, c := range conversations {
		pbConversations[i] = conversationToProto(&c)
	}

	return &pb.ListConversationsResponse{
		Conversations: pbConversations,
		Total:         total,
	}, nil
}

func (h *ChatHandler) DeleteConversation(ctx context.Context, req *pb.DeleteConversationRequest) (*pb.EmptyResponse, error) {
	err := h.service.DeleteConversation(ctx, req.ConversationId, req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "delete conversation failed: %v", err)
	}

	return &pb.EmptyResponse{}, nil
}

func (h *ChatHandler) AddParticipant(ctx context.Context, req *pb.AddParticipantRequest) (*pb.ConversationResponse, error) {
	conv, err := h.service.AddParticipant(ctx, req.ConversationId, req.UserId, req.ParticipantId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "add participant failed: %v", err)
	}

	return &pb.ConversationResponse{
		Conversation: conversationToProto(conv),
	}, nil
}

func (h *ChatHandler) RemoveParticipant(ctx context.Context, req *pb.RemoveParticipantRequest) (*pb.ConversationResponse, error) {
	conv, err := h.service.RemoveParticipant(ctx, req.ConversationId, req.UserId, req.ParticipantId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "remove participant failed: %v", err)
	}

	return &pb.ConversationResponse{
		Conversation: conversationToProto(conv),
	}, nil
}

func conversationToProto(conv *model.Conversation) *pb.Conversation {
	participantIDs := make([]string, len(conv.ParticipantIDs))
	for i, p := range conv.ParticipantIDs {
		participantIDs[i] = p.Hex()
	}

	pbConv := &pb.Conversation{
		Id:             conv.ID.Hex(),
		Type:           conv.Type,
		ParticipantIds: participantIDs,
		GroupName:      conv.GroupName,
		GroupAvatar:    conv.GroupAvatar,
		CreatedAt:      conv.CreatedAt.Unix(),
	}

	if conv.LastMessage != nil {
		pbConv.LastMessage = &pb.MessagePreview{
			Content:   conv.LastMessage.Content,
			SenderId:  conv.LastMessage.SenderID,
			Timestamp: conv.LastMessage.Timestamp.Unix(),
		}
	}

	return pbConv
}
