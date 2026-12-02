# Configuration

sokrat reads `.sokrat.yml`, searching from the current directory upwards, or the file given with `--config`. The defaults are embedded in the binary, so a config file lists only what differs. `sokrat config` prints the result.

Unknown keys are an error.

| Key | Default | Meaning |
| --- | --- | --- |
| `language` | `auto` | Message language: `auto` (from `SOKRAT_LANG`, then `LANG`), `en`, `de`, `ru`. |
| `package` | `acronym` | Definition syntax. Only `acronym` is supported at the moment. |
| `files` | `[]` | Definition files, relative to the config file. |
| `scan.include` | `["**/*.tex"]` | Globs of files that `check` scans for uses. |
| `scan.exclude` | `**/.git/**`, `**/build/**`, `**/node_modules/**`, `**/*.bak.tex` | Globs removed from the scan. |
| `config_file` | `.sokrat.yml` | Name of the project config file that is searched upward. |
| `environment` | `acronym` | Name of the LaTeX environment that wraps the list. |
| `definition_commands` | `acro`, `newacro`, `acrodef` | Commands read as definitions. |
| `format.definition_command` | `acro` | Command written for every entry. |
| `format.newline` | `auto` | `auto` keeps the file's line ending, or `lf`, `crlf`. |
| `usage_commands` | `ac`, `acs`, `acl`, `acf`, `acp`, `acsp`, `aclp`, `acfp`, `acuse`, and capitalised forms | Commands that count as a use. A star or an optional argument after the command is accepted. |
| `sort.by` | `short` | Sort by the short form or by the key. |
| `sort.case_sensitive` | `false` | Whether upper and lower case sort apart. |
| `sort.fold` | `ä: a`, `ö: o`, `ü: u`, `ß: ss`, `ё: е`, and other accented letters | Characters replaced before comparing. Only the sort key changes, never the text. |
| `format.indent` | tab | Indent in front of each entry. |
| `format.environment_options` | empty | Text written after the width argument of `\begin{acronym}`. |
| `format.width` | `longest` | `longest` sets the width argument to the longest short form, `none` leaves it as it is. |

### update

| Key | Default | Meaning |
| --- | --- | --- |
| `update.repo` | `lukassto/latex-acronym-automatic-sorter-test` | GitHub `owner/name` that publishes the releases. |
| `update.api_url` | `https://api.github.com` | API host. Must be https, plain http only for loopback addresses. |
| `update.download_url` | `https://github.com` | Download host, same rule. |
| `update.binary` | `sokrat` | Name of the file inside the archive. |
| `update.asset_template` | `{name}_{version}_{os}_{arch}.tar.gz` | Archive name with `{name}`, `{version}`, `{os}` and `{arch}` filled in. |
| `update.checksums` | `checksums.txt` | Name of the checksums file of a release. |

### watch

| Key | Default | Meaning |
| --- | --- | --- |
| `watch.delay` | `30s` | Quiet time after the last change before a file is sorted. Go duration, for example `90s` or `2m`. |
| `watch.poll_interval` | `1s` | How often files are checked for changes. |

## Example

```yaml
language: de
files:
  - chapters/abbreviation.tex
scan:
  exclude: ["build/**", "drafts/**"]
sort:
  fold:
    "ä": "a"
    "ö": "o"
    "ü": "u"
    "ß": "ss"
format:
  indent: "  "
```

A `fold` entry in your file replaces the same character from the defaults and keeps the others.
