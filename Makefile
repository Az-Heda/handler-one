# Build and check handler-one.
BIN := bin/handler-one
ifeq ($(OS),Windows_NT)
	BIN := bin/handler-one.exe
endif

# Optional: make build VERSION=v1.2.3
VERSION ?=
LDFLAGS := $(if $(VERSION),-X handler-one/apps/gitlane.version=$(VERSION) -X handler-one/apps/postcli.version=$(VERSION))

.PHONY: all build vet fmt test check bench clean

all: build

build:
	go build -ldflags "$(LDFLAGS)" -o $(BIN) .

vet:
	go vet ./...

# Fails if a file needs formatting.
fmt:
	@test -z "$$(gofmt -l .)" || (gofmt -l . && echo "run gofmt -w ." && exit 1)

test:
	go test ./...

check: build vet fmt test

bench:
	go test ./apps/gitlane/internal/git ./apps/gitlane/internal/ui -run XXX -bench .

clean:
	go clean
	-$(RM) bin/handler-one bin/handler-one.exe
