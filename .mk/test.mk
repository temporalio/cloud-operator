# ==== Test targets ====

TEST_GDT_ARGS ?= 
TEST_CLUSTER_NAME ?= tco-test
TEST_KUBE_CONTEXT ?= kind-$(TEST_CLUSTER_NAME)
TEST_OPERATOR_NAMESPACE ?= temporal-cloud-operator
TEST_CONTAINER_IMAGE ?= temporal-cloud-operator
TEST_BUILD_DIR ?= $(BUILD_DIR)/$(TEST_CLUSTER_NAME)
$(TEST_BUILD_DIR):
	@mkdir -p "$(TEST_BUILD_DIR)"

KIND ?= $(BIN_DIR)/kind
KIND_VERSION ?= v0.33.0
$(KIND): | $(BIN_DIR)
	@echo -n "installing kind@$(KIND_VERSION) ... "
	@$(call go-install-tool,$(KIND),sigs.k8s.io/kind,$(KIND_VERSION))
	@echo "ok."

GDT ?= $(BIN_DIR)/gdt
GDT_VERSION ?= main
$(GDT): | $(BIN_DIR)
	@echo -n "installing gdt@$(GDT_VERSION) ... "
	@$(call go-install-tool,$(GDT),github.com/gdt-dev/gdt/cmd/gdt,$(GDT_VERSION))
	@echo "ok."

##@ Test

.PHONY: test
test: test-unit ## Run all tests.

.PHONY: test-unit
test-unit: ## Run all unit tests.
	@go test -v ./... -coverprofile=cover.out

.PHONY: test-cluster-delete
test-cluster-delete: $(KIND) ## Delete the testing cluster.
	@echo -n "deleting '${TEST_CLUSTER_NAME}' kind cluster ... "
	@$(KIND) delete cluster -q -n "${TEST_CLUSTER_NAME}"
	@echo "ok."

.PHONY: test-cluster-create
test-cluster-create: $(KIND) ## Create the testing cluster.
	@echo -n "creating '${TEST_CLUSTER_NAME}' kind cluster ... "
	@$(KIND) create cluster -q -n "${TEST_CLUSTER_NAME}"
	@echo "ok."
	@sleep 5

.PHONY: test-cluster-load-image
test-cluster-load-image: $(KIND) test-build-cloud-operator-image ## Load all images into the test cluster.
	@echo -n "loading image '$(TEST_CONTAINER_IMAGE):$(BUILD_GIT_VERSION)' into '$(TEST_CLUSTER_NAME)' kind cluster ... "
	@$(KIND) load docker-image -q -n "$(TEST_CLUSTER_NAME)" "$(TEST_CONTAINER_IMAGE):$(BUILD_GIT_VERSION)"
	@echo "ok."

.PHONY: test-cluster-reset
test-cluster-reset: test-cluster-delete test-cluster-create test-cluster-load-image ## Reset the test cluster entirely.

.PHONY: test-build-cloud-operator-image
test-build-cloud-operator-image: build-image-snapshot ## Build cloud-operator container image for use in test cluster.
	@$(CONTAINER_TOOL) tag "$(GORELEASER_IMAGE):$(BUILD_GIT_VERSION)-$(BUILD_ARCH)" "$(TEST_CONTAINER_IMAGE):$(BUILD_GIT_VERSION)"

.PHONY: test-deploy
test-deploy: $(TEST_BUILD_DIR) $(KUSTOMIZE) test-clean-build ## Install temporal-cloud-operator artifacts to the test cluster.
	@cp -r deploy $(TEST_BUILD_DIR)/deploy
	@cd $(TEST_BUILD_DIR)/deploy/kustomize/cloud-operator && \
		"$(KUSTOMIZE)" edit set image $(BUILD_CONTAINER_IMAGE)="$(TEST_CONTAINER_IMAGE):$(BUILD_GIT_VERSION)" && \
		"$(KUSTOMIZE)" build $(TEST_BUILD_DIR)/deploy/kustomize/overlays/develop | \
		"$(KUBECTL)" --context $(TEST_KUBE_CONTEXT) apply -f -

.PHONY: test-undeploy
test-undeploy: $(TEST_BUILD_DIR) $(KUSTOMIZE) ## Uninstall temporal-cloud-operator artifacts from the test cluster.
	@"$(KUSTOMIZE)" build $(TEST_BUILD_DIR)/deploy/kustomize/overlays/develop | \
		"$(KUBECTL)" --context $(TEST_KUBE_CONTEXT) delete --ignore-not-found -f -

.PHONY: test-cloud-operator-logs
test-cloud-operator-logs: ## Show logs from temporal-cloud-operator pod.
	@POD_NAME=$(shell "$(KUBECTL)" --context "$(TEST_KUBE_CONTEXT)" get pods -n $(TEST_OPERATOR_NAMESPACE) -o jsonpath='{.items[*].metadata.name}'); \
		"$(KUBECTL)" --context $(TEST_KUBE_CONTEXT) -n $(TEST_OPERATOR_NAMESPACE) logs $$POD_NAME

.PHONY: test-clean-build
test-clean-build:
	@rm -rf $(TEST_BUILD_DIR)/deploy

.PHONY: test-clean
test-clean: test-clean-build test-cluster-delete ## Clean up the test environment.

.PHONY: test-e2e
test-e2e: test-e2e-install test-e2e-resource ## Run all end to end tests.

.PHONY: test-e2e-install
test-e2e-install: $(GDT) ## Test that expected artifacts are all present in test cluster.
	@$(GDT) $(TEST_GDT_ARGS) run test/install/check.yaml

.PHONY: test-e2e-resource
test-e2e-resource: test-e2e-namespace test-e2e-connectivityrule ## Run end to end tests for all ressources managed by temporal-cloud-operator.

.PHONY: test-e2e-namespace
test-e2e-namespace: $(GDT) test-e2e-namespace-resource test-e2e-namespace-validation ## Test handling Temporal Cloud Namespace resources by the temporal-cloud-operator.

.PHONY: test-e2e-namespace-resource
test-e2e-namespace-resource: $(GDT) ## Test lifecycle management of Temporal Cloud Namespace by the temporal-cloud-operator.
	@TEST_USER_NAMESPACE=tco-e2e-cluster $(GDT) $(TEST_GDT_ARGS) run test/e2e/namespace/happy-default.yaml

.PHONY: test-e2e-namespace-validation
test-e2e-namespace-validation: $(GDT) ## Test that the Namespace CRD accepts valid and rejects invalid Namespace manifests.
	@TEST_USER_NAMESPACE=tco-e2e-validation $(GDT) $(TEST_GDT_ARGS) run test/e2e/namespace/validation.yaml

.PHONY: test-e2e-connectivityrule
test-e2e-connectivityrule: $(GDT) test-e2e-connectivityrule-validation ## Test handling Temporal Cloud Connectivity Rule resources by the temporal-cloud-operator.

.PHONY: test-e2e-connectivityrule-validation
test-e2e-connectivityrule-validation: $(GDT) ## Test that the ConnectivityRule CRD accepts valid and rejects invalid ConnectivityRule manifests.
	@TEST_USER_NAMESPACE=tco-e2e-validation $(GDT) $(TEST_GDT_ARGS) run test/e2e/connectivityrule/validation.yaml
