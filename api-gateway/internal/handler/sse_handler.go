package handler

import (
	"fmt"
	"io"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
)

type SSEClient struct {
	UserID string
	Chan   chan string
}

type SSEHandler struct {
	clients map[string][]*SSEClient
	mu      sync.RWMutex
}

func NewSSEHandler() *SSEHandler {
	return &SSEHandler{
		clients: make(map[string][]*SSEClient),
	}
}

func (h *SSEHandler) Connect(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	client := &SSEClient{
		UserID: userID,
		Chan:   make(chan string, 100),
	}

	h.mu.Lock()
	h.clients[userID] = append(h.clients[userID], client)
	h.mu.Unlock()

	defer func() {
		h.mu.Lock()
		clients := h.clients[userID]
		for i, cl := range clients {
			if cl == client {
				h.clients[userID] = append(clients[:i], clients[i+1:]...)
				break
			}
		}
		h.mu.Unlock()
		close(client.Chan)
	}()

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")

	c.Stream(func(w io.Writer) bool {
		if msg, ok := <-client.Chan; ok {
			fmt.Fprintf(w, "data: %s\n\n", msg)
			return true
		}
		return false
	})
}

func (h *SSEHandler) SendToUser(userID string, message string) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	clients, exists := h.clients[userID]
	if !exists {
		return
	}

	for _, client := range clients {
		select {
		case client.Chan <- message:
		default:
		}
	}
}
