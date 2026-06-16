package main

import (
	"fmt"
	"log"
	"net"

	"github.com/yourusername/chatserver/notification-service/internal/handler"
	"github.com/yourusername/chatserver/notification-service/internal/repository"
	"github.com/yourusername/chatserver/notification-service/internal/service"
	pb "github.com/yourusername/chatserver/notification-service/proto"
	"github.com/yourusername/chatserver/shared/config"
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

	notificationRepo := repository.NewNotificationRepository(mongoDB)
	notificationSvc := service.NewNotificationService(notificationRepo)
	notificationHandler := handler.NewNotificationHandler(notificationSvc)

	lis, err := net.Listen("tcp", fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port))
	if err != nil {
		logger.Error("Failed to listen", zap.Error(err))
		log.Fatal(err)
	}

	s := grpc.NewServer()
	pb.RegisterNotificationServiceServer(s, notificationHandler)

	logger.Info("Notification service started", zap.String("address", lis.Addr().String()))
	if err := s.Serve(lis); err != nil {
		logger.Error("Failed to serve", zap.Error(err))
		log.Fatal(err)
	}
}
