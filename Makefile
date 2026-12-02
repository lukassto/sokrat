GO_TOOL := go tool -modfile=tools/go.mod
BINARY := sokrat
MODULE := github.com/lukassto/latex-acronym-automatic-sorter-test
UNIT_PACKAGES := $(shell go list ./... | grep -v /tests/e2e)

.PHONY: check test lint fmt vuln build install-script-test e2e

# Everything CI checks, in one command.
check: fmt lint test e2e install-script-test

fmt:
	$(GO_TOOL) gofumpt -l -w .

lint:
	go vet ./...
	$(GO_TOOL) golangci-lint run

# Unit tests only: the end-to-end tests have their own target.
test:
	go test -race -shuffle=on -cover $(UNIT_PACKAGES)

# Black-box tests: build the binary and run it against temp projects.
e2e:
	go test -count=1 -shuffle=on ./tests/e2e/...

vuln:
	$(GO_TOOL) govulncheck ./...

build:
	go build -trimpath -ldflags "-s -w" -o bin/$(BINARY) ./cmd/$(BINARY)

# Offline behaviour tests of scripts/install.sh against a fake release directory.
# shellcheck is used when it is installed, CI always runs it.
install-script-test:
	sh -n scripts/install.sh
	@if command -v shellcheck >/dev/null 2>&1; then shellcheck -S style scripts/install.sh tests/install/test.sh; fi
	bash tests/install/test.sh
