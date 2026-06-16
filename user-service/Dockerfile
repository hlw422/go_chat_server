FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY shared/go.mod shared/go.sum ./shared/
COPY user-service/go.mod user-service/go.sum ./user-service/

RUN cd user-service && go mod download

COPY shared ./shared
COPY user-service ./user-service

RUN cd user-service && CGO_ENABLED=0 GOOS=linux go build -o main ./cmd

FROM alpine:3.19

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/user-service/main .
COPY --from=builder /app/user-service/config ./config

EXPOSE 50051

CMD ["./main"]
