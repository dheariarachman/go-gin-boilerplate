.PHONY: help build run test clean install-deps docker-up docker-down

help:
	@echo "Available commands:"
	@echo "  make install-deps    - Install Go dependencies"
	@echo "  make build           - Build the application"
	@echo "  make run             - Run the application"
	@echo "  make test            - Run tests"
	@echo "  make clean           - Clean build artifacts"
	@echo "  make docker-up       - Start Docker containers"
	@echo "  make docker-down     - Stop Docker containers"

install-deps:
	go mod download

build:
	CGO_ENABLED=0 go build -o bin/app cmd/main/main.go

run:
	go run cmd/main/main.go

test:
	go test ./... -v

clean:
	rm -rf bin/
	docker-compose down -v

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f