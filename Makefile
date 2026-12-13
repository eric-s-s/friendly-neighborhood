GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0

.PHONY: check test lint conventions

# Run everything CI runs, reporting every failure rather than stopping at the first.
check:
	@$(MAKE) --keep-going --no-print-directory test lint conventions

# Behaviour: feature specs and unit tests.
test:
	go test $$(go list ./... | grep -v /internal/codecheck)

# Off-the-shelf linters, configured in .golangci.yml.
lint:
	$(GOLANGCI_LINT) run ./...

# This repository's own rules, in internal/codecheck.
conventions:
	go test -count=1 ./internal/codecheck
