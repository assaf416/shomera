.PHONY: help build run run-core run-agent run-employer seed clean install

help:
	@echo "Perla V2 - Go Microservices"
	@echo ""
	@echo "Available commands:"
	@echo "  make install      - Install dependencies"
	@echo "  make build        - Build all services"
	@echo "  make run-core     - Run Core API service on port 3001"
	@echo "  make run-agent    - Run Agent Web App on port 3002"
	@echo "  make run-employer - Run Employer Web App on port 3003"
	@echo "  make seed         - Seed database with import data"
	@echo "  make clean        - Clean build artifacts and database"

install:
	@echo "📦 Installing dependencies..."
	cd core && go mod download && go mod tidy
	cd ../shared && go mod download 2>/dev/null || echo "shared has no go.mod"
	@echo "✓ Dependencies installed"

build:
	@echo "🔨 Building services..."
	cd core && go build -o ../bin/core-api main.go
	@echo "✓ Build complete"

run-core:
	@echo "🚀 Starting Core API on port 3001..."
	cd core && PORT=3001 go run main.go

run-agent:
	@echo "🚀 Starting Agent Web App on port 3002..."
	cd agent-web && PORT=3002 go run main.go || echo "Agent service not yet implemented"

run-employer:
	@echo "🚀 Starting Employer Web App on port 3003..."
	cd employer-web && PORT=3003 go run main.go || echo "Employer service not yet implemented"

seed:
	@echo "🌱 Seeding database..."
	cd core && SEED_DATA_PATH=../import\ data/perla-export-tables.json go run main.go

test:
	@echo "🧪 Running tests..."
	cd core && go test ./...

clean:
	@echo "🧹 Cleaning..."
	rm -f core/perla.db
	rm -f agent-web/perla.db
	rm -f employer-web/perla.db
	rm -rf bin/
	@echo "✓ Clean complete"

dev:
	@echo "👨‍💻 Starting development environment..."
	@echo "To run all services, open multiple terminals and run:"
	@echo "  Terminal 1: make run-core"
	@echo "  Terminal 2: make run-agent"
	@echo "  Terminal 3: make run-employer"
