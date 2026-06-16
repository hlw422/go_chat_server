package handler

import (
	"context"

	"github.com/yourusername/chatserver/call-service/internal/model"
	"github.com/yourusername/chatserver/call-service/internal/service"
	"github.com/yourusername/chatserver/call-service/internal/signaling"
	pb "github.com/yourusername/chatserver/call-service/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CallHandler struct {
	pb.UnimplementedCallServiceServer
	service *service.CallService
}

func NewCallHandler(service *service.CallService) *CallHandler {
	return &CallHandler{service: service}
}

func (h *CallHandler) InitiateCall(ctx context.Context, req *pb.InitiateCallRequest) (*pb.CallResponse, error) {
	call, err := h.service.InitiateCall(req.CallerId, req.CalleeId, req.Type)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "initiate call failed: %v", err)
	}

	return &pb.CallResponse{
		Call: callToProto(call),
	}, nil
}

func (h *CallHandler) AcceptCall(ctx context.Context, req *pb.AcceptCallRequest) (*pb.CallResponse, error) {
	call, err := h.service.AcceptCall(req.CallId, req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "accept call failed: %v", err)
	}

	return &pb.CallResponse{
		Call: callToProto(call),
	}, nil
}

func (h *CallHandler) RejectCall(ctx context.Context, req *pb.RejectCallRequest) (*pb.CallResponse, error) {
	call, err := h.service.RejectCall(req.CallId, req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "reject call failed: %v", err)
	}

	return &pb.CallResponse{
		Call: callToProto(call),
	}, nil
}

func (h *CallHandler) EndCall(ctx context.Context, req *pb.EndCallRequest) (*pb.CallResponse, error) {
	call, err := h.service.EndCall(req.CallId, req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "end call failed: %v", err)
	}

	return &pb.CallResponse{
		Call: callToProto(call),
	}, nil
}

func (h *CallHandler) GetActiveCall(ctx context.Context, req *pb.GetActiveCallRequest) (*pb.CallResponse, error) {
	call, err := h.service.GetActiveCall(req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "no active call: %v", err)
	}

	return &pb.CallResponse{
		Call: callToProto(call),
	}, nil
}

func (h *CallHandler) HandleSignal(ctx context.Context, req *pb.SignalRequest) (*pb.SignalResponse, error) {
	err := h.service.HandleSignal(signaling.SignalMessage{
		CallID:     req.CallId,
		FromUserID: req.FromUserId,
		ToUserID:   req.ToUserId,
		Type:       signaling.SignalType(req.Type),
		Data:       req.Data,
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "handle signal failed: %v", err)
	}

	return &pb.SignalResponse{
		Success: true,
	}, nil
}

func callToProto(call *model.Call) *pb.Call {
	pbCall := &pb.Call{
		Id:        call.ID,
		CallerId:  call.CallerID,
		CalleeId:  call.CalleeID,
		Type:      string(call.Type),
		Status:    string(call.Status),
		StartedAt: call.StartedAt.Unix(),
		Duration:  call.Duration,
	}
	if call.EndedAt != nil {
		pbCall.EndedAt = call.EndedAt.Unix()
	}
	return pbCall
}
