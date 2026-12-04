# Standard project commands. Override the artifact location if needed:
#   make build ARTIFACTS_DIR=/some/other/dir
ARTIFACTS_DIR ?= $(CURDIR)/artifacts
COVERAGE_PROFILE := $(ARTIFACTS_DIR)/coverage.out
COVERAGE_HTML := $(ARTIFACTS_DIR)/coverage.html
BUILD_DIR ?= $(CURDIR)/bin
BINARY ?= adder
VACUUM ?= go run github.com/daveshanley/vacuum@v0.18.5

.PHONY: all build test coverage run openapi-lint clean

all: build

# A normal build always compiles, tests, and finishes by generating coverage.
build:
	go build -o "$(BUILD_DIR)/$(BINARY)" ./cmd/server
	@$(MAKE) --no-print-directory coverage

# Run tests and generate coverage, preserving the test exit status.
test:
	@mkdir -p "$(ARTIFACTS_DIR)"
	@set +e; \
	go test ./... -coverprofile="$(COVERAGE_PROFILE)"; \
	test_status=$$?; \
	if [ -f "$(COVERAGE_PROFILE)" ]; then \
		go tool cover -func="$(COVERAGE_PROFILE)"; \
		summary_status=$$?; \
		go tool cover -html="$(COVERAGE_PROFILE)" -o "$(COVERAGE_HTML)"; \
		html_status=$$?; \
	else \
		echo "Coverage profile was not generated: $(COVERAGE_PROFILE)" >&2; \
		summary_status=1; html_status=1; \
	fi; \
	if [ $$test_status -ne 0 ]; then exit $$test_status; fi; \
	if [ $$summary_status -ne 0 ]; then exit $$summary_status; fi; \
	exit $$html_status

# Run tests with coverage and produce both machine-readable and HTML reports.
coverage: test

run:
	go run ./cmd/server

# Validate the OpenAPI contract.
openapi-lint:
	$(VACUUM) lint --details api/openapi.yaml

clean:
	rm -rf "$(ARTIFACTS_DIR)" "$(BUILD_DIR)"
