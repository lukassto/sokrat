# Exit codes

| Code | Meaning | Examples |
| --- | --- | --- |
| 0 | Success. | Sorted, nothing unused, `--check` found nothing, `watch` ended with Ctrl-C. |
| 1 | Findings or warnings. | `sort --check` or `--diff` would change a file, `check` found something, `doctor` found warnings, `update --check` found a newer release, `update` on a development build. |
| 2 | Usage or config error. | Unknown command or flag, missing argument, invalid or unknown config key, duplicate key in `add`, no list file found or several candidates for `add`. |
| 3 | File, parse or network error. | A file is missing or unreadable, a file has no acronym environment, a list does not parse, a write failed, `doctor` found a failure, `update` could not reach the release host or the checksum did not match. |

The same codes apply to every command, so a CI step can rely on 1 meaning "fix your document" and on 2 or 3 meaning "fix the call or the setup".

## Which code does each command use?

| Command | 0 | 1 | 2 | 3 |
| --- | --- | --- | --- | --- |
| `init` | project set up | not used | bad flag, config exists, path outside or wrong extension, nothing to ask | the file has no acronym environment, unreadable file, write error |
| `sort` | done or already sorted | `--check` or `--diff` would change a file | bad flag, bad config, no list found | unreadable, no environment, parse error, write error |
| `add` | entry added | not used | bad arguments, duplicate key, no single target | unreadable, no environment, parse error, write error |
| `check` | clean | findings | bad flag, bad config | unreadable file, a list does not parse |
| `watch` | stopped with Ctrl-C | not used | no list found, bad flag | file error while resolving the targets |
| `doctor` | all ok | warnings | bad config | failures |
| `update` | up to date or updated | newer release (`--check`), development build | bad config | network, checksum or write error |
| `config`, `version` | always | not used | bad config | not used |

`-h` prints the usage and exits with 0.
