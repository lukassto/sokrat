# How do I migrate from the Python script?

The first version of this project was `sortAbbreviation.py`. Its history is part of this repository. The Go tool replaces it and keeps the idea: one command adds an entry and keeps the list sorted.

## What changes in the call?

Old, with a `.env` file that held the path:

```
# sortAbbreviation.env
PATH=./test/abbreviation.tex
```

```sh
python sortAbbreviation.py "eu" "EU" "European Union"
```

New, with a config file:

```toml
# sokrat.toml
files = ["test/abbreviation.tex"]
```

```sh
sokrat add eu EU "European Union"
```

The arguments keep their order: key (the old "Kürzel"), short form, long form.

## What is different?

| Old script | sokrat |
| --- | --- |
| Config key `PATH` in a `.env` file, which clashes with the shell variable of the same name | `files` in `sokrat.toml`, and `--file` per call |
| Only adds entries | `add` and `sort` for existing lists |
| One regular expression, so multi-line entries and comments broke it | A parser that keeps comments and multi-line entries |
| Replaced the options after `\begin{acronym}[...]` with `\itemsep0pt` | Keeps your options, sets only the width. To give files without options a default, set `format.environment_options = '\itemsep0pt'` |
| Wrote `output.json` next to the script | No side files |
| Umlauts sorted wrongly (a to-do of the old README) | `Ä` sorts like `A`, see [German and Russian](german-and-russian.md) |
| German messages only | English, German and Russian |
| Python and a path to the script | One binary |

## What stays the same?

The default order is by short form, ignoring case, as before, and the width argument is the longest short form. Run `sokrat sort --diff` once on your list: if the old script was your only tool, the diff should be empty or show only the umlaut order.

## What should I delete?

`sortAbbreviation.py`, `sortAbbreviation.env` and `output.json`. A config file replaces the `.env` file.
