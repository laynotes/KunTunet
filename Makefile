APP := kuntunet
VERSION ?= 0.1.0
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
VERSION_PKG := github.com/laycoding/kuntunet/internal/version
LDFLAGS := -s -w -X $(VERSION_PKG).Version=$(VERSION) -X $(VERSION_PKG).Commit=$(COMMIT) -X $(VERSION_PKG).Date=$(DATE)

DIST_DIR := dist
CURRENT_OS := $(shell go env GOOS)
CURRENT_ARCH := $(shell go env GOARCH)

.PHONY: help test clean build build-current build-one build-linux build-macos build-windows build-all
.PHONY: package-all package-linux package-linux-amd64 package-linux-arm64 package-macos package-darwin-arm64 package-darwin-amd64 package-windows package-windows-amd64
.PHONY: package-one-unix package-one-windows

help:
	@echo "KunTunet build targets:"
	@echo "  make test              Run Go tests"
	@echo "  make build             Build current platform into dist/"
	@echo "  make build-linux       Build Linux amd64/arm64 binaries into dist/"
	@echo "  make build-macos       Build macOS arm64/amd64 binaries into dist/"
	@echo "  make build-windows     Build Windows amd64 binaries into dist/"
	@echo "  make build-all         Build macOS, Linux, and Windows binaries"
	@echo "  make package-linux     Build Linux amd64/arm64 tar.gz packages"
	@echo "  make package-macos     Build macOS arm64/amd64 tar.gz packages"
	@echo "  make package-windows   Build Windows amd64 zip package"
	@echo "  make package-all       Build all release packages"
	@echo "  make clean             Remove dist/"

test:
	go test -count=1 ./...

clean:
	rm -rf $(DIST_DIR)

build: build-current

build-current:
	$(MAKE) build-one TARGET_OS=$(CURRENT_OS) TARGET_ARCH=$(CURRENT_ARCH)

build-linux:
	$(MAKE) build-one TARGET_OS=linux TARGET_ARCH=amd64
	$(MAKE) build-one TARGET_OS=linux TARGET_ARCH=arm64

build-macos:
	$(MAKE) build-one TARGET_OS=darwin TARGET_ARCH=arm64
	$(MAKE) build-one TARGET_OS=darwin TARGET_ARCH=amd64

build-windows:
	$(MAKE) build-one TARGET_OS=windows TARGET_ARCH=amd64

build-all: build-macos build-linux build-windows

build-one:
	@test -n "$(TARGET_OS)" || (echo "TARGET_OS is required" >&2; exit 1)
	@test -n "$(TARGET_ARCH)" || (echo "TARGET_ARCH is required" >&2; exit 1)
	@set -eu; \
	platform_dir="$(DIST_DIR)/$(if $(filter darwin,$(TARGET_OS)),macos,$(TARGET_OS))"; \
	package_dir="$$platform_dir/$(APP)_$(VERSION)_$(TARGET_OS)_$(TARGET_ARCH)"; \
	bin_ext=""; \
	if [ "$(TARGET_OS)" = "windows" ]; then bin_ext=".exe"; fi; \
	rm -rf "$$package_dir"; \
	mkdir -p "$$package_dir/bin"; \
	GOOS=$(TARGET_OS) GOARCH=$(TARGET_ARCH) go build -trimpath -ldflags "$(LDFLAGS)" -o "$$package_dir/bin/kuntunet-server$$bin_ext" ./cmd/kuntunet-server; \
	GOOS=$(TARGET_OS) GOARCH=$(TARGET_ARCH) go build -trimpath -ldflags "$(LDFLAGS)" -o "$$package_dir/bin/kuntunet-client$$bin_ext" ./cmd/kuntunet-client

package-all: package-macos package-linux package-windows

package-linux: package-linux-amd64 package-linux-arm64

package-linux-amd64:
	$(MAKE) package-one-unix TARGET_OS=linux TARGET_ARCH=amd64

package-linux-arm64:
	$(MAKE) package-one-unix TARGET_OS=linux TARGET_ARCH=arm64

package-macos: package-darwin-arm64 package-darwin-amd64

package-darwin-arm64:
	$(MAKE) package-one-unix TARGET_OS=darwin TARGET_ARCH=arm64

package-darwin-amd64:
	$(MAKE) package-one-unix TARGET_OS=darwin TARGET_ARCH=amd64

package-windows: package-windows-amd64

package-windows-amd64:
	$(MAKE) package-one-windows TARGET_OS=windows TARGET_ARCH=amd64

package-one-unix:
	@test -n "$(TARGET_OS)" || (echo "TARGET_OS is required" >&2; exit 1)
	@test -n "$(TARGET_ARCH)" || (echo "TARGET_ARCH is required" >&2; exit 1)
	$(MAKE) build-one TARGET_OS=$(TARGET_OS) TARGET_ARCH=$(TARGET_ARCH)
	@set -eu; \
	platform_dir="$(DIST_DIR)/$(if $(filter darwin,$(TARGET_OS)),macos,$(TARGET_OS))"; \
	package_name="$(APP)_$(VERSION)_$(TARGET_OS)_$(TARGET_ARCH)"; \
	package_dir="$$platform_dir/$$package_name"; \
	mkdir -p "$$package_dir/configs" "$$package_dir/docs" "$$package_dir/env" "$$package_dir/scripts"; \
	install -m 0644 README.md "$$package_dir/README.md"; \
	install -m 0644 docs/deployment.zh-CN.md "$$package_dir/docs/deployment.zh-CN.md"; \
	install -m 0644 docs/product-roadmap.zh-CN.md "$$package_dir/docs/product-roadmap.zh-CN.md"; \
	install -m 0644 configs/client.example.json "$$package_dir/configs/client.example.json"; \
	install -m 0644 configs/tokens.example.json "$$package_dir/configs/tokens.example.json"; \
	install -m 0644 packaging/unix/env/server.env.example "$$package_dir/env/server.env.example"; \
	install -m 0644 packaging/unix/env/client.env.example "$$package_dir/env/client.env.example"; \
	install -m 0755 packaging/unix/scripts/start-server.sh "$$package_dir/scripts/start-server.sh"; \
	install -m 0755 packaging/unix/scripts/start-client.sh "$$package_dir/scripts/start-client.sh"; \
	if [ "$(TARGET_OS)" = "linux" ]; then \
		mkdir -p "$$package_dir/systemd"; \
		install -m 0644 packaging/linux/systemd/kuntunet-server.service "$$package_dir/systemd/kuntunet-server.service"; \
		install -m 0644 packaging/linux/systemd/kuntunet-client.service "$$package_dir/systemd/kuntunet-client.service"; \
	fi; \
	LC_ALL=C tar -C "$$platform_dir" -czf "$$platform_dir/$$package_name.tar.gz" "$$package_name"; \
	LC_ALL=C shasum -a 256 "$$platform_dir/$$package_name.tar.gz" > "$$platform_dir/$$package_name.tar.gz.sha256"

package-one-windows:
	@test -n "$(TARGET_OS)" || (echo "TARGET_OS is required" >&2; exit 1)
	@test -n "$(TARGET_ARCH)" || (echo "TARGET_ARCH is required" >&2; exit 1)
	$(MAKE) build-one TARGET_OS=$(TARGET_OS) TARGET_ARCH=$(TARGET_ARCH)
	@set -eu; \
	platform_dir="$(DIST_DIR)/$(TARGET_OS)"; \
	package_name="$(APP)_$(VERSION)_$(TARGET_OS)_$(TARGET_ARCH)"; \
	package_dir="$$platform_dir/$$package_name"; \
	mkdir -p "$$package_dir/configs" "$$package_dir/docs" "$$package_dir/env" "$$package_dir/scripts"; \
	install -m 0644 README.md "$$package_dir/README.md"; \
	install -m 0644 docs/deployment.zh-CN.md "$$package_dir/docs/deployment.zh-CN.md"; \
	install -m 0644 docs/product-roadmap.zh-CN.md "$$package_dir/docs/product-roadmap.zh-CN.md"; \
	install -m 0644 configs/client.example.json "$$package_dir/configs/client.example.json"; \
	install -m 0644 configs/tokens.example.json "$$package_dir/configs/tokens.example.json"; \
	install -m 0644 packaging/windows/env/server.env.example "$$package_dir/env/server.env.example"; \
	install -m 0644 packaging/windows/env/client.env.example "$$package_dir/env/client.env.example"; \
	install -m 0644 packaging/windows/scripts/start-server.ps1 "$$package_dir/scripts/start-server.ps1"; \
	install -m 0644 packaging/windows/scripts/start-client.ps1 "$$package_dir/scripts/start-client.ps1"; \
	(cd "$$platform_dir" && zip -qr "$$package_name.zip" "$$package_name"); \
	LC_ALL=C shasum -a 256 "$$platform_dir/$$package_name.zip" > "$$platform_dir/$$package_name.zip.sha256"
