.PHONY: all build test clean docker-up docker-down

SERVICES = api-gateway user-service friend-service chat-service message-service offline-service media-service call-service notification-service

all: build

build:
	@for service in $(SERVICES); do \
		echo "Building $$service..."; \
		cd $$service && go build -o bin/$$service ./cmd && cd ..; \
	done

test:
	@for service in $(SERVICES); do \
		echo "Testing $$service..."; \
		cd $$service && go test ./... && cd ..; \
	done

clean:
	@for service in $(SERVICES); do \
		rm -rf $$service/bin; \
	 done

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

lint:
	@for service in $(SERVICES); do \
		echo "Linting $$service..."; \
		cd $$service && golangci-lint run && cd ..; \
	 done

proto:
	@for service in user-service friend-service chat-service message-service offline-service media-service call-service notification-service; do \
		echo "Generating proto for $$service..."; \
		cd $$service && protoc --go_out=. --go_opt=paths=source_relative \
			--go-grpc_out=. --go-grpc_opt=paths=source_relative \
			proto/*.proto && cd ..; \
	 done
