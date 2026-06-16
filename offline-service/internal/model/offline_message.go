package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type OfflineMessage struct {
	ID             primitive.ObjectID `bson:"_id,omitempty"`
	UserID         primitive.ObjectID `bson:"user_id"`
	MessageID      primitive.ObjectID `bson:"message_id"`
	ConversationID primitive.ObjectID `bson:"conversation_id"`
	Delivered      bool               `bson:"delivered"`
	CreatedAt      time.Time          `bson:"created_at"`
}
