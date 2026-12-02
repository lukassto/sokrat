# How sorting works

## Parsing

sokrat reads the definition file as a token stream, not with one regular expression. It finds `\begin{acronym}` and `\end{acronym}`, then reads each `\acro`, `\newacro` or `\acrodef` entry with its key, optional short form and long form. Braces are matched by depth, so a long form such as `{Bund {\"u}ber alles}` or an entry that spans several lines stays in one piece. A comment line (`%`) inside the environment travels with the entry below it. Text outside the environment is copied unchanged.

## Sort key

For each entry sokrat builds a key from the short form (or from the key, with `sort.by: key`):

1. Apply the `sort.fold` table, character by character.
2. Lower-case the result unless `sort.case_sensitive` is true.
3. Compare the keys as Unicode strings. Ties fall back to the original text, so the order is stable.

With the default table, `ÖPNV` becomes `opnv` and sits between `OEM` and `OSI`, and a Cyrillic `Ё` sorts with `Е`. The table only affects ordering, the written text keeps its letters.

## Width argument

`\begin{acronym}[ECoJ]` tells the package how wide the label column is. With `format.width: longest`, sokrat measures the short forms in characters and writes the longest into the brackets. Options that follow, such as `\itemsep0pt`, are kept. If none are present, `format.environment_options` is added.

## Writing back

The file is rewritten only if the result differs, through a temporary file and a rename, so an interrupted run never leaves half a file. Line endings of the original are kept.

## Check

`check` collects the keys defined in the definition files, then scans the files matched by `scan.include` for the commands in `usage_commands` and collects the keys they mention. Comments are ignored. The difference in one direction is the list of unused acronyms, in the other direction the list of undefined ones.
