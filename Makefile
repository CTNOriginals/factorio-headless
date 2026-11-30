include ./.make/main.mk

PROJECT_NAME := factorio-headless
BUILD_DIR    := build

# The version from the latest tag is put into the binary, so factorio-headless version reports it
LDFLAGS      := -s -w -X main.version=$(VERSION)

EXE          := $(if $(filter Windows_NT,$(OS)),.exe)

.PHONY: build build-all install run test vet clean

build: ##@build Build the binary for this platform into build/
	go build -ldflags "$(LDFLAGS)" -o "$(BUILD_DIR)/$(PROJECT_NAME)$(EXE)" .

# Builds $(1)/$(2) into build/, with $(3) as the file extension
define build-target
	GOOS=$(1) GOARCH=$(2) go build -ldflags "$(LDFLAGS)" -o "$(BUILD_DIR)/$(PROJECT_NAME)_$(VERSION)_$(1)_$(2)$(3)" .

endef

build-all: ##@build Build the release binaries for windows, linux and mac into build/
	$(call build-target,windows,amd64,.exe)
	$(call build-target,linux,amd64,)
	$(call build-target,darwin,amd64,)
	$(call build-target,darwin,arm64,)

install: ##@build Install the binary into the go bin folder
	go install -ldflags "$(LDFLAGS)" .

run: ##@run Run from source, pass arguments with args="test --verbose"
	go run -ldflags "$(LDFLAGS)" . $(args)

test: ##@check Run the go tests
	go test ./...

vet: ##@check Check the formatting and run go vet
	@test -z "$$(gofmt -l .)" || { echo "Not formatted, run gofmt -w ."; gofmt -l .; exit 1; }
	go vet ./...

clean: ##@build Remove the build folder
	rm -rf "$(BUILD_DIR)"
