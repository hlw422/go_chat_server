package service

import (
	"context"
	"errors"

	"github.com/yourusername/chatserver/message-service/internal/model"
	"github.com/yourusername/chatserver/message-service/internal/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type MessageService struct {
	repo repository.MessageRepositoryInterface
}

func NewMessageService(repo repository.MessageRepositoryInterface) *MessageService {
	return &MessageService{repo: repo}
}

func (s *MessageService) SendMessage(ctx context.Context, conversationID, senderID, msgType, content, mediaURL string) (*model.Message, error) {
	convObjID, err := primitive.ObjectIDFromHex(conversationID)
	if err != nil {
		return nil, errors.New("invalid conversation id")
	}

	senderObjID, err := primitive.ObjectIDFromHex(senderID)
	if err != nil {
		return nil, errors.New("invalid sender id")
	}

	validTypes := map[string]bool{
		"text": true, "image": true, "file": true, "audio": true, "video": true,
	}
	if !validTypes[msgType] {
		return nil, errors.New("invalid message type, must be text/image/file/audio/video")
	}

	msg := &model.Message{
		ConversationID: convObjID,
		SenderID:       senderObjID,
		Type:           msgType,
		Content:        content,
		MediaURL:       mediaURL,
	}

	return s.repo.Create(ctx, msg)
}

func (s *MessageService) GetMessages(ctx context.Context, conversationID string, limit, offset int32, beforeID string) ([]model.Message, int32, bool, error) {
	convObjID, err := primitive.ObjectIDFromHex(conversationID)
	if err != nil {
		return nil, 0, false, errors.New("invalid conversation id")
	}

	if limit <= 0 {
		limit = 20
	}

	var beforeObjID *primitive.ObjectID
	if beforeID != "" {
		objID, err := primitive.ObjectIDFromHex(beforeID)
		if err != nil {
			return nil, 0, false, errors.New("invalid before_id")
		}
		beforeObjID = &objID
	}

	return s.repo.FindByConversation(ctx, convObjID, limit, offset, beforeObjID)
}

func (s *MessageService) DeleteMessage(ctx context.Context, messageID, userID string) error {
	objID, err := primitive.ObjectIDFromHex(messageID)
	if err != nil {
		return errors.New("invalid message id")
	}

	msg, err := s.repo.FindByID(ctx, objID)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return errors.New("message not found")
		}
		return err
	}

	if msg.SenderID.Hex() != userID {
		return errors.New("only the sender can delete the message")
	}

	return s.repo.Delete(ctx, objID)
}

func (s *MessageService) UpdateMessageStatus(ctx context.Context, messageID, status string) (*model.Message, error) {
	objID, err := primitive.ObjectIDFromHex(messageID)
	if err != nil {
		return nil, errors.New("invalid message id")
	}

	if status != "delivered" && status != "read" {
		return nil, errors.New("invalid status, must be delivered or read")
	}

	return s.repo.UpdateStatus(ctx, objID, status)
}
