# Changelog

All notable changes are listed here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow [Semantic Versioning](https://semver.org/).

## 0.1.0 (2026-12-02)


### Features

* rewrite as sokrat in Go with sort, add, check, doctor, update and watch ([#1](https://github.com/lukassto/latex-acronym-automatic-sorter-test/issues/1)) ([ce12770](https://github.com/lukassto/latex-acronym-automatic-sorter-test/commit/ce12770d1a1b9f3cae3b1fdbf2ff1a9f3de5e13a))

## [Unreleased]

### Added

- Rewrite in Go: a single static binary named `sokrat`.
- Commands `sort`, `add`, `check`, `doctor`, `update`, `config` and `version`.
- `watch` sorts a list after it was quiet for a configurable time (default 30 seconds).
- `doctor` checks config, language, version and every acronym list. `update` replaces the binary after a SHA-256 check.
- `sort --check` and `--diff` for CI and pre-commit.
- `check` reports acronyms that are defined but unused, or used but undefined.
- Tokenising parser: comments and multi-line entries are handled.
- Sort folds umlauts, `ß` and Cyrillic `ё` through a configurable table.
- YAML configuration `.sokrat.yml` with embedded defaults.
- Messages in English, German and Russian.
- Install script with checksum and build provenance verification.

### Changed

- The width argument of the environment keeps any options that follow it.
- Project name, documentation and layout.

### Removed

- The Python script `sortAbbreviation.py`, its `.env` file and `output.json`.
