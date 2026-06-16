package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/yourusername/chatserver/message-service/internal/model"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type MockMessageRepository struct {
	mock.Mock
}

func (m *MockMessageRepository) Create(ctx context.Context, msg *model.Message) (*model.Message, error) {
	args := m.Called(ctx, msg)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Message), args.Error(1)
}

func (m *MockMessageRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*model.Message, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Message), args.Error(1)
}

func (m *MockMessageRepository) FindByConversation(ctx context.Context, conversationID primitive.ObjectID, limit, offset int32, beforeID *primitive.ObjectID) ([]model.Message, int32, bool, error) {
	args := m.Called(ctx, conversationID, limit, offset, beforeID)
	return args.Get(0).([]model.Message), args.Get(1).(int32), args.Get(2).(bool), args.Error(3)
}

func (m *MockMessageRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockMessageRepository) UpdateStatus(ctx context.Context, id primitive.ObjectID, status string) (*model.Message, error) {
	args := m.Called(ctx, id, status)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Message), args.Error(1)
}

func TestSendMessage(t *testing.T) {
	mockRepo := new(MockMessageRepository)
	service := NewMessageService(mockRepo)

	convID := primitive.NewObjectID()
	senderID := primitive.NewObjectID()

	expectedMsg := &model.Message{
		ID:             primitive.NewObjectID(),
		ConversationID: convID,
		SenderID:       senderID,
		Type:           "text",
		Content:        "Hello, World!",
		Status:         "sent",
	}

	mockRepo.On("Create", mock.Anything, mock.Anything).Return(expectedMsg, nil)

	msg, err := service.SendMessage(context.Background(), convID.Hex(), senderID.Hex(), "text", "Hello, World!", "")

	assert.NoError(t, err)
	assert.Equal(t, expectedMsg.Content, msg.Content)
	assert.Equal(t, expectedMsg.Type, msg.Type)
	assert.Equal(t, expectedMsg.Status, msg.Status)
	mockRepo.AssertExpectations(t)
}

func TestSendMessageInvalidConversationID(t *testing.T) {
	mockRepo := new(MockMessageRepository)
	service := NewMessageService(mockRepo)

	_, err := service.SendMessage(context.Background(), "invalid-id", primitive.NewObjectID().Hex(), "text", "Hello", "")

	assert.Error(t, err)
	assert.Equal(t, "invalid conversation id", err.Error())
}

func TestSendMessageInvalidSenderID(t *testing.T) {
	mockRepo := new(MockMessageRepository)
	service := NewMessageService(mockRepo)

	_, err := service.SendMessage(context.Background(), primitive.NewObjectID().Hex(), "invalid-id", "text", "Hello", "")

	assert.Error(t, err)
	assert.Equal(t, "invalid sender id", err.Error())
}

func TestSendMessageInvalidType(t *testing.T) {
	mockRepo := new(MockMessageRepository)
	service := NewMessageService(mockRepo)

	_, err := service.SendMessage(context.Background(), primitive.NewObjectID().Hex(), primitive.NewObjectID().Hex(), "invalid", "Hello", "")

	assert.Error(t, err)
	assert.Equal(t, "invalid message type, must be text/image/file/audio/video", err.Error())
}

func TestGetMessages(t *testing.T) {
	mockRepo := new(MockMessageRepository)
	service := NewMessageService(mockRepo)

	convID := primitive.NewObjectID()
	expectedMessages := []model.Message{
		{ID: primitive.NewObjectID(), ConversationID: convID, Content: "Message 1"},
		{ID: primitive.NewObjectID(), ConversationID: convID, Content: "Message 2"},
	}

	mockRepo.On("FindByConversation", mock.Anything, convID, int32(20), int32(0), (*primitive.ObjectID)(nil)).Return(expectedMessages, int32(2), false, nil)

	messages, total, hasMore, err := service.GetMessages(context.Background(), convID.Hex(), 20, 0, "")

	assert.NoError(t, err)
	assert.Len(t, messages, 2)
	assert.Equal(t, int32(2), total)
	assert.False(t, hasMore)
	mockRepo.AssertExpectations(t)
}

func TestGetMessagesInvalidConversationID(t *testing.T) {
	mockRepo := new(MockMessageRepository)
	service := NewMessageService(mockRepo)

	_, _, _, err := service.GetMessages(context.Background(), "invalid-id", 20, 0, "")

	assert.Error(t, err)
	assert.Equal(t, "invalid conversation id", err.Error())
}

func TestGetMessagesDefaultLimit(t *testing.T) {
	mockRepo := new(MockMessageRepository)
	service := NewMessageService(mockRepo)

	convID := primitive.NewObjectID()
	expectedMessages := []model.Message{}

	mockRepo.On("FindByConversation", mock.Anything, convID, int32(20), int32(0), (*primitive.ObjectID)(nil)).Return(expectedMessages, int32(0), false, nil)

	_, _, _, err := service.GetMessages(context.Background(), convID.Hex(), 0, 0, "")

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestDeleteMessage(t *testing.T) {
	mockRepo := new(MockMessageRepository)
	service := NewMessageService(mockRepo)

	msgID := primitive.NewObjectID()
	userID := primitive.NewObjectID().Hex()

	existingMsg := &model.Message{
		ID:       msgID,
		SenderID: primitive.ObjectID{},
	}
	copy(existingMsg.SenderID[:], []byte(userID)[:12])

	// Use the actual hex of the sender ID for comparison
	existingMsg.SenderID, _ = primitive.ObjectIDFromHex(userID)

	mockRepo.On("FindByID", mock.Anything, msgID).Return(existingMsg, nil)
	mockRepo.On("Delete", mock.Anything, msgID).Return(nil)

	err := service.DeleteMessage(context.Background(), msgID.Hex(), userID)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestDeleteMessageNotFound(t *testing.T) {
	mockRepo := new(MockMessageRepository)
	service := NewMessageService(mockRepo)

	msgID := primitive.NewObjectID()

	mockRepo.On("FindByID", mock.Anything, msgID).Return(nil, mongo.ErrNoDocuments)

	err := service.DeleteMessage(context.Background(), msgID.Hex(), primitive.NewObjectID().Hex())

	assert.Error(t, err)
	assert.Equal(t, "message not found", err.Error())
}

func TestDeleteMessageUnauthorized(t *testing.T) {
	mockRepo := new(MockMessageRepository)
	service := NewMessageService(mockRepo)

	msgID := primitive.NewObjectID()
	senderID := primitive.NewObjectID()
	otherUserID := primitive.NewObjectID()

	existingMsg := &model.Message{
		ID:       msgID,
		SenderID: senderID,
	}

	mockRepo.On("FindByID", mock.Anything, msgID).Return(existingMsg, nil)

	err := service.DeleteMessage(context.Background(), msgID.Hex(), otherUserID.Hex())

	assert.Error(t, err)
	assert.Equal(t, "only the sender can delete the message", err.Error())
}

func TestUpdateMessageStatus(t *testing.T) {
	mockRepo := new(MockMessageRepository)
	service := NewMessageService(mockRepo)

	msgID := primitive.NewObjectID()
	expectedMsg := &model.Message{
		ID:     msgID,
		Status: "delivered",
	}

	mockRepo.On("UpdateStatus", mock.Anything, msgID, "delivered").Return(expectedMsg, nil)

	msg, err := service.UpdateMessageStatus(context.Background(), msgID.Hex(), "delivered")

	assert.NoError(t, err)
	assert.Equal(t, "delivered", msg.Status)
	mockRepo.AssertExpectations(t)
}

func TestUpdateMessageStatusInvalidStatus(t *testing.T) {
	mockRepo := new(MockMessageRepository)
	service := NewMessageService(mockRepo)

	_, err := service.UpdateMessageStatus(context.Background(), primitive.NewObjectID().Hex(), "invalid")

	assert.Error(t, err)
	assert.Equal(t, "invalid status, must be delivered or read", err.Error())
}

func TestUpdateMessageStatusInvalidID(t *testing.T) {
	mockRepo := new(MockMessageRepository)
	service := NewMessageService(mockRepo)

	_, err := service.UpdateMessageStatus(context.Background(), "invalid-id", "delivered")

	assert.Error(t, err)
	assert.Equal(t, "invalid message id", err.Error())
}
