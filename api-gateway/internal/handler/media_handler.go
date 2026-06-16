package handler

import (
	"context"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/chatserver/media-service/proto"
	"google.golang.org/grpc"
)

type MediaHandler struct {
	client proto.MediaServiceClient
}

func NewMediaHandler(conn *grpc.ClientConn) *MediaHandler {
	return &MediaHandler{
		client: proto.NewMediaServiceClient(conn),
	}
}

func (h *MediaHandler) Upload(c *gin.Context) {
	userID := c.GetString("user_id")

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file required"})
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read file"})
		return
	}

	resp, err := h.client.Upload(context.Background(), &proto.UploadRequest{
		UserId:      userID,
		Filename:    header.Filename,
		ContentType: header.Header.Get("Content-Type"),
		Data:        data,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *MediaHandler) GetMedia(c *gin.Context) {
	mediaID := c.Param("id")

	resp, err := h.client.GetMedia(context.Background(), &proto.GetMediaRequest{
		MediaId: mediaID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *MediaHandler) DeleteMedia(c *gin.Context) {
	userID := c.GetString("user_id")
	mediaID := c.Param("id")

	_, err := h.client.DeleteMedia(context.Background(), &proto.DeleteMediaRequest{
		MediaId: mediaID,
		UserId:  userID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "media deleted"})
}
