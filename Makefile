.PHONY: help build test lint fmt clean docker-up docker-down deploy

help:
	@echo "Available targets:"
	@echo "  build        Build all binaries"
	@echo "  test         Run tests with coverage"
	@echo "  lint         Run golangci-lint"
	@echo "  fmt          Format code"
	@echo "  docker-up    Start fabric network"
	@echo "  docker-down  Stop fabric network"
	@echo "  deploy       Deploy chaincode"

build:
	@mkdir -p bin
	go build -o bin/chaincode cmd/chaincode/main.go
	go build -o bin/client cmd/client/main.go
	go build -o bin/api cmd/api/main.go

test:
	go test -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

lint:
	golangci-lint run ./...

fmt:
	gofmt -w .
	go mod tidy

clean:
	rm -rf bin coverage.out coverage.html

docker-up:
	docker compose -f deployments/docker/docker-compose.yaml up -d

docker-down:
	docker compose -f deployments/docker/docker-compose.yaml down

deploy:
	./scripts/deploy.sh
