FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY shared/go.mod shared/go.sum ./shared/
COPY media-service/go.mod media-service/go.sum ./media-service/

RUN cd media-service && go mod download

COPY shared ./shared
COPY media-service ./media-service

RUN cd media-service && CGO_ENABLED=0 GOOS=linux go build -o main ./cmd

FROM alpine:3.19

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/media-service/main .
COPY --from=builder /app/media-service/config ./config

EXPOSE 50056

CMD ["./main"]
