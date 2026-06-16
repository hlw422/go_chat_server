package main

import (
	"fmt"
	"log"
	"net"

	"github.com/yourusername/chatserver/call-service/internal/handler"
	"github.com/yourusername/chatserver/call-service/internal/service"
	"github.com/yourusername/chatserver/call-service/internal/signaling"
	pb "github.com/yourusername/chatserver/call-service/proto"
	"github.com/yourusername/chatserver/shared/config"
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

	signalingMgr := signaling.NewSignalingManager()
	callSvc := service.NewCallService(signalingMgr)
	callHandler := handler.NewCallHandler(callSvc)

	lis, err := net.Listen("tcp", fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port))
	if err != nil {
		logger.Error("Failed to listen", zap.Error(err))
		log.Fatal(err)
	}

	s := grpc.NewServer()
	pb.RegisterCallServiceServer(s, callHandler)

	logger.Info("Call service started", zap.String("address", lis.Addr().String()))
	if err := s.Serve(lis); err != nil {
		logger.Error("Failed to serve", zap.Error(err))
		log.Fatal(err)
	}
}
