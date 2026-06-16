FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY shared/go.mod shared/go.sum ./shared/
COPY friend-service/go.mod friend-service/go.sum ./friend-service/

RUN cd friend-service && go mod download

COPY shared ./shared
COPY friend-service ./friend-service

RUN cd friend-service && CGO_ENABLED=0 GOOS=linux go build -o main ./cmd

FROM alpine:3.19

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/friend-service/main .
COPY --from=builder /app/friend-service/config ./config

EXPOSE 50052

CMD ["./main"]
