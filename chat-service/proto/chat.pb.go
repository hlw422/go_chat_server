package proto

type CreateConversationRequest struct {
	Type           string   `protobuf:"bytes,1,opt,name=type,proto3" json:"type,omitempty"`
	ParticipantIds []string `protobuf:"bytes,2,rep,name=participant_ids,json=participantIds,proto3" json:"participant_ids,omitempty"`
	GroupName      string   `protobuf:"bytes,3,opt,name=group_name,json=groupName,proto3" json:"group_name,omitempty"`
	GroupAvatar    string   `protobuf:"bytes,4,opt,name=group_avatar,json=groupAvatar,proto3" json:"group_avatar,omitempty"`
}

func (x *CreateConversationRequest) GetType() string {
	if x != nil {
		return x.Type
	}
	return ""
}

func (x *CreateConversationRequest) GetParticipantIds() []string {
	if x != nil {
		return x.ParticipantIds
	}
	return nil
}

func (x *CreateConversationRequest) GetGroupName() string {
	if x != nil {
		return x.GroupName
	}
	return ""
}

func (x *CreateConversationRequest) GetGroupAvatar() string {
	if x != nil {
		return x.GroupAvatar
	}
	return ""
}

func (x *CreateConversationRequest) Reset()         {}
func (x *CreateConversationRequest) String() string  { return "" }
func (x *CreateConversationRequest) ProtoMessage()   {}

type GetConversationRequest struct {
	ConversationId string `protobuf:"bytes,1,opt,name=conversation_id,json=conversationId,proto3" json:"conversation_id,omitempty"`
}

func (x *GetConversationRequest) GetConversationId() string {
	if x != nil {
		return x.ConversationId
	}
	return ""
}

func (x *GetConversationRequest) Reset()         {}
func (x *GetConversationRequest) String() string  { return "" }
func (x *GetConversationRequest) ProtoMessage()   {}

type ListConversationsRequest struct {
	UserId string `protobuf:"bytes,1,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
	Limit  int32  `protobuf:"varint,2,opt,name=limit,proto3" json:"limit,omitempty"`
	Offset int32  `protobuf:"varint,3,opt,name=offset,proto3" json:"offset,omitempty"`
}

func (x *ListConversationsRequest) GetUserId() string {
	if x != nil {
		return x.UserId
	}
	return ""
}

func (x *ListConversationsRequest) GetLimit() int32 {
	if x != nil {
		return x.Limit
	}
	return 0
}

func (x *ListConversationsRequest) GetOffset() int32 {
	if x != nil {
		return x.Offset
	}
	return 0
}

func (x *ListConversationsRequest) Reset()         {}
func (x *ListConversationsRequest) String() string  { return "" }
func (x *ListConversationsRequest) ProtoMessage()   {}

type ListConversationsResponse struct {
	Conversations []*Conversation `protobuf:"bytes,1,rep,name=conversations,proto3" json:"conversations,omitempty"`
	Total         int32           `protobuf:"varint,2,opt,name=total,proto3" json:"total,omitempty"`
}

func (x *ListConversationsResponse) GetConversations() []*Conversation {
	if x != nil {
		return x.Conversations
	}
	return nil
}

func (x *ListConversationsResponse) GetTotal() int32 {
	if x != nil {
		return x.Total
	}
	return 0
}

func (x *ListConversationsResponse) Reset()         {}
func (x *ListConversationsResponse) String() string  { return "" }
func (x *ListConversationsResponse) ProtoMessage()   {}

type DeleteConversationRequest struct {
	ConversationId string `protobuf:"bytes,1,opt,name=conversation_id,json=conversationId,proto3" json:"conversation_id,omitempty"`
	UserId         string `protobuf:"bytes,2,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
}

func (x *DeleteConversationRequest) GetConversationId() string {
	if x != nil {
		return x.ConversationId
	}
	return ""
}

func (x *DeleteConversationRequest) GetUserId() string {
	if x != nil {
		return x.UserId
	}
	return ""
}

func (x *DeleteConversationRequest) Reset()         {}
func (x *DeleteConversationRequest) String() string  { return "" }
func (x *DeleteConversationRequest) ProtoMessage()   {}

type AddParticipantRequest struct {
	ConversationId string `protobuf:"bytes,1,opt,name=conversation_id,json=conversationId,proto3" json:"conversation_id,omitempty"`
	UserId         string `protobuf:"bytes,2,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
	ParticipantId  string `protobuf:"bytes,3,opt,name=participant_id,json=participantId,proto3" json:"participant_id,omitempty"`
}

func (x *AddParticipantRequest) GetConversationId() string {
	if x != nil {
		return x.ConversationId
	}
	return ""
}

func (x *AddParticipantRequest) GetUserId() string {
	if x != nil {
		return x.UserId
	}
	return ""
}

func (x *AddParticipantRequest) GetParticipantId() string {
	if x != nil {
		return x.ParticipantId
	}
	return ""
}

func (x *AddParticipantRequest) Reset()         {}
func (x *AddParticipantRequest) String() string  { return "" }
func (x *AddParticipantRequest) ProtoMessage()   {}

type RemoveParticipantRequest struct {
	ConversationId string `protobuf:"bytes,1,opt,name=conversation_id,json=conversationId,proto3" json:"conversation_id,omitempty"`
	UserId         string `protobuf:"bytes,2,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
	ParticipantId  string `protobuf:"bytes,3,opt,name=participant_id,json=participantId,proto3" json:"participant_id,omitempty"`
}

func (x *RemoveParticipantRequest) GetConversationId() string {
	if x != nil {
		return x.ConversationId
	}
	return ""
}

func (x *RemoveParticipantRequest) GetUserId() string {
	if x != nil {
		return x.UserId
	}
	return ""
}

func (x *RemoveParticipantRequest) GetParticipantId() string {
	if x != nil {
		return x.ParticipantId
	}
	return ""
}

func (x *RemoveParticipantRequest) Reset()         {}
func (x *RemoveParticipantRequest) String() string  { return "" }
func (x *RemoveParticipantRequest) ProtoMessage()   {}

type ConversationResponse struct {
	Conversation *Conversation `protobuf:"bytes,1,opt,name=conversation,proto3" json:"conversation,omitempty"`
}

func (x *ConversationResponse) GetConversation() *Conversation {
	if x != nil {
		return x.Conversation
	}
	return nil
}

func (x *ConversationResponse) Reset()         {}
func (x *ConversationResponse) String() string  { return "" }
func (x *ConversationResponse) ProtoMessage()   {}

type Conversation struct {
	Id             string           `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	Type           string           `protobuf:"bytes,2,opt,name=type,proto3" json:"type,omitempty"`
	ParticipantIds []string         `protobuf:"bytes,3,rep,name=participant_ids,json=participantIds,proto3" json:"participant_ids,omitempty"`
	GroupName      string           `protobuf:"bytes,4,opt,name=group_name,json=groupName,proto3" json:"group_name,omitempty"`
	GroupAvatar    string           `protobuf:"bytes,5,opt,name=group_avatar,json=groupAvatar,proto3" json:"group_avatar,omitempty"`
	LastMessage    *MessagePreview  `protobuf:"bytes,6,opt,name=last_message,json=lastMessage,proto3" json:"last_message,omitempty"`
	CreatedAt      int64            `protobuf:"varint,7,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"`
}

func (x *Conversation) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *Conversation) GetType() string {
	if x != nil {
		return x.Type
	}
	return ""
}

func (x *Conversation) GetParticipantIds() []string {
	if x != nil {
		return x.ParticipantIds
	}
	return nil
}

func (x *Conversation) GetGroupName() string {
	if x != nil {
		return x.GroupName
	}
	return ""
}

func (x *Conversation) GetGroupAvatar() string {
	if x != nil {
		return x.GroupAvatar
	}
	return ""
}

func (x *Conversation) GetLastMessage() *MessagePreview {
	if x != nil {
		return x.LastMessage
	}
	return nil
}

func (x *Conversation) GetCreatedAt() int64 {
	if x != nil {
		return x.CreatedAt
	}
	return 0
}

func (x *Conversation) Reset()         {}
func (x *Conversation) String() string  { return "" }
func (x *Conversation) ProtoMessage()   {}

type MessagePreview struct {
	Content   string `protobuf:"bytes,1,opt,name=content,proto3" json:"content,omitempty"`
	SenderId  string `protobuf:"bytes,2,opt,name=sender_id,json=senderId,proto3" json:"sender_id,omitempty"`
	Timestamp int64  `protobuf:"varint,3,opt,name=timestamp,proto3" json:"timestamp,omitempty"`
}

func (x *MessagePreview) GetContent() string {
	if x != nil {
		return x.Content
	}
	return ""
}

func (x *MessagePreview) GetSenderId() string {
	if x != nil {
		return x.SenderId
	}
	return ""
}

func (x *MessagePreview) GetTimestamp() int64 {
	if x != nil {
		return x.Timestamp
	}
	return 0
}

func (x *MessagePreview) Reset()         {}
func (x *MessagePreview) String() string  { return "" }
func (x *MessagePreview) ProtoMessage()   {}

type EmptyResponse struct{}

func (x *EmptyResponse) Reset()         {}
func (x *EmptyResponse) String() string  { return "" }
func (x *EmptyResponse) ProtoMessage()   {}
