package signaling

import (
	"sync"

	"github.com/yourusername/chatserver/shared/logger"
	"go.uber.org/zap"
)

type SignalType string

const (
	SignalOffer        SignalType = "offer"
	SignalAnswer       SignalType = "answer"
	SignalICECandidate SignalType = "ice-candidate"
)

type SignalMessage struct {
	CallID     string     `json:"call_id"`
	FromUserID string     `json:"from_user_id"`
	ToUserID   string     `json:"to_user_id"`
	Type       SignalType `json:"type"`
	Data       string     `json:"data"`
}

type SignalHandler func(message SignalMessage) error

type SignalingManager struct {
	handlers map[string]SignalHandler
	mu       sync.RWMutex
}

func NewSignalingManager() *SignalingManager {
	return &SignalingManager{
		handlers: make(map[string]SignalHandler),
	}
}

func (m *SignalingManager) RegisterHandler(userID string, handler SignalHandler) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.handlers[userID] = handler
}

func (m *SignalingManager) UnregisterHandler(userID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.handlers, userID)
}

func (m *SignalingManager) SendSignal(message SignalMessage) error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	handler, exists := m.handlers[message.ToUserID]
	if !exists {
		logger.Warn("User not connected for signaling",
			zap.String("user_id", message.ToUserID))
		return nil
	}

	return handler(message)
}
