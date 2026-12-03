# ==== Build targets ====

# CONTAINER_TOOL defines the container tool to be used for building images.
# Be aware that the target commands are only tested with Docker which is
# scaffolded by default. However, you might want to replace it to use other
# tools. (i.e. podman)
CONTAINER_TOOL ?= docker

## Location to put temporary build artifacts
BUILD_DIR ?= $(shell pwd)/build
$(BUILD_DIR):
	@mkdir -p "$(BUILD_DIR)"

BUILD_DATE ?= $(shell date +%Y-%m-%dT%H:%M)
BUILD_GIT_VERSION ?= $(GIT_VERSION)
BUILD_GIT_COMMIT ?= $(GIT_COMMIT)
BUILD_VERSION_PKG ?= $(VERSION_PKG)

BUILD_CONTAINER_IMAGE ?= temporalio/cloud-operator

BUILD_ARCH ?= $(shell go env GOARCH)
GORELEASER_IMAGE ?= temporalio/cloud-operator

BUILD_GOTOOLCHAIN ?= go$(shell go list -m -f '{{.GoVersion}}')

GORELEASER ?= $(BIN_DIR)/goreleaser
GORELEASER_VERSION ?= v2.11.2
$(GORELEASER): | $(BIN_DIR)
	@echo -n "installing goreleaser@$(GORELEASER_VERSION) ... "
	@$(call go-install-tool,$(GORELEASER),github.com/goreleaser/goreleaser/v2,$(GORELEASER_VERSION))
	@echo "ok."

.PHONY: goreleaser-version
goreleaser-version:
	@echo "$(GORELEASER_VERSION)"

##@ Build binaries and container images

.PHONY: build-all
build-all: build build-image ## Build all binaries and container images.

.PHONY: build
build: build-cloud-operator ## Build all binaries.

.PHONY: build-cloud-operator
build-cloud-operator: | $(BUILD_DIR) ## Build cloud-operator binary.
	@echo -n "building cloud-operator binary ($(BUILD_GIT_VERSION)) ... "
	@go build -ldflags="-X $(BUILD_VERSION_PKG).GitVersion=$(BUILD_GIT_VERSION) -X $(BUILD_VERSION_PKG).GitCommit=$(BUILD_GIT_COMMIT) -X $(BUILD_VERSION_PKG).BuildDate=$(BUILD_DATE)" \
		-a -o $(BUILD_DIR)/cloud-operator cmd/cloud-operator/main.go
	@echo "ok."

.PHONY: build-image
build-image: build-cloud-operator-image ## Build all container images.

.PHONY: build-cloud-operator-image
build-cloud-operator-image: build-image-snapshot ## Build cloud-operator container image.
	@$(CONTAINER_TOOL) tag "$(GORELEASER_IMAGE):$(BUILD_GIT_VERSION)-$(BUILD_ARCH)" "$(BUILD_CONTAINER_IMAGE):$(BUILD_GIT_VERSION)"

.PHONY: build-image-snapshot
build-image-snapshot: $(GORELEASER) ## Build cloud-operator binaries and container images for all architectures.
	@GOTOOLCHAIN="$(BUILD_GOTOOLCHAIN)" GORELEASER_CURRENT_TAG="$(BUILD_GIT_VERSION)" "$(GORELEASER)" release --snapshot --clean

.PHONY: build-clean
build-clean: ## Removes all temporary build artifacts.
	@rm -rf build/ dist/
