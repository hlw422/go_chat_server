package handler

import (
	"context"

	"github.com/yourusername/chatserver/user-service/internal/model"
	"github.com/yourusername/chatserver/user-service/internal/service"
	pb "github.com/yourusername/chatserver/user-service/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UserHandler struct {
	pb.UnimplementedUserServiceServer
	service *service.UserService
}

func NewUserHandler(service *service.UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.UserResponse, error) {
	user, err := h.service.Register(ctx, req.Username, req.Email, req.Password)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "register failed: %v", err)
	}

	return &pb.UserResponse{
		User: modelToProto(user),
	}, nil
}

func (h *UserHandler) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	token, user, err := h.service.Login(ctx, req.Email, req.Password)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "login failed: %v", err)
	}

	return &pb.LoginResponse{
		Token: token,
		User:  modelToProto(user),
	}, nil
}

func (h *UserHandler) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.UserResponse, error) {
	user, err := h.service.GetUser(ctx, req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "user not found")
	}

	return &pb.UserResponse{
		User: modelToProto(user),
	}, nil
}

func (h *UserHandler) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UserResponse, error) {
	input := model.UpdateUserInput{}

	if req.Username != "" {
		input.Username = &req.Username
	}
	if req.AvatarUrl != "" {
		input.AvatarURL = &req.AvatarUrl
	}

	user, err := h.service.UpdateUser(ctx, req.UserId, input)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "update failed: %v", err)
	}

	return &pb.UserResponse{
		User: modelToProto(user),
	}, nil
}

func (h *UserHandler) SearchUsers(ctx context.Context, req *pb.SearchUsersRequest) (*pb.SearchUsersResponse, error) {
	users, total, err := h.service.SearchUsers(ctx, req.Query, req.Limit, req.Offset)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "search failed: %v", err)
	}

	pbUsers := make([]*pb.User, len(users))
	for i, user := range users {
		pbUsers[i] = modelToProto(&user)
	}

	return &pb.SearchUsersResponse{
		Users: pbUsers,
		Total: total,
	}, nil
}

func modelToProto(user *model.User) *pb.User {
	return &pb.User{
		Id:        user.ID.Hex(),
		Username:  user.Username,
		Email:     user.Email,
		AvatarUrl: user.AvatarURL,
		Status:    user.Status,
		LastSeen:  user.LastSeen.Unix(),
		CreatedAt: user.CreatedAt.Unix(),
	}
}
