.PHONY: dev dev-backend dev-frontend build test lint clean

PORT ?= 8095
FRONTEND_PORT ?= 5174

dev:
	@echo "Starting Onora Architecture Studio (Go :$(PORT) + React :$(FRONTEND_PORT))..."
	@trap 'kill 0' INT TERM EXIT; \
	(cd backend && PORT=$(PORT) go run ./cmd/server) & \
	(cd frontend && pnpm dev --port $(FRONTEND_PORT)) & \
	wait

dev-backend:
	cd backend && PORT=$(PORT) go run ./cmd/server

dev-frontend:
	cd frontend && pnpm dev --port $(FRONTEND_PORT)

build:
	cd frontend && pnpm build
	cd backend && mkdir -p bin && go build -o bin/onora-studio ./cmd/server

test:
	cd backend && go vet ./... && go test -race ./...
	cd frontend && pnpm typecheck && pnpm test

lint:
	cd backend && go vet ./...
	cd frontend && pnpm lint && pnpm typecheck

clean:
	rm -rf backend/bin frontend/dist .onora-game-data backend/.onora-game-data
