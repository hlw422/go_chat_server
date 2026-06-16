package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type FriendRequest struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	UserID    primitive.ObjectID `bson:"user_id"`
	FriendID  primitive.ObjectID `bson:"friend_id"`
	Status    string             `bson:"status"` // pending/accepted/rejected
	CreatedAt time.Time          `bson:"created_at"`
}

type Friend struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	UserID    primitive.ObjectID `bson:"user_id"`
	FriendID  primitive.ObjectID `bson:"friend_id"`
	CreatedAt time.Time          `bson:"created_at"`
}
