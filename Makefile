.PHONY: test-browser dev build install clean test test-verbose test-frontend

test:
	@go test ./...

test-verbose:
	@go test ./... -v

test-frontend:
	@pnpm --dir frontend lint
	@pnpm --dir frontend test

# Needs Docker. Run "pnpm --dir e2e exec playwright install chromium" once before.
test-browser: build
	@pnpm --dir e2e install --frozen-lockfile
	@pnpm --dir e2e test

dev:
	@echo "Starting development server..."
	@go run . & pnpm --dir frontend dev

build:
	@echo "Building frontend..."
	@pnpm --dir frontend build
	@echo "Building backend..."
	@go build -o docklog .

install: build
	@echo "Installing docklog to /usr/local/bin (may require sudo)..."
	@install -m 755 docklog /usr/local/bin/docklog
	@echo "Installed: docklog (run 'docklog help')"

docker-build:
	@echo "Building Docker image..."
	@docker build -t docklog:latest .

up:
	@echo "Starting DockLog and test containers..."
	@touch docklog.db
	@docker-compose up --build -d

down:
	@echo "Stopping containers..."
	@docker-compose down

clean:
	@rm -rf docklog frontend/dist
	@echo "Cleaned up."
