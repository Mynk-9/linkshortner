.PHONY: test mocks setup-config run build

setup:
	go install go.uber.org/mock/mockgen@v0.4.0

# Run tests
test:
	go test ./...

# Generate mocks (requires mockgen: go install go.uber.org/mock/mockgen@v0.4.0)
mocks:
	@command -v mockgen >/dev/null 2>&1 || (echo "install mockgen: go install go.uber.org/mock/mockgen@v0.4.0" && exit 1)
	go generate ./internal/store
	go generate ./internal/cache

# Copy sample config to .env (optional; app reads from env)
setup-config:
	cp -n env.sample .env 2>/dev/null || true
	@echo "Edit .env and run: make run. Or export vars from env.sample."

# Run the server (sources .env if present)
run:
	@if [ -f .env ]; then set -a; . ./.env; set +a; fi; go run ./cmd/server

gen-token:
	@if [ -f .env ]; then set -a; . ./.env; set +a; fi; go run ./cmd/gen-token

# Build binaries
build:
	go build -o server ./cmd/server
	go build -o gen-token ./cmd/gen-token
