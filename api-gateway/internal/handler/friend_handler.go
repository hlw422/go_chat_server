package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/chatserver/friend-service/proto"
	"google.golang.org/grpc"
)

type FriendHandler struct {
	client proto.FriendServiceClient
}

func NewFriendHandler(conn *grpc.ClientConn) *FriendHandler {
	return &FriendHandler{
		client: proto.NewFriendServiceClient(conn),
	}
}

func (h *FriendHandler) SendRequest(c *gin.Context) {
	userID := c.GetString("user_id")

	var req struct {
		FriendID string `json:"friend_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.client.SendRequest(context.Background(), &proto.SendRequestRequest{
		UserId:   userID,
		FriendId: req.FriendID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *FriendHandler) AcceptRequest(c *gin.Context) {
	userID := c.GetString("user_id")

	var req struct {
		RequestID string `json:"request_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.client.AcceptRequest(context.Background(), &proto.AcceptRequestRequest{
		UserId:    userID,
		RequestId: req.RequestID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *FriendHandler) RejectRequest(c *gin.Context) {
	userID := c.GetString("user_id")

	var req struct {
		RequestID string `json:"request_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.client.RejectRequest(context.Background(), &proto.RejectRequestRequest{
		UserId:    userID,
		RequestId: req.RequestID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *FriendHandler) RemoveFriend(c *gin.Context) {
	userID := c.GetString("user_id")
	friendID := c.Param("id")

	_, err := h.client.RemoveFriend(context.Background(), &proto.RemoveFriendRequest{
		UserId:   userID,
		FriendId: friendID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "friend removed"})
}

func (h *FriendHandler) GetFriends(c *gin.Context) {
	userID := c.GetString("user_id")

	resp, err := h.client.GetFriends(context.Background(), &proto.GetFriendsRequest{
		UserId: userID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *FriendHandler) GetRequests(c *gin.Context) {
	userID := c.GetString("user_id")

	resp, err := h.client.GetPendingRequests(context.Background(), &proto.GetPendingRequestsRequest{
		UserId: userID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}
