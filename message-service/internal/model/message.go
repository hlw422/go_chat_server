package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Message struct {
	ID             primitive.ObjectID `bson:"_id,omitempty"`
	ConversationID primitive.ObjectID `bson:"conversation_id"`
	SenderID       primitive.ObjectID `bson:"sender_id"`
	Type           string             `bson:"type"` // text/image/file/audio/video
	Content        string             `bson:"content"`
	MediaURL       string             `bson:"media_url,omitempty"`
	Status         string             `bson:"status"` // sent/delivered/read
	CreatedAt      time.Time          `bson:"created_at"`
}
