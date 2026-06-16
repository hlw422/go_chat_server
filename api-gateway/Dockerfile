FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY shared/go.mod shared/go.sum ./shared/
COPY user-service/go.mod user-service/go.sum ./user-service/
COPY friend-service/go.mod friend-service/go.sum ./friend-service/
COPY chat-service/go.mod chat-service/go.sum ./chat-service/
COPY message-service/go.mod message-service/go.sum ./message-service/
COPY media-service/go.mod media-service/go.sum ./media-service/
COPY call-service/go.mod call-service/go.sum ./call-service/
COPY notification-service/go.mod notification-service/go.sum ./notification-service/
COPY api-gateway/go.mod api-gateway/go.sum ./api-gateway/

RUN cd api-gateway && go mod download

COPY shared ./shared
COPY user-service ./user-service
COPY friend-service ./friend-service
COPY chat-service ./chat-service
COPY message-service ./message-service
COPY media-service ./media-service
COPY call-service ./call-service
COPY notification-service ./notification-service
COPY api-gateway ./api-gateway

RUN cd api-gateway && CGO_ENABLED=0 GOOS=linux go build -o main ./cmd

FROM alpine:3.19

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/api-gateway/main .
COPY --from=builder /app/api-gateway/config ./config

EXPOSE 8080

CMD ["./main"]
