FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY shared/go.mod shared/go.sum ./shared/
COPY message-service/go.mod message-service/go.sum ./message-service/

RUN cd message-service && go mod download

COPY shared ./shared
COPY message-service ./message-service

RUN cd message-service && CGO_ENABLED=0 GOOS=linux go build -o main ./cmd

FROM alpine:3.19

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/message-service/main .
COPY --from=builder /app/message-service/config ./config

EXPOSE 50054

CMD ["./main"]
