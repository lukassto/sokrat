# Roadmap

Version 1 covers the `acronym` package. Planned next, in this order:

1. **acro.** Read and sort `\DeclareAcronym` entries of the [acro](https://ctan.org/pkg/acro) package, with `package: acro` in the config. The key-value body needs its own parser.
2. **glossaries-extra.** Read and sort `\newabbreviation` and `\newacronym` entries of [glossaries-extra](https://ctan.org/pkg/glossaries-extra), and check their `\gls` uses.
3. **Converter.** `sokrat convert --to acro` rewrites a list from one package to another, so a project can move without retyping.
4. **Editor integration.** A task for [texlab](https://github.com/latex-lsp/texlab) and VS Code that runs `sokrat check` on save and shows findings as diagnostics.

Not planned: running TeX, or replacing the packages themselves.
