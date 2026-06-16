package handler

import (
	"context"

	"github.com/yourusername/chatserver/media-service/internal/service"
	pb "github.com/yourusername/chatserver/media-service/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type MediaHandler struct {
	pb.UnimplementedMediaServiceServer
	service *service.MediaService
}

func NewMediaHandler(service *service.MediaService) *MediaHandler {
	return &MediaHandler{service: service}
}

func (h *MediaHandler) Upload(ctx context.Context, req *pb.UploadRequest) (*pb.MediaResponse, error) {
	media, err := h.service.Upload(ctx, req.UserId, req.Filename, req.ContentType, req.Data)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "upload failed: %v", err)
	}

	return &pb.MediaResponse{
		Media: &pb.Media{
			Id:          media.ID.Hex(),
			UserId:      media.UserID,
			Filename:    media.Filename,
			ContentType: media.ContentType,
			Size:        media.Size,
			CreatedAt:   media.CreatedAt.Unix(),
		},
	}, nil
}

func (h *MediaHandler) GetMedia(ctx context.Context, req *pb.GetMediaRequest) (*pb.MediaResponse, error) {
	media, err := h.service.GetMedia(ctx, req.MediaId)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "get media failed: %v", err)
	}

	return &pb.MediaResponse{
		Media: &pb.Media{
			Id:          media.ID.Hex(),
			UserId:      media.UserID,
			Filename:    media.Filename,
			ContentType: media.ContentType,
			Size:        media.Size,
			CreatedAt:   media.CreatedAt.Unix(),
		},
	}, nil
}

func (h *MediaHandler) DeleteMedia(ctx context.Context, req *pb.DeleteMediaRequest) (*pb.EmptyResponse, error) {
	err := h.service.DeleteMedia(ctx, req.MediaId, req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "delete media failed: %v", err)
	}

	return &pb.EmptyResponse{}, nil
}
