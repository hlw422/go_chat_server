package main

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/chatserver/api-gateway/internal/config"
	"github.com/yourusername/chatserver/api-gateway/internal/handler"
	"github.com/yourusername/chatserver/api-gateway/internal/middleware"
	"github.com/yourusername/chatserver/api-gateway/internal/proxy"
	"github.com/yourusername/chatserver/shared/auth"
	"github.com/yourusername/chatserver/shared/logger"
	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if err := logger.Init("info"); err != nil {
		log.Fatalf("Failed to init logger: %v", err)
	}

	clients, err := proxy.NewGRPCClients(
		cfg.Services.User,
		cfg.Services.Friend,
		cfg.Services.Chat,
		cfg.Services.Message,
		cfg.Services.Media,
		cfg.Services.Call,
		cfg.Services.Notification,
	)
	if err != nil {
		logger.Error("Failed to connect to services", zap.Error(err))
		log.Fatal(err)
	}
	defer clients.Close()

	jwtManager := auth.NewJWTManager(cfg.JWT.Secret, time.Duration(cfg.JWT.Expiration)*time.Hour)

	userHandler := handler.NewUserHandler(clients.UserConn)
	friendHandler := handler.NewFriendHandler(clients.FriendConn)
	chatHandler := handler.NewChatHandler(clients.ChatConn)
	messageHandler := handler.NewMessageHandler(clients.MessageConn)
	mediaHandler := handler.NewMediaHandler(clients.MediaConn)
	callHandler := handler.NewCallHandler(clients.CallConn)
	notificationHandler := handler.NewNotificationHandler(clients.NotificationConn)
	sseHandler := handler.NewSSEHandler()

	r := gin.Default()

	r.Use(middleware.CORSMiddleware())

	api := r.Group("/api/v1")
	{
		api.POST("/users/register", userHandler.Register)
		api.POST("/users/login", userHandler.Login)

		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware(jwtManager))
		{
			protected.GET("/users/profile", userHandler.GetProfile)
			protected.PUT("/users/profile", userHandler.UpdateProfile)
			protected.GET("/users/search", userHandler.SearchUsers)

			protected.POST("/friends/request", friendHandler.SendRequest)
			protected.POST("/friends/accept", friendHandler.AcceptRequest)
			protected.POST("/friends/reject", friendHandler.RejectRequest)
			protected.DELETE("/friends/:id", friendHandler.RemoveFriend)
			protected.GET("/friends", friendHandler.GetFriends)
			protected.GET("/friends/requests", friendHandler.GetRequests)

			protected.POST("/conversations", chatHandler.CreateConversation)
			protected.GET("/conversations", chatHandler.ListConversations)
			protected.GET("/conversations/:id", chatHandler.GetConversation)
			protected.DELETE("/conversations/:id", chatHandler.DeleteConversation)
			protected.POST("/conversations/:id/participants", chatHandler.AddParticipant)
			protected.DELETE("/conversations/:id/participants/:uid", chatHandler.RemoveParticipant)

			protected.GET("/conversations/:id/messages", messageHandler.GetMessages)
			protected.POST("/conversations/:id/messages", messageHandler.SendMessage)
			protected.DELETE("/messages/:id", messageHandler.DeleteMessage)
			protected.PUT("/messages/:id/status", messageHandler.UpdateStatus)

			protected.POST("/media/upload", mediaHandler.Upload)
			protected.GET("/media/:id", mediaHandler.GetMedia)
			protected.DELETE("/media/:id", mediaHandler.DeleteMedia)

			protected.POST("/calls/initiate", callHandler.InitiateCall)
			protected.POST("/calls/accept", callHandler.AcceptCall)
			protected.POST("/calls/reject", callHandler.RejectCall)
			protected.POST("/calls/end", callHandler.EndCall)

			protected.GET("/notifications", notificationHandler.GetNotifications)
			protected.GET("/notifications/unread/count", notificationHandler.GetUnreadCount)
			protected.POST("/notifications/:id/read", notificationHandler.MarkAsRead)
			protected.POST("/notifications/read-all", notificationHandler.MarkAllAsRead)

			protected.GET("/sse/connect", sseHandler.Connect)
		}
	}

	logger.Info("API Gateway started", zap.String("port", cfg.Server.Port))
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		logger.Error("Failed to start server", zap.Error(err))
		log.Fatal(err)
	}
}
