# Glossary

- **acronym (package)**: The LaTeX package whose `acronym` environment sokrat sorts. Entries look like `\acro{key}[short]{long}`. It prints the list in the order you wrote it.
- **acro (package)**: Another LaTeX package for abbreviations, with `\DeclareAcronym` and its own sort option. Not supported yet, see the [roadmap](explanation/roadmap.md).
- **definition command**: A command that defines an acronym: `\acro`, `\newacro` or `\acrodef`. The list is `definition_commands` in the config.
- **entry**: One definition: key, optional short form and long form, plus the comments that belong to it.
- **environment**: The LaTeX `\begin{acronym}` ... `\end{acronym}` block that holds the list. Its name is the config key `environment`.
- **fold table**: The `sort.fold` map that replaces letters in the sort key, so `Ä` sorts like `A`. It changes the order, never the text.
- **glossaries-extra, bib2gls**: A LaTeX package family and an external tool that keep entries in a `.bib` file. Not supported by sokrat.
- **key**: The label you use in the text, `eu` in `\ac{eu}`.
- **list file**: A file with an acronym environment. Set with `files` or found by scanning.
- **long form**: The full text of an acronym, `European Union`.
- **provenance, attestation**: A signed statement that a release archive was built by this repository's workflow. `gh attestation verify` checks it.
- **quiet time**: The pause after the last change of a file before `watch` sorts it, `watch.delay`.
- **scan root**: The directory below which `check` and discovery look for files: the working directory, or `--root`.
- **short form**: The abbreviation, `EU`. The list is sorted by it unless `sort.by` says otherwise.
- **usage command**: A command that uses an acronym in the text: `\ac`, `\acs`, `\acl` and the others in `usage_commands`.
- **width argument**: The bracket after `\begin{acronym}`, which tells the package how wide the label column is. sokrat sets it to the longest short form.
