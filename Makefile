.PHONY: build test deploy clean dev help

# Variables
BINARY_NAME=umpire
VERSION=1.0.0
GOOS=$(shell go env GOOS)
GOARCH=$(shell go env GOARCH)

# Build
build:
	@echo "Building Cyvra Umpire..."
	CGO_ENABLED=0 go build -ldflags="-w -s" -o bin/$(BINARY_NAME) ./cmd/umpire

build-all:
	GOOS=linux GOARCH=amd64 go build -o bin/$(BINARY_NAME)-linux-amd64 ./cmd/umpire
	GOOS=darwin GOARCH=amd64 go build -o bin/$(BINARY_NAME)-darwin-amd64 ./cmd/umpire

# Test
test:
	@echo "Running tests..."
	go test -v ./...

test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

test-e2e:
	go test -v ./tests/e2e/... -timeout 30m

# Development
dev:
	docker-compose up -d
	cd web && npm run dev

dev-stop:
	docker-compose down

# Deployment
deploy-k8s:
	kubectl apply -f deployments/kubernetes/

deploy-rollback:
	kubectl rollout undo deployment/cyvra-umpire -n cyvra

# Docker
docker-build:
	docker build -f deployments/Dockerfile.umpire -t cyvra/umpire:$(VERSION) .

docker-push:
	docker push cyvra/umpire:$(VERSION)

# Clean
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html
	go clean

# Help
help:
	@echo "Cyvra Platform Makefile"
	@echo ""
	@echo "Commands:"
	@echo "  make build          - Build binary"
	@echo "  make test           - Run tests"
	@echo "  make dev            - Start development environment"
	@echo "  make deploy-k8s     - Deploy to Kubernetes"
	@echo "  make clean          - Clean build artifacts"
	@echo "  make help           - Show this help"
