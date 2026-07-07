BINARY      := containerlite
BUILD_DIR   := .
GOOS        := linux
GOARCH      := amd64
GO          := go

.PHONY: all build test bench rootfs clean fmt vet

all: build

build:
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) \
		$(GO) build -o $(BUILD_DIR)/$(BINARY) ./cmd/containerlite

test: build
	@echo "Running tests (requires root and a rootfs at ./rootfs)"
	sudo CONTAINERLITE_BINARY=$(BUILD_DIR)/$(BINARY) \
		CONTAINERLITE_ROOTFS=./rootfs \
		$(GO) test -v ./tests/...

bench: build rootfs
	sudo bash scripts/benchmark.sh ./rootfs /bin/true 10

rootfs:
	bash scripts/create-rootfs.sh rootfs

clean:
	rm -f $(BINARY)
	bash scripts/cleanup.sh 2>/dev/null || true

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...
