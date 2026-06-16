FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY shared/go.mod shared/go.sum ./shared/
COPY notification-service/go.mod notification-service/go.sum ./notification-service/

RUN cd notification-service && go mod download

COPY shared ./shared
COPY notification-service ./notification-service

RUN cd notification-service && CGO_ENABLED=0 GOOS=linux go build -o main ./cmd

FROM alpine:3.19

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/notification-service/main .
COPY --from=builder /app/notification-service/config ./config

EXPOSE 50057

CMD ["./main"]
