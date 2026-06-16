package service

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/yourusername/chatserver/call-service/internal/model"
	"github.com/yourusername/chatserver/call-service/internal/signaling"
	"github.com/yourusername/chatserver/shared/logger"
	"go.uber.org/zap"
)

var (
	ErrCallNotFound   = errors.New("call not found")
	ErrCallNotRinging = errors.New("call is not in ringing state")
	ErrUserNotInCall  = errors.New("user is not part of this call")
)

type CallService struct {
	calls   map[string]*model.Call
	mu      sync.RWMutex
	signals *signaling.SignalingManager
}

func NewCallService(signals *signaling.SignalingManager) *CallService {
	return &CallService{
		calls:   make(map[string]*model.Call),
		signals: signals,
	}
}

func (s *CallService) InitiateCall(callerID, calleeID, callType string) (*model.Call, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, c := range s.calls {
		if (c.CallerID == callerID || c.CalleeID == callerID) &&
			(c.Status == model.CallStatusRinging || c.Status == model.CallStatusActive) {
			return nil, errors.New("caller is already in an active call")
		}
		if (c.CallerID == calleeID || c.CalleeID == calleeID) &&
			(c.Status == model.CallStatusRinging || c.Status == model.CallStatusActive) {
			return nil, errors.New("callee is already in an active call")
		}
	}

	call := &model.Call{
		ID:        uuid.New().String(),
		CallerID:  callerID,
		CalleeID:  calleeID,
		Type:      model.CallType(callType),
		Status:    model.CallStatusRinging,
		StartedAt: time.Now(),
	}

	s.calls[call.ID] = call
	logger.Info("Call initiated",
		zap.String("call_id", call.ID),
		zap.String("caller_id", callerID),
		zap.String("callee_id", calleeID),
		zap.String("type", callType))

	return call, nil
}

func (s *CallService) AcceptCall(callID, userID string) (*model.Call, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	call, exists := s.calls[callID]
	if !exists {
		return nil, ErrCallNotFound
	}

	if call.CallerID != userID && call.CalleeID != userID {
		return nil, ErrUserNotInCall
	}

	if call.Status != model.CallStatusRinging {
		return nil, ErrCallNotRinging
	}

	call.Status = model.CallStatusActive
	logger.Info("Call accepted",
		zap.String("call_id", callID),
		zap.String("user_id", userID))

	return call, nil
}

func (s *CallService) RejectCall(callID, userID string) (*model.Call, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	call, exists := s.calls[callID]
	if !exists {
		return nil, ErrCallNotFound
	}

	if call.CallerID != userID && call.CalleeID != userID {
		return nil, ErrUserNotInCall
	}

	now := time.Now()
	call.Status = model.CallStatusRejected
	call.EndedAt = &now
	logger.Info("Call rejected",
		zap.String("call_id", callID),
		zap.String("user_id", userID))

	return call, nil
}

func (s *CallService) EndCall(callID, userID string) (*model.Call, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	call, exists := s.calls[callID]
	if !exists {
		return nil, ErrCallNotFound
	}

	if call.CallerID != userID && call.CalleeID != userID {
		return nil, ErrUserNotInCall
	}

	now := time.Now()
	call.Status = model.CallStatusEnded
	call.EndedAt = &now
	call.Duration = int64(now.Sub(call.StartedAt).Seconds())
	logger.Info("Call ended",
		zap.String("call_id", callID),
		zap.String("user_id", userID),
		zap.Int64("duration", call.Duration))

	return call, nil
}

func (s *CallService) GetActiveCall(userID string) (*model.Call, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, c := range s.calls {
		if (c.CallerID == userID || c.CalleeID == userID) &&
			(c.Status == model.CallStatusRinging || c.Status == model.CallStatusActive) {
			return c, nil
		}
	}

	return nil, ErrCallNotFound
}

func (s *CallService) HandleSignal(msg signaling.SignalMessage) error {
	return s.signals.SendSignal(msg)
}
