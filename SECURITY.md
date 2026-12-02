# Security policy

## Reporting a vulnerability

Please use the private vulnerability reporting of the repository (Security tab, "Report a vulnerability"). Do not open a public issue.

We aim to acknowledge a report within 3 working days and to give a first assessment within 10.

## What counts

- sokrat writing outside the files it was asked to change, for example through a crafted path or symlink.
- A crafted `.tex` or config file that makes sokrat run code, read other files or hang.
- A problem in our release process or install script.

sokrat reads and writes plain text files. It runs no TeX, starts no other program and makes no network requests.

## Verifying a release

Releases carry a `checksums.txt` and a build provenance attestation. The install script checks both. To verify by hand, download the archive and `checksums.txt` from the release page, then:

```sh
sha256sum --check --ignore-missing checksums.txt
gh attestation verify sokrat_<version>_<os>_<arch>.tar.gz --repo lukassto/latex-acronym-automatic-sorter-test
```
