.PHONY: build test clean install lint help

# Build variables
BINARY_NAME=histree
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS=-ldflags "-X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME}"

# Default target
all: build

# Build the binary
build:
	@echo "Building ${BINARY_NAME}..."
	go build ${LDFLAGS} -o ${BINARY_NAME} .
	@echo "Build complete: ${BINARY_NAME}"

# Build for multiple platforms
build-all: clean
	@echo "Building for multiple platforms..."
	GOOS=linux GOARCH=amd64 go build ${LDFLAGS} -o ${BINARY_NAME}-linux-amd64 .
	GOOS=darwin GOARCH=amd64 go build ${LDFLAGS} -o ${BINARY_NAME}-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 go build ${LDFLAGS} -o ${BINARY_NAME}-darwin-arm64 .
	GOOS=windows GOARCH=amd64 go build ${LDFLAGS} -o ${BINARY_NAME}-windows-amd64.exe .
	@echo "Multi-platform build complete"

# Install the binary
install:
	@echo "Installing ${BINARY_NAME}..."
	go install ${LDFLAGS} .
	@echo "Installation complete"

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...
	@echo "Tests complete"

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run tests in race condition mode
test-race:
	@echo "Running tests with race detection..."
	go test -race -v ./...
	@echo "Race detection tests complete"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -f ${BINARY_NAME}
	rm -f ${BINARY_NAME}-*
	rm -f coverage.out coverage.html
	@echo "Clean complete"

# Lint the code
lint:
	@echo "Running linter..."
	golangci-lint run
	@echo "Linting complete"

# Format the code
fmt:
	@echo "Formatting code..."
	go fmt ./...
	@echo "Formatting complete"

# Run the application
run:
	@echo "Running ${BINARY_NAME}..."
	go run .

# Generate documentation
docs:
	@echo "Generating documentation..."
	@echo "# ${BINARY_NAME} - Version ${VERSION}" > README.md
	@echo "" >> README.md
	@echo "Built on: ${BUILD_TIME}" >> README.md
	@echo "" >> README.md
	@echo "## Usage" >> README.md
	@echo "" >> README.md
	@echo "\`\`\`bash" >> README.md
	@echo "./${BINARY_NAME} --help" >> README.md
	@echo "\`\`\`" >> README.md
	@echo "Documentation generated"

# Check for security vulnerabilities
security:
	@echo "Checking for security vulnerabilities..."
	go list -json -deps . | nancy sleuth
	@echo "Security check complete"

# Development mode (build and run tests)
dev: build test

# Release build (optimized)
release: clean
	@echo "Building release version..."
	CGO_ENABLED=0 go build ${LDFLAGS} -a -installsuffix cgo -o ${BINARY_NAME} .
	@echo "Release build complete"

# Show help
help:
	@echo "Available targets:"
	@echo "  build        - Build the binary"
	@echo "  build-all    - Build for multiple platforms"
	@echo "  install      - Install the binary"
	@echo "  test         - Run tests"
	@echo "  test-coverage- Run tests with coverage report"
	@echo "  test-race    - Run tests with race detection"
	@echo "  clean        - Clean build artifacts"
	@echo "  lint         - Run linter"
	@echo "  fmt          - Format code"
	@echo "  run          - Run the application"
	@echo "  docs         - Generate documentation"
	@echo "  security     - Check for security vulnerabilities"
	@echo "  dev          - Development mode (build + test)"
	@echo "  release      - Build optimized release version"
	@echo "  help         - Show this help message"
