# How do I keep several list files?

A thesis may keep acronyms per chapter, or a separate list for symbols. List every file in `files`:

```toml
files = ["chapters/abbreviation.tex", "chapters/symbols.tex"]
```

Names are relative to the config file. Then:

- `sokrat sort` and `sokrat watch` process all of them. Each file is sorted on its own, sokrat never moves entries between files.
- `sokrat add` needs to know the target: `sokrat add --file chapters/symbols.tex pi π "Kreiszahl"`. Without `--file` it refuses when it finds more than one list.
- `sokrat check` treats all lists as one set: an acronym used anywhere counts as used, a key defined in two files is reported as `duplicate key`.

Without `files`, sokrat discovers every file below the working directory that matches `scan.include` and contains an acronym environment. That is convenient for small projects, and `sokrat doctor` shows which lists it found. Set `files` once the project grows, so that sorting never touches a file you did not mean.

## What if one file has two environments?

Only the first `acronym` environment of a file is used. Split the lists into two files.

## What if the lists use another environment name?

Set `environment` in the config, for example `environment = "abbreviations"`. One config describes one environment name, so a project with two names needs one config per name and `--config`.
