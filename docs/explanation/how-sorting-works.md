# How does sorting work?

The idea: sokrat reads the list as structured data, orders it by a key that you can configure, and writes it back without touching anything else in the file.

## How is the file read?

sokrat reads the list file as text, not with one regular expression. It finds `\begin{acronym}` and `\end{acronym}`, then reads each entry (`\acro`, `\newacro` or `\acrodef`) with its key, optional short form and long form. Braces are matched by depth, so a long form such as `{Bund {\"u}ber alles}` or an entry that spans several lines stays in one piece. Comment lines inside the environment travel with the entry below them. Text outside the environment is copied unchanged. The exact rules, and what is refused, are in [File format](../reference/file-format.md).

## How is the order decided?

For every entry sokrat builds a sort key from the short form, or from the key with `sort.by = "key"`:

1. Replace the characters listed in `sort.fold`, longest match first. Both the lower-case and the upper-case form of a source letter are replaced.
2. Remove surrounding braces and spaces, so `{\"A}rzte` sorts like its folded spelling.
3. Lower-case the result unless `sort.case_sensitive` is true.
4. Compare the keys by Unicode code point.

When two keys are equal, the plain short form decides, then the label. The result is the same on every run, which keeps diffs small.

With the default table, `ÖPNV` becomes `opnv` and sits between `Ofen` and `Übung`, and a Cyrillic `Ё` sorts with `Е`. Cyrillic keys come after Latin ones because their code points are higher. The table only changes the key, never the written text. A worked example with German and Russian entries is in [Sort German and Russian lists](../how-to/german-and-russian.md).

## How is the width argument set?

`\begin{acronym}[ECoJ]` tells the `acronym` package how wide the label column is. With `format.width = "longest"`, sokrat counts the characters of every short form, takes the longest and writes it between the brackets. If several are equally long, the first in sorted order wins. Options that follow the bracket, such as `\itemsep0pt`, are kept. If the file has none, `format.environment_options` is used.

## How is the file written back?

If the new text equals the old one, nothing is written. Otherwise sokrat writes a temporary file in the same directory and renames it over the original, so an interrupted run never leaves half a file. Permissions and line endings are kept.

## How does `check` work?

`check` reads every file matched by `scan.include`. From files with an acronym environment it collects the defined keys. From all files it collects the keys named by the `usage_commands` (`\ac{key}`, `\acs*{key}`, `\acl[opt]{k1,k2}`), after blanking out comments and `\verb` arguments. A use may span several lines, and `\\ac{x}` (an escaped backslash followed by text) is not a use. A use is recognised where the `\ac{key}` text itself appears: a macro you wrote that wraps `\ac` is not expanded. A key that is used but not defined is undefined, a key that is defined but not used is unused, and a key defined twice is a duplicate. Findings are sorted by file and line.
