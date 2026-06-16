package proto

type InitiateCallRequest struct {
	CallerId string `protobuf:"bytes,1,opt,name=caller_id,json=callerId,proto3" json:"caller_id,omitempty"`
	CalleeId string `protobuf:"bytes,2,opt,name=callee_id,json=calleeId,proto3" json:"callee_id,omitempty"`
	Type     string `protobuf:"bytes,3,opt,name=type,proto3" json:"type,omitempty"`
}

func (x *InitiateCallRequest) GetCallerId() string {
	if x != nil {
		return x.CallerId
	}
	return ""
}

func (x *InitiateCallRequest) GetCalleeId() string {
	if x != nil {
		return x.CalleeId
	}
	return ""
}

func (x *InitiateCallRequest) GetType() string {
	if x != nil {
		return x.Type
	}
	return ""
}

func (x *InitiateCallRequest) Reset()         {}
func (x *InitiateCallRequest) String() string  { return "" }
func (x *InitiateCallRequest) ProtoMessage()   {}

type AcceptCallRequest struct {
	CallId string `protobuf:"bytes,1,opt,name=call_id,json=callId,proto3" json:"call_id,omitempty"`
	UserId string `protobuf:"bytes,2,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
}

func (x *AcceptCallRequest) GetCallId() string {
	if x != nil {
		return x.CallId
	}
	return ""
}

func (x *AcceptCallRequest) GetUserId() string {
	if x != nil {
		return x.UserId
	}
	return ""
}

func (x *AcceptCallRequest) Reset()         {}
func (x *AcceptCallRequest) String() string  { return "" }
func (x *AcceptCallRequest) ProtoMessage()   {}

type RejectCallRequest struct {
	CallId string `protobuf:"bytes,1,opt,name=call_id,json=callId,proto3" json:"call_id,omitempty"`
	UserId string `protobuf:"bytes,2,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
}

func (x *RejectCallRequest) GetCallId() string {
	if x != nil {
		return x.CallId
	}
	return ""
}

func (x *RejectCallRequest) GetUserId() string {
	if x != nil {
		return x.UserId
	}
	return ""
}

func (x *RejectCallRequest) Reset()         {}
func (x *RejectCallRequest) String() string  { return "" }
func (x *RejectCallRequest) ProtoMessage()   {}

type EndCallRequest struct {
	CallId string `protobuf:"bytes,1,opt,name=call_id,json=callId,proto3" json:"call_id,omitempty"`
	UserId string `protobuf:"bytes,2,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
}

func (x *EndCallRequest) GetCallId() string {
	if x != nil {
		return x.CallId
	}
	return ""
}

func (x *EndCallRequest) GetUserId() string {
	if x != nil {
		return x.UserId
	}
	return ""
}

func (x *EndCallRequest) Reset()         {}
func (x *EndCallRequest) String() string  { return "" }
func (x *EndCallRequest) ProtoMessage()   {}

type GetActiveCallRequest struct {
	UserId string `protobuf:"bytes,1,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
}

func (x *GetActiveCallRequest) GetUserId() string {
	if x != nil {
		return x.UserId
	}
	return ""
}

func (x *GetActiveCallRequest) Reset()         {}
func (x *GetActiveCallRequest) String() string  { return "" }
func (x *GetActiveCallRequest) ProtoMessage()   {}

type SignalRequest struct {
	CallId     string `protobuf:"bytes,1,opt,name=call_id,json=callId,proto3" json:"call_id,omitempty"`
	FromUserId string `protobuf:"bytes,2,opt,name=from_user_id,json=fromUserId,proto3" json:"from_user_id,omitempty"`
	ToUserId   string `protobuf:"bytes,3,opt,name=to_user_id,json=toUserId,proto3" json:"to_user_id,omitempty"`
	Type       string `protobuf:"bytes,4,opt,name=type,proto3" json:"type,omitempty"`
	Data       string `protobuf:"bytes,5,opt,name=data,proto3" json:"data,omitempty"`
}

func (x *SignalRequest) GetCallId() string {
	if x != nil {
		return x.CallId
	}
	return ""
}

func (x *SignalRequest) GetFromUserId() string {
	if x != nil {
		return x.FromUserId
	}
	return ""
}

func (x *SignalRequest) GetToUserId() string {
	if x != nil {
		return x.ToUserId
	}
	return ""
}

func (x *SignalRequest) GetType() string {
	if x != nil {
		return x.Type
	}
	return ""
}

func (x *SignalRequest) GetData() string {
	if x != nil {
		return x.Data
	}
	return ""
}

func (x *SignalRequest) Reset()         {}
func (x *SignalRequest) String() string  { return "" }
func (x *SignalRequest) ProtoMessage()   {}

type SignalResponse struct {
	Success bool `protobuf:"varint,1,opt,name=success,proto3" json:"success,omitempty"`
}

func (x *SignalResponse) GetSuccess() bool {
	if x != nil {
		return x.Success
	}
	return false
}

func (x *SignalResponse) Reset()         {}
func (x *SignalResponse) String() string  { return "" }
func (x *SignalResponse) ProtoMessage()   {}

type CallResponse struct {
	Call *Call `protobuf:"bytes,1,opt,name=call,proto3" json:"call,omitempty"`
}

func (x *CallResponse) GetCall() *Call {
	if x != nil {
		return x.Call
	}
	return nil
}

func (x *CallResponse) Reset()         {}
func (x *CallResponse) String() string  { return "" }
func (x *CallResponse) ProtoMessage()   {}

type Call struct {
	Id        string `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	CallerId  string `protobuf:"bytes,2,opt,name=caller_id,json=callerId,proto3" json:"caller_id,omitempty"`
	CalleeId  string `protobuf:"bytes,3,opt,name=callee_id,json=calleeId,proto3" json:"callee_id,omitempty"`
	Type      string `protobuf:"bytes,4,opt,name=type,proto3" json:"type,omitempty"`
	Status    string `protobuf:"bytes,5,opt,name=status,proto3" json:"status,omitempty"`
	StartedAt int64  `protobuf:"varint,6,opt,name=started_at,json=startedAt,proto3" json:"started_at,omitempty"`
	EndedAt   int64  `protobuf:"varint,7,opt,name=ended_at,json=endedAt,proto3" json:"ended_at,omitempty"`
	Duration  int64  `protobuf:"varint,8,opt,name=duration,proto3" json:"duration,omitempty"`
}

func (x *Call) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *Call) GetCallerId() string {
	if x != nil {
		return x.CallerId
	}
	return ""
}

func (x *Call) GetCalleeId() string {
	if x != nil {
		return x.CalleeId
	}
	return ""
}

func (x *Call) GetType() string {
	if x != nil {
		return x.Type
	}
	return ""
}

func (x *Call) GetStatus() string {
	if x != nil {
		return x.Status
	}
	return ""
}

func (x *Call) GetStartedAt() int64 {
	if x != nil {
		return x.StartedAt
	}
	return 0
}

func (x *Call) GetEndedAt() int64 {
	if x != nil {
		return x.EndedAt
	}
	return 0
}

func (x *Call) GetDuration() int64 {
	if x != nil {
		return x.Duration
	}
	return 0
}

func (x *Call) Reset()         {}
func (x *Call) String() string  { return "" }
func (x *Call) ProtoMessage()   {}
