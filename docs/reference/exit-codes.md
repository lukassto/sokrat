# Exit codes

| Code | Meaning | Examples |
| --- | --- | --- |
| 0 | Success. | Sorted, nothing unused, `--check` found nothing. |
| 1 | Findings. | `sort --check` would change a file, `check` found unused or undefined acronyms, `doctor` found warnings, `update --check` found a newer release. |
| 2 | Usage error. | Unknown command or flag, missing argument, invalid config value, duplicate key in `add`. |
| 3 | File or parse error. | File missing or unreadable, no `acronym` environment found, unbalanced braces in an entry. |

The same codes apply to every command, so a CI step can rely on 1 meaning "fix your document" and 2 or 3 meaning "fix the call or the setup".
