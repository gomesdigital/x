.PHONY: build run clean init test

# Build the application
build:
	go build -buildvcs=false -o dashboard ./cmd/dashboard/

# Run the application
run: build
	./dashboard

# Initialize with default config
init: build
	./dashboard --init

# Clean build artifacts
clean:
	rm -f dashboard
	rm -f portfolio.enc

# Run tests
test:
	go test -v ./...

# Build for multiple platforms
build-all:
	GOOS=linux GOARCH=amd64 go build -buildvcs=false -o dashboard-linux-amd64 ./cmd/dashboard/
	GOOS=darwin GOARCH=amd64 go build -buildvcs=false -o dashboard-darwin-amd64 ./cmd/dashboard/
	GOOS=darwin GOARCH=arm64 go build -buildvcs=false -o dashboard-darwin-arm64 ./cmd/dashboard/
	GOOS=windows GOARCH=amd64 go build -buildvcs=false -o dashboard-windows-amd64.exe ./cmd/dashboard/

# Install dependencies
deps:
	go mod download
	go mod tidy

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	go vet ./...
