# Troubleshooting

Each entry gives the message or symptom, the cause and the fix. Exit codes are in [Exit codes](reference/exit-codes.md).

## no acronym environment found

Exit code 3. The file you named, or one found by scanning, has no uncommented `\begin{acronym}`. Check the file name. If your list uses another environment name, set `environment` in the config. With `sokrat sort main.tex` on a file that is not a list, this is expected: name the list file, or set `files`.

## unknown command \x inside the list

Exit code 3. Between `\begin` and `\end` sokrat accepts only entries, comment lines and whitespace. A line such as `\itemsep0pt` on its own is neither. Put it on the `\begin{acronym}` line, where options belong, or if `\x` is an entry command add it to `definition_commands`. See [File format](reference/file-format.md).

## comment at the end of the list belongs to no entry

Exit code 3. A comment line stays with the entry below it, so a comment after the last entry has nothing to stay with. Move it above an entry or out of the environment.

## no file with an acronym list found

Exit code 2. `sort`, `add` and `watch` found neither `files` in a config nor a file with an acronym environment below the working directory. Run the command from the project, name the file, or set `files`.

## config: ... field x not found

Exit code 2. The config file has a key sokrat does not know, or a value of the wrong type. Unknown keys are refused on purpose so that a typo does not pass silently. Compare your keys with the [configuration reference](reference/config.md), and remember that top-level keys come before any `[table]` in a TOML file.

## sokrat ignores my config file

The file is searched upward from the working directory under the names `.sokrat.toml` and `sokrat.toml`, and the first match wins. Run `sokrat doctor` to see which file is in use, or `sokrat config` to see the effective values. `--config FILE` overrides the search. Names in `files` are relative to the config file, names on the command line are relative to where you stand.

## Check reports an acronym as undefined but it is defined

`check` reads the lists named in `files` (relative to the config file) and every file below its scan root, which is the working directory. A list that is neither named in `files` nor below the working directory is invisible to it. Name it in `files`, or pass a root that contains it:

```sh
sokrat check --root ..
```

## check reports an acronym as unused, but I use it

The use is probably written with a command that is not in `usage_commands`, for example a package-specific `\gls`. Add the command name, without backslash, to the list in your config. A use inside a `%` comment or a `\verb` argument does not count. A use hidden in a macro you wrote yourself (for example `\newcommand{\eu}{\ac{eu}}`) is found only where the `\ac{eu}` text itself appears, so `check` cannot see how often you call `\eu`.

## the width argument or the order is not what I expect

Run `sokrat sort --diff` to see the change. The order follows the fold table, see [How sorting works](explanation/how-sorting-works.md). If the width comes out one character too wide or narrow, remember that it is the longest short form measured in characters, and that a key without `[short]` counts as the short form.

## sort changes `\newacro` to `\acro`

Every entry is written with `format.definition_command`, default `acro`. Set it to the command you use:

```toml
[format]
definition_command = "newacro"
```

## doctor always exits with 1

Warnings give exit code 1. Typical warnings are no config file, a development build (`dev`) and an unsorted list. A config file, a release build and `sokrat sort` clear them.

## watch does not sort my file

Check that the file is one that `watch` started with: the set is fixed at start. Then remember the quiet time: the file is sorted `watch.delay` after the last change, 30 seconds by default, and each new change restarts the wait. A list that cannot be parsed is reported on standard error and not written.

## update: HTTP 404

The release host answered that the latest release does not exist for the unauthenticated request. Either no release has been published yet, or `update.repo` points to a private repository. Install from a release you can download with `install.sh --from-dir`.

## update: permission denied

`update` replaces the binary in its own directory and needs write permission there. Run it as the user that installed sokrat, or install into a directory you own with `install.sh --install-dir`.

## messages are in the wrong language

See the order in [Messages and languages](reference/messages-and-languages.md): `--lang`, `SOKRAT_LANG`, `language` in the config, then the locale. The error text of a mistyped flag is always English.
