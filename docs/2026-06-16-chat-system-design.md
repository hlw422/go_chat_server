# Go Chat System Design

## [S1] 整体架构

微服务架构，包含以下服务：

**核心服务**：
- `api-gateway` - API网关，统一入口，路由和认证
- `user-service` - 用户注册、登录、资料管理
- `chat-service` - 单聊、群聊消息处理
- `message-service` - 消息存储和历史记录
- `offline-service` - 离线消息处理和存储
- `notification-service` - 推送通知
- `media-service` - 多媒体文件上传和管理
- `call-service` - 音视频通话信令处理
- `friend-service` - 好友关系管理

**基础设施**：
- MongoDB - 消息和用户数据存储
- Redis - 会话缓存、在线状态、消息队列
- MinIO/S3 - 文件存储
- Nginx - 负载均衡

**通信方式**：
- 服务间：gRPC
- 客户端到服务器：REST API + SSE

**离线消息流程**：
1. 用户A发送消息给用户B
2. chat-service检查用户B是否在线
3. 如果离线，将消息存入offline-service
4. 用户B上线时，从offline-service拉取未读消息
5. 标记消息为已送达

## [S2] 数据库设计

### MongoDB Collections

**users** - 用户集合
```json
{
  "_id": ObjectId,
  "username": String,
  "email": String,
  "password_hash": String,
  "avatar_url": String,
  "status": String, // online/offline/away
  "last_seen": DateTime,
  "created_at": DateTime
}
```

**conversations** - 会话集合
```json
{
  "_id": ObjectId,
  "type": String, // single/group
  "participants": [ObjectId],
  "group_name": String, // 仅群聊
  "group_avatar": String, // 仅群聊
  "last_message": {
    "content": String,
    "sender_id": ObjectId,
    "timestamp": DateTime
  },
  "created_at": DateTime
}
```

**messages** - 消息集合
```json
{
  "_id": ObjectId,
  "conversation_id": ObjectId,
  "sender_id": ObjectId,
  "type": String, // text/image/file/audio/video
  "content": String,
  "media_url": String,
  "status": String, // sent/delivered/read
  "created_at": DateTime
}
```

**offline_messages** - 离线消息集合
```json
{
  "_id": ObjectId,
  "user_id": ObjectId,
  "message_id": ObjectId,
  "conversation_id": ObjectId,
  "delivered": Boolean,
  "created_at": DateTime
}
```

**friends** - 好友关系集合
```json
{
  "_id": ObjectId,
  "user_id": ObjectId,
  "friend_id": ObjectId,
  "status": String, // pending/accepted/rejected
  "created_at": DateTime
}
```

## [S3] API设计

### 用户服务 API
- `POST /api/v1/users/register` - 用户注册
- `POST /api/v1/users/login` - 用户登录
- `GET /api/v1/users/profile` - 获取用户资料
- `PUT /api/v1/users/profile` - 更新用户资料
- `GET /api/v1/users/search` - 搜索用户

### 好友服务 API
- `POST /api/v1/friends/request` - 发送好友请求
- `POST /api/v1/friends/accept` - 接受好友请求
- `POST /api/v1/friends/reject` - 拒绝好友请求
- `DELETE /api/v1/friends/:id` - 删除好友
- `GET /api/v1/friends` - 获取好友列表
- `GET /api/v1/friends/requests` - 获取好友请求列表

### 会话服务 API
- `GET /api/v1/conversations` - 获取会话列表
- `POST /api/v1/conversations` - 创建会话
- `GET /api/v1/conversations/:id` - 获取会话详情
- `DELETE /api/v1/conversations/:id` - 删除会话
- `POST /api/v1/conversations/:id/participants` - 添加群成员
- `DELETE /api/v1/conversations/:id/participants/:uid` - 移除群成员

### 消息服务 API
- `GET /api/v1/conversations/:id/messages` - 获取消息历史
- `POST /api/v1/conversations/:id/messages` - 发送消息
- `DELETE /api/v1/messages/:id` - 删除消息
- `PUT /api/v1/messages/:id/status` - 更新消息状态

### 媒体服务 API
- `POST /api/v1/media/upload` - 上传文件
- `GET /api/v1/media/:id` - 获取文件

### 通话服务 API
- `POST /api/v1/calls/initiate` - 发起通话
- `POST /api/v1/calls/accept` - 接听通话
- `POST /api/v1/calls/reject` - 拒绝通话
- `POST /api/v1/calls/end` - 结束通话

### SSE 端点
- `GET /api/v1/sse/connect` - 建立SSE连接
- 事件类型：`message`, `typing`, `status`, `call`, `notification`, `friend_request`

## [S4] 项目目录结构

```
chatserver/
├── api-gateway/          # API网关服务
│   ├── cmd/
│   ├── internal/
│   │   ├── handler/      # HTTP处理器
│   │   ├── middleware/    # 中间件
│   │   └── proxy/        # 请求代理
│   ├── config/
│   └── main.go
│
├── user-service/         # 用户服务
│   ├── cmd/
│   ├── internal/
│   │   ├── handler/      # gRPC处理器
│   │   ├── service/      # 业务逻辑
│   │   ├── repository/   # 数据访问
│   │   └── model/        # 数据模型
│   ├── proto/            # gRPC定义
│   └── main.go
│
├── chat-service/         # 聊天服务
│   ├── cmd/
│   ├── internal/
│   │   ├── handler/
│   │   ├── service/
│   │   ├── repository/
│   │   └── model/
│   ├── proto/
│   └── main.go
│
├── message-service/      # 消息服务
│   ├── cmd/
│   ├── internal/
│   │   ├── handler/
│   │   ├── service/
│   │   ├── repository/
│   │   └── model/
│   ├── proto/
│   └── main.go
│
├── offline-service/      # 离线消息服务
│   ├── cmd/
│   ├── internal/
│   │   ├── handler/
│   │   ├── service/
│   │   ├── repository/
│   │   └── model/
│   ├── proto/
│   └── main.go
│
├── media-service/        # 媒体服务
│   ├── cmd/
│   ├── internal/
│   │   ├── handler/
│   │   ├── service/
│   │   ├── storage/      # 文件存储抽象
│   │   └── model/
│   ├── proto/
│   └── main.go
│
├── call-service/         # 通话服务
│   ├── cmd/
│   ├── internal/
│   │   ├── handler/
│   │   ├── service/
│   │   ├── signaling/    # 信令处理
│   │   └── model/
│   ├── proto/
│   └── main.go
│
├── notification-service/ # 通知服务
│   ├── cmd/
│   ├── internal/
│   │   ├── handler/
│   │   ├── service/
│   │   ├── push/         # 推送实现
│   │   └── model/
│   ├── proto/
│   └── main.go
│
├── friend-service/       # 好友服务
│   ├── cmd/
│   ├── internal/
│   │   ├── handler/
│   │   ├── service/
│   │   ├── repository/
│   │   └── model/
│   ├── proto/
│   └── main.go
│
├── shared/               # 共享代码
│   ├── config/           # 配置工具
│   ├── logger/           # 日志工具
│   ├── database/         # 数据库连接
│   ├── redis/            # Redis连接
│   └── auth/             # 认证工具
│
├── deploy/               # 部署配置
│   ├── docker/
│   ├── k8s/
│   └── nginx/
│
├── docs/                 # 文档
│   ├── api/
│   └── architecture/
│
├── go.work               # Go工作空间
├── docker-compose.yml
└── Makefile
```

## [S5] 技术栈和依赖

**核心框架**：
- Go 1.21+
- gRPC - 服务间通信
- Protocol Buffers - 序列化

**Web框架**：
- Gin - HTTP路由和中间件

**数据库**：
- MongoDB - 主数据库
- Redis - 缓存和会话

**存储**：
- MinIO - 文件存储（S3兼容）

**消息队列**：
- Redis Pub/Sub - 实时消息分发
- 或 NATS - 轻量级消息队列

**认证**：
- JWT - 令牌认证
- bcrypt - 密码加密

**日志**：
- Zap - 高性能日志

**配置**：
- Viper - 配置管理

**部署**：
- Docker - 容器化
- Docker Compose - 本地开发
- Nginx - 反向代理和负载均衡

**开发工具**：
- golangci-lint - 代码检查
- swag - API文档生成
- mockery - Mock生成

## 实现优先级建议

### Phase 1: 核心功能
1. 用户服务（注册、登录）
2. 好友服务（添加、删除好友）
3. 单聊功能
4. 消息存储

### Phase 2: 扩展功能
1. 群聊功能
2. 多媒体消息
3. 离线消息
4. 消息状态

### Phase 3: 高级功能
1. 音视频通话
2. 推送通知
3. 消息加密
4. 性能优化

## 注意事项

1. **服务发现**：考虑使用Consul或etcd进行服务发现
2. **配置中心**：使用Consul或Nacos进行配置管理
3. **链路追踪**：集成Jaeger或Zipkin
4. **监控告警**：集成Prometheus和Grafana
5. **日志聚合**：使用ELK或Loki
6. **安全性**：HTTPS、WSS、数据加密
7. **性能**：连接池、缓存策略、消息压缩