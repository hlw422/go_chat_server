package repository

import (
	"context"

	"github.com/yourusername/chatserver/user-service/internal/model"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UserRepositoryInterface interface {
	Create(ctx context.Context, input model.CreateUserInput) (*model.User, error)
	FindByEmail(ctx context.Context, email string) (*model.User, error)
	FindByID(ctx context.Context, id primitive.ObjectID) (*model.User, error)
	Update(ctx context.Context, id primitive.ObjectID, input model.UpdateUserInput) (*model.User, error)
	Search(ctx context.Context, query string, limit, offset int32) ([]model.User, int32, error)
}
