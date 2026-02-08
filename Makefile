APP_NAME   := kindle-go
CMD_DIR    := ./cmd/app
BUILD_DIR  := build

# Kindle target: kindlehf (FW >= 5.16.3) or kindlepw2 (FW < 5.16.3)
KINDLE_TARGET ?= kindlehf

ifeq ($(KINDLE_TARGET),kindlehf)
  TC_NAME := arm-kindlehf-linux-gnueabihf
else ifeq ($(KINDLE_TARGET),kindlepw2)
  TC_NAME := arm-kindlepw2-linux-gnueabi
else
  $(error Unknown KINDLE_TARGET=$(KINDLE_TARGET). Use kindlehf or kindlepw2)
endif

KINDLE_TC      := $(HOME)/x-tools/$(TC_NAME)
KINDLE_CC      := $(KINDLE_TC)/bin/$(TC_NAME)-gcc
KINDLE_CXX     := $(KINDLE_TC)/bin/$(TC_NAME)-g++
KINDLE_SYSROOT := $(KINDLE_TC)/$(TC_NAME)/sysroot
KINDLE_PKG_CFG := $(KINDLE_SYSROOT)/usr/lib/pkgconfig

.PHONY: all run build build-kindle clean setup-sdk

all: build

# Build and run locally (uses your host GTK2)
run:
	go run $(CMD_DIR)

# Build for local machine
build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME) $(CMD_DIR)
	@echo "Built: $(BUILD_DIR)/$(APP_NAME)"

# Build for Kindle (ARM cross-compile)
build-kindle:
	@mkdir -p $(BUILD_DIR)
	@test -f "$(KINDLE_CC)" || { echo "ERROR: Toolchain not found. Run: make setup-sdk"; exit 1; }
	@test -d "$(KINDLE_PKG_CFG)" || { echo "ERROR: SDK not installed. Run: make setup-sdk"; exit 1; }
	CGO_ENABLED=1 \
	GOOS=linux \
	GOARCH=arm \
	GOARM=7 \
	CC="$(KINDLE_CC)" \
	CXX="$(KINDLE_CXX)" \
	PKG_CONFIG_SYSROOT_DIR="$(KINDLE_SYSROOT)" \
	PKG_CONFIG_LIBDIR="$(KINDLE_PKG_CFG)" \
	CGO_CFLAGS="--sysroot=$(KINDLE_SYSROOT) -Wno-incompatible-pointer-types" \
	CGO_LDFLAGS="--sysroot=$(KINDLE_SYSROOT) -static-libstdc++ -static-libgcc" \
	go build -o $(BUILD_DIR)/$(APP_NAME)-kindle $(CMD_DIR)
	@echo "Built for Kindle: $(BUILD_DIR)/$(APP_NAME)-kindle"
	@file $(BUILD_DIR)/$(APP_NAME)-kindle

# Install toolchain + Kindle SDK (requires sudo for firmware extraction)
setup-sdk:
	./build/setup-toolchain.sh $(KINDLE_TARGET)

clean:
	rm -rf $(BUILD_DIR)
