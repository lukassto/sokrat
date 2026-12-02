# File format

This page says exactly what sokrat reads from a list file, what it writes back and what it refuses. Everything here was checked against the parser.

## What does sokrat read?

A list file is any LaTeX file with an acronym environment. sokrat processes the first `\begin{acronym}` that is not commented out (the name is the config key `environment`). A line counts as commented out if an unescaped `%` stands in front of the `\begin`. Other environments in the same file are ignored and stay as they are.

The environment must be laid out like this:

```latex
\begin{acronym}[width]options
	% a comment line
	\acro{key}[short]{long} % trailing comment
	\acro{key2}{long form}
\end{acronym}
```

- `\begin{acronym}` stands on its own line. Whatever follows it on that line (`[width]`, `\itemsep0pt`, a comment) is the options text. An entry on that line is refused with an error, because it would be left out of the sorting.
- Between `\begin` and `\end` there are only entries, comment lines and whitespace.
- An entry is a definition command from `definition_commands` (default `acro`, `newacro`, `acrodef`), then `{key}`, an optional `[short]` and `{long}`. Spaces and line breaks between the parts are allowed.
- Braces and brackets nest, and a backslash escapes the next character, so `{Bund {\"u}ber alles}` and `\{` work. A long form may span several lines.
- Without `[short]` the key serves as the short form.
- A `%` comment on the line after an entry's closing brace belongs to that entry. Comment lines above an entry belong to the entry below them.

## What does sokrat write?

| Part | Result |
| --- | --- |
| Text before `\begin{acronym}` and after `\end{acronym}` | Unchanged, byte for byte, even with mixed line endings. Only an explicit `format.newline` that differs from the file's own line ending converts the whole file. |
| The `\begin` line | `\begin{acronym}`, then `[width]` with the longest short form (if `format.width` is `longest`), then the rest of the options text unchanged. |
| Every entry | `indent`, `\command{key}[short]{long}`. The command is `format.definition_command`, so `\newacro` and `\acrodef` entries become `\acro` unless you configure otherwise. |
| Comments | Comment lines stay above their entry and move with it. A trailing comment stays after its entry, separated by one space. |
| Blank lines inside the list | Removed. |
| A long form | Kept verbatim, including line breaks and the indentation inside the braces. |
| An entry written without `[short]` | Stays without it. |
| Line endings | The ones of the file (`format.newline = "auto"`), or `lf` / `crlf` if configured. |
| Permissions | Kept. The file is replaced through a temporary file and a rename. |

If the result equals the current text, the file is not touched.

## What does sokrat refuse, and why?

sokrat stops with exit code 3 and the line number instead of guessing. A list is the one place of a thesis where a wrong rewrite loses text, so anything it cannot map to an entry is an error and the file stays as it is.

| Message | Cause |
| --- | --- |
| `no acronym environment found` | The file has no uncommented `\begin{acronym}`. |
| `unknown command \x inside the list` | Something other than an entry, for example `\itemsep0pt` on its own line. Add the command to `definition_commands` if it is an entry command. |
| `unexpected text "..." inside the list` | Plain text between the entries. |
| `comment at the end of the list belongs to no entry` | A comment after the last entry. Move it above an entry. |
| `\acro{key}: long form: missing "}"` | Unbalanced braces or brackets. |
| `missing \end{acronym}` | No `\end`, or `\begin` and `\end` on one line. |
| `unterminated environment` | `\begin{acronym}` is the last line, without a line break. |

## Which files does `check` read?

`check` reads every file matched by `scan.include` and not by `scan.exclude`. A file with an acronym environment contributes definitions, a file without one is only searched for uses. A file whose list is broken fails the whole run with exit code 3.
