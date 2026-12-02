# FAQ

## Does sokrat compile my LaTeX?

No. It reads and rewrites text files and never runs TeX.

## What does it change in my files?

Only the acronym list: its order, the indentation of the entries and the width argument. Everything outside `\begin{acronym}` and `\end{acronym}` stays byte for byte, and an unchanged list is not even rewritten. See [File format](reference/file-format.md).

## Which packages does it support?

The `acronym` package, with the commands `\acro`, `\newacro` and `\acrodef`. Support for `acro` and `glossaries-extra` is on the [roadmap](explanation/roadmap.md), not done.

## Can I sort by the key instead of the short form?

Yes, set `sort.by = "key"` in the config.

## Why is `Ä` not sorted after `Z`?

The default fold table treats `Ä` like `A`, which is how German dictionaries sort. To change it see [Sort German and Russian lists](how-to/german-and-russian.md).

## Does it send any data anywhere?

No telemetry. The only network use is `sokrat update`, which contacts the release host named in `update.api_url` and `update.download_url` when you run it, and the installer, which downloads a release when you run it.

## Does it work on Windows?

The release builds include Windows archives (zip). The install script supports Linux and macOS shells only, and `sokrat update` does not read zip archives. On Windows download the archive from the release page. Windows has not been tested for these docs.

## Can I run it on several lists in one project?

Yes, see [Keep several list files](how-to/several-lists.md).

## Where does the config go?

Next to your `main.tex`, named `sokrat.toml` or `.sokrat.toml`. It is searched upward from where you run the command, so one file serves the whole project.

## How do I stop `watch`?

Ctrl-C. Nothing keeps running afterwards.

## Why does `doctor` warn about my version?

A binary built from source reports `dev`, which `update` cannot compare with a release. Releases report their version number.

## How do I report a bug or contribute?

See [CONTRIBUTING.md](../CONTRIBUTING.md) for the set-up and [SECURITY.md](../SECURITY.md) for security reports.
