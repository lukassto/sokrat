# Command line

```
sokrat [global flags] <command> [flags] [arguments]
```

## Global flags

| Flag | Environment | Meaning |
| --- | --- | --- |
| `--config FILE` | `SOKRAT_CONFIG` | Use this config file instead of searching for `.sokrat.yml`. |
| `--lang en\|de\|ru` | `SOKRAT_LANG` | Language of messages. Overrides `language` in the config. |

The flag wins over the environment variable, the environment variable wins over the config file.

## sort

```
sokrat sort [--check] [--diff] [files...]
```

Sorts the acronym entries of each file and sets the width argument. Without files, the `files` list of the config is used.

- `--check`: change nothing, exit 1 if any file would change.
- `--diff`: print the change as a unified diff instead of writing it. Combined with `--check`, nothing is written either.

## add

```
sokrat add [--file FILE] <key> <short> <long>
```

Adds an entry and writes the file sorted. Without `--file`, the first file in `files` is used. A key that already exists is an error.

## check

```
sokrat check [--root DIR]
```

Reads the definitions from `files`, scans the files matched by `scan.include` (minus `scan.exclude`) under `--root` (default: the current directory), and reports:

- defined but unused acronyms,
- used but undefined keys.

## config

```
sokrat config
```

Prints the effective configuration after merging the defaults and the config file.

## watch

```
sokrat watch [--delay DURATION] [files...]
```

Watches the list files (the given ones, `files` from the config, or the ones that are found) and sorts a file once it has stayed unchanged for `watch.delay` (default 30 seconds, for example `--delay 2m`). Every new change restarts the wait, so a list you are still editing is left alone. A file that cannot be parsed is reported and tried again after its next change. The command runs in the foreground until Ctrl-C and starts no background service.

## doctor

```
sokrat doctor
```

Checks the setup: which config is in use, the message language, the version, and every acronym list that was found (readable, parseable, sorted). Prints one line per check. Exit 0 when everything is fine, 1 with warnings (for example no `.sokrat.yml`, a development build or an unsorted list), 3 when a list cannot be read or parsed.

## update

```
sokrat update [--check]
```

Looks up the latest release of `update.repo`, downloads the archive for this platform, verifies its SHA-256 against the release's `checksums.txt` and replaces the running binary in one rename. `--check` only reports and exits 1 when a newer release exists. A development build cannot be compared and prints a hint. `update` verifies the checksum only. To verify the build provenance too, install with `scripts/install.sh`, which also checks the attestation with `gh`.

## version

```
sokrat version
```

Prints version, commit and build date.
