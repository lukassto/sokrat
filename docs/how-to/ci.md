# How do I use sokrat in CI?

Two commands do the work, and both exit with 1 when they find something, see [exit codes](../reference/exit-codes.md):

- `sokrat sort --check` fails if a list is not sorted. It writes nothing.
- `sokrat check` fails on unused, undefined or duplicate acronyms.

Run both from the project root, where `sokrat.toml` lives.

## GitHub Actions

```yaml
name: acronyms
on: [push, pull_request]
permissions:
  contents: read
jobs:
  acronyms:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          persist-credentials: false
      - uses: actions/setup-go@v5
        with:
          go-version: stable
      - name: Install sokrat
        run: |
          go install github.com/lukassto/latex-acronym-automatic-sorter-test/cmd/sokrat@latest
          echo "$(go env GOPATH)/bin" >> "$GITHUB_PATH"
      - run: sokrat sort --check
      - run: sokrat check
```

For a reproducible build replace `@latest` with a release tag such as `@v0.1.0`, and pin the actions by commit SHA.

## GitLab CI

```yaml
acronyms:
  image: golang:1
  script:
    - go install github.com/lukassto/latex-acronym-automatic-sorter-test/cmd/sokrat@latest
    - export PATH="$PATH:$(go env GOPATH)/bin"
    - sokrat sort --check
    - sokrat check
```

## What if I want the review to see the fix?

`sokrat sort --check --diff` prints the unified diff of every file that would change, then exits with 1. The diff is in the job log, so the author sees the exact change to make.

## What if the repository is private?

`go install` needs access to the module. Set `GOPRIVATE` and give the job a token with read access, or install a release archive with [install.sh](update-and-verify.md) instead.
