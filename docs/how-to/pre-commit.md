# How do I use sokrat as a pre-commit hook?

The repository ships a [pre-commit](https://pre-commit.com) manifest, `.pre-commit-hooks.yaml`, with two hooks:

| Hook | Runs | Fails when |
| --- | --- | --- |
| `sokrat-sort-check` | `sokrat sort --check` | a list is not sorted |
| `sokrat-check` | `sokrat check` | an acronym is unused, undefined or duplicate |

Add them to `.pre-commit-config.yaml` of your LaTeX project:

```yaml
repos:
  - repo: https://github.com/lukassto/latex-acronym-automatic-sorter-test
    rev: v0.1.0
    hooks:
      - id: sokrat-sort-check
      - id: sokrat-check
```

Use the latest release tag as `rev`. pre-commit builds the binary with Go, so Go must be installed.

## Why do the hooks not receive file names?

Both hooks run once per commit and ignore the list of changed files. `sokrat sort` refuses a file without an acronym environment (exit code 3), and a commit usually touches `.tex` files that are not lists. The hooks start when any `.tex` file changes and then let sokrat find the lists itself, through `files` in `sokrat.toml` or by scanning.

## How do I sort instead of only checking?

Use a local hook that writes:

```yaml
repos:
  - repo: local
    hooks:
      - id: sokrat-sort
        name: sokrat sort
        entry: sokrat sort
        language: system
        files: \.tex$
        pass_filenames: false
```

pre-commit stops the commit when a hook changes files, you review the change and commit again.
