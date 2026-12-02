# Getting started

This walks through a thesis with an `acronym` list from install to a CI check.

## 1. Install

Follow the install steps in the [README](../../README.md#install), then check:

```sh
sokrat version
```

## 2. Tell sokrat where the list is

Create `.sokrat.yml` next to `main.tex`:

```yaml
files:
  - chapters/abbreviation.tex
```

Everything else uses the defaults. Run `sokrat config` to see the full effective configuration.

## 3. Sort

```sh
sokrat sort --diff     # preview
sokrat sort            # write
```

Entries are ordered by short form, and `\begin{acronym}[...]` gets the width of the longest short form. Anything else in the file is left alone.

## 4. Add an entry

```sh
sokrat add ecoj ECoJ "European Court of Justice"
```

The entry lands in its sorted position.

## 5. Check usage

```sh
sokrat check
```

It scans the files from `scan.include` for `\ac`, `\acs`, `\acl`, `\acf` and the other commands in `usage_commands`, and reports acronyms that are defined but unused, and keys that are used but not defined.

## 6. Automate

As a pre-commit hook:

```yaml
- repo: local
  hooks:
    - id: sokrat
      name: sokrat
      entry: sokrat sort --check
      language: system
      files: \.tex$
      pass_filenames: false
```

In CI, run `sokrat sort --check && sokrat check`. Both exit with 1 when they find something, see [exit codes](../reference/exit-codes.md).
