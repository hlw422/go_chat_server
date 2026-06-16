package service

import (
	"context"
	"errors"
	"sort"

	"github.com/yourusername/chatserver/chat-service/internal/model"
	"github.com/yourusername/chatserver/chat-service/internal/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type ChatService struct {
	repo *repository.ConversationRepository
}

func NewChatService(repo *repository.ConversationRepository) *ChatService {
	return &ChatService{repo: repo}
}

func (s *ChatService) CreateConversation(ctx context.Context, convType string, participantIDs []string, groupName, groupAvatar string) (*model.Conversation, error) {
	if convType != "single" && convType != "group" {
		return nil, errors.New("invalid conversation type, must be single or group")
	}

	if len(participantIDs) < 2 {
		return nil, errors.New("at least 2 participants required")
	}

	objIDs := make([]primitive.ObjectID, len(participantIDs))
	for i, id := range participantIDs {
		objID, err := primitive.ObjectIDFromHex(id)
		if err != nil {
			return nil, errors.New("invalid participant id: " + id)
		}
		objIDs[i] = objID
	}

	if convType == "single" {
		if len(participantIDs) != 2 {
			return nil, errors.New("single conversation requires exactly 2 participants")
		}

		sorted := make([]primitive.ObjectID, len(objIDs))
		copy(sorted, objIDs)
		sort.Slice(sorted, func(i, j int) bool {
			return sorted[i].Hex() < sorted[j].Hex()
		})

		existing, _ := s.repo.FindByParticipants(ctx, sorted)
		if existing != nil {
			return existing, nil
		}
	}

	conv := &model.Conversation{
		Type:           convType,
		ParticipantIDs: objIDs,
		GroupName:      groupName,
		GroupAvatar:    groupAvatar,
	}

	return s.repo.Create(ctx, conv)
}

func (s *ChatService) GetConversation(ctx context.Context, conversationID string) (*model.Conversation, error) {
	objID, err := primitive.ObjectIDFromHex(conversationID)
	if err != nil {
		return nil, errors.New("invalid conversation id")
	}

	conv, err := s.repo.FindByID(ctx, objID)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("conversation not found")
		}
		return nil, err
	}

	return conv, nil
}

func (s *ChatService) ListConversations(ctx context.Context, userID string, limit, offset int32) ([]model.Conversation, int32, error) {
	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, 0, errors.New("invalid user id")
	}

	if limit <= 0 {
		limit = 20
	}

	return s.repo.ListByUser(ctx, objID, limit, offset)
}

func (s *ChatService) DeleteConversation(ctx context.Context, conversationID, userID string) error {
	objID, err := primitive.ObjectIDFromHex(conversationID)
	if err != nil {
		return errors.New("invalid conversation id")
	}

	conv, err := s.repo.FindByID(ctx, objID)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return errors.New("conversation not found")
		}
		return err
	}

	isParticipant := false
	for _, p := range conv.ParticipantIDs {
		if p.Hex() == userID {
			isParticipant = true
			break
		}
	}
	if !isParticipant {
		return errors.New("user is not a participant of this conversation")
	}

	return s.repo.Delete(ctx, objID)
}

func (s *ChatService) AddParticipant(ctx context.Context, conversationID, userID, participantID string) (*model.Conversation, error) {
	convObjID, err := primitive.ObjectIDFromHex(conversationID)
	if err != nil {
		return nil, errors.New("invalid conversation id")
	}

	_, err = primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, errors.New("invalid user id")
	}

	partObjID, err := primitive.ObjectIDFromHex(participantID)
	if err != nil {
		return nil, errors.New("invalid participant id")
	}

	conv, err := s.repo.FindByID(ctx, convObjID)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("conversation not found")
		}
		return nil, err
	}

	if conv.Type != "group" {
		return nil, errors.New("can only add participants to group conversations")
	}

	isParticipant := false
	for _, p := range conv.ParticipantIDs {
		if p.Hex() == userID {
			isParticipant = true
			break
		}
	}
	if !isParticipant {
		return nil, errors.New("user is not a participant of this conversation")
	}

	return s.repo.AddParticipant(ctx, convObjID, partObjID)
}

func (s *ChatService) RemoveParticipant(ctx context.Context, conversationID, userID, participantID string) (*model.Conversation, error) {
	convObjID, err := primitive.ObjectIDFromHex(conversationID)
	if err != nil {
		return nil, errors.New("invalid conversation id")
	}

	_, err = primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, errors.New("invalid user id")
	}

	partObjID, err := primitive.ObjectIDFromHex(participantID)
	if err != nil {
		return nil, errors.New("invalid participant id")
	}

	conv, err := s.repo.FindByID(ctx, convObjID)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("conversation not found")
		}
		return nil, err
	}

	if conv.Type != "group" {
		return nil, errors.New("can only remove participants from group conversations")
	}

	isParticipant := false
	for _, p := range conv.ParticipantIDs {
		if p.Hex() == userID {
			isParticipant = true
			break
		}
	}
	if !isParticipant {
		return nil, errors.New("user is not a participant of this conversation")
	}

	return s.repo.RemoveParticipant(ctx, convObjID, partObjID)
}
