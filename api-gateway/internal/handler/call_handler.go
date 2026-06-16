package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/chatserver/call-service/proto"
	"google.golang.org/grpc"
)

type CallHandler struct {
	client proto.CallServiceClient
}

func NewCallHandler(conn *grpc.ClientConn) *CallHandler {
	return &CallHandler{
		client: proto.NewCallServiceClient(conn),
	}
}

func (h *CallHandler) InitiateCall(c *gin.Context) {
	callerID := c.GetString("user_id")

	var req struct {
		CalleeID string `json:"callee_id" binding:"required"`
		Type     string `json:"type" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.client.InitiateCall(context.Background(), &proto.InitiateCallRequest{
		CallerId: callerID,
		CalleeId: req.CalleeID,
		Type:     req.Type,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *CallHandler) AcceptCall(c *gin.Context) {
	userID := c.GetString("user_id")

	var req struct {
		CallID string `json:"call_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.client.AcceptCall(context.Background(), &proto.AcceptCallRequest{
		CallId: req.CallID,
		UserId: userID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *CallHandler) RejectCall(c *gin.Context) {
	userID := c.GetString("user_id")

	var req struct {
		CallID string `json:"call_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.client.RejectCall(context.Background(), &proto.RejectCallRequest{
		CallId: req.CallID,
		UserId: userID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *CallHandler) EndCall(c *gin.Context) {
	userID := c.GetString("user_id")

	var req struct {
		CallID string `json:"call_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.client.EndCall(context.Background(), &proto.EndCallRequest{
		CallId: req.CallID,
		UserId: userID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}
