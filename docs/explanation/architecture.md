# What is the architecture?

sokrat is one Go program with small packages in layers. Lower layers do not import higher ones, and everything that touches the disk, the network or the clock sits behind an interface so tests can replace it.

## Which packages are there?

| Package | Role |
| --- | --- |
| `cmd/sokrat` | Entry point. Builds the real file system, HTTP client, clock and signal handling, then calls `cli.Run`. |
| `internal/cli` | Flag parsing, calling the services, printing messages from the catalog, choosing the exit code. No business logic. |
| `internal/lists` | Use cases on list files: choose targets, sort, add, write. |
| `internal/check` | Finds unused, undefined and duplicate acronyms in a project. |
| `internal/doctor` | Runs the setup checks and returns results as data, the CLI turns them into text. |
| `internal/watch` | The polling loop with a debounce, using an injected clock. |
| `internal/update` | Checks the latest release, verifies the checksum, replaces the binary. |
| `internal/acronym` | The model, the parser and the renderer of a list file. Pure functions. |
| `internal/collate` | Builds sort keys and sorts entries. |
| `internal/usage` | Finds uses of acronym commands in source text. |
| `internal/glob` | Matches paths against include and exclude patterns. |
| `internal/diff` | Renders a line diff for `sort --diff`. |
| `internal/config` | Loads and validates configuration. The defaults are embedded. |
| `internal/messages` | The message catalog in English, German and Russian. |
| `internal/fsx` | The file system interface: read, atomic write, stat, walk. |
| `internal/version` | Version, commit and date, set by the linker. |

## How do they depend on each other?

```
cmd/sokrat
  └─ cli ── lists ── collate ── acronym
      │       └────── check ─── usage, glob
      ├── doctor ── lists
      ├── watch ─── lists
      ├── update
      ├── messages, diff, version
      └── config, fsx (used by most of the above)
```

`acronym`, `collate`, `usage`, `glob` and `diff` are pure: text in, text or data out. `config` and `messages` read only embedded files. Only `fsx`, the HTTP client and the clock reach outside the process.

## Where do the rules live?

In `internal/config/defaults.toml`, embedded in the binary and documented in the [configuration reference](../reference/config.md). The code contains no file names, command names, folding rules or layout values. Wording lives in the message catalog, never in the code. [Design decisions](design-decisions.md) gives the reasons.

## How is it tested?

Unit tests per package with table tests, a fuzz target for the parser, the CLI tested end to end through `cli.Run` with a temporary directory, and a test that keeps the three message catalogs in step. The installer has its own offline test script, `tests/install/test.sh`. `make check` runs format, lint and all tests.
