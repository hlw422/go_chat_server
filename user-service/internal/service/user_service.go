package service

import (
	"context"
	"errors"

	"github.com/yourusername/chatserver/shared/auth"
	"github.com/yourusername/chatserver/user-service/internal/model"
	"github.com/yourusername/chatserver/user-service/internal/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo       repository.UserRepositoryInterface
	jwtManager *auth.JWTManager
}

func NewUserService(repo repository.UserRepositoryInterface, jwtManager *auth.JWTManager) *UserService {
	return &UserService{
		repo:       repo,
		jwtManager: jwtManager,
	}
}

func (s *UserService) Register(ctx context.Context, username, email, password string) (*model.User, error) {
	existing, _ := s.repo.FindByEmail(ctx, email)
	if existing != nil {
		return nil, errors.New("email already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	return s.repo.Create(ctx, model.CreateUserInput{
		Username: username,
		Email:    email,
		Password: string(hashedPassword),
	})
}

func (s *UserService) Login(ctx context.Context, email, password string) (string, *model.User, error) {
	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return "", nil, errors.New("invalid credentials")
		}
		return "", nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", nil, errors.New("invalid credentials")
	}

	token, err := s.jwtManager.Generate(user.ID.Hex(), user.Username)
	if err != nil {
		return "", nil, err
	}

	user, _ = s.repo.Update(ctx, user.ID, model.UpdateUserInput{
		Status: stringPtr("online"),
	})

	return token, user, nil
}

func (s *UserService) GetUser(ctx context.Context, id string) (*model.User, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.New("invalid user id")
	}

	return s.repo.FindByID(ctx, objectID)
}

func (s *UserService) UpdateUser(ctx context.Context, id string, input model.UpdateUserInput) (*model.User, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.New("invalid user id")
	}

	return s.repo.Update(ctx, objectID, input)
}

func (s *UserService) SearchUsers(ctx context.Context, query string, limit, offset int32) ([]model.User, int32, error) {
	return s.repo.Search(ctx, query, limit, offset)
}

func (s *UserService) SetUserStatus(ctx context.Context, id string, status string) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid user id")
	}

	_, err = s.repo.Update(ctx, objectID, model.UpdateUserInput{
		Status: &status,
	})
	return err
}

func stringPtr(s string) *string {
	return &s
}
