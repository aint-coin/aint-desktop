# Aint Desktop build/development Makefile.
#
# The interface opens in a native web view (webview/webview_go), which links
# through cgo to the platform's web engine:
#   Linux   -> WebKitGTK 4.1 + GTK 3 (libgtk-3-dev libwebkit2gtk-4.1-dev)
#   macOS   -> Xcode CLT (xcode-select --install)
#   Windows -> MinGW-w64 gcc/g++ and the WebView2 runtime (see INSTALL.md)
#
# The native web view cannot be cross-compiled, so build natively on each OS
# (see build.ps1 for Windows).

GO      ?= go
APP     := aint-desktop
BIN_DIR := bin
PKG     := .
LDFLAGS := -s -w
GOFLAGS := -trimpath

.PHONY: all build run test vet fmt tidy clean install \
        build-darwin build-deb build-dmg help

all: build ## Build the binary (default target)

build: ## Build for the current OS
	@mkdir -p $(BIN_DIR)
	$(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(APP) $(PKG)

run: ## Run for the current OS
	$(GO) run $(PKG)

test: ## Run tests
	$(GO) test ./...

vet: ## Run go vet
	$(GO) vet ./...

fmt: ## Format all Go sources
	$(GO) fmt ./...

tidy: ## Tidy module dependencies
	$(GO) mod tidy

clean: ## Remove build artifacts
	rm -rf $(BIN_DIR)

install: ## Install the binary with go install
	$(GO) install $(PKG)

build-darwin: ## Build for macOS (must be run on macOS)
	@test "$$(go env GOOS)" = "darwin" || { echo "error: build-darwin requires macOS (the web view uses cgo/Objective-C)"; exit 1; }
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=1 $(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(APP)-darwin $(PKG)

build-deb: ## Build a .deb package for Debian/Ubuntu/Linux Mint
	./build-deb.sh

build-dmg: ## Build a macOS .dmg disk image (must be run on macOS)
	@test "$$(go env GOOS)" = "darwin" || { echo "error: build-dmg requires macOS"; exit 1; }
	./build-dmg.sh

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-16s %s\n", $$1, $$2}'
