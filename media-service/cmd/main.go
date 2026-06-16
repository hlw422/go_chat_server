package main

import (
	"fmt"
	"log"
	"net"

	"github.com/yourusername/chatserver/media-service/config"
	"github.com/yourusername/chatserver/media-service/internal/handler"
	"github.com/yourusername/chatserver/media-service/internal/service"
	"github.com/yourusername/chatserver/media-service/internal/storage"
	pb "github.com/yourusername/chatserver/media-service/proto"
	"github.com/yourusername/chatserver/shared/database"
	"github.com/yourusername/chatserver/shared/logger"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

func main() {
	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if err := logger.Init("info"); err != nil {
		log.Fatalf("Failed to init logger: %v", err)
	}

	mongoDB, err := database.NewMongoDB(cfg.Database.URI, cfg.Database.Database)
	if err != nil {
		logger.Error("Failed to connect to MongoDB", zap.Error(err))
		log.Fatal(err)
	}
	defer mongoDB.Close(nil)

	minioStorage, err := storage.NewMinIOStorage(
		cfg.MinIO.Endpoint,
		cfg.MinIO.AccessKey,
		cfg.MinIO.SecretKey,
		cfg.MinIO.BucketName,
		cfg.MinIO.UseSSL,
	)
	if err != nil {
		logger.Error("Failed to connect to MinIO", zap.Error(err))
		log.Fatal(err)
	}

	mediaSvc := service.NewMediaService(mongoDB, minioStorage)
	mediaHandler := handler.NewMediaHandler(mediaSvc)

	lis, err := net.Listen("tcp", fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port))
	if err != nil {
		logger.Error("Failed to listen", zap.Error(err))
		log.Fatal(err)
	}

	s := grpc.NewServer()
	pb.RegisterMediaServiceServer(s, mediaHandler)

	logger.Info("Media service started", zap.String("address", lis.Addr().String()))
	if err := s.Serve(lis); err != nil {
		logger.Error("Failed to serve", zap.Error(err))
		log.Fatal(err)
	}
}
