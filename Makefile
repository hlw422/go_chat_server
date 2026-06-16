.PHONY: all build test clean lint

all: build

build:
	go build ./...

test:
	go test ./...

clean:
	go clean ./...

lint:
	golangci-lint run ./...

.PHONY: build-%
build-%:
	go build ./$*

.PHONY: test-%
test-%:
	go test ./$*

.PHONY: docker-up
docker-up:
	docker-compose up -d

.PHONY: docker-down
docker-down:
	docker-compose down
