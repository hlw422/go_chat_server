package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Media struct {
	ID          primitive.ObjectID `bson:"_id,omitempty"`
	UserID      string             `bson:"user_id"`
	Filename    string             `bson:"filename"`
	ContentType string             `bson:"content_type"`
	Key         string             `bson:"key"`
	Size        int64              `bson:"size"`
	CreatedAt   time.Time          `bson:"created_at"`
}
