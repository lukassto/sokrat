# What is planned?

Version 1 covers the `acronym` package. Everything below is planned and **not done**, in this order:

1. **acro.** Read and sort `\DeclareAcronym` entries of the [acro](https://ctan.org/pkg/acro) package, with `package = "acro"` in the config. The key-value body needs its own parser. Not started.
2. **glossaries-extra.** Read and sort `\newabbreviation` and `\newacronym` entries of [glossaries-extra](https://ctan.org/pkg/glossaries-extra), and check their `\gls` uses. Not started.
3. **Converter.** `sokrat convert --to acro` rewrites a list from one package to another, so a project can move without retyping. Not started.
4. **Editor integration.** A task for [texlab](https://github.com/latex-lsp/texlab) and VS Code that runs `sokrat check` on save and shows findings as diagnostics. Not started. Until then use the tasks in [VS Code and Overleaf](../how-to/editors-and-overleaf.md).

## What is done?

`sort`, `add`, `check`, `watch`, `doctor`, `update`, `config` and `version`, messages in three languages, and the installer with checksum and provenance verification.

## What are known gaps?

- `sokrat update` does not verify the build provenance and does not read Windows zip archives.
- `watch` fixes its file set at start.
- There is no install script for Windows shells.

Not planned: running TeX, or replacing the packages themselves.
