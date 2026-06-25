.PHONY: dev dev-backend dev-frontend build build-backend build-frontend clean

# Development
dev:
	@echo "Starting backend and frontend..."
	@make -j2 dev-backend dev-frontend

dev-backend:
	@echo "Starting Go backend..."
	cd backend && go run cmd/server/main.go

dev-frontend:
	@echo "Starting frontend dev server..."
	cd frontend && npm run dev

# Build
build: build-backend build-frontend

build-backend:
	@echo "Building Go backend..."
	cd backend && CGO_ENABLED=0 GOOS=linux go build -o ../bin/music-support ./cmd/server

build-frontend:
	@echo "Building frontend..."
	cd frontend && npm run build

# Docker
docker-up:
	docker compose up -d --build

docker-down:
	docker compose down

# Clean
clean:
	rm -rf bin/
	rm -rf frontend/dist/
	rm -rf frontend/node_modules/
