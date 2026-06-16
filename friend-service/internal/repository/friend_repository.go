package repository

import (
	"context"
	"time"

	"github.com/yourusername/chatserver/friend-service/internal/model"
	"github.com/yourusername/chatserver/shared/database"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type FriendRepository struct {
	requests *mongo.Collection
	friends  *mongo.Collection
}

func NewFriendRepository(db *database.MongoDB) *FriendRepository {
	return &FriendRepository{
		requests: db.Collection("friend_requests"),
		friends:  db.Collection("friends"),
	}
}

func (r *FriendRepository) CreateRequest(ctx context.Context, userID, friendID primitive.ObjectID) (*model.FriendRequest, error) {
	req := &model.FriendRequest{
		ID:        primitive.NewObjectID(),
		UserID:    userID,
		FriendID:  friendID,
		Status:    "pending",
		CreatedAt: time.Now(),
	}

	_, err := r.requests.InsertOne(ctx, req)
	if err != nil {
		return nil, err
	}

	return req, nil
}

func (r *FriendRepository) FindRequestByID(ctx context.Context, id primitive.ObjectID) (*model.FriendRequest, error) {
	var req model.FriendRequest
	err := r.requests.FindOne(ctx, bson.M{"_id": id}).Decode(&req)
	if err != nil {
		return nil, err
	}
	return &req, nil
}

func (r *FriendRepository) UpdateRequestStatus(ctx context.Context, id primitive.ObjectID, status string) (*model.FriendRequest, error) {
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var req model.FriendRequest
	err := r.requests.FindOneAndUpdate(
		ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"status": status}},
		opts,
	).Decode(&req)
	if err != nil {
		return nil, err
	}
	return &req, nil
}

func (r *FriendRepository) FindPendingRequest(ctx context.Context, userID, friendID primitive.ObjectID) (*model.FriendRequest, error) {
	var req model.FriendRequest
	err := r.requests.FindOne(ctx, bson.M{
		"user_id":   userID,
		"friend_id": friendID,
		"status":    "pending",
	}).Decode(&req)
	if err != nil {
		return nil, err
	}
	return &req, nil
}

func (r *FriendRepository) CreateFriend(ctx context.Context, userID, friendID primitive.ObjectID) (*model.Friend, error) {
	friend := &model.Friend{
		ID:        primitive.NewObjectID(),
		UserID:    userID,
		FriendID:  friendID,
		CreatedAt: time.Now(),
	}

	_, err := r.friends.InsertOne(ctx, friend)
	if err != nil {
		return nil, err
	}

	return friend, nil
}

func (r *FriendRepository) FindFriend(ctx context.Context, userID, friendID primitive.ObjectID) (*model.Friend, error) {
	var friend model.Friend
	err := r.friends.FindOne(ctx, bson.M{
		"$or": []bson.M{
			{"user_id": userID, "friend_id": friendID},
			{"user_id": friendID, "friend_id": userID},
		},
	}).Decode(&friend)
	if err != nil {
		return nil, err
	}
	return &friend, nil
}

func (r *FriendRepository) DeleteFriend(ctx context.Context, userID, friendID primitive.ObjectID) error {
	_, err := r.friends.DeleteOne(ctx, bson.M{
		"$or": []bson.M{
			{"user_id": userID, "friend_id": friendID},
			{"user_id": friendID, "friend_id": userID},
		},
	})
	return err
}

func (r *FriendRepository) GetFriends(ctx context.Context, userID primitive.ObjectID) ([]model.Friend, error) {
	cursor, err := r.friends.Find(ctx, bson.M{
		"$or": []bson.M{
			{"user_id": userID},
			{"friend_id": userID},
		},
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var friends []model.Friend
	if err := cursor.All(ctx, &friends); err != nil {
		return nil, err
	}

	return friends, nil
}

func (r *FriendRepository) GetPendingRequests(ctx context.Context, userID primitive.ObjectID) ([]model.FriendRequest, error) {
	cursor, err := r.requests.Find(ctx, bson.M{
		"friend_id": userID,
		"status":    "pending",
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var requests []model.FriendRequest
	if err := cursor.All(ctx, &requests); err != nil {
		return nil, err
	}

	return requests, nil
}
