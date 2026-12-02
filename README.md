<p align="center">
  <img src="assets/logo.svg" alt="sokrat" width="380">
</p>

<p align="center"><b>Sort and check your LaTeX acronym list.</b></p>

<p align="center">
  English · <a href="README.de.md">Deutsch</a> · <a href="README.ru.md">Русский</a>
</p>

<p align="center">
  <a href="https://github.com/lukassto/latex-acronym-automatic-sorter-test/actions/workflows/ci.yml"><img src="https://github.com/lukassto/latex-acronym-automatic-sorter-test/actions/workflows/ci.yml/badge.svg" alt="ci"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache--2.0-0F766E" alt="License: Apache-2.0"></a>
  <a href="https://github.com/lukassto/latex-acronym-automatic-sorter-test/releases"><img src="https://img.shields.io/github/v/release/lukassto/latex-acronym-automatic-sorter-test?include_prereleases&color=868DA6" alt="release"></a>
</p>

sokrat keeps the acronym list of a LaTeX thesis in order. It sorts the `\acro` entries of the `acronym` package, sets the width argument of the environment, adds new entries in the right place, and checks the whole project for acronyms that are defined but never used or used but never defined. It is one static binary with no runtime, and every rule it follows is read from a config file.

The name comes from the Russian word for abbreviation, *сокращение*.

## Why it exists

The `acronym` package prints the list in the order you wrote it. Keeping that list alphabetical by hand is tedious, and a forgotten entry or a stale one only shows up in the final PDF. sokrat does the sorting on every save or commit, and the check fails a CI job when the list and the text drift apart.

<p align="center">
  <img src="assets/demo.svg" alt="Animated terminal: sokrat sort --check reports an unsorted list, sokrat sort fixes it, sokrat check finds nothing unused or undefined." width="760">
</p>

## What it does

<p align="center">
  <img src="assets/before-after.svg" alt="A LaTeX acronym list before and after sokrat sort: alphabetical order, Ö sorted as O, width argument set to the longest short form." width="880">
</p>

The list is sorted by short form, ignoring case. Umlauts and other accented letters sort next to their base letter, so `ÖPNV` sits among the `O` entries and Cyrillic `Ё` sorts with `Е`. The fold table is part of the config, so you can change it. Comments, blank lines and everything outside the environment stay as they are.

## Install

Download the script, read it, then run it. Nothing is piped into a shell.

```sh
curl -fsSLO https://github.com/lukassto/latex-acronym-automatic-sorter-test/releases/latest/download/install.sh
less install.sh
sh install.sh
```

The script checks the SHA-256 and the signed build provenance of the archive (this needs the GitHub CLI `gh`), installs one file, `~/.local/bin/sokrat`, and changes nothing else. It never uses `sudo` and never edits your shell files.

With Go: `go install github.com/lukassto/latex-acronym-automatic-sorter-test/cmd/sokrat@latest`.

## Quick start

```sh
sokrat init --file chapters/abbreviation.tex # point sokrat at the .tex file with your list (created if missing)
sokrat sort                                  # sort the files named in the config
sokrat add eu EU "European Union"            # add one entry, in its place
sokrat sort --check                          # exit 1 if a file is not sorted (CI, pre-commit)
sokrat check                                 # unused and undefined acronyms in the project
```

`sokrat init` writes a `.sokrat.toml` next to your `main.tex` that names the list file. Without `--file` it asks for the path, or offers the list it finds. See [Getting started](docs/tutorials/getting-started.md).

## Commands

| Command | What it does |
| --- | --- |
| `sokrat init [--file PATH]` | Set the project up: create the list file if needed and write `.sokrat.toml` that names it. |
| `sokrat sort [files...]` | Sort the entries and set the width argument. `--check` only reports, `--diff` shows the change. |
| `sokrat add <key> <short> <long>` | Add one entry to the list and keep it sorted. `--file` picks the file. |
| `sokrat check [--root DIR]` | Report acronyms that are defined but unused, or used but undefined. |
| `sokrat watch [--delay 30s]` | Sort a list automatically once it has stopped changing. |
| `sokrat doctor` | Check the setup: config, language, version and every acronym list. |
| `sokrat update [--check]` | Update to the latest release after verifying its SHA-256. |
| `sokrat config` | Print the effective configuration. |
| `sokrat version` | Print the version. |

Global flags are `--config FILE` and `--lang en|de|ru`. The environment variables `SOKRAT_CONFIG` and `SOKRAT_LANG` do the same. Messages come in English, German and Russian. Exit codes are in [docs/reference/exit-codes.md](docs/reference/exit-codes.md). AI coding agents find a short guide in [docs/agents/README.md](docs/agents/README.md) and an index for language models in [llms.txt](llms.txt).

## Configuration

sokrat looks for `.sokrat.toml` or `sokrat.toml` from the current directory upwards. Defaults are built in, so the file only lists what differs.

```toml
language = "auto"         # "auto", "en", "de" or "ru"
files = ["chapters/abbreviation.tex"]

[scan]
include = ["**/*.tex"]
exclude = ["build/**"]

[sort]
by = "short"              # "short" or "key"
case_sensitive = false

[sort.fold]
"ä" = "a"
"ö" = "o"
"ü" = "u"
"ß" = "ss"
"ё" = "е"

[format]
indent = "\t"
environment_options = '\itemsep0pt'
width = "longest"         # "longest" or "none"

[watch]
delay = "30s"
```

The full reference is in [docs/reference/config.md](docs/reference/config.md).

## How it compares

| Tool | Sorts the list | Adds entries | Finds unused or undefined | Works on the source file |
| --- | --- | --- | --- | --- |
| sokrat | yes | yes | yes | yes |
| [acro](https://ctan.org/pkg/acro) `sort` option | at compile time, marked experimental | no | `list` option prints only used ones | no, the file keeps its order |
| bib2gls with [glossaries-extra](https://ctan.org/pkg/glossaries-extra) | yes, from a `.bib` file | no | selects used entries | no, needs Java and a different package |
| [LaTex-Sort-Acronym-List](https://github.com/rahilchughtai/LaTex-Sort-Acronym-List) | yes | no | no | copies through `acro.txt` and `output.txt` |

The `acronym` package itself does not sort, see [issue 43](https://github.com/oetiker/acronym/issues/43). sokrat leaves your packages as they are and fixes the source file.

## Roadmap

Support for `acro` and `glossaries-extra` definitions, a converter between the packages, and an editor task for [texlab](https://github.com/latex-lsp/texlab) and VS Code. Details are in [docs/explanation/roadmap.md](docs/explanation/roadmap.md).

## Origin

sokrat started as a small Python script, `sortAbbreviation.py`. The history of that script is part of this repository.

## License

Apache-2.0, see [LICENSE](LICENSE).
