.PHONY: build run test clean docker-up docker-down migrate swagger

# Development
build:
	cd backend && go build -o bin/server ./cmd/server

run:
	cd backend && go run ./cmd/server

test:
	cd backend && go test -v ./...

clean:
	rm -rf backend/bin

# Docker
docker-up:
	docker-compose up -d --build

docker-down:
	docker-compose down -v

docker-logs:
	docker-compose logs -f

# Database
migrate:
	cd backend && go run ./cmd/server -migrate

# Documentation
swagger:
	cd backend && swag init -g cmd/server/main.go -o docs

# Extension build
ext-build:
	cd extension && npm run build

ext-dev:
	cd extension && npm run dev

# Frontend
frontend-dev:
	cd frontend && npm run dev

frontend-build:
	cd frontend && npm run build

# All-in-one setup
setup: docker-up
	@echo "Enterprise Browser Security Platform is running!"
	@echo "API: http://localhost:8080"
	@echo "Dashboard: http://localhost:3000"
	@echo "Swagger: http://localhost:8080/swagger/index.html"
