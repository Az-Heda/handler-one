# Build and check handler-one.
# Folder of the executables: the all-in-one and one for each application.
OUT ?= bin
APPS := gitlane postcli sshman

# Optional: make build VERSION=v1.2.3
VERSION ?=
LDFLAGS := $(if $(VERSION),-X handler-one/apps/gitlane.version=$(VERSION) -X handler-one/apps/postcli.version=$(VERSION))

.PHONY: all build vet fmt test check bench clean

all: build

build:
	go build -ldflags "$(LDFLAGS)" -o $(OUT)/ . $(APPS:%=./standalone/%)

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
	-$(RM) $(foreach n,handler-one $(APPS),$(OUT)/$(n) $(OUT)/$(n).exe)
