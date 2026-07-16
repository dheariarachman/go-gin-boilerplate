.PHONY: help build run test clean install-deps swagger docker-up docker-down docker-logs

help:
	@echo "Available commands:"
	@echo "  make install-deps    - Install Go dependencies"
	@echo "  make build           - Build the application"
	@echo "  make run             - Run the application"
	@echo "  make test            - Run tests (loads .env.testing)"
	@echo "  make swagger         - Regenerate Swagger docs (docs/)"
	@echo "  make clean           - Clean build artifacts"
	@echo "  make docker-up       - Start Docker containers"
	@echo "  make docker-down     - Stop Docker containers"
	@echo "  make docker-logs     - Follow Docker container logs"

install-deps:
	go mod download

build:
	CGO_ENABLED=0 go build -o bin/app cmd/main/main.go

run:
	go run cmd/main/main.go

test:
	@if [ -f .env.testing ]; then set -a && . ./.env.testing && set +a; fi && go test ./... -v

swagger:
	swag init -g cmd/main/main.go --parseInternal -o docs

clean:
	rm -rf bin/
	docker-compose down -v

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f