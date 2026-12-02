# Using sokrat as an AI coding agent

This page is for coding agents that work in someone else's LaTeX project and use sokrat to keep the acronym list correct. People who work on sokrat itself should read [AGENTS.md](../../AGENTS.md) instead.

## What is sokrat, from the agent's side?

A command line tool that sorts the acronym list (the `acronym` package: `\acro`, `\newacro`, `\acrodef`) and finds acronyms that are defined but unused, used but undefined, or defined twice. It reads and writes plain text files and never runs TeX. It needs no network, except `sokrat update`, which you do not run.

## When do I run which command?

| Situation | Command |
| --- | --- |
| Before you finish a change that touches `.tex` files | `sokrat check` |
| Before you commit | `sokrat sort --check` |
| The list is not sorted | `sokrat sort` |
| You introduced a new acronym | `sokrat add <key> <short> <long>`, then use it as `\ac{<key>}` |
| A project has no config yet | `sokrat init --file <path>.tex` (never plain `sokrat init`: it may ask a question) |
| Something behaves oddly or nothing is found | `sokrat doctor` |
| You want to know which settings apply | `sokrat config` |

Never reorder the entries of the list by hand. The order comes from the sort rules in the config (umlauts and Cyrillic included), so a hand-made order shows up as a diff the next time anyone runs `sokrat sort`. Never run `sokrat watch` in an agent session: it runs until Ctrl-C. Do not run `sokrat update`.

## Which exit codes can I rely on?

| Code | Meaning | What to do |
| --- | --- | --- |
| 0 | Fine. | Continue. |
| 1 | Findings or warnings. | Fix the document: sort the list, remove or define the acronyms that `check` names. |
| 2 | Wrong call or config. | Fix the command line or `.sokrat.toml`. Do not retry the same call. |
| 3 | File or parse error. | Read the message: it names the file and line. Fix the list syntax or the path. |

The full table is in [Exit codes](../reference/exit-codes.md).

## How do I read the output of check?

```
main.tex:1: undefined acronym "ghost"
abbreviation.tex:3: unused acronym "zoll"
1 unused, 1 undefined, 0 duplicate
```

- **undefined**: a `\ac{key}` at that place has no definition. Add the entry with `sokrat add`, or fix the key if it is a typo.
- **unused**: the list defines a key that no `\ac`-style command uses. Remove the entry only if the author does not need it; ask when unsure, because a list may be shared between documents.
- **duplicate key**: the same key is defined twice. Keep one and tell the user which.

The findings go to standard output, the summary line to standard error. A use inside a `%` comment does not count.

## How does sokrat find its config and files?

It searches upward from the working directory for `.sokrat.toml`, then `sokrat.toml`, and falls back to built-in defaults. `files` in the config names the list files, relative to the config file. Without it, sokrat finds the files that contain `\begin{acronym}`. `--config FILE` or `SOKRAT_CONFIG` overrides the search. Run `sokrat doctor` to see what was picked. See [Configuration](../reference/config.md).

## Which flags are safe?

- `sort --check` and `sort --diff` never write. Use them to look first.
- `check` never writes.
- `sort`, `add` and `watch` write files. `sort` rewrites only the list inside `\begin{acronym}`; everything outside stays byte for byte.
- Paths on the command line are relative to your working directory, so run commands from the project root or pass paths explicitly.

## How do I get messages in another language?

Add `--lang en`, `--lang de` or `--lang ru`, or set `SOKRAT_LANG`. Parse the exit code and the `file:line` prefix, not the wording, because the wording depends on the language. See [Messages and languages](../reference/messages-and-languages.md).
