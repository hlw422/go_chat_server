package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/yourusername/chatserver/shared/auth"
	"github.com/yourusername/chatserver/user-service/internal/model"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, input model.CreateUserInput) (*model.User, error) {
	args := m.Called(ctx, input)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*model.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) Update(ctx context.Context, id primitive.ObjectID, input model.UpdateUserInput) (*model.User, error) {
	args := m.Called(ctx, id, input)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) Search(ctx context.Context, query string, limit, offset int32) ([]model.User, int32, error) {
	args := m.Called(ctx, query, limit, offset)
	return args.Get(0).([]model.User), args.Get(1).(int32), args.Error(2)
}

func TestRegister(t *testing.T) {
	mockRepo := new(MockUserRepository)
	mockJWT := auth.NewJWTManager("test-secret", 3600)
	service := NewUserService(mockRepo, mockJWT)

	input := model.CreateUserInput{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
	}

	expectedUser := &model.User{
		ID:       primitive.NewObjectID(),
		Username: input.Username,
		Email:    input.Email,
	}

	mockRepo.On("FindByEmail", mock.Anything, input.Email).Return(nil, nil)
	mockRepo.On("Create", mock.Anything, mock.Anything).Return(expectedUser, nil)

	user, err := service.Register(context.Background(), input.Username, input.Email, input.Password)

	assert.NoError(t, err)
	assert.Equal(t, expectedUser.Username, user.Username)
	assert.Equal(t, expectedUser.Email, user.Email)
	mockRepo.AssertExpectations(t)
}

func TestRegisterDuplicateEmail(t *testing.T) {
	mockRepo := new(MockUserRepository)
	mockJWT := auth.NewJWTManager("test-secret", 3600)
	service := NewUserService(mockRepo, mockJWT)

	existingUser := &model.User{
		ID:    primitive.NewObjectID(),
		Email: "existing@example.com",
	}

	mockRepo.On("FindByEmail", mock.Anything, "existing@example.com").Return(existingUser, nil)

	_, err := service.Register(context.Background(), "newuser", "existing@example.com", "password")

	assert.Error(t, err)
	assert.Equal(t, "email already exists", err.Error())
	mockRepo.AssertExpectations(t)
}

func TestLoginSuccess(t *testing.T) {
	mockRepo := new(MockUserRepository)
	mockJWT := auth.NewJWTManager("test-secret", 3600)
	service := NewUserService(mockRepo, mockJWT)

	hashedPassword := "$2a$10$cNyRbaeSQ1oKMASLi2tPqex627S5DlpkMXzP.dC72HfTKxTHyMBve"

	user := &model.User{
		ID:       primitive.NewObjectID(),
		Username: "testuser",
		Email:    "test@example.com",
		Password: hashedPassword,
	}

	updatedUser := &model.User{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		Status:   "online",
	}

	mockRepo.On("FindByEmail", mock.Anything, "test@example.com").Return(user, nil)
	mockRepo.On("Update", mock.Anything, user.ID, mock.Anything).Return(updatedUser, nil)

	token, returnedUser, err := service.Login(context.Background(), "test@example.com", "password123")

	assert.NoError(t, err)
	assert.NotEmpty(t, token)
	assert.Equal(t, "online", returnedUser.Status)
	mockRepo.AssertExpectations(t)
}

func TestLoginInvalidEmail(t *testing.T) {
	mockRepo := new(MockUserRepository)
	mockJWT := auth.NewJWTManager("test-secret", 3600)
	service := NewUserService(mockRepo, mockJWT)

	mockRepo.On("FindByEmail", mock.Anything, "nonexistent@example.com").Return(nil, mongo.ErrNoDocuments)

	_, _, err := service.Login(context.Background(), "nonexistent@example.com", "password")

	assert.Error(t, err)
	assert.Equal(t, "invalid credentials", err.Error())
}

func TestLoginWrongPassword(t *testing.T) {
	mockRepo := new(MockUserRepository)
	mockJWT := auth.NewJWTManager("test-secret", 3600)
	service := NewUserService(mockRepo, mockJWT)

	hashedPassword := "$2a$10$cNyRbaeSQ1oKMASLi2tPqex627S5DlpkMXzP.dC72HfTKxTHyMBve"

	user := &model.User{
		ID:       primitive.NewObjectID(),
		Username: "testuser",
		Email:    "test@example.com",
		Password: hashedPassword,
	}

	mockRepo.On("FindByEmail", mock.Anything, "test@example.com").Return(user, nil)

	_, _, err := service.Login(context.Background(), "test@example.com", "wrongpassword")

	assert.Error(t, err)
	assert.Equal(t, "invalid credentials", err.Error())
}

func TestGetUser(t *testing.T) {
	mockRepo := new(MockUserRepository)
	mockJWT := auth.NewJWTManager("test-secret", 3600)
	service := NewUserService(mockRepo, mockJWT)

	userID := primitive.NewObjectID()
	expectedUser := &model.User{
		ID:       userID,
		Username: "testuser",
		Email:    "test@example.com",
	}

	mockRepo.On("FindByID", mock.Anything, userID).Return(expectedUser, nil)

	user, err := service.GetUser(context.Background(), userID.Hex())

	assert.NoError(t, err)
	assert.Equal(t, expectedUser.Username, user.Username)
	mockRepo.AssertExpectations(t)
}

func TestGetUserInvalidID(t *testing.T) {
	mockRepo := new(MockUserRepository)
	mockJWT := auth.NewJWTManager("test-secret", 3600)
	service := NewUserService(mockRepo, mockJWT)

	_, err := service.GetUser(context.Background(), "invalid-id")

	assert.Error(t, err)
	assert.Equal(t, "invalid user id", err.Error())
}

func TestSearchUsers(t *testing.T) {
	mockRepo := new(MockUserRepository)
	mockJWT := auth.NewJWTManager("test-secret", 3600)
	service := NewUserService(mockRepo, mockJWT)

	expectedUsers := []model.User{
		{ID: primitive.NewObjectID(), Username: "user1", Email: "user1@example.com"},
		{ID: primitive.NewObjectID(), Username: "user2", Email: "user2@example.com"},
	}

	mockRepo.On("Search", mock.Anything, "user", int32(10), int32(0)).Return(expectedUsers, int32(2), nil)

	users, total, err := service.SearchUsers(context.Background(), "user", 10, 0)

	assert.NoError(t, err)
	assert.Equal(t, int32(2), total)
	assert.Len(t, users, 2)
	mockRepo.AssertExpectations(t)
}

func TestSetUserStatus(t *testing.T) {
	mockRepo := new(MockUserRepository)
	mockJWT := auth.NewJWTManager("test-secret", 3600)
	service := NewUserService(mockRepo, mockJWT)

	userID := primitive.NewObjectID()
	updatedUser := &model.User{
		ID:     userID,
		Status: "online",
	}

	mockRepo.On("Update", mock.Anything, userID, mock.Anything).Return(updatedUser, nil)

	err := service.SetUserStatus(context.Background(), userID.Hex(), "online")

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestSetUserStatusInvalidID(t *testing.T) {
	mockRepo := new(MockUserRepository)
	mockJWT := auth.NewJWTManager("test-secret", 3600)
	service := NewUserService(mockRepo, mockJWT)

	err := service.SetUserStatus(context.Background(), "invalid-id", "online")

	assert.Error(t, err)
	assert.Equal(t, "invalid user id", err.Error())
}

func TestUpdateUser(t *testing.T) {
	mockRepo := new(MockUserRepository)
	mockJWT := auth.NewJWTManager("test-secret", 3600)
	service := NewUserService(mockRepo, mockJWT)

	userID := primitive.NewObjectID()
	input := model.UpdateUserInput{
		Username: stringPtr("newusername"),
	}

	expectedUser := &model.User{
		ID:       userID,
		Username: "newusername",
	}

	mockRepo.On("Update", mock.Anything, userID, input).Return(expectedUser, nil)

	user, err := service.UpdateUser(context.Background(), userID.Hex(), input)

	assert.NoError(t, err)
	assert.Equal(t, "newusername", user.Username)
	mockRepo.AssertExpectations(t)
}
