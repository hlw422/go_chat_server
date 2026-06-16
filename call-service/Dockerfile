FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY shared/go.mod shared/go.sum ./shared/
COPY call-service/go.mod call-service/go.sum ./call-service/

RUN cd call-service && go mod download

COPY shared ./shared
COPY call-service ./call-service

RUN cd call-service && CGO_ENABLED=0 GOOS=linux go build -o main ./cmd

FROM alpine:3.19

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/call-service/main .
COPY --from=builder /app/call-service/config ./config

EXPOSE 50058

CMD ["./main"]
