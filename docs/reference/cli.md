# Command line

```
sokrat [global flags] <command> [flags] [arguments]
```

Global flags may stand before or after the command. Run `sokrat help` for the command list and `sokrat <command> -h` for the flags of one command.

## Global flags

| Flag | Environment | Meaning |
| --- | --- | --- |
| `--config FILE` | `SOKRAT_CONFIG` | Use this config file instead of searching for one. |
| `--lang en\|de\|ru` | `SOKRAT_LANG` | Language of messages. Overrides `language` in the config. |

The flag wins over the environment variable, the environment variable wins over the config file, see [Messages and languages](messages-and-languages.md).

## How are file arguments resolved?

Paths on the command line are relative to the working directory. Names in `files` of the config are relative to the directory of the config file. The config file is searched upward from the working directory, so a command run in `chapters/` still finds `sokrat.toml` in the parent.

## init

```
sokrat init [--file PATH] [--yes] [--force]
```

Sets the project in the working directory up. It needs the path of the `.tex` file that holds the acronym list:

1. `--file PATH`, if given.
2. On a terminal, the answer to the question "Path of the .tex file with your acronym list [default]". The default is the first list that sokrat finds in the project, otherwise `init.default_file` (`abbreviations.tex`). An empty answer takes the default.
3. Without a terminal, or with `--yes`, the list that is found, or with `--yes` the default path. Without a terminal, without `--file`, without `--yes` and without a list in the project it stops with exit code 2 and never waits for input.

If the file does not exist it is created, with its directories, from `init.list_template`: an empty `acronym` environment. If it exists it is not changed. A file without an acronym environment is refused (exit code 3). Then `.sokrat.toml` is written with `files = ["<path>"]` and a short comment header from `init.config_header`. `--lang` is also written as `language`. An existing config is not overwritten (exit code 2) unless you pass `--force`; `--force` also allows a list path outside the working directory. The path must end with `init.extension` (`.tex`). Nothing is written when a check fails.

```sh
sokrat init --file chapters/abbreviation.tex
```

## sort

```
sokrat sort [--check] [--diff] [files...]
```

Sorts the entries of each file and sets the width argument. Without file arguments it uses `files` from the config, and without that every file with an acronym environment that the scan finds.

- `--check`: change nothing, exit 1 if any file would change.
- `--diff`: print the change as a unified diff and write nothing. The exit code is 1 if a file would change.

A file without an acronym environment, or with a list that cannot be parsed, is an error (exit 3), also when it was found by scanning. See [File format](file-format.md).

## add

```
sokrat add [--file FILE] <key> <short> <long>
```

Adds an entry and writes the file sorted. The target is `--file`, else the single entry of `files`, else the single list the scan finds. With several candidates it refuses and asks for `--file`. A key that exists already is an error (exit 2).

## check

```
sokrat check [--root DIR]
```

Scans the files matched by `scan.include` (minus `scan.exclude`) below `--root` (default: the working directory), collects the definitions of every file with an acronym environment and the uses of all `usage_commands`, and reports:

- `duplicate key`: a key defined twice, with the place of the first definition,
- `undefined acronym`: used, but never defined,
- `unused acronym`: defined, but never used.

Findings go to standard output as `file:line: message`, the summary line to standard error. Comments are ignored. Definitions are read from the scanned files only, so run `check` from the project root or pass `--root`.

## watch

```
sokrat watch [--delay DURATION] [files...]
```

Watches the list files (the given ones, `files` from the config, or the ones found) and sorts a file once it has been unchanged for `watch.delay` (`--delay` overrides it, for example `--delay 2m`). Every change restarts the wait. A file that cannot be parsed is reported and tried again after its next change. The command runs in the foreground until Ctrl-C, which ends it with exit code 0. See [Sort automatically while you write](../how-to/auto-sort-watch.md).

## doctor

```
sokrat doctor
```

Checks the setup and prints one line per check: the config file in use, the message language, the version, and for every list found whether it is readable, parseable and sorted. Exit 0 if everything is fine, 1 with warnings (no config file, a development build, an unsorted list, no list found), 3 if a list cannot be read or parsed.

## update

```
sokrat update [--check]
```

Looks up the latest release of `update.repo`, prints the host it downloads from, downloads the archive for this platform, verifies its SHA-256 against `checksums.txt`, verifies the build provenance with `gh attestation verify` when `gh` is on `PATH` (a warning otherwise, an error with `update.require_attestation`), and replaces the running binary in one rename. A failed provenance check exits 3 and changes nothing. The `[update]` settings must not come from a project file, see the [configuration reference](config.md). `--check` only reports and exits 1 if a newer release exists. A development build cannot be compared and exits 1 with a hint. A failed request, a checksum mismatch or a missing archive for the platform exits 3. See [Install, update and verify](../how-to/update-and-verify.md).

## config

```
sokrat config
```

Prints the effective configuration after merging the defaults and the config file.

## version

```
sokrat version
```

Prints version, commit and build date.
