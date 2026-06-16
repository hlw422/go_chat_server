package proto

type StoreOfflineMessageRequest struct {
	UserId         string `protobuf:"bytes,1,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
	MessageId      string `protobuf:"bytes,2,opt,name=message_id,json=messageId,proto3" json:"message_id,omitempty"`
	ConversationId string `protobuf:"bytes,3,opt,name=conversation_id,json=conversationId,proto3" json:"conversation_id,omitempty"`
}

func (x *StoreOfflineMessageRequest) GetUserId() string {
	if x != nil {
		return x.UserId
	}
	return ""
}

func (x *StoreOfflineMessageRequest) GetMessageId() string {
	if x != nil {
		return x.MessageId
	}
	return ""
}

func (x *StoreOfflineMessageRequest) GetConversationId() string {
	if x != nil {
		return x.ConversationId
	}
	return ""
}

func (x *StoreOfflineMessageRequest) Reset()         {}
func (x *StoreOfflineMessageRequest) String() string  { return "" }
func (x *StoreOfflineMessageRequest) ProtoMessage()   {}

type GetOfflineMessagesRequest struct {
	UserId string `protobuf:"bytes,1,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
	Limit  int32  `protobuf:"varint,2,opt,name=limit,proto3" json:"limit,omitempty"`
}

func (x *GetOfflineMessagesRequest) GetUserId() string {
	if x != nil {
		return x.UserId
	}
	return ""
}

func (x *GetOfflineMessagesRequest) GetLimit() int32 {
	if x != nil {
		return x.Limit
	}
	return 0
}

func (x *GetOfflineMessagesRequest) Reset()         {}
func (x *GetOfflineMessagesRequest) String() string  { return "" }
func (x *GetOfflineMessagesRequest) ProtoMessage()   {}

type GetOfflineMessagesResponse struct {
	Messages []*OfflineMessage `protobuf:"bytes,1,rep,name=messages,proto3" json:"messages,omitempty"`
	Total    int32             `protobuf:"varint,2,opt,name=total,proto3" json:"total,omitempty"`
}

func (x *GetOfflineMessagesResponse) GetMessages() []*OfflineMessage {
	if x != nil {
		return x.Messages
	}
	return nil
}

func (x *GetOfflineMessagesResponse) GetTotal() int32 {
	if x != nil {
		return x.Total
	}
	return 0
}

func (x *GetOfflineMessagesResponse) Reset()         {}
func (x *GetOfflineMessagesResponse) String() string  { return "" }
func (x *GetOfflineMessagesResponse) ProtoMessage()   {}

type MarkAsDeliveredRequest struct {
	UserId     string   `protobuf:"bytes,1,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
	MessageIds []string `protobuf:"bytes,2,rep,name=message_ids,json=messageIds,proto3" json:"message_ids,omitempty"`
}

func (x *MarkAsDeliveredRequest) GetUserId() string {
	if x != nil {
		return x.UserId
	}
	return ""
}

func (x *MarkAsDeliveredRequest) GetMessageIds() []string {
	if x != nil {
		return x.MessageIds
	}
	return nil
}

func (x *MarkAsDeliveredRequest) Reset()         {}
func (x *MarkAsDeliveredRequest) String() string  { return "" }
func (x *MarkAsDeliveredRequest) ProtoMessage()   {}

type DeleteOldMessagesRequest struct {
	DaysOld int32 `protobuf:"varint,1,opt,name=days_old,json=daysOld,proto3" json:"days_old,omitempty"`
}

func (x *DeleteOldMessagesRequest) GetDaysOld() int32 {
	if x != nil {
		return x.DaysOld
	}
	return 0
}

func (x *DeleteOldMessagesRequest) Reset()         {}
func (x *DeleteOldMessagesRequest) String() string  { return "" }
func (x *DeleteOldMessagesRequest) ProtoMessage()   {}

type OfflineMessage struct {
	Id             string `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	UserId         string `protobuf:"bytes,2,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
	MessageId      string `protobuf:"bytes,3,opt,name=message_id,json=messageId,proto3" json:"message_id,omitempty"`
	ConversationId string `protobuf:"bytes,4,opt,name=conversation_id,json=conversationId,proto3" json:"conversation_id,omitempty"`
	Delivered      bool   `protobuf:"varint,5,opt,name=delivered,proto3" json:"delivered,omitempty"`
	CreatedAt      int64  `protobuf:"varint,6,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"`
}

func (x *OfflineMessage) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *OfflineMessage) GetUserId() string {
	if x != nil {
		return x.UserId
	}
	return ""
}

func (x *OfflineMessage) GetMessageId() string {
	if x != nil {
		return x.MessageId
	}
	return ""
}

func (x *OfflineMessage) GetConversationId() string {
	if x != nil {
		return x.ConversationId
	}
	return ""
}

func (x *OfflineMessage) GetDelivered() bool {
	if x != nil {
		return x.Delivered
	}
	return false
}

func (x *OfflineMessage) GetCreatedAt() int64 {
	if x != nil {
		return x.CreatedAt
	}
	return 0
}

func (x *OfflineMessage) Reset()         {}
func (x *OfflineMessage) String() string  { return "" }
func (x *OfflineMessage) ProtoMessage()   {}

type EmptyResponse struct{}

func (x *EmptyResponse) Reset()         {}
func (x *EmptyResponse) String() string  { return "" }
func (x *EmptyResponse) ProtoMessage()   {}
