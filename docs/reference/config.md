# Configuration

Nothing in sokrat is hardcoded: file names, command names, the folding table, layout and update source all come from configuration. The built-in defaults are embedded in the binary. A project file overrides single keys, so it only lists what differs. `sokrat config` prints the effective configuration after merging.

## Where does sokrat look for the config file?

From the working directory upward, in each directory first for `.sokrat.toml`, then for `sokrat.toml`, and it stops at the first match. If both exist in one directory, the dotted one wins. `--config FILE` or the environment variable `SOKRAT_CONFIG` names a file explicitly and skips the search.

## Is there a user-level config?

Yes. `$XDG_CONFIG_HOME/sokrat/config.toml`, or `~/.config/sokrat/config.toml` when `XDG_CONFIG_HOME` is not set, is read first, and the project file is merged on top of it. Use it for personal habits such as `language`. A missing file is fine, a broken one is an error. Where this file lives is decided by the built-in defaults only (`user_config_home`, `user_config_file`).

## How are values merged?

- Scalars and lists in the project file replace the default.
- Tables are merged key by key. Adding one entry to `sort.fold` keeps all default entries. To undo a default entry, map the character to itself.
- Unknown keys and values of the wrong type are an error (exit code 2), so a typo never passes silently.

## What are the keys?

Top level, written before any `[table]` in the file:

| Key | Default | Meaning |
| --- | --- | --- |
| `language` | `"auto"` | Message language: `auto`, `en`, `de` or `ru`. `auto` uses `SOKRAT_LANG`, then `LC_ALL`, `LC_MESSAGES` and `LANG`, then English. |
| `config_files` | `[".sokrat.toml", "sokrat.toml"]` | Names of the project config file, searched upward in this order. |
| `package` | `"acronym"` | Definition syntax. Only `acronym` is supported at the moment. |
| `files` | `[]` | List files, relative to the config file. Empty means: find them by scanning. |
| `environment` | `"acronym"` | Name of the LaTeX environment that wraps the list. |
| `definition_commands` | `["acro", "newacro", "acrodef"]` | Commands read as definitions: `\cmd{key}[short]{long}`. |
| `usage_commands` | `ac`, `Ac`, `acs`, `Acs`, `acl`, `Acl`, `acf`, `Acf`, `acp`, `Acp`, `acsp`, `Acsp`, `aclp`, `Aclp`, `acfp`, `Acfp`, `acuse`, `iac`, `Iac` | Commands that count as a use. Must not be empty. A star, an optional argument and comma separated keys are accepted. |

`[scan]` selects the sources that `check` reads and that discovery looks through. Paths are slash style and relative to the scan root, `**` crosses directories.

| Key | Default | Meaning |
| --- | --- | --- |
| `scan.include` | `["**/*.tex"]` | Globs of files to read. |
| `scan.exclude` | `["**/.git/**", "**/build/**", "**/node_modules/**", "**/*.bak.tex"]` | Globs removed again. |

`[sort]` controls the order.

| Key | Default | Meaning |
| --- | --- | --- |
| `sort.by` | `"short"` | Order by the short form or by the key (`"key"`). |
| `sort.case_sensitive` | `false` | `true` puts upper case before lower case. |
| `sort.fold` | see below | Replacements applied to the sort key before comparing. Longest match first, both cases of a source letter are folded. |

The default `sort.fold` maps `ä` `ö` `ü` to `a` `o` `u`, `ß` to `ss`, `é` `è` `ê` to `e`, `á` `à` to `a`, `ç` to `c`, `ё` to `е` (Cyrillic) and the LaTeX spellings `\"a`, `\"o`, `\"u`, `\"A`, `\"O`, `\"U` and `\ss`. It only changes ordering, never the written text.

`[format]` controls how the list is written back.

| Key | Default | Meaning |
| --- | --- | --- |
| `format.indent` | `"\t"` | Indent in front of every entry. |
| `format.definition_command` | `"acro"` | Command written for every entry. It must be one of `definition_commands`, so the next run can read what this one wrote. Entries read with `\newacro` or `\acrodef` are rewritten with this command. |
| `format.environment_options` | `""` | Text written after the width argument of `\begin{acronym}`, only when the file has none of its own. |
| `format.width` | `"longest"` | `"longest"` sets the width argument to the longest short form, `"none"` leaves it. |
| `format.newline` | `"auto"` | `"auto"` keeps the line ending of the file, or `"lf"`, `"crlf"`. |

`[update]` is where `sokrat update` looks for releases. It decides where a new binary comes from, so it is honoured only in the built-in defaults, in the user-level config and in a file given with `--config` or `SOKRAT_CONFIG`. A project file found by the upward search that contains an `[update]` table is an error (exit code 2): a LaTeX repository you check out must not be able to point `sokrat update` at another server.

| Key | Default | Meaning |
| --- | --- | --- |
| `update.repo` | `"lukassto/latex-acronym-automatic-sorter-test"` | GitHub `owner/name` that publishes the releases. |
| `update.api_url` | `"https://api.github.com"` | API host. Must be https with a host and no user info. Plain http is accepted only when the host is exactly `127.0.0.1`, `localhost` or `::1`. |
| `update.download_url` | `"https://github.com"` | Download host, same rule. |
| `update.binary` | `"sokrat"` | Name of the file inside the archive. |
| `update.asset_template` | `"{name}_{version}_{os}_{arch}.tar.gz"` | Archive name, with `{name}`, `{version}`, `{os}` and `{arch}` filled in. |
| `update.checksums` | `"checksums.txt"` | Name of the checksums file of a release. |
| `update.attestation_tool` | `"gh"` | Program that verifies build provenance, looked up on `PATH`. |
| `update.attestation_args` | `["attestation", "verify", "{file}", "--repo", "{repo}", "--source-ref", "refs/tags/v{version}", "--deny-self-hosted-runners"]` | Its arguments, with `{file}`, `{repo}` and `{version}` filled in. |
| `update.require_attestation` | `false` | `true` refuses to update when the tool is missing. `false` warns and relies on the checksum only. |

`[watch]` is for `sokrat watch`. Durations are strings such as `"30s"`, `"90s"` or `"2m"`.

| Key | Default | Meaning |
| --- | --- | --- |
| `watch.delay` | `"30s"` | Quiet time after the last change before a file is sorted. Must not be negative. |
| `watch.poll_interval` | `"1s"` | How often files are checked for changes. Must be positive. |

`[init]` is for `sokrat init`. See [init](cli.md#init).

| Key | Default | Meaning |
| --- | --- | --- |
| `init.extension` | `".tex"` | The list file must end with this. |
| `init.default_file` | `"abbreviations.tex"` | The path offered when no list is found. |
| `init.list_template` | a comment line and an empty environment | Content of a new list file. `<environment>` is replaced by `environment`. Must contain `<environment>`. |
| `init.config_header` | two comment lines | Comment block at the top of the written `.sokrat.toml`. |

## What does a complete example look like?

```toml
# sokrat.toml, next to main.tex. Everything here is optional.
language = "de"
files = ["chapters/abbreviation.tex"]
usage_commands = ["ac", "acs", "acl", "acf", "acp", "acuse"]

[scan]
exclude = ["**/.git/**", "**/build/**", "drafts/**"]

[sort]
by = "short"
case_sensitive = false

[sort.fold]
"å" = "a"          # added to the defaults
"ä" = "ae"         # replaces the default entry, phone book order

[format]
indent = "    "
width = "longest"
environment_options = '\itemsep0pt'   # literal string: the backslash stays as it is

[watch]
delay = "1m"
```

Backslashes in TOML basic strings (`"..."`) are escape characters. Use literal strings (`'...'`) for LaTeX commands, as in `environment_options` above.
