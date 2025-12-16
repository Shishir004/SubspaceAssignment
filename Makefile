.PHONY: build run clean test fmt vet lint help

# Build the application
build:
	go build -o linkedin-automation .

# Run the application
run:
	go run main.go

# Clean build artifacts
clean:
	rm -f linkedin-automation
	rm -f *.exe
	rm -f *.db
	rm -f cookies.json

# Run tests
test:
	go test -v ./...

# Run tests with coverage
test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

# Format code
fmt:
	go fmt ./...

# Run go vet
vet:
	go vet ./...

# Install dependencies
deps:
	go mod download
	go mod tidy

# Setup development environment
setup: deps
	cp .env.example .env
	@echo "Please edit .env with your credentials"

# Help
help:
	@echo "Available targets:"
	@echo "  build         - Build the application"
	@echo "  run           - Run the application"
	@echo "  clean         - Clean build artifacts"
	@echo "  test          - Run tests"
	@echo "  test-coverage - Run tests with coverage report"
	@echo "  fmt           - Format code"
	@echo "  vet           - Run go vet"
	@echo "  deps          - Download and tidy dependencies"
	@echo "  setup         - Setup development environment"
	@echo "  help          - Show this help message"

