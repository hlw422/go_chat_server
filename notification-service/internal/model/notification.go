package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Notification struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	UserID    primitive.ObjectID `bson:"user_id"`
	Type      string             `bson:"type"`
	Title     string             `bson:"title"`
	Body      string             `bson:"body"`
	Data      string             `bson:"data"`
	Read      bool               `bson:"read"`
	CreatedAt time.Time          `bson:"created_at"`
}
