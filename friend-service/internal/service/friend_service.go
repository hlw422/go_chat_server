package service

import (
	"context"
	"errors"

	"github.com/yourusername/chatserver/friend-service/internal/model"
	"github.com/yourusername/chatserver/friend-service/internal/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type FriendService struct {
	repo *repository.FriendRepository
}

func NewFriendService(repo *repository.FriendRepository) *FriendService {
	return &FriendService{repo: repo}
}

func (s *FriendService) SendRequest(ctx context.Context, userID, friendID string) (*model.FriendRequest, error) {
	userObjID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, errors.New("invalid user id")
	}

	friendObjID, err := primitive.ObjectIDFromHex(friendID)
	if err != nil {
		return nil, errors.New("invalid friend id")
	}

	if userID == friendID {
		return nil, errors.New("cannot send friend request to yourself")
	}

	existing, _ := s.repo.FindFriend(ctx, userObjID, friendObjID)
	if existing != nil {
		return nil, errors.New("already friends")
	}

	existingReq, _ := s.repo.FindPendingRequest(ctx, userObjID, friendObjID)
	if existingReq != nil {
		return nil, errors.New("friend request already sent")
	}

	return s.repo.CreateRequest(ctx, userObjID, friendObjID)
}

func (s *FriendService) AcceptRequest(ctx context.Context, userID, requestID string) (*model.FriendRequest, error) {
	reqObjID, err := primitive.ObjectIDFromHex(requestID)
	if err != nil {
		return nil, errors.New("invalid request id")
	}

	req, err := s.repo.FindRequestByID(ctx, reqObjID)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("request not found")
		}
		return nil, err
	}

	if req.FriendID.Hex() != userID {
		return nil, errors.New("unauthorized to accept this request")
	}

	if req.Status != "pending" {
		return nil, errors.New("request already processed")
	}

	updatedReq, err := s.repo.UpdateRequestStatus(ctx, reqObjID, "accepted")
	if err != nil {
		return nil, err
	}

	_, err = s.repo.CreateFriend(ctx, req.UserID, req.FriendID)
	if err != nil {
		return nil, err
	}

	return updatedReq, nil
}

func (s *FriendService) RejectRequest(ctx context.Context, userID, requestID string) error {
	reqObjID, err := primitive.ObjectIDFromHex(requestID)
	if err != nil {
		return errors.New("invalid request id")
	}

	req, err := s.repo.FindRequestByID(ctx, reqObjID)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return errors.New("request not found")
		}
		return err
	}

	if req.FriendID.Hex() != userID {
		return errors.New("unauthorized to reject this request")
	}

	if req.Status != "pending" {
		return errors.New("request already processed")
	}

	_, err = s.repo.UpdateRequestStatus(ctx, reqObjID, "rejected")
	return err
}

func (s *FriendService) RemoveFriend(ctx context.Context, userID, friendID string) error {
	userObjID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return errors.New("invalid user id")
	}

	friendObjID, err := primitive.ObjectIDFromHex(friendID)
	if err != nil {
		return errors.New("invalid friend id")
	}

	return s.repo.DeleteFriend(ctx, userObjID, friendObjID)
}

func (s *FriendService) GetFriends(ctx context.Context, userID string) ([]model.Friend, error) {
	userObjID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, errors.New("invalid user id")
	}

	return s.repo.GetFriends(ctx, userObjID)
}

func (s *FriendService) GetPendingRequests(ctx context.Context, userID string) ([]model.FriendRequest, error) {
	userObjID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, errors.New("invalid user id")
	}

	return s.repo.GetPendingRequests(ctx, userObjID)
}
