# Agent guide

sokrat sorts and checks LaTeX acronym lists. Go, one binary, Apache-2.0.

## Layout

- `cmd/sokrat`: entry point only. It builds the dependencies and calls `internal/cli`.
- `internal/cli`: flag parsing and output. No business logic.
- `internal/lists`: use cases (sort, add) on acronym files. `internal/check`: unused, undefined and duplicate acronyms.
- `internal/acronym`: the model, the parser and the renderer. Pure functions. `internal/collate`, `internal/usage`, `internal/glob`, `internal/diff`: small pure helpers.
- `internal/config`: loading, merging and validating configuration. Defaults live in the embedded `defaults.toml`.
- `internal/messages`: the message catalog with `en.yml`, `de.yml` and `ru.yml`.
- `internal/fsx`: file access behind an interface, so tests can use fakes.

Lower layers never import higher ones. Keep modules small and inject dependencies.

## Rules

- **Config only.** No file name, command name, pattern, glob, fold rule, indent or width rule in Go code. It goes into `defaults.toml` and is documented in `docs/reference/config.md`.
- **Messages.** Every text a person reads goes through the catalog and exists in all three languages. A test fails if a key or placeholder differs between languages.
- **Docs.** English, no em dashes, no spaced en dashes. Keep `README.de.md` and `README.ru.md` in step with `README.md`.
- **Tests.** Unit tests first. Parser and sorter get table tests and a fuzz target. Do not leave simulations or UI loops in the suite.

## Workflow

- `make check` runs format, lint and tests. It must pass before a commit.
- Conventional commits (`feat:`, `fix:`, `docs:`, `chore:`), one branch per change, merge through a pull request.
- Never commit secrets. gitleaks runs in pre-commit and CI.
