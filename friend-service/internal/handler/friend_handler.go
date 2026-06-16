package handler

import (
	"context"

	"github.com/yourusername/chatserver/friend-service/internal/model"
	"github.com/yourusername/chatserver/friend-service/internal/service"
	pb "github.com/yourusername/chatserver/friend-service/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type FriendHandler struct {
	pb.UnimplementedFriendServiceServer
	service *service.FriendService
}

func NewFriendHandler(service *service.FriendService) *FriendHandler {
	return &FriendHandler{service: service}
}

func (h *FriendHandler) SendRequest(ctx context.Context, req *pb.SendRequestRequest) (*pb.FriendResponse, error) {
	friendReq, err := h.service.SendRequest(ctx, req.UserId, req.FriendId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "send request failed: %v", err)
	}

	return &pb.FriendResponse{
		Request: requestToProto(friendReq),
	}, nil
}

func (h *FriendHandler) AcceptRequest(ctx context.Context, req *pb.AcceptRequestRequest) (*pb.FriendResponse, error) {
	friendReq, err := h.service.AcceptRequest(ctx, req.UserId, req.RequestId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "accept request failed: %v", err)
	}

	return &pb.FriendResponse{
		Request: requestToProto(friendReq),
	}, nil
}

func (h *FriendHandler) RejectRequest(ctx context.Context, req *pb.RejectRequestRequest) (*pb.EmptyResponse, error) {
	err := h.service.RejectRequest(ctx, req.UserId, req.RequestId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "reject request failed: %v", err)
	}

	return &pb.EmptyResponse{}, nil
}

func (h *FriendHandler) RemoveFriend(ctx context.Context, req *pb.RemoveFriendRequest) (*pb.EmptyResponse, error) {
	err := h.service.RemoveFriend(ctx, req.UserId, req.FriendId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "remove friend failed: %v", err)
	}

	return &pb.EmptyResponse{}, nil
}

func (h *FriendHandler) GetFriends(ctx context.Context, req *pb.GetFriendsRequest) (*pb.GetFriendsResponse, error) {
	friends, err := h.service.GetFriends(ctx, req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "get friends failed: %v", err)
	}

	pbFriends := make([]*pb.Friend, len(friends))
	for i, f := range friends {
		pbFriends[i] = friendToProto(&f)
	}

	return &pb.GetFriendsResponse{
		Friends: pbFriends,
	}, nil
}

func (h *FriendHandler) GetPendingRequests(ctx context.Context, req *pb.GetPendingRequestsRequest) (*pb.GetPendingRequestsResponse, error) {
	requests, err := h.service.GetPendingRequests(ctx, req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "get pending requests failed: %v", err)
	}

	pbRequests := make([]*pb.FriendRequest, len(requests))
	for i, r := range requests {
		pbRequests[i] = requestToProto(&r)
	}

	return &pb.GetPendingRequestsResponse{
		Requests: pbRequests,
	}, nil
}

func requestToProto(req *model.FriendRequest) *pb.FriendRequest {
	return &pb.FriendRequest{
		Id:        req.ID.Hex(),
		UserId:    req.UserID.Hex(),
		FriendId:  req.FriendID.Hex(),
		Status:    req.Status,
		CreatedAt: req.CreatedAt.Unix(),
	}
}

func friendToProto(f *model.Friend) *pb.Friend {
	return &pb.Friend{
		Id:        f.ID.Hex(),
		UserId:    f.UserID.Hex(),
		FriendId:  f.FriendID.Hex(),
		CreatedAt: f.CreatedAt.Unix(),
	}
}
