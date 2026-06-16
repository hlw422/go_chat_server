package repository

import (
	"context"

	"github.com/yourusername/chatserver/message-service/internal/model"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type MessageRepositoryInterface interface {
	Create(ctx context.Context, msg *model.Message) (*model.Message, error)
	FindByID(ctx context.Context, id primitive.ObjectID) (*model.Message, error)
	FindByConversation(ctx context.Context, conversationID primitive.ObjectID, limit, offset int32, beforeID *primitive.ObjectID) ([]model.Message, int32, bool, error)
	Delete(ctx context.Context, id primitive.ObjectID) error
	UpdateStatus(ctx context.Context, id primitive.ObjectID, status string) (*model.Message, error)
}
