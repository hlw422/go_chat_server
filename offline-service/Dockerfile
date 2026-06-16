FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY shared/go.mod shared/go.sum ./shared/
COPY offline-service/go.mod offline-service/go.sum ./offline-service/

RUN cd offline-service && go mod download

COPY shared ./shared
COPY offline-service ./offline-service

RUN cd offline-service && CGO_ENABLED=0 GOOS=linux go build -o main ./cmd

FROM alpine:3.19

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/offline-service/main .
COPY --from=builder /app/offline-service/config ./config

EXPOSE 50055

CMD ["./main"]
