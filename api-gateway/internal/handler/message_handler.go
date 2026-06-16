package handler

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/chatserver/message-service/proto"
	"google.golang.org/grpc"
)

type MessageHandler struct {
	client proto.MessageServiceClient
}

func NewMessageHandler(conn *grpc.ClientConn) *MessageHandler {
	return &MessageHandler{
		client: proto.NewMessageServiceClient(conn),
	}
}

func (h *MessageHandler) SendMessage(c *gin.Context) {
	userID := c.GetString("user_id")
	conversationID := c.Param("id")

	var req struct {
		Type     string `json:"type" binding:"required"`
		Content  string `json:"content"`
		MediaURL string `json:"media_url"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.client.SendMessage(context.Background(), &proto.SendMessageRequest{
		ConversationId: conversationID,
		SenderId:       userID,
		Type:           req.Type,
		Content:        req.Content,
		MediaUrl:       req.MediaURL,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *MessageHandler) GetMessages(c *gin.Context) {
	conversationID := c.Param("id")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	beforeID := c.Query("before_id")

	resp, err := h.client.GetMessages(context.Background(), &proto.GetMessagesRequest{
		ConversationId: conversationID,
		Limit:          int32(limit),
		Offset:         int32(offset),
		BeforeId:       beforeID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *MessageHandler) DeleteMessage(c *gin.Context) {
	userID := c.GetString("user_id")
	messageID := c.Param("id")

	_, err := h.client.DeleteMessage(context.Background(), &proto.DeleteMessageRequest{
		MessageId: messageID,
		UserId:    userID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "message deleted"})
}

func (h *MessageHandler) UpdateStatus(c *gin.Context) {
	messageID := c.Param("id")

	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.client.UpdateMessageStatus(context.Background(), &proto.UpdateMessageStatusRequest{
		MessageId: messageID,
		Status:    req.Status,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}
