GINKGO_FLAGS ?= -p --randomize-all --keep-going

.PHONY: all test test-e2e

all:
	go build -o butze .

# Unit and integration tests.
test:
	ginkgo -r $(GINKGO_FLAGS) --skip-package=test/e2e .

# Tests the compiled binary against real libvirt.
test-e2e: all
	ginkgo -r $(GINKGO_FLAGS) ./test/e2e
