package handler

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/chatserver/chat-service/proto"
	"google.golang.org/grpc"
)

type ChatHandler struct {
	client proto.ChatServiceClient
}

func NewChatHandler(conn *grpc.ClientConn) *ChatHandler {
	return &ChatHandler{
		client: proto.NewChatServiceClient(conn),
	}
}

func (h *ChatHandler) CreateConversation(c *gin.Context) {
	var req struct {
		Type           string   `json:"type" binding:"required"`
		ParticipantIDs []string `json:"participant_ids" binding:"required"`
		GroupName      string   `json:"group_name"`
		GroupAvatar    string   `json:"group_avatar"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.client.CreateConversation(context.Background(), &proto.CreateConversationRequest{
		Type:           req.Type,
		ParticipantIds: req.ParticipantIDs,
		GroupName:      req.GroupName,
		GroupAvatar:    req.GroupAvatar,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *ChatHandler) GetConversation(c *gin.Context) {
	conversationID := c.Param("id")

	resp, err := h.client.GetConversation(context.Background(), &proto.GetConversationRequest{
		ConversationId: conversationID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *ChatHandler) ListConversations(c *gin.Context) {
	userID := c.GetString("user_id")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	resp, err := h.client.ListConversations(context.Background(), &proto.ListConversationsRequest{
		UserId: userID,
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *ChatHandler) DeleteConversation(c *gin.Context) {
	userID := c.GetString("user_id")
	conversationID := c.Param("id")

	_, err := h.client.DeleteConversation(context.Background(), &proto.DeleteConversationRequest{
		ConversationId: conversationID,
		UserId:         userID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "conversation deleted"})
}

func (h *ChatHandler) AddParticipant(c *gin.Context) {
	userID := c.GetString("user_id")
	conversationID := c.Param("id")

	var req struct {
		ParticipantID string `json:"participant_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.client.AddParticipant(context.Background(), &proto.AddParticipantRequest{
		ConversationId: conversationID,
		UserId:         userID,
		ParticipantId:  req.ParticipantID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *ChatHandler) RemoveParticipant(c *gin.Context) {
	userID := c.GetString("user_id")
	conversationID := c.Param("id")
	participantID := c.Param("uid")

	resp, err := h.client.RemoveParticipant(context.Background(), &proto.RemoveParticipantRequest{
		ConversationId: conversationID,
		UserId:         userID,
		ParticipantId:  participantID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}
