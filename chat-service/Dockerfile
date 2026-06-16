FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY shared/go.mod shared/go.sum ./shared/
COPY chat-service/go.mod chat-service/go.sum ./chat-service/

RUN cd chat-service && go mod download

COPY shared ./shared
COPY chat-service ./chat-service

RUN cd chat-service && CGO_ENABLED=0 GOOS=linux go build -o main ./cmd

FROM alpine:3.19

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/chat-service/main .
COPY --from=builder /app/chat-service/config ./config

EXPOSE 50053

CMD ["./main"]
