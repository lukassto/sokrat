# How do I install, update and verify sokrat?

There are three ways to get the binary. They differ in what they verify.

| Way | Checksum | Build provenance | Needs |
| --- | --- | --- | --- |
| `scripts/install.sh` | yes | yes, with `gh attestation verify` | `curl` or `wget`, `tar`, and `gh` for provenance |
| `sokrat update` | yes | yes when `gh` is on `PATH`, otherwise a warning | a sokrat that is already installed |
| `go install ...@version` | the Go module checksum database | no | Go |

## How do I install it?

Download the script from a release, read it, then run it. Nothing is piped into a shell.

```sh
curl -fsSLO https://github.com/lukassto/latex-acronym-automatic-sorter-test/releases/latest/download/install.sh
less install.sh
sh install.sh
```

The script installs one file, `~/.local/bin/sokrat`, uses no `sudo` and edits no shell file. Useful options:

- `--release 0.1.0` installs a given version, `--install-dir DIR` another place.
- `--dry-run` shows what would happen, `--verify-only` downloads and verifies without installing.
- `--from-dir DIR` installs from files you downloaded yourself, offline.
- `--skip-attestation` skips the provenance check with a warning, the checksum is still enforced.
- `--uninstall` removes the binary and the receipt the script wrote.

Run `sh install.sh --help` for all options and exit codes.

## How do I update it?

```sh
sokrat update --check   # only report
sokrat update
```

`update` asks the release host for the latest version, prints which host it downloads from, downloads the archive for your platform, compares its SHA-256 with `checksums.txt`, and, when `gh` is on `PATH`, runs `gh attestation verify` on the archive. Only then does it replace the running binary in one rename. If the checksum or the provenance check fails, nothing is changed. Without `gh` it prints a warning that only the checksum was checked. Set `update.require_attestation = true` in your user config to make a missing `gh` an error. The directory of the binary must be writable. The release archives for Windows are zip files, which `update` does not read, download them by hand.

A binary built from source reports the version `dev` and cannot be compared, `update` then exits with 1 and a hint.

## Which one should I use?

Use `install.sh` the first time. Use `sokrat update` for the routine upgrade. With `gh` installed both check the provenance of the build. The word `latest` is read from `checksums.txt`, which proves nothing by itself, so the provenance check is what authenticates a release: do not skip it for software you run.

`sokrat update` does not rewrite the receipt of `install.sh`. After an update, `sh install.sh --uninstall` sees a binary that differs from its receipt and refuses unless you add `--force`.

## What does `gh attestation verify` add?

A checksum shows that the archive matches `checksums.txt` from the same server. The attestation shows that the archive was built by this repository's release workflow from the tagged commit. The installer runs the check for you. By hand:

```sh
gh attestation verify sokrat_0.1.0_linux_amd64.tar.gz --repo lukassto/latex-acronym-automatic-sorter-test
```

## Where does the update look?

At `update.repo` through `update.api_url` and `update.download_url`, see the [configuration reference](../reference/config.md#what-are-the-keys). Only https is accepted, plain http only for the exact hosts `127.0.0.1`, `localhost` and `::1`, and redirects to anything else are refused. These settings are honoured only in the user config (`~/.config/sokrat/config.toml`), in a file passed with `--config` or `SOKRAT_CONFIG`, and in the defaults, never in a `.sokrat.toml` found in a project. If the repository is private, the unauthenticated request ends with HTTP 404 and exit code 3.
