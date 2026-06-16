package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Conversation struct {
	ID             primitive.ObjectID   `bson:"_id,omitempty"`
	Type           string               `bson:"type"` // single/group
	ParticipantIDs []primitive.ObjectID `bson:"participant_ids"`
	GroupName      string               `bson:"group_name,omitempty"`
	GroupAvatar    string               `bson:"group_avatar,omitempty"`
	LastMessage    *MessagePreview      `bson:"last_message,omitempty"`
	CreatedAt      time.Time            `bson:"created_at"`
}

type MessagePreview struct {
	Content   string    `bson:"content"`
	SenderID  string    `bson:"sender_id"`
	Timestamp time.Time `bson:"timestamp"`
}
