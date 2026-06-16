# Go Chat System Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use compose:subagent (recommended) or compose:execute to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a complete chat system with single/group chat, media messages, voice/video calls, message status, and user profile management using Go microservices architecture.

**Architecture:** Microservices with API Gateway, gRPC inter-service communication, SSE for real-time client updates, MongoDB for data storage, Redis for caching and pub/sub.

**Tech Stack:** Go 1.21+, Gin, gRPC, MongoDB, Redis, MinIO, JWT, Zap, Viper, Docker

---

## Phase 1: Project Setup and Infrastructure

### Task 1: Initialize Go Workspace and Project Structure

**Covers:** S4

**Files:**
- Create: `go.work`
- Create: `go.mod` (root)
- Create: `shared/go.mod`
- Create: `Makefile`
- Create: `docker-compose.yml`
- Create: `.gitignore`

- [ ] **Step 1: Initialize Go workspace**

```bash
go work init
```

- [ ] **Step 2: Create root go.mod**

```bash
go mod init github.com/yourusername/chatserver
```

- [ ] **Step 3: Create shared module**

```bash
mkdir -p shared
cd shared
go mod init github.com/yourusername/chatserver/shared
```

- [ ] **Step 4: Create directory structure**

```bash
mkdir -p api-gateway/{cmd,internal/{handler,middleware,proxy},config}
mkdir -p user-service/{cmd,internal/{handler,service,repository,model},proto}
mkdir -p chat-service/{cmd,internal/{handler,service,repository,model},proto}
mkdir -p message-service/{cmd,internal/{handler,service,repository,model},proto}
mkdir -p offline-service/{cmd,internal/{handler,service,repository,model},proto}
mkdir -p media-service/{cmd,internal/{handler,service,storage,model},proto}
mkdir -p call-service/{cmd,internal/{handler,service,signaling,model},proto}
mkdir -p notification-service/{cmd,internal/{handler,service,push,model},proto}
mkdir -p friend-service/{cmd,internal/{handler,service,repository,model},proto}
mkdir -p deploy/{docker,k8s,nginx}
mkdir -p docs/{api,architecture}
```

- [ ] **Step 5: Add all modules to workspace**

```bash
go work use ./shared
```

- [ ] **Step 6: Create .gitignore**

```gitignore
# Binaries
*.exe
*.exe~
*.dll
*.so
*.dylib

# Test binary
*.test

# Output of go coverage
*.out

# IDE
.idea/
.vscode/
*.swp
*.swo

# Environment
.env
.env.local

# Docker
docker-compose.override.yml

# Logs
*.log
```

- [ ] **Step 7: Commit**

```bash
git add .
git commit -m "chore: initialize project structure and go workspace"
```

---

### Task 2: Setup Shared Utilities

**Covers:** S5

**Files:**
- Create: `shared/config/config.go`
- Create: `shared/logger/logger.go`
- Create: `shared/database/mongodb.go`
- Create: `shared/database/redis.go`
- Create: `shared/auth/jwt.go`

- [ ] **Step 1: Create config package**

```go
// shared/config/config.go
package config

import (
	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	JWT      JWTConfig      `mapstructure:"jwt"`
}

type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Host string `mapstructure:"host"`
}

type DatabaseConfig struct {
	URI      string `mapstructure:"uri"`
	Database string `mapstructure:"database"`
}

type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type JWTConfig struct {
	Secret     string `mapstructure:"secret"`
	Expiration int    `mapstructure:"expiration"`
}

func Load(path string) (*Config, error) {
	viper.SetConfigFile(path)
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	return &config, nil
}
```

- [ ] **Step 2: Create logger package**

```go
// shared/logger/logger.go
package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Log *zap.Logger

func Init(level string) error {
	config := zap.NewProductionConfig()
	config.EncoderConfig.TimeKey = "timestamp"
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	switch level {
	case "debug":
		config.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
	case "info":
		config.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	case "warn":
		config.Level = zap.NewAtomicLevelAt(zap.WarnLevel)
	case "error":
		config.Level = zap.NewAtomicLevelAt(zap.ErrorLevel)
	}

	var err error
	Log, err = config.Build()
	return err
}

func Info(msg string, fields ...zap.Field) {
	Log.Info(msg, fields...)
}

func Error(msg string, fields ...zap.Field) {
	Log.Error(msg, fields...)
}

func Debug(msg string, fields ...zap.Field) {
	Log.Debug(msg, fields...)
}

func Warn(msg string, fields ...zap.Field) {
	Log.Warn(msg, fields...)
}
```

- [ ] **Step 3: Create MongoDB connection**

```go
// shared/database/mongodb.go
package database

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoDB struct {
	Client   *mongo.Client
	Database *mongo.Database
}

func NewMongoDB(uri, database string) (*MongoDB, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOpts := options.Client().ApplyURI(uri)
	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		return nil, err
	}

	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}

	return &MongoDB{
		Client:   client,
		Database: client.Database(database),
	}, nil
}

func (m *MongoDB) Collection(name string) *mongo.Collection {
	return m.Database.Collection(name)
}

func (m *MongoDB) Close(ctx context.Context) error {
	return m.Client.Disconnect(ctx)
}
```

- [ ] **Step 4: Create Redis connection**

```go
// shared/database/redis.go
package database

import (
	"context"

	"github.com/redis/go-redis/v9"
)

type Redis struct {
	Client *redis.Client
}

func NewRedis(addr, password string, db int) (*Redis, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return &Redis{Client: client}, nil
}

func (r *Redis) Close() error {
	return r.Client.Close()
}
```

- [ ] **Step 5: Create JWT utility**

```go
// shared/auth/jwt.go
package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTManager struct {
	secret     []byte
	expiration time.Duration
}

type Claims struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func NewJWTManager(secret string, expiration time.Duration) *JWTManager {
	return &JWTManager{
		secret:     []byte(secret),
		expiration: expiration,
	}
}

func (j *JWTManager) Generate(userID, username string) (string, error) {
	claims := Claims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(j.expiration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.secret)
}

func (j *JWTManager) Verify(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return j.secret, nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}
```

- [ ] **Step 6: Install dependencies**

```bash
cd shared
go get go.uber.org/zap
go get github.com/spf13/viper
go get go.mongodb.org/mongo-driver/mongo
go get github.com/redis/go-redis/v9
go get github.com/golang-jwt/jwt/v5
```

- [ ] **Step 7: Commit**

```bash
git add shared/
git commit -m "feat: add shared utilities (config, logger, database, auth)"
```

---

### Task 3: Setup Docker Compose for Development

**Covers:** S5

**Files:**
- Create: `docker-compose.yml`
- Create: `deploy/docker/Dockerfile`

- [ ] **Step 1: Create docker-compose.yml**

```yaml
version: '3.8'

services:
  mongodb:
    image: mongo:7
    container_name: chatserver-mongodb
    ports:
      - "27017:27017"
    environment:
      MONGO_INITDB_ROOT_USERNAME: admin
      MONGO_INITDB_ROOT_PASSWORD: password
      MONGO_INITDB_DATABASE: chatserver
    volumes:
      - mongodb_data:/data/db
    networks:
      - chatserver-network

  redis:
    image: redis:7-alpine
    container_name: chatserver-redis
    ports:
      - "6379:6379"
    command: redis-server --appendonly yes
    volumes:
      - redis_data:/data
    networks:
      - chatserver-network

  minio:
    image: minio/minio
    container_name: chatserver-minio
    ports:
      - "9000:9000"
      - "9001:9001"
    environment:
      MINIO_ROOT_USER: minioadmin
      MINIO_ROOT_PASSWORD: minioadmin
    command: server /data --console-address ":9001"
    volumes:
      - minio_data:/data
    networks:
      - chatserver-network

volumes:
  mongodb_data:
  redis_data:
  minio_data:

networks:
  chatserver-network:
    driver: bridge
```

- [ ] **Step 2: Create base Dockerfile**

```dockerfile
# deploy/docker/Dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd

FROM alpine:3.19

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/main .

EXPOSE 8080

CMD ["./main"]
```

- [ ] **Step 3: Commit**

```bash
git add docker-compose.yml deploy/docker/
git commit -m "chore: add docker-compose and base Dockerfile"
```

---

## Phase 2: User Service

### Task 4: Define User Service Proto

**Covers:** S3

**Files:**
- Create: `user-service/proto/user.proto`

- [ ] **Step 1: Create user.proto**

```protobuf
syntax = "proto3";

package user;

option go_package = "github.com/yourusername/chatserver/user-service/proto";

service UserService {
  rpc Register(RegisterRequest) returns (UserResponse);
  rpc Login(LoginRequest) returns (LoginResponse);
  rpc GetUser(GetUserRequest) returns (UserResponse);
  rpc UpdateUser(UpdateUserRequest) returns (UserResponse);
  rpc SearchUsers(SearchUsersRequest) returns (SearchUsersResponse);
}

message RegisterRequest {
  string username = 1;
  string email = 2;
  string password = 3;
}

message LoginRequest {
  string email = 1;
  string password = 2;
}

message LoginResponse {
  string token = 1;
  User user = 2;
}

message GetUserRequest {
  string user_id = 1;
}

message UpdateUserRequest {
  string user_id = 1;
  string username = 2;
  string avatar_url = 3;
}

message SearchUsersRequest {
  string query = 1;
  int32 limit = 2;
  int32 offset = 3;
}

message SearchUsersResponse {
  repeated User users = 1;
  int32 total = 2;
}

message UserResponse {
  User user = 1;
}

message User {
  string id = 1;
  string username = 2;
  string email = 3;
  string avatar_url = 4;
  string status = 5;
  int64 last_seen = 6;
  int64 created_at = 7;
}
```

- [ ] **Step 2: Generate Go code**

```bash
cd user-service
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       proto/user.proto
```

- [ ] **Step 3: Commit**

```bash
git add user-service/proto/
git commit -m "feat: add user service proto definition"
```

---

### Task 5: Implement User Repository

**Covers:** S2

**Files:**
- Create: `user-service/internal/model/user.go`
- Create: `user-service/internal/repository/user_repository.go`

- [ ] **Step 1: Create user model**

```go
// user-service/internal/model/user.go
package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Username  string             `bson:"username" json:"username"`
	Email     string             `bson:"email" json:"email"`
	Password  string             `bson:"password_hash" json:"-"`
	AvatarURL string             `bson:"avatar_url" json:"avatar_url"`
	Status    string             `bson:"status" json:"status"`
	LastSeen  time.Time          `bson:"last_seen" json:"last_seen"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
}

type CreateUserInput struct {
	Username string
	Email    string
	Password string
}

type UpdateUserInput struct {
	Username  *string
	AvatarURL *string
	Status    *string
}
```

- [ ] **Step 2: Create user repository**

```go
// user-service/internal/repository/user_repository.go
package repository

import (
	"context"
	"time"

	"github.com/yourusername/chatserver/shared/database"
	"github.com/yourusername/chatserver/user-service/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type UserRepository struct {
	collection *mongo.Collection
}

func NewUserRepository(db *database.MongoDB) *UserRepository {
	return &UserRepository{
		collection: db.Collection("users"),
	}
}

func (r *UserRepository) Create(ctx context.Context, input model.CreateUserInput) (*model.User, error) {
	user := &model.User{
		ID:        primitive.NewObjectID(),
		Username:  input.Username,
		Email:     input.Email,
		Password:  input.Password,
		Status:    "offline",
		LastSeen:  time.Now(),
		CreatedAt: time.Now(),
	}

	_, err := r.collection.InsertOne(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	err := r.collection.FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*model.User, error) {
	var user model.User
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) Update(ctx context.Context, id primitive.ObjectID, input model.UpdateUserInput) (*model.User, error) {
	update := bson.M{}

	if input.Username != nil {
		update["username"] = *input.Username
	}
	if input.AvatarURL != nil {
		update["avatar_url"] = *input.AvatarURL
	}
	if input.Status != nil {
		update["status"] = *input.Status
		update["last_seen"] = time.Now()
	}

	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var user model.User
	err := r.collection.FindOneAndUpdate(
		ctx,
		bson.M{"_id": id},
		bson.M{"$set": update},
		opts,
	).Decode(&user)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) Search(ctx context.Context, query string, limit, offset int32) ([]model.User, int32, error) {
	filter := bson.M{
		"$or": []bson.M{
			{"username": bson.M{"$regex": query, "$options": "i"}},
			{"email": bson.M{"$regex": query, "$options": "i"}},
		},
	}

	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	opts := options.Find().
		SetLimit(int64(limit)).
		SetSkip(int64(offset)).
		SetSort(bson.M{"username": 1})

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var users []model.User
	if err := cursor.All(ctx, &users); err != nil {
		return nil, 0, err
	}

	return users, int32(total), nil
}
```

- [ ] **Step 3: Commit**

```bash
git add user-service/internal/
git commit -m "feat: add user model and repository"
```

---

### Task 6: Implement User Service Business Logic

**Covers:** S1

**Files:**
- Create: `user-service/internal/service/user_service.go`

- [ ] **Step 1: Create user service**

```go
// user-service/internal/service/user_service.go
package service

import (
	"context"
	"errors"
	"time"

	"github.com/yourusername/chatserver/shared/auth"
	"github.com/yourusername/chatserver/user-service/internal/model"
	"github.com/yourusername/chatserver/user-service/internal/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo       *repository.UserRepository
	jwtManager *auth.JWTManager
}

func NewUserService(repo *repository.UserRepository, jwtManager *auth.JWTManager) *UserService {
	return &UserService{
		repo:       repo,
		jwtManager: jwtManager,
	}
}

func (s *UserService) Register(ctx context.Context, username, email, password string) (*model.User, error) {
	existing, _ := s.repo.FindByEmail(ctx, email)
	if existing != nil {
		return nil, errors.New("email already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	return s.repo.Create(ctx, model.CreateUserInput{
		Username: username,
		Email:    email,
		Password: string(hashedPassword),
	})
}

func (s *UserService) Login(ctx context.Context, email, password string) (string, *model.User, error) {
	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return "", nil, errors.New("invalid credentials")
		}
		return "", nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", nil, errors.New("invalid credentials")
	}

	token, err := s.jwtManager.Generate(user.ID.Hex(), user.Username)
	if err != nil {
		return "", nil, err
	}

	user, _ = s.repo.Update(ctx, user.ID, model.UpdateUserInput{
		Status: stringPtr("online"),
	})

	return token, user, nil
}

func (s *UserService) GetUser(ctx context.Context, id string) (*model.User, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.New("invalid user id")
	}

	return s.repo.FindByID(ctx, objectID)
}

func (s *UserService) UpdateUser(ctx context.Context, id string, input model.UpdateUserInput) (*model.User, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.New("invalid user id")
	}

	return s.repo.Update(ctx, objectID, input)
}

func (s *UserService) SearchUsers(ctx context.Context, query string, limit, offset int32) ([]model.User, int32, error) {
	return s.repo.Search(ctx, query, limit, offset)
}

func (s *UserService) SetUserStatus(ctx context.Context, id string, status string) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid user id")
	}

	_, err = s.repo.Update(ctx, objectID, model.UpdateUserInput{
		Status: &status,
	})
	return err
}

func stringPtr(s string) *string {
	return &s
}
```

- [ ] **Step 2: Commit**

```bash
git add user-service/internal/service/
git commit -m "feat: implement user service business logic"
```

---

### Task 7: Implement User gRPC Handler

**Covers:** S3

**Files:**
- Create: `user-service/internal/handler/user_handler.go`

- [ ] **Step 1: Create user handler**

```go
// user-service/internal/handler/user_handler.go
package handler

import (
	"context"

	"github.com/yourusername/chatserver/user-service/internal/model"
	"github.com/yourusername/chatserver/user-service/internal/service"
	pb "github.com/yourusername/chatserver/user-service/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UserHandler struct {
	pb.UnimplementedUserServiceServer
	service *service.UserService
}

func NewUserHandler(service *service.UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.UserResponse, error) {
	user, err := h.service.Register(ctx, req.Username, req.Email, req.Password)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "register failed: %v", err)
	}

	return &pb.UserResponse{
		User: modelToProto(user),
	}, nil
}

func (h *UserHandler) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	token, user, err := h.service.Login(ctx, req.Email, req.Password)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "login failed: %v", err)
	}

	return &pb.LoginResponse{
		Token: token,
		User:  modelToProto(user),
	}, nil
}

func (h *UserHandler) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.UserResponse, error) {
	user, err := h.service.GetUser(ctx, req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "user not found")
	}

	return &pb.UserResponse{
		User: modelToProto(user),
	}, nil
}

func (h *UserHandler) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UserResponse, error) {
	input := model.UpdateUserInput{}

	if req.Username != "" {
		input.Username = &req.Username
	}
	if req.AvatarUrl != "" {
		input.AvatarURL = &req.AvatarUrl
	}

	user, err := h.service.UpdateUser(ctx, req.UserId, input)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "update failed: %v", err)
	}

	return &pb.UserResponse{
		User: modelToProto(user),
	}, nil
}

func (h *UserHandler) SearchUsers(ctx context.Context, req *pb.SearchUsersRequest) (*pb.SearchUsersResponse, error) {
	users, total, err := h.service.SearchUsers(ctx, req.Query, req.Limit, req.Offset)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "search failed: %v", err)
	}

	pbUsers := make([]*pb.User, len(users))
	for i, user := range users {
		pbUsers[i] = modelToProto(&user)
	}

	return &pb.SearchUsersResponse{
		Users: pbUsers,
		Total: total,
	}, nil
}

func modelToProto(user *model.User) *pb.User {
	return &pb.User{
		Id:        user.ID.Hex(),
		Username:  user.Username,
		Email:     user.Email,
		AvatarUrl: user.AvatarURL,
		Status:    user.Status,
		LastSeen:  user.LastSeen.Unix(),
		CreatedAt: user.CreatedAt.Unix(),
	}
}
```

- [ ] **Step 2: Commit**

```bash
git add user-service/internal/handler/
git commit -m "feat: implement user gRPC handler"
```

---

### Task 8: Create User Service Main Entry

**Covers:** S1

**Files:**
- Create: `user-service/cmd/main.go`
- Create: `user-service/config/config.yaml`

- [ ] **Step 1: Create config file**

```yaml
# user-service/config/config.yaml
server:
  port: 50051
  host: "0.0.0.0"

database:
  uri: "mongodb://admin:password@localhost:27017"
  database: "chatserver"

redis:
  addr: "localhost:6379"
  password: ""
  db: 0

jwt:
  secret: "your-secret-key-change-in-production"
  expiration: 24
```

- [ ] **Step 2: Create main.go**

```go
// user-service/cmd/main.go
package main

import (
	"fmt"
	"log"
	"net"
	"time"

	"github.com/yourusername/chatserver/shared/auth"
	"github.com/yourusername/chatserver/shared/config"
	"github.com/yourusername/chatserver/shared/database"
	"github.com/yourusername/chatserver/shared/logger"
	"github.com/yourusername/chatserver/user-service/internal/handler"
	"github.com/yourusername/chatserver/user-service/internal/repository"
	"github.com/yourusername/chatserver/user-service/internal/service"
	pb "github.com/yourusername/chatserver/user-service/proto"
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

	userRepo := repository.NewUserRepository(mongoDB)
	jwtManager := auth.NewJWTManager(cfg.JWT.Secret, time.Duration(cfg.JWT.Expiration)*time.Hour)
	userSvc := service.NewUserService(userRepo, jwtManager)
	userHandler := handler.NewUserHandler(userSvc)

	lis, err := net.Listen("tcp", fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port))
	if err != nil {
		logger.Error("Failed to listen", zap.Error(err))
		log.Fatal(err)
	}

	s := grpc.NewServer()
	pb.RegisterUserServiceServer(s, userHandler)

	logger.Info("User service started", zap.String("address", lis.Addr().String()))
	if err := s.Serve(lis); err != nil {
		logger.Error("Failed to serve", zap.Error(err))
		log.Fatal(err)
	}
}
```

- [ ] **Step 3: Install dependencies**

```bash
cd user-service
go mod init github.com/yourusername/chatserver/user-service
go mod edit -replace github.com/yourusername/chatserver/shared=../shared
go get google.golang.org/grpc
go get google.golang.org/protobuf
go get golang.org/x/crypto/bcrypt
```

- [ ] **Step 4: Add to workspace**

```bash
cd ..
go work use ./user-service
```

- [ ] **Step 5: Commit**

```bash
git add user-service/
git commit -m "feat: complete user service implementation"
```

---

## Phase 3: Friend Service

### Task 9: Implement Friend Service

**Covers:** S3

**Files:**
- Create: `friend-service/proto/friend.proto`
- Create: `friend-service/internal/model/friend.go`
- Create: `friend-service/internal/repository/friend_repository.go`
- Create: `friend-service/internal/service/friend_service.go`
- Create: `friend-service/internal/handler/friend_handler.go`
- Create: `friend-service/cmd/main.go`

- [ ] **Step 1: Create friend.proto**

```protobuf
syntax = "proto3";

package friend;

option go_package = "github.com/yourusername/chatserver/friend-service/proto";

service FriendService {
  rpc SendRequest(SendRequestRequest) returns (FriendResponse);
  rpc AcceptRequest(AcceptRequestRequest) returns (FriendResponse);
  rpc RejectRequest(RejectRequestRequest) returns (EmptyResponse);
  rpc RemoveFriend(RemoveFriendRequest) returns (EmptyResponse);
  rpc GetFriends(GetFriendsRequest) returns (GetFriendsResponse);
  rpc GetPendingRequests(GetPendingRequestsRequest) returns (GetPendingRequestsResponse);
}

message SendRequestRequest {
  string user_id = 1;
  string friend_id = 2;
}

message AcceptRequestRequest {
  string user_id = 1;
  string request_id = 2;
}

message RejectRequestRequest {
  string user_id = 1;
  string request_id = 2;
}

message RemoveFriendRequest {
  string user_id = 1;
  string friend_id = 2;
}

message GetFriendsRequest {
  string user_id = 1;
}

message GetFriendsResponse {
  repeated Friend friends = 1;
}

message GetPendingRequestsRequest {
  string user_id = 1;
}

message GetPendingRequestsResponse {
  repeated FriendRequest requests = 1;
}

message FriendResponse {
  FriendRequest request = 1;
}

message FriendRequest {
  string id = 1;
  string user_id = 2;
  string friend_id = 3;
  string status = 4;
  int64 created_at = 5;
}

message Friend {
  string id = 1;
  string user_id = 2;
  string friend_id = 3;
  int64 created_at = 4;
}

message EmptyResponse {}
```

- [ ] **Step 2: Generate Go code and implement service**

```bash
cd friend-service
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       proto/friend.proto
```

- [ ] **Step 3: Create friend model**

```go
// friend-service/internal/model/friend.go
package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type FriendRequest struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	UserID    primitive.ObjectID `bson:"user_id"`
	FriendID  primitive.ObjectID `bson:"friend_id"`
	Status    string             `bson:"status"` // pending/accepted/rejected
	CreatedAt time.Time          `bson:"created_at"`
}

type Friend struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	UserID    primitive.ObjectID `bson:"user_id"`
	FriendID  primitive.ObjectID `bson:"friend_id"`
	CreatedAt time.Time          `bson:"created_at"`
}
```

- [ ] **Step 4: Implement repository, service, and handler**

Follow the same pattern as user-service to implement:
- `friend_repository.go` - CRUD operations for friends and friend_requests collections
- `friend_service.go` - Business logic for friend operations
- `friend_handler.go` - gRPC handler

- [ ] **Step 5: Create main.go and config**

Similar structure to user-service with port 50052

- [ ] **Step 6: Install dependencies and add to workspace**

```bash
cd friend-service
go mod init github.com/yourusername/chatserver/friend-service
go mod edit -replace github.com/yourusername/chatserver/shared=../shared
go get google.golang.org/grpc
go get google.golang.org/protobuf

cd ..
go work use ./friend-service
```

- [ ] **Step 7: Commit**

```bash
git add friend-service/
git commit -m "feat: implement friend service with request/accept/reject"
```

---

## Phase 4: Chat and Message Services

### Task 10: Implement Chat Service

**Covers:** S1, S3

**Files:**
- Create: `chat-service/proto/chat.proto`
- Create: `chat-service/internal/model/conversation.go`
- Create: `chat-service/internal/repository/conversation_repository.go`
- Create: `chat-service/internal/service/chat_service.go`
- Create: `chat-service/internal/handler/chat_handler.go`
- Create: `chat-service/cmd/main.go`

- [ ] **Step 1: Create chat.proto**

```protobuf
syntax = "proto3";

package chat;

option go_package = "github.com/yourusername/chatserver/chat-service/proto";

service ChatService {
  rpc CreateConversation(CreateConversationRequest) returns (ConversationResponse);
  rpc GetConversation(GetConversationRequest) returns (ConversationResponse);
  rpc ListConversations(ListConversationsRequest) returns (ListConversationsResponse);
  rpc DeleteConversation(DeleteConversationRequest) returns (EmptyResponse);
  rpc AddParticipant(AddParticipantRequest) returns (ConversationResponse);
  rpc RemoveParticipant(RemoveParticipantRequest) returns (ConversationResponse);
}

message CreateConversationRequest {
  string type = 1; // single/group
  repeated string participant_ids = 2;
  string group_name = 3;
  string group_avatar = 4;
}

message GetConversationRequest {
  string conversation_id = 1;
}

message ListConversationsRequest {
  string user_id = 1;
  int32 limit = 2;
  int32 offset = 3;
}

message ListConversationsResponse {
  repeated Conversation conversations = 1;
  int32 total = 2;
}

message DeleteConversationRequest {
  string conversation_id = 1;
  string user_id = 2;
}

message AddParticipantRequest {
  string conversation_id = 1;
  string user_id = 2;
  string participant_id = 3;
}

message RemoveParticipantRequest {
  string conversation_id = 1;
  string user_id = 2;
  string participant_id = 3;
}

message ConversationResponse {
  Conversation conversation = 1;
}

message Conversation {
  string id = 1;
  string type = 2;
  repeated string participant_ids = 3;
  string group_name = 4;
  string group_avatar = 5;
  MessagePreview last_message = 6;
  int64 created_at = 7;
}

message MessagePreview {
  string content = 1;
  string sender_id = 2;
  int64 timestamp = 3;
}

message EmptyResponse {}
```

- [ ] **Step 2: Implement full chat service**

Follow the established pattern with:
- `conversation.go` model with MongoDB tags
- `conversation_repository.go` for CRUD operations
- `chat_service.go` with business logic including single/group chat creation
- `chat_handler.go` as gRPC handler

- [ ] **Step 3: Create main.go and add to workspace**

Port 50053

- [ ] **Step 4: Commit**

```bash
git add chat-service/
git commit -m "feat: implement chat service for conversations"
```

---

### Task 11: Implement Message Service

**Covers:** S1, S2, S3

**Files:**
- Create: `message-service/proto/message.proto`
- Create: `message-service/internal/model/message.go`
- Create: `message-service/internal/repository/message_repository.go`
- Create: `message-service/internal/service/message_service.go`
- Create: `message-service/internal/handler/message_handler.go`
- Create: `message-service/cmd/main.go`

- [ ] **Step 1: Create message.proto**

```protobuf
syntax = "proto3";

package message;

option go_package = "github.com/yourusername/chatserver/message-service/proto";

service MessageService {
  rpc SendMessage(SendMessageRequest) returns (MessageResponse);
  rpc GetMessages(GetMessagesRequest) returns (GetMessagesResponse);
  rpc DeleteMessage(DeleteMessageRequest) returns (EmptyResponse);
  rpc UpdateMessageStatus(UpdateMessageStatusRequest) returns (MessageResponse);
}

message SendMessageRequest {
  string conversation_id = 1;
  string sender_id = 2;
  string type = 3; // text/image/file/audio/video
  string content = 4;
  string media_url = 5;
}

message GetMessagesRequest {
  string conversation_id = 1;
  int32 limit = 2;
  int32 offset = 3;
  string before_id = 4; // for pagination
}

message GetMessagesResponse {
  repeated Message messages = 1;
  int32 total = 2;
  bool has_more = 3;
}

message DeleteMessageRequest {
  string message_id = 1;
  string user_id = 2;
}

message UpdateMessageStatusRequest {
  string message_id = 1;
  string status = 2; // delivered/read
}

message MessageResponse {
  Message message = 1;
}

message Message {
  string id = 1;
  string conversation_id = 2;
  string sender_id = 3;
  string type = 4;
  string content = 5;
  string media_url = 6;
  string status = 7;
  int64 created_at = 8;
}

message EmptyResponse {}
```

- [ ] **Step 2: Implement message service**

- `message.go` model
- `message_repository.go` with MongoDB operations and indexing
- `message_service.go` with send, retrieve, delete logic
- `message_handler.go` as gRPC handler

- [ ] **Step 3: Create main.go and add to workspace**

Port 50054

- [ ] **Step 4: Commit**

```bash
git add message-service/
git commit -m "feat: implement message service for chat messages"
```

---

## Phase 5: Offline Service

### Task 12: Implement Offline Service

**Covers:** S1

**Files:**
- Create: `offline-service/proto/offline.proto`
- Create: `offline-service/internal/model/offline_message.go`
- Create: `offline-service/internal/repository/offline_repository.go`
- Create: `offline-service/internal/service/offline_service.go`
- Create: `offline-service/internal/handler/offline_handler.go`
- Create: `offline-service/cmd/main.go`

- [ ] **Step 1: Create offline.proto**

```protobuf
syntax = "proto3";

package offline;

option go_package = "github.com/yourusername/chatserver/offline-service/proto";

service OfflineService {
  rpc StoreOfflineMessage(StoreOfflineMessageRequest) returns (EmptyResponse);
  rpc GetOfflineMessages(GetOfflineMessagesRequest) returns (GetOfflineMessagesResponse);
  rpc MarkAsDelivered(MarkAsDeliveredRequest) returns (EmptyResponse);
  rpc DeleteOldMessages(DeleteOldMessagesRequest) returns (EmptyResponse);
}

message StoreOfflineMessageRequest {
  string user_id = 1;
  string message_id = 2;
  string conversation_id = 3;
}

message GetOfflineMessagesRequest {
  string user_id = 1;
  int32 limit = 2;
}

message GetOfflineMessagesResponse {
  repeated OfflineMessage messages = 1;
  int32 total = 2;
}

message MarkAsDeliveredRequest {
  string user_id = 1;
  repeated string message_ids = 2;
}

message DeleteOldMessagesRequest {
  int32 days_old = 1;
}

message OfflineMessage {
  string id = 1;
  string user_id = 2;
  string message_id = 3;
  string conversation_id = 4;
  bool delivered = 5;
  int64 created_at = 6;
}

message EmptyResponse {}
```

- [ ] **Step 2: Implement offline service**

- `offline_message.go` model
- `offline_repository.go` with store, retrieve, mark delivered operations
- `offline_service.go` with business logic
- `offline_handler.go` as gRPC handler

- [ ] **Step 3: Create main.go and add to workspace**

Port 50055

- [ ] **Step 4: Commit**

```bash
git add offline-service/
git commit -m "feat: implement offline message service"
```

---

## Phase 6: Media Service

### Task 13: Implement Media Service

**Covers:** S3

**Files:**
- Create: `media-service/proto/media.proto`
- Create: `media-service/internal/model/media.go`
- Create: `media-service/internal/storage/storage.go`
- Create: `media-service/internal/storage/minio.go`
- Create: `media-service/internal/service/media_service.go`
- Create: `media-service/internal/handler/media_handler.go`
- Create: `media-service/cmd/main.go`

- [ ] **Step 1: Create media.proto**

```protobuf
syntax = "proto3";

package media;

option go_package = "github.com/yourusername/chatserver/media-service/proto";

service MediaService {
  rpc Upload(UploadRequest) returns (MediaResponse);
  rpc GetMedia(GetMediaRequest) returns (MediaResponse);
  rpc DeleteMedia(DeleteMediaRequest) returns (EmptyResponse);
}

message UploadRequest {
  string user_id = 1;
  string filename = 2;
  string content_type = 3;
  bytes data = 4;
}

message GetMediaRequest {
  string media_id = 1;
}

message DeleteMediaRequest {
  string media_id = 1;
  string user_id = 2;
}

message MediaResponse {
  Media media = 1;
}

message Media {
  string id = 1;
  string user_id = 2;
  string filename = 3;
  string content_type = 4;
  string url = 5;
  int64 size = 6;
  int64 created_at = 7;
}

message EmptyResponse {}
```

- [ ] **Step 2: Implement storage abstraction**

```go
// media-service/internal/storage/storage.go
package storage

import (
	"context"
	"io"
)

type Storage interface {
	Upload(ctx context.Context, key string, reader io.Reader, contentType string) (string, error)
	Download(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
	GetURL(key string) string
}
```

- [ ] **Step 3: Implement MinIO storage**

```go
// media-service/internal/storage/minio.go
package storage

import (
	"context"
	"fmt"
	"io"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinIOStorage struct {
	client     *minio.Client
	bucketName string
	endpoint   string
}

func NewMinIOStorage(endpoint, accessKey, secretKey, bucketName string, useSSL bool) (*MinIOStorage, error) {
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	exists, err := client.BucketExists(ctx, bucketName)
	if err != nil {
		return nil, err
	}

	if !exists {
		err = client.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{})
		if err != nil {
			return nil, err
		}
	}

	return &MinIOStorage{
		client:     client,
		bucketName: bucketName,
		endpoint:   endpoint,
	}, nil
}

func (s *MinIOStorage) Upload(ctx context.Context, key string, reader io.Reader, contentType string) (string, error) {
	_, err := s.client.PutObject(ctx, s.bucketName, key, reader, -1, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return "", err
	}

	return s.GetURL(key), nil
}

func (s *MinIOStorage) Download(ctx context.Context, key string) (io.ReadCloser, error) {
	return s.client.GetObject(ctx, s.bucketName, key, minio.GetObjectOptions{})
}

func (s *MinIOStorage) Delete(ctx context.Context, key string) error {
	return s.client.RemoveObject(ctx, s.bucketName, key, minio.RemoveObjectOptions{})
}

func (s *MinIOStorage) GetURL(key string) string {
	protocol := "http"
	return fmt.Sprintf("%s://%s/%s/%s", protocol, s.endpoint, s.bucketName, key)
}
```

- [ ] **Step 4: Implement remaining service components**

- `media.go` model
- `media_service.go` with upload/retrieve logic
- `media_handler.go` as gRPC handler

- [ ] **Step 5: Create main.go and add to workspace**

Port 50056

- [ ] **Step 6: Commit**

```bash
git add media-service/
git commit -m "feat: implement media service with MinIO storage"
```

---

## Phase 7: Notification Service

### Task 14: Implement Notification Service

**Covers:** S3

**Files:**
- Create: `notification-service/proto/notification.proto`
- Create: `notification-service/internal/model/notification.go`
- Create: `notification-service/internal/repository/notification_repository.go`
- Create: `notification-service/internal/service/notification_service.go`
- Create: `notification-service/internal/handler/notification_handler.go`
- Create: `notification-service/cmd/main.go`

- [ ] **Step 1: Create notification.proto**

```protobuf
syntax = "proto3";

package notification;

option go_package = "github.com/yourusername/chatserver/notification-service/proto";

service NotificationService {
  rpc CreateNotification(CreateNotificationRequest) returns (NotificationResponse);
  rpc GetNotifications(GetNotificationsRequest) returns (GetNotificationsResponse);
  rpc MarkAsRead(MarkAsReadRequest) returns (EmptyResponse);
  rpc MarkAllAsRead(MarkAllAsReadRequest) returns (EmptyResponse);
  rpc GetUnreadCount(GetUnreadCountRequest) returns (UnreadCountResponse);
}

message CreateNotificationRequest {
  string user_id = 1;
  string type = 2; // message/friend_request/call/system
  string title = 3;
  string body = 4;
  string data = 5; // JSON string with additional data
}

message GetNotificationsRequest {
  string user_id = 1;
  int32 limit = 2;
  int32 offset = 3;
  bool unread_only = 4;
}

message GetNotificationsResponse {
  repeated Notification notifications = 1;
  int32 total = 2;
}

message MarkAsReadRequest {
  string notification_id = 1;
  string user_id = 2;
}

message MarkAllAsReadRequest {
  string user_id = 1;
}

message GetUnreadCountRequest {
  string user_id = 1;
}

message UnreadCountResponse {
  int32 count = 1;
}

message NotificationResponse {
  Notification notification = 1;
}

message Notification {
  string id = 1;
  string user_id = 2;
  string type = 3;
  string title = 4;
  string body = 5;
  string data = 6;
  bool read = 7;
  int64 created_at = 8;
}

message EmptyResponse {}
```

- [ ] **Step 2: Implement notification service**

Follow established patterns for model, repository, service, handler

- [ ] **Step 3: Create main.go and add to workspace**

Port 50057

- [ ] **Step 4: Commit**

```bash
git add notification-service/
git commit -m "feat: implement notification service"
```

---

## Phase 8: Call Service

### Task 15: Implement Call Service

**Covers:** S3

**Files:**
- Create: `call-service/proto/call.proto`
- Create: `call-service/internal/model/call.go`
- Create: `call-service/internal/signaling/signaling.go`
- Create: `call-service/internal/service/call_service.go`
- Create: `call-service/internal/handler/call_handler.go`
- Create: `call-service/cmd/main.go`

- [ ] **Step 1: Create call.proto**

```protobuf
syntax = "proto3";

package call;

option go_package = "github.com/yourusername/chatserver/call-service/proto";

service CallService {
  rpc InitiateCall(InitiateCallRequest) returns (CallResponse);
  rpc AcceptCall(AcceptCallRequest) returns (CallResponse);
  rpc RejectCall(RejectCallRequest) returns (CallResponse);
  rpc EndCall(EndCallRequest) returns (CallResponse);
  rpc GetActiveCall(GetActiveCallRequest) returns (CallResponse);
  rpc HandleSignal(SignalRequest) returns (SignalResponse);
}

message InitiateCallRequest {
  string caller_id = 1;
  string callee_id = 2;
  string type = 3; // audio/video
}

message AcceptCallRequest {
  string call_id = 1;
  string user_id = 2;
}

message RejectCallRequest {
  string call_id = 1;
  string user_id = 2;
}

message EndCallRequest {
  string call_id = 1;
  string user_id = 2;
}

message GetActiveCallRequest {
  string user_id = 1;
}

message SignalRequest {
  string call_id = 1;
  string from_user_id = 2;
  string to_user_id = 3;
  string type = 4; // offer/answer/ice-candidate
  string data = 5; // SDP or ICE candidate data
}

message SignalResponse {
  bool success = 1;
}

message CallResponse {
  Call call = 1;
}

message Call {
  string id = 1;
  string caller_id = 2;
  string callee_id = 3;
  string type = 4;
  string status = 5; // ringing/active/ended/rejected
  int64 started_at = 6;
  int64 ended_at = 7;
  int64 duration = 8; // seconds
}
```

- [ ] **Step 2: Implement signaling logic**

```go
// call-service/internal/signaling/signaling.go
package signaling

import (
	"sync"

	"github.com/yourusername/chatserver/shared/logger"
	"go.uber.org/zap"
)

type SignalType string

const (
	SignalOffer       SignalType = "offer"
	SignalAnswer      SignalType = "answer"
	SignalICECandidate SignalType = "ice-candidate"
)

type SignalMessage struct {
	CallID     string     `json:"call_id"`
	FromUserID string     `json:"from_user_id"`
	ToUserID   string     `json:"to_user_id"`
	Type       SignalType `json:"type"`
	Data       string     `json:"data"`
}

type SignalHandler func(message SignalMessage) error

type SignalingManager struct {
	handlers map[string]SignalHandler // user_id -> handler
	mu       sync.RWMutex
}

func NewSignalingManager() *SignalingManager {
	return &SignalingManager{
		handlers: make(map[string]SignalHandler),
	}
}

func (m *SignalingManager) RegisterHandler(userID string, handler SignalHandler) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.handlers[userID] = handler
}

func (m *SignalingManager) UnregisterHandler(userID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.handlers, userID)
}

func (m *SignalingManager) SendSignal(message SignalMessage) error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	handler, exists := m.handlers[message.ToUserID]
	if !exists {
		logger.Warn("User not connected for signaling",
			zap.String("user_id", message.ToUserID))
		return nil
	}

	return handler(message)
}
```

- [ ] **Step 3: Implement remaining service components**

- `call.go` model
- `call_service.go` with call lifecycle management
- `call_handler.go` as gRPC handler

- [ ] **Step 4: Create main.go and add to workspace**

Port 50058

- [ ] **Step 5: Commit**

```bash
git add call-service/
git commit -m "feat: implement call service with WebRTC signaling"
```

---

## Phase 9: API Gateway

### Task 16: Implement API Gateway

**Covers:** S3

**Files:**
- Create: `api-gateway/internal/handler/user_handler.go`
- Create: `api-gateway/internal/handler/chat_handler.go`
- Create: `api-gateway/internal/handler/friend_handler.go`
- Create: `api-gateway/internal/handler/message_handler.go`
- Create: `api-gateway/internal/handler/media_handler.go`
- Create: `api-gateway/internal/handler/call_handler.go`
- Create: `api-gateway/internal/handler/notification_handler.go`
- Create: `api-gateway/internal/handler/sse_handler.go`
- Create: `api-gateway/internal/middleware/auth.go`
- Create: `api-gateway/internal/middleware/cors.go`
- Create: `api-gateway/internal/proxy/grpc_client.go`
- Create: `api-gateway/cmd/main.go`

- [ ] **Step 1: Create gRPC client wrapper**

```go
// api-gateway/internal/proxy/grpc_client.go
package proxy

import (
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type GRPCClients struct {
	UserConn         *grpc.ClientConn
	FriendConn       *grpc.ClientConn
	ChatConn         *grpc.ClientConn
	MessageConn      *grpc.ClientConn
	MediaConn        *grpc.ClientConn
	CallConn         *grpc.ClientConn
	NotificationConn *grpc.ClientConn
}

func NewGRPCClients(userAddr, friendAddr, chatAddr, messageAddr, mediaAddr, callAddr, notificationAddr string) (*GRPCClients, error) {
	conns := make([]*grpc.ClientConn, 7)
	addrs := []string{userAddr, friendAddr, chatAddr, messageAddr, mediaAddr, callAddr, notificationAddr}

	for i, addr := range addrs {
		conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			return nil, fmt.Errorf("failed to connect to %s: %v", addr, err)
		}
		conns[i] = conn
	}

	return &GRPCClients{
		UserConn:         conns[0],
		FriendConn:       conns[1],
		ChatConn:         conns[2],
		MessageConn:      conns[3],
		MediaConn:        conns[4],
		CallConn:         conns[5],
		NotificationConn: conns[6],
	}, nil
}

func (c *GRPCClients) Close() {
	conns := []*grpc.ClientConn{
		c.UserConn, c.FriendConn, c.ChatConn,
		c.MessageConn, c.MediaConn, c.CallConn,
		c.NotificationConn,
	}

	for _, conn := range conns {
		if conn != nil {
			conn.Close()
		}
	}
}
```

- [ ] **Step 2: Create auth middleware**

```go
// api-gateway/internal/middleware/auth.go
package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/chatserver/shared/auth"
)

func AuthMiddleware(jwtManager *auth.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authorization header required"})
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization format"})
			c.Abort()
			return
		}

		claims, err := jwtManager.Verify(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Next()
	}
}
```

- [ ] **Step 3: Create CORS middleware**

```go
// api-gateway/internal/middleware/cors.go
package middleware

import (
	"github.com/gin-gonic/gin"
)

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
```

- [ ] **Step 4: Create SSE handler for real-time updates**

```go
// api-gateway/internal/handler/sse_handler.go
package handler

import (
	"fmt"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
)

type SSEClient struct {
	UserID string
	Chan   chan string
}

type SSEHandler struct {
	clients map[string][]*SSEClient
	mu      sync.RWMutex
}

func NewSSEHandler() *SSEHandler {
	return &SSEHandler{
		clients: make(map[string][]*SSEClient),
	}
}

func (h *SSEHandler) Connect(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	client := &SSEClient{
		UserID: userID,
		Chan:   make(chan string, 100),
	}

	h.mu.Lock()
	h.clients[userID] = append(h.clients[userID], client)
	h.mu.Unlock()

	defer func() {
		h.mu.Lock()
		clients := h.clients[userID]
		for i, cl := range clients {
			if cl == client {
				h.clients[userID] = append(clients[:i], clients[i+1:]...)
				break
			}
		}
		h.mu.Unlock()
		close(client.Chan)
	}()

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")

	c.Stream(func(w gin.StreamWriter) bool {
		if msg, ok := <-client.Chan; ok {
			fmt.Fprintf(w, "data: %s\n\n", msg)
			return true
		}
		return false
	})
}

func (h *SSEHandler) SendToUser(userID string, message string) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	clients, exists := h.clients[userID]
	if !exists {
		return
	}

	for _, client := range clients {
		select {
		case client.Chan <- message:
		default:
			// Channel full, skip
		}
	}
}
```

- [ ] **Step 5: Create HTTP handlers for each service**

Create handlers that convert HTTP requests to gRPC calls:
- `user_handler.go` - Register, Login, GetProfile, UpdateProfile, SearchUsers
- `friend_handler.go` - SendRequest, AcceptRequest, RejectRequest, RemoveFriend, GetFriends, GetRequests
- `chat_handler.go` - CreateConversation, GetConversation, ListConversations, DeleteConversation, AddParticipant, RemoveParticipant
- `message_handler.go` - SendMessage, GetMessages, DeleteMessage, UpdateStatus
- `media_handler.go` - Upload, GetMedia, DeleteMedia
- `call_handler.go` - InitiateCall, AcceptCall, RejectCall, EndCall
- `notification_handler.go` - GetNotifications, MarkAsRead, MarkAllAsRead, GetUnreadCount

- [ ] **Step 6: Create main.go with route setup**

```go
// api-gateway/cmd/main.go
package main

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/chatserver/api-gateway/internal/handler"
	"github.com/yourusername/chatserver/api-gateway/internal/middleware"
	"github.com/yourusername/chatserver/api-gateway/internal/proxy"
	"github.com/yourusername/chatserver/shared/auth"
	"github.com/yourusername/chatserver/shared/config"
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
		// Public routes
		api.POST("/users/register", userHandler.Register)
		api.POST("/users/login", userHandler.Login)

		// Protected routes
		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware(jwtManager))
		{
			// User routes
			protected.GET("/users/profile", userHandler.GetProfile)
			protected.PUT("/users/profile", userHandler.UpdateProfile)
			protected.GET("/users/search", userHandler.SearchUsers)

			// Friend routes
			protected.POST("/friends/request", friendHandler.SendRequest)
			protected.POST("/friends/accept", friendHandler.AcceptRequest)
			protected.POST("/friends/reject", friendHandler.RejectRequest)
			protected.DELETE("/friends/:id", friendHandler.RemoveFriend)
			protected.GET("/friends", friendHandler.GetFriends)
			protected.GET("/friends/requests", friendHandler.GetRequests)

			// Chat routes
			protected.POST("/conversations", chatHandler.CreateConversation)
			protected.GET("/conversations", chatHandler.ListConversations)
			protected.GET("/conversations/:id", chatHandler.GetConversation)
			protected.DELETE("/conversations/:id", chatHandler.DeleteConversation)
			protected.POST("/conversations/:id/participants", chatHandler.AddParticipant)
			protected.DELETE("/conversations/:id/participants/:uid", chatHandler.RemoveParticipant)

			// Message routes
			protected.GET("/conversations/:id/messages", messageHandler.GetMessages)
			protected.POST("/conversations/:id/messages", messageHandler.SendMessage)
			protected.DELETE("/messages/:id", messageHandler.DeleteMessage)
			protected.PUT("/messages/:id/status", messageHandler.UpdateStatus)

			// Media routes
			protected.POST("/media/upload", mediaHandler.Upload)
			protected.GET("/media/:id", mediaHandler.GetMedia)
			protected.DELETE("/media/:id", mediaHandler.DeleteMedia)

			// Call routes
			protected.POST("/calls/initiate", callHandler.InitiateCall)
			protected.POST("/calls/accept", callHandler.AcceptCall)
			protected.POST("/calls/reject", callHandler.RejectCall)
			protected.POST("/calls/end", callHandler.EndCall)

			// Notification routes
			protected.GET("/notifications", notificationHandler.GetNotifications)
			protected.GET("/notifications/unread/count", notificationHandler.GetUnreadCount)
			protected.POST("/notifications/:id/read", notificationHandler.MarkAsRead)
			protected.POST("/notifications/read-all", notificationHandler.MarkAllAsRead)

			// SSE
			protected.GET("/sse/connect", sseHandler.Connect)
		}
	}

	logger.Info("API Gateway started", zap.String("port", cfg.Server.Port))
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		logger.Error("Failed to start server", zap.Error(err))
		log.Fatal(err)
	}
}
```

- [ ] **Step 7: Create config and add to workspace**

```yaml
# api-gateway/config/config.yaml
server:
  port: "8080"

jwt:
  secret: "your-secret-key-change-in-production"
  expiration: 24

services:
  user: "localhost:50051"
  friend: "localhost:50052"
  chat: "localhost:50053"
  message: "localhost:50054"
  media: "localhost:50056"
  call: "localhost:50058"
  notification: "localhost:50057"
```

```bash
cd api-gateway
go mod init github.com/yourusername/chatserver/api-gateway
go mod edit -replace github.com/yourusername/chatserver/shared=../shared
go get github.com/gin-gonic/gin
go get google.golang.org/grpc

cd ..
go work use ./api-gateway
```

- [ ] **Step 8: Commit**

```bash
git add api-gateway/
git commit -m "feat: implement API gateway with REST endpoints and SSE"
```

---

## Phase 10: Testing and Documentation

### Task 17: Write Unit Tests

**Covers:** All

**Files:**
- Create: `user-service/internal/service/user_service_test.go`
- Create: `message-service/internal/service/message_service_test.go`

- [ ] **Step 1: Create user service test**

```go
// user-service/internal/service/user_service_test.go
package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/yourusername/chatserver/user-service/internal/model"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, input model.CreateUserInput) (*model.User, error) {
	args := m.Called(ctx, input)
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*model.User, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) Update(ctx context.Context, id primitive.ObjectID, input model.UpdateUserInput) (*model.User, error) {
	args := m.Called(ctx, id, input)
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) Search(ctx context.Context, query string, limit, offset int32) ([]model.User, int32, error) {
	args := m.Called(ctx, query, limit, offset)
	return args.Get(0).([]model.User), args.Get(1).(int32), args.Error(2)
}

func TestRegister(t *testing.T) {
	mockRepo := new(MockUserRepository)
	mockJWT := &auth.JWTManager{}
	service := NewUserService(mockRepo, mockJWT)

	input := model.CreateUserInput{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
	}

	expectedUser := &model.User{
		ID:       primitive.NewObjectID(),
		Username: input.Username,
		Email:    input.Email,
	}

	mockRepo.On("FindByEmail", mock.Anything, input.Email).Return(nil, nil)
	mockRepo.On("Create", mock.Anything, input).Return(expectedUser, nil)

	user, err := service.Register(context.Background(), input.Username, input.Email, input.Password)

	assert.NoError(t, err)
	assert.Equal(t, expectedUser.Username, user.Username)
	mockRepo.AssertExpectations(t)
}

func TestRegisterDuplicateEmail(t *testing.T) {
	mockRepo := new(MockUserRepository)
	mockJWT := &auth.JWTManager{}
	service := NewUserService(mockRepo, mockJWT)

	existingUser := &model.User{
		ID:    primitive.NewObjectID(),
		Email: "existing@example.com",
	}

	mockRepo.On("FindByEmail", mock.Anything, "existing@example.com").Return(existingUser, nil)

	_, err := service.Register(context.Background(), "newuser", "existing@example.com", "password")

	assert.Error(t, err)
	assert.Equal(t, "email already exists", err.Error())
}
```

- [ ] **Step 2: Run tests**

```bash
cd user-service
go test ./internal/service/ -v
```

- [ ] **Step 3: Create message service test**

Similar pattern for message service tests

- [ ] **Step 4: Commit**

```bash
git add user-service/internal/service/*_test.go
git add message-service/internal/service/*_test.go
git commit -m "test: add unit tests for user and message services"
```

---

### Task 18: Create API Documentation

**Covers:** S3

**Files:**
- Create: `docs/api/openapi.yaml`

- [ ] **Step 1: Create OpenAPI spec**

Create a comprehensive OpenAPI 3.0 specification documenting all API endpoints

- [ ] **Step 2: Commit**

```bash
git add docs/api/
git commit -m "docs: add OpenAPI specification"
```

---

## Phase 11: Deployment Configuration

### Task 19: Create Production Dockerfiles

**Covers:** S5

**Files:**
- Create: `api-gateway/Dockerfile`
- Create: `user-service/Dockerfile`
- Create: `chat-service/Dockerfile`
- Create: `message-service/Dockerfile`
- Create: `friend-service/Dockerfile`
- Create: `offline-service/Dockerfile`
- Create: `media-service/Dockerfile`
- Create: `call-service/Dockerfile`
- Create: `notification-service/Dockerfile`

- [ ] **Step 1: Create service Dockerfile template**

```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
COPY ../shared ./shared

RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd

FROM alpine:3.19

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/main .

EXPOSE 8080

CMD ["./main"]
```

- [ ] **Step 2: Update docker-compose.yml for all services**

Add all microservices to docker-compose.yml with proper configuration

- [ ] **Step 3: Commit**

```bash
git add */Dockerfile docker-compose.yml
git commit -m "chore: add Dockerfiles for all services"
```

---

### Task 20: Create Makefile

**Covers:** S5

**Files:**
- Create: `Makefile`

- [ ] **Step 1: Create Makefile**

```makefile
.PHONY: all build test clean docker-up docker-down

SERVICES = api-gateway user-service friend-service chat-service message-service offline-service media-service call-service notification-service

all: build

build:
	@for service in $(SERVICES); do \
		echo "Building $$service..."; \
		cd $$service && go build -o bin/$$service ./cmd && cd ..; \
	done

test:
	@for service in $(SERVICES); do \
		echo "Testing $$service..."; \
		cd $$service && go test ./... && cd ..; \
	done

clean:
	@for service in $(SERVICES); do \
		rm -rf $$service/bin; \
	done

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

lint:
	@for service in $(SERVICES); do \
		echo "Linting $$service..."; \
		cd $$service && golangci-lint run && cd ..; \
	done

proto:
	@for service in user-service friend-service chat-service message-service offline-service media-service call-service notification-service; do \
		echo "Generating proto for $$service..."; \
		cd $$service && protoc --go_out=. --go_opt=paths=source_relative \
			--go-grpc_out=. --go-grpc_opt=paths=source_relative \
			proto/*.proto && cd ..; \
	done
```

- [ ] **Step 2: Commit**

```bash
git add Makefile
git commit -m "chore: add Makefile for build automation"
```

---

## Summary

This implementation plan covers:

1. **9 Microservices**: API Gateway, User, Friend, Chat, Message, Offline, Media, Call, Notification
2. **Complete CRUD operations** for all entities
3. **Real-time communication** via SSE
4. **Offline message handling**
5. **Media storage** with MinIO
6. **WebRTC signaling** for voice/video calls
7. **Docker deployment** configuration
8. **Unit tests** for core services
9. **API documentation** with OpenAPI

**Estimated Total Tasks**: 20
**Estimated Time**: 40-60 hours for full implementation