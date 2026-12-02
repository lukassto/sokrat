GO_TOOL := go tool -modfile=tools/go.mod
BINARY := sokrat
MODULE := github.com/lukassto/latex-acronym-automatic-sorter-test

.PHONY: check test lint fmt vuln build install-script-test

# Everything CI checks, in one command.
check: fmt lint test install-script-test

fmt:
	$(GO_TOOL) gofumpt -l -w .

lint:
	go vet ./...
	$(GO_TOOL) golangci-lint run

test:
	go test -race -shuffle=on -cover ./...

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
