# Getting started

This walks through a thesis with an `acronym` list, from install to a CI check. Every command and output below was run against the sample project in `testdata/project`.

## What do I need?

A LaTeX project that lists its acronyms in an `acronym` environment, for example:

```latex
\begin{acronym}[ECoJ]\itemsep0pt
	\acro{ecoj}[ECoJ]{European Court of Justice}
	\acro{eu}[EU]{European Union}
\end{acronym}
```

## 1. How do I install it?

Follow the install steps in the [README](../../README.md#install), then check that the binary runs:

```sh
sokrat version
```

For an installed release this prints the version, the commit and the build date. A binary built from source prints `sokrat dev (none, unknown)`. Other ways to install, update and verify are in [Install, update and verify](../how-to/update-and-verify.md).

## 2. How do I tell sokrat where the list is?

Run `sokrat init` in the project directory and give it the path of the `.tex` file that holds, or should hold, the list:

```sh
sokrat init --file abbreviation.tex
```

```
abbreviation.tex: using the existing acronym list (2 entries)
.sokrat.toml: written
next steps:
  sokrat add eu EU "European Union"   add an entry in its place
  sokrat sort                         sort abbreviation.tex
  sokrat check                        find unused and undefined acronyms
  sokrat doctor                       check the setup
```

Without `--file`, on a terminal, it asks for the path and offers the list it finds. A file that does not exist is created with an empty list. An existing file is never changed, and one without an `acronym` environment is refused. The result is a `.sokrat.toml` like this one, which you can also write by hand:

```toml
files = ["abbreviation.tex"]
```

File names in `files` are relative to the config file. Everything else uses the defaults. `sokrat config` prints the effective configuration, the [configuration reference](../reference/config.md) explains every key.

## 3. How do I check that everything is in place?

```sh
sokrat doctor
```

```
ok   config: .sokrat.toml
ok   language: en
ok   version: 0.1.0
ok   abbreviation.tex: 2 entries, sorted
4 ok, 0 warnings, 0 failures
```

Without a config file the first line is a warning, and a development build warns about its version. Warnings give exit code 1, failures exit code 3.

## 4. How do I sort the list?

Preview first, then write:

```sh
sokrat sort --diff
sokrat sort
```

`--diff` shows what would change and writes nothing. `sort` orders the entries by short form, sets the width argument of `\begin{acronym}[...]` to the longest short form and leaves everything else in the file alone. Details are in [How sorting works](../explanation/how-sorting-works.md).

## 5. How do I add an entry?

```sh
sokrat add db DB Database
```

```
abbreviation.tex: added "db" (DB), 3 entries
```

The entry lands in its sorted position. `add` needs exactly one list file, either through `files`, because only one list was found, or with `--file`. A key that exists already is refused with exit code 2.

## 6. How do I find unused and undefined acronyms?

```sh
sokrat check
```

```
abbreviation.tex:5: unused acronym "db"
1 unused, 0 undefined, 0 duplicate
```

The first line goes to standard output, the summary to standard error. `check` reads every file matched by `scan.include`, collects the definitions and the uses (`\ac`, `\acs`, `\acl` and the other `usage_commands`) and compares them. It exits with 1 when it finds something. Run it from the project root, or pass `--root`, see [Troubleshooting](../troubleshooting.md#check-reports-an-acronym-as-undefined-but-it-is-defined).

## 7. How do I automate it?

- While you write: [Sort automatically while you write](../how-to/auto-sort-watch.md).
- On every commit: [Use sokrat as a pre-commit hook](../how-to/pre-commit.md).
- On every push: [Use sokrat in CI](../how-to/ci.md).
