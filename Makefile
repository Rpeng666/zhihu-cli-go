BINARY   := zhihu
VERSION  := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS  := -ldflags "-s -w -X main.version=$(VERSION)"
GOFLAGS  :=

# Auto-detect Windows (works with GnuWin32 make on CMD/PowerShell)
ifeq ($(OS),Windows_NT)
  EXE := .exe
  export GOOS=windows
  export GOARCH=amd64
else
  EXE :=
endif

.PHONY: build install clean test lint cross

## build: compile for the current OS/arch
build:
	go build $(LDFLAGS) -o $(BINARY)$(EXE) ./cmd/zhihu

## install: install to $GOPATH/bin
install:
	go install $(LDFLAGS) ./cmd/zhihu

## test: run all unit tests
test:
	go test ./... -v -count=1

## lint: run go vet + staticcheck
lint:
	go vet ./...
	@which staticcheck > /dev/null 2>&1 && staticcheck ./... || echo "staticcheck not installed, skipping"

## clean: remove build artifacts
clean:
	rm -f zhihu zhihu.exe

## cross: build for Linux / macOS / Windows (amd64)
cross:
	GOOS=linux   GOARCH=amd64 go build $(LDFLAGS) -o dist/zhihu-linux-amd64   ./cmd/zhihu
	GOOS=darwin  GOARCH=amd64 go build $(LDFLAGS) -o dist/zhihu-darwin-amd64  ./cmd/zhihu
	GOOS=darwin  GOARCH=arm64 go build $(LDFLAGS) -o dist/zhihu-darwin-arm64  ./cmd/zhihu
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o dist/zhihu-windows-amd64.exe ./cmd/zhihu

## tidy: tidy and verify modules
tidy:
	go mod tidy
	go mod verify
