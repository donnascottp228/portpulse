BINARY_NAME = portpulse
VERSION = 0.1.0
LDFLAGS = -ldflags="-s -w -X main.version=$(VERSION)"

all: test build

build: ; go build $(LDFLAGS) -o $(BINARY_NAME) .

test: ; go test -v -race ./...

fmt: ; gofmt -s -w .

vet: ; go vet ./...

windows: ; GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build $(LDFLAGS) -o $(BINARY_NAME)-x64.exe .

clean: ; rm -f $(BINARY_NAME) $(BINARY_NAME)-x64.exe

.PHONY: all build test fmt vet windows clean
