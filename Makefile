# The version pinned in go.mod, as the CLI has to match the library.
GINKGO ?= go run github.com/onsi/ginkgo/v2/ginkgo
GINKGO_FLAGS ?= -p --randomize-all --keep-going

.PHONY: all test test-e2e

all:
	go build -o butze .

# Unit and integration tests.
test:
	$(GINKGO) -r $(GINKGO_FLAGS) --skip-package=test/e2e .

# Tests the compiled binary against real nix and libvirt.
test-e2e:
	$(GINKGO) $(GINKGO_FLAGS) --tags=e2e ./test/e2e
