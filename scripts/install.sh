#!/bin/sh
# Sokrat installer.
#
# What it does: downloads one release archive from GitHub Releases, checks its
# SHA-256 against checksums.txt, verifies its build provenance with
# `gh attestation verify`, and installs one file: <dir>/sokrat.
#
# What it never does: use sudo, edit shell rc files, edit your LaTeX files,
# ask questions while installing, or send telemetry.
#
# Read it first, then run it:
#   curl -fsSLO https://github.com/lukassto/latex-acronym-automatic-sorter-test/releases/latest/download/install.sh
#   sh install.sh --help
#
# Layout rule: nothing runs at top level. Every statement is inside a function
# and the last line calls main, so a truncated download defines functions at
# most and can never execute half an installation.

# ---------------------------------------------------------------- defaults

set_defaults() {
  NAME=sokrat
  REPO_DEFAULT='lukassto/latex-acronym-automatic-sorter-test'
  REPO=$REPO_DEFAULT
  RELEASES="https://github.com/$REPO/releases"

  REQ_VERSION=${SOKRAT_VERSION:-}
  REQ_DIR=${SOKRAT_INSTALL_DIR:-}
  SKIP_ATTEST=0
  [ "${SOKRAT_SKIP_ATTESTATION:-}" = 1 ] && SKIP_ATTEST=1
  ACTION=install # install | uninstall
  DRY_RUN=0
  VERIFY_ONLY=0
  ASSUME_YES=0
  FORCE=0
  QUIET=0
  FROM_DIR=

  TMP=
  TMPBIN=
  CREATED_BINDIR=0
  CREATED_DATADIR=0
  OUT_COLOR=0
  ERR_COLOR=0
  FETCHER=
  TEST_MODE=0
}

# ------------------------------------------------------------------ output

setup_output() {
  OUT_COLOR=0
  ERR_COLOR=0
  if [ -z "${NO_COLOR:-}" ] && [ "${TERM:-}" != dumb ] && [ -n "${TERM:-}" ]; then
    [ -t 1 ] && OUT_COLOR=1
    [ -t 2 ] && ERR_COLOR=1
  fi
}

# paint <fd 1|2> <ansi code> <text>
paint() {
  _p_on=$OUT_COLOR
  [ "$1" = 2 ] && _p_on=$ERR_COLOR
  if [ "$_p_on" = 1 ]; then
    printf '\033[%sm%s\033[0m' "$2" "$3"
  else
    printf '%s' "$3"
  fi
}

say() {
  [ "$QUIET" = 1 ] && return 0
  printf '%s\n' "$*"
}

# step <label> <value>: one finished step, "ok" or a check mark on a colour terminal
step() {
  [ "$QUIET" = 1 ] && return 0
  if [ "$OUT_COLOR" = 1 ]; then
    printf '  %s %-18s %s\n' "$(paint 1 32 '✓')" "$1" "$2"
  else
    printf '  ok %-18s %s\n' "$1" "$2"
  fi
}

warn() {
  printf '%s %s\n' "$(paint 2 33 'warning:')" "$*" >&2
}

# die <exit code> <message...>: the message goes to stderr, never hidden
die() {
  _d_code=$1
  shift
  printf '%s %s\n' "$(paint 2 31 'error:')" "$*" >&2
  exit "$_d_code"
}

banner() {
  # Only on a colour-capable terminal: never when piped, quiet, NO_COLOR or TERM=dumb.
  [ "$QUIET" = 1 ] && return 0
  [ "$OUT_COLOR" = 1 ] || return 0
  case ${COLORTERM:-} in
    truecolor | 24bit) _b_col='38;2;15;118;110' ;;
    *) _b_col='38;5;30' ;;
  esac
  printf '\033[%sm' "$_b_col"
  cat <<'BANNER'
███████╗ ██████╗ ██╗  ██╗██████╗  █████╗ ████████╗
██╔════╝██╔═══██╗██║ ██╔╝██╔══██╗██╔══██╗╚══██╔══╝
███████╗██║   ██║█████╔╝ ██████╔╝███████║   ██║
╚════██║██║   ██║██╔═██╗ ██╔══██╗██╔══██║   ██║
███████║╚██████╔╝██║  ██╗██║  ██║██║  ██║   ██║
╚══════╝ ╚═════╝ ╚═╝  ╚═╝╚═╝  ╚═╝╚═╝  ╚═╝   ╚═╝

        Sort, add and check LaTeX acronyms
BANNER
  printf '\033[0m\n'
}

usage() {
  cat <<'USAGE'
Sokrat installer

Usage: sh install.sh [options]

Options:
  --release VERSION      install this version instead of the latest (env SOKRAT_VERSION)
  --install-dir DIR      install into DIR (env SOKRAT_INSTALL_DIR, default ~/.local/bin)
  --skip-attestation     do not verify build provenance. Prints a warning; the
                         checksum is still enforced (env SOKRAT_SKIP_ATTESTATION=1)
  --from-dir DIR         offline: take the archive and checksums.txt from DIR
  --dry-run              show what would happen, change nothing
  --verify-only          download and verify, do not install
  --force                reinstall, or replace a file this script did not install
  --uninstall            remove the binary and the receipt this script created
  -y, --yes              answer yes to the uninstall confirmation
  -q, --quiet            print errors and the final result only
  -h, --help             show this text

Environment: NO_COLOR disables colour. The installer asks nothing while installing.
https_proxy and SSL_CERT_FILE / CURL_CA_BUNDLE are honoured through curl.

Exit codes:
  0 ok            1 internal error     2 bad usage or input   3 unsupported platform
  4 missing tool  5 download failed    6 integrity failed     7 provenance failed
  8 filesystem    9 refused to touch something this script did not create
USAGE
}

# ------------------------------------------------------------------ helpers

need() {
  command -v "$1" >/dev/null 2>&1
}

cleanup() {
  [ -n "$TMPBIN" ] && rm -f "$TMPBIN"
  [ -n "$TMP" ] && rm -rf "$TMP"
  return 0
}

on_signal() {
  printf '\n' >&2
  exit 130
}

parse_args() {
  while [ $# -gt 0 ]; do
    case $1 in
      --release)
        [ $# -ge 2 ] || die 2 "--release needs a value"
        REQ_VERSION=$2
        shift
        ;;
      --release=*) REQ_VERSION=${1#--release=} ;;
      --install-dir)
        [ $# -ge 2 ] || die 2 "--install-dir needs a value"
        REQ_DIR=$2
        shift
        ;;
      --install-dir=*) REQ_DIR=${1#--install-dir=} ;;
      --from-dir)
        [ $# -ge 2 ] || die 2 "--from-dir needs a value"
        FROM_DIR=$2
        shift
        ;;
      --from-dir=*) FROM_DIR=${1#--from-dir=} ;;
      --skip-attestation) SKIP_ATTEST=1 ;;
      --dry-run) DRY_RUN=1 ;;
      --verify-only) VERIFY_ONLY=1 ;;
      --force) FORCE=1 ;;
      --uninstall) ACTION=uninstall ;;
      -y | --yes) ASSUME_YES=1 ;;
      -q | --quiet) QUIET=1 ;;
      -h | --help)
        usage
        exit 0
        ;;
      *) die 2 "unknown option: $(printf '%s' "$1" | tr -cd '[:alnum:]_.=/:-' | cut -c1-60) (see --help)" ;;
    esac
    shift
  done
}

# Test hook. The base URL and platform overrides exist only for the installer's
# own test suite. They are refused unless SOKRAT_TEST_MODE=1 is set, the base
# must point at a loopback or docker-host name, and a loud warning is printed.
setup_test_mode() {
  if [ "${SOKRAT_TEST_MODE:-}" = 1 ]; then
    TEST_MODE=1
  elif [ -n "${SOKRAT_TEST_BASE_URL:-}${SOKRAT_TEST_UNAME_S:-}${SOKRAT_TEST_UNAME_M:-}" ]; then
    die 2 "SOKRAT_TEST_* variables are only for the installer test suite and need SOKRAT_TEST_MODE=1"
  fi
  [ "$TEST_MODE" = 1 ] || return 0
  if [ -n "${SOKRAT_TEST_BASE_URL:-}" ]; then
    case $SOKRAT_TEST_BASE_URL in
      http://127.0.0.1:* | http://localhost:* | http://host.docker.internal:* | http://\[::1\]:*) ;;
      *) die 2 "test mode accepts only a loopback or host.docker.internal base URL" ;;
    esac
    case $SOKRAT_TEST_BASE_URL in
      *[!A-Za-z0-9._:/-]*) die 2 "test base URL contains unexpected characters" ;;
    esac
    RELEASES=$SOKRAT_TEST_BASE_URL
  fi
  warn "TEST MODE: releases come from ${RELEASES}, not from GitHub. Never use this outside the test suite."
}

# ---------------------------------------------------------- input validation

valid_version() {
  # 1.2.3 or 1.2.3-rc.1, no leading v, nothing else.
  case $1 in
    '' | *[!0-9A-Za-z.-]*) return 1 ;;
  esac
  printf '%s\n' "$1" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z]+(\.[0-9A-Za-z]+)*)?$'
}

normalize_inputs() {
  if [ -n "$REQ_VERSION" ]; then
    REQ_VERSION=${REQ_VERSION#v}
    valid_version "$REQ_VERSION" || die 2 "invalid version: expected 1.2.3 or v1.2.3 (letters, digits, dots, hyphens only)"
  fi

  # A path may contain spaces or shell characters. It is only ever used quoted.
  # Control characters (newline, escapes) are refused: they corrupt the receipt and the output.
  if [ -z "$REQ_DIR" ]; then
    [ -n "${HOME:-}" ] || die 2 "HOME is not set; pass --install-dir"
    BINDIR=$HOME/.local/bin
  else
    # shellcheck disable=SC2088
    case $REQ_DIR in
      '~') REQ_DIR=${HOME:-} ;;
      '~/'*) REQ_DIR=${HOME:-}/${REQ_DIR#'~/'} ;;
    esac
    BINDIR=$REQ_DIR
  fi
  case $BINDIR in
    /*) ;;
    *) die 2 "install directory must be an absolute path" ;;
  esac
  # Count the bytes, a command substitution would swallow a trailing newline.
  # ([:print:] is broken in busybox tr, [:cntrl:] works everywhere.)
  if [ "$(printf '%s' "$BINDIR" | tr -cd '[:cntrl:]' | wc -c | tr -d ' ')" != 0 ]; then
    die 2 "install directory contains control characters"
  fi
  BINDIR=${BINDIR%/}
  [ -n "$BINDIR" ] || die 2 "refusing to install into /"
  TARGET=$BINDIR/$NAME

  if [ -n "$FROM_DIR" ]; then
    [ -d "$FROM_DIR" ] || die 2 "--from-dir: not a directory: $FROM_DIR"
  fi

  DATA_HOME=${XDG_DATA_HOME:-${HOME:-}/.local/share}
  [ -n "${HOME:-}" ] || [ -n "${XDG_DATA_HOME:-}" ] || die 2 "HOME is not set"
  DATADIR=$DATA_HOME/$NAME
  RECEIPT=$DATADIR/install-receipt
}

# ----------------------------------------------------------------- platform

detect_platform() {
  _s=$(uname -s 2>/dev/null || echo unknown)
  _m=$(uname -m 2>/dev/null || echo unknown)
  if [ "$TEST_MODE" = 1 ]; then
    _s=${SOKRAT_TEST_UNAME_S:-$_s}
    _m=${SOKRAT_TEST_UNAME_M:-$_m}
  fi
  case $_s in
    Linux) OS=linux ;;
    Darwin) OS=darwin ;;
    MINGW* | MSYS* | CYGWIN*) die 3 "Windows shells are not supported by this script. Use WSL, or the zip from the release page." ;;
    *) die 3 "unsupported operating system: $(printf '%s' "$_s" | tr -cd '[:alnum:]_.-' | cut -c1-30)" ;;
  esac
  case $_m in
    x86_64 | amd64) ARCH=amd64 ;;
    aarch64 | arm64) ARCH=arm64 ;;
    *) die 3 "unsupported CPU architecture: $(printf '%s' "$_m" | tr -cd '[:alnum:]_.-' | cut -c1-30)" ;;
  esac
  # A shell running under Rosetta reports x86_64 on an Apple Silicon Mac. Install the native build.
  if [ "$OS" = darwin ] && [ "$ARCH" = amd64 ] && [ "$TEST_MODE" != 1 ]; then
    if [ "$(sysctl -n sysctl.proc_translated 2>/dev/null)" = 1 ]; then
      ARCH=arm64
    fi
  fi
  # The Linux binaries are static (CGO_ENABLED=0), so glibc and musl need no separate asset.
}

detect_tools() {
  if need curl; then
    FETCHER=curl
  elif need wget; then
    FETCHER=wget
  elif [ -z "$FROM_DIR" ]; then
    die 4 "need curl or wget to download. Install one, or use --from-dir with files you downloaded yourself."
  fi
  for _t in tar uname mktemp mkdir rm mv cp chmod grep awk sed tr cut head wc; do
    need "$_t" || die 4 "required tool not found: $_t"
  done
  if need sha256sum; then
    SHATOOL=sha256sum
  elif need shasum; then
    SHATOOL=shasum
  elif need openssl; then
    SHATOOL=openssl
  else
    die 4 "no SHA-256 tool found (sha256sum, shasum or openssl). The installer never skips the checksum."
  fi
}

sha256_of() {
  case $SHATOOL in
    sha256sum) sha256sum "$1" | cut -d' ' -f1 ;;
    shasum) shasum -a 256 "$1" | cut -d' ' -f1 ;;
    openssl) openssl dgst -sha256 -r "$1" | cut -d' ' -f1 ;;
  esac
}

# ------------------------------------------------------------------- network

# fetch <url> <dest>: HTTPS only in production, errors stay visible.
fetch() {
  if [ "$FETCHER" = curl ]; then
    if [ "$TEST_MODE" = 1 ]; then
      curl -fsSL --connect-timeout 15 --max-time 120 -o "$2" "$1"
    else
      curl -fsSL --proto '=https' --proto-redir '=https' --tlsv1.2 \
        --connect-timeout 15 --max-time 600 --retry 2 -o "$2" "$1"
    fi
  else
    # --https-only stops a redirect from leaving https. GNU wget has it, busybox wget does not.
    if [ "$TEST_MODE" != 1 ] && wget --help 2>&1 | grep -q -- '--https-only'; then
      wget -q --https-only -O "$2" "$1"
    else
      wget -q -O "$2" "$1"
    fi
  fi
}

# get <remote path under releases> <local name> <dest>
get() {
  if [ -n "$FROM_DIR" ]; then
    [ -f "$FROM_DIR/$2" ] || die 5 "--from-dir: missing file: $2"
    cp "$FROM_DIR/$2" "$3" || die 8 "cannot copy $2"
  else
    fetch "$RELEASES/$1" "$3" || die 5 "download failed: $RELEASES/$1"
  fi
}

# ---------------------------------------------------------- release resolving

resolve_version() {
  if [ -n "$REQ_VERSION" ]; then
    VERSION=$REQ_VERSION
    CHANNEL=pinned
  else
    # GitHub serves releases/latest/download/<asset> for the newest release, and the archive
    # name carries the version, so checksums.txt alone tells us what "latest" is.
    get "latest/download/checksums.txt" checksums.txt "$TMP/checksums.latest"
    VERSION=$(sed -n "s/^[0-9a-fA-F]\\{64\\}  ${NAME}_\\(.*\\)_${OS}_${ARCH}\\.tar\\.gz\$/\\1/p" "$TMP/checksums.latest" | head -n 1)
    [ -n "$VERSION" ] || die 6 "latest checksums.txt has no entry for ${OS}/${ARCH}"
    valid_version "$VERSION" || die 6 "latest checksums.txt names an invalid version"
    CHANNEL=latest
    say "  note: \"latest\" is read from checksums.txt, which is not authenticated by itself."
    say "        The provenance check below is what proves this project built the file."
  fi
  ARCHIVE=${NAME}_${VERSION}_${OS}_${ARCH}.tar.gz
}

# ---------------------------------------------------------------- receipt

# The receipt is data, never sourced. read_receipt <key>
receipt_get() {
  [ -f "$RECEIPT" ] || return 1
  sed -n "s/^$1=//p" "$RECEIPT" | head -n 1
}

write_receipt() {
  if [ ! -d "$DATADIR" ]; then
    mkdir -p "$DATADIR" || die 8 "cannot create $DATADIR"
    CREATED_DATADIR=1
  else
    CREATED_DATADIR=$(receipt_get created_datadir || echo 0)
    [ -n "$CREATED_DATADIR" ] || CREATED_DATADIR=0
  fi
  if [ -f "$RECEIPT" ] && [ "$CREATED_BINDIR" = 0 ]; then
    CREATED_BINDIR=$(receipt_get created_bindir || echo 0)
    [ -n "$CREATED_BINDIR" ] || CREATED_BINDIR=0
  fi
  _r=$(mktemp "$DATADIR/.receipt.XXXXXX") || die 8 "cannot write into $DATADIR"
  {
    printf 'binary=%s\n' "$TARGET"
    printf 'version=%s\n' "$VERSION"
    printf 'sha256=%s\n' "$NEW_SHA"
    printf 'created_bindir=%s\n' "$CREATED_BINDIR"
    printf 'created_datadir=%s\n' "$CREATED_DATADIR"
  } >"$_r"
  mv -f "$_r" "$RECEIPT" || die 8 "cannot write $RECEIPT"
}

# ----------------------------------------------------------- state inspection

# Sets STATE to: absent | current | modified | other-version | foreign
inspect_target() {
  STATE=absent
  if [ -L "$TARGET" ] || [ -e "$TARGET" ]; then
    _rb=$(receipt_get binary || true)
    if [ "$_rb" = "$TARGET" ] && [ -f "$TARGET" ] && [ ! -L "$TARGET" ]; then
      OLD_VERSION=$(receipt_get version || true)
      _rs=$(receipt_get sha256 || true)
      _ns=$(sha256_of "$TARGET")
      if [ "$_ns" != "$_rs" ]; then
        STATE=modified
      elif [ "$OLD_VERSION" = "$VERSION" ]; then
        STATE=current
      else
        STATE=other-version
      fi
    else
      STATE=foreign
    fi
  fi
}

# ---------------------------------------------------------------- verification

attestation_check() {
  if [ "$SKIP_ATTEST" = 1 ]; then
    warn "build provenance was NOT verified (--skip-attestation). The checksum proves the file matches checksums.txt from the same server, not that this project built it."
    ATTEST_RESULT="SKIPPED by request"
    return 0
  fi
  if ! need gh; then
    {
      printf '%s build provenance cannot be verified: the GitHub CLI (gh) is not installed.\n' "$(paint 2 31 'error:')"
      printf '  The installer does not continue without this check. Pick one:\n'
      printf '    1. install gh (https://cli.github.com) and run this script again\n'
      printf '    2. verify elsewhere, then run with --skip-attestation (prints a warning, still checks the SHA-256)\n'
      printf '    3. build from source: go install github.com/lukassto/latex-acronym-automatic-sorter-test/cmd/sokrat@v%s\n' "$VERSION"
    } >&2
    exit 7
  fi
  set -- attestation verify "$ARCHIVE_PATH" --repo "$REPO" --source-ref "refs/tags/v$VERSION" --deny-self-hosted-runners
  if [ -n "$FROM_DIR" ] && [ -f "$FROM_DIR/attestation.jsonl" ]; then
    set -- "$@" --bundle "$FROM_DIR/attestation.jsonl"
    [ -f "$FROM_DIR/trusted_root.jsonl" ] && set -- "$@" --custom-trusted-root "$FROM_DIR/trusted_root.jsonl"
  fi
  if ! gh "$@" >"$TMP/gh.out" 2>&1; then
    cat "$TMP/gh.out" >&2
    printf '%s gh attestation verify failed. Nothing was installed.\n' "$(paint 2 31 'error:')" >&2
    printf '  If gh says you are not logged in, run: gh auth login, or set GH_TOKEN, then retry.\n' >&2
    exit 7
  fi
  ATTEST_RESULT="verified with gh attestation verify"
}

verify_archive() {
  # Exactly one checksum entry, 64 hex characters, matching the downloaded bytes.
  _entries=$(awk -v f="$ARCHIVE" '$2 == f { n++ } END { print n + 0 }' "$TMP/checksums.txt")
  [ "$_entries" = 1 ] || die 6 "checksums.txt has $_entries entries for $ARCHIVE (expected exactly 1). Nothing was installed."
  EXPECTED=$(awk -v f="$ARCHIVE" '$2 == f { print $1 }' "$TMP/checksums.txt")
  printf '%s\n' "$EXPECTED" | grep -Eq '^[0-9a-fA-F]{64}$' || die 6 "checksums.txt entry for $ARCHIVE is malformed"
  EXPECTED=$(printf '%s' "$EXPECTED" | tr 'A-F' 'a-f')
  NEW_ARCHIVE_SHA=$(sha256_of "$ARCHIVE_PATH")
  if [ "$NEW_ARCHIVE_SHA" != "$EXPECTED" ]; then
    die 6 "SHA-256 mismatch for $ARCHIVE (expected $EXPECTED, got $NEW_ARCHIVE_SHA). Nothing was installed."
  fi
  step "sha256 checksum" "matches checksums.txt"
  attestation_check
  case $ATTEST_RESULT in
    SKIPPED*) step "build provenance" "SKIPPED (see warning above)" ;;
    *) step "build provenance" "$ATTEST_RESULT" ;;
  esac
}

extract_binary() {
  _bad=$(tar -tzf "$ARCHIVE_PATH" 2>/dev/null | grep -E '(^/|(^|/)\.\.(/|$))' || true)
  [ -z "$_bad" ] || die 6 "archive contains unsafe paths. Nothing was installed."
  mkdir "$TMP/x" || die 8 "cannot create a temporary directory"
  tar -xzf "$ARCHIVE_PATH" -C "$TMP/x" "$NAME" 2>/dev/null || die 6 "archive does not contain a $NAME file"
  [ -f "$TMP/x/$NAME" ] && [ ! -L "$TMP/x/$NAME" ] || die 6 "archive entry $NAME is not a regular file"
  chmod 755 "$TMP/x/$NAME" || die 8 "cannot chmod the extracted binary"
  # Smoke test of the verified file before it replaces anything.
  _v=$("$TMP/x/$NAME" version </dev/null 2>&1) || die 6 "the downloaded binary does not run on this machine: $(printf '%s' "$_v" | head -n 1 | cut -c1-120)"
  # "sokrat 1.2.3 (commit, date)": the second word must be exactly the version, a substring is not enough.
  _first=$(printf '%s\n' "$_v" | head -n 1)
  _reported=$(printf '%s' "$_first" | awk '{ print $2 }')
  [ "$_reported" = "$VERSION" ] || die 6 "the binary reports '$(printf '%s' "$_first" | cut -c1-60)', expected version $VERSION"
}

# -------------------------------------------------------------------- install

install_binary() {
  if [ ! -d "$BINDIR" ]; then
    # The umask is 077 for temporary files; a directory that other tools must reach is created with 022.
    (umask 022 && mkdir -p "$BINDIR") 2>/dev/null || die 8 "cannot create $BINDIR (no permission?). Pick another directory with --install-dir. The installer never uses sudo."
    CREATED_BINDIR=1
  fi
  [ -w "$BINDIR" ] || die 8 "$BINDIR is not writable. Pick another directory with --install-dir. The installer never uses sudo."
  TMPBIN=$(mktemp "$BINDIR/.$NAME.XXXXXX") || die 8 "cannot write into $BINDIR (read-only or no permission?). Pick another directory with --install-dir. The installer never uses sudo."
  cp "$TMP/x/$NAME" "$TMPBIN" || die 8 "cannot copy into $BINDIR"
  chmod 755 "$TMPBIN" || die 8 "cannot chmod in $BINDIR"
  mv -f "$TMPBIN" "$TARGET" || die 8 "cannot move the binary into place"
  TMPBIN=
  NEW_SHA=$(sha256_of "$TARGET")
  write_receipt
}

# Fail before any download when the target cannot possibly be written.
preflight_dir() {
  _pd=$BINDIR
  while [ ! -d "$_pd" ]; do
    _pd=$(dirname "$_pd")
  done
  [ -w "$_pd" ] || die 8 "$_pd is not writable, so $BINDIR cannot be created or used. Pick another directory with --install-dir. The installer never uses sudo."
}

path_hint() {
  case ":${PATH:-}:" in
    *":$BINDIR:"*) ;;
    *)
      say ""
      say "  $BINDIR is not on your PATH. The installer does not edit your shell files."
      say "  Add it yourself if you want to type 'sokrat' without the full path:"
      case ${SHELL:-} in
        */fish) say "    fish_add_path $BINDIR" ;;
        *) say "    export PATH=\"$BINDIR:\$PATH\"   # put this in your shell profile" ;;
      esac
      ;;
  esac
  _found=$(command -v "$NAME" 2>/dev/null || true)
  if [ -n "$_found" ] && [ "$_found" != "$TARGET" ]; then
    warn "another '$NAME' comes first on PATH: $_found"
  fi
}

next_steps() {
  say ""
  say "  Set up a LaTeX project:"
  say "    $TARGET init     create .sokrat.toml and ask for the path to your acronym list"
  say "    $TARGET sort     sort the acronym list in place"
  say "    $TARGET check    report unused and undefined acronyms"
}

do_install() {
  detect_tools
  detect_platform
  TMP=$(mktemp -d "${TMPDIR:-/tmp}/sokrat-install.XXXXXX") || die 8 "cannot create a temporary directory"
  banner
  say "sokrat installer"
  step "platform" "$OS/$ARCH"
  resolve_version
  step "release" "v$VERSION ($CHANNEL)"
  inspect_target
  if [ -d "$TARGET" ]; then
    die 9 "$TARGET is a directory. Remove it, or pick another directory with --install-dir. --force does not replace directories."
  fi
  case $STATE in
    current)
      if [ "$FORCE" != 1 ] && [ "$VERIFY_ONLY" != 1 ]; then
        step "already installed" "$TARGET (v$VERSION, unchanged since install)"
        path_hint
        return 0
      fi
      ;;
    foreign)
      if [ "$FORCE" != 1 ] && [ "$VERIFY_ONLY" != 1 ]; then
        die 9 "$TARGET exists and was not installed by this script (package manager or go install?). Use --force to replace it, or --install-dir for another place."
      fi
      ;;
    modified)
      [ "$VERIFY_ONLY" = 1 ] || warn "$TARGET differs from what the installer put there. It will be replaced."
      ;;
    other-version)
      say "  upgrading v$OLD_VERSION to v$VERSION"
      ;;
  esac

  preflight_dir
  if [ "$DRY_RUN" = 1 ]; then
    step "dry run" "would download ${ARCHIVE} and checksums.txt from ${FROM_DIR:-$RELEASES/download/v$VERSION/}"
    [ "$VERIFY_ONLY" = 1 ] || step "dry run" "would install $TARGET (state: $STATE) and write $RECEIPT"
    say "  nothing was changed."
    return 0
  fi

  get "download/v$VERSION/checksums.txt" checksums.txt "$TMP/checksums.txt"
  ARCHIVE_PATH=$TMP/$ARCHIVE
  get "download/v$VERSION/$ARCHIVE" "$ARCHIVE" "$ARCHIVE_PATH"
  step "downloaded" "$ARCHIVE"
  verify_archive
  extract_binary
  if [ "$VERIFY_ONLY" = 1 ]; then
    step "verify only" "release is intact, nothing was installed"
    return 0
  fi
  install_binary
  step "installed" "$TARGET"
  path_hint
  next_steps
}

# ------------------------------------------------------------------ uninstall

do_uninstall() {
  [ -f "$RECEIPT" ] || {
    if [ -e "$TARGET" ] || [ -L "$TARGET" ]; then
      die 9 "$TARGET exists but there is no install receipt, so this script did not create it. Remove it yourself (or with the package manager that installed it)."
    fi
    say "nothing to uninstall: no receipt at $RECEIPT"
    return 0
  }
  _rb=$(receipt_get binary || true)
  [ -n "$_rb" ] || die 9 "receipt is unreadable: $RECEIPT"
  case $_rb in
    /*) ;;
    *) die 9 "receipt names a relative path; refusing" ;;
  esac
  _bindir=$(dirname "$_rb")
  # The binary the receipt names, nothing else.
  if [ -e "$_rb" ] || [ -L "$_rb" ]; then
    if [ -L "$_rb" ] || [ ! -f "$_rb" ]; then
      die 9 "$_rb is not a regular file any more; refusing to remove it"
    fi
    _rs=$(receipt_get sha256 || true)
    if [ "$(sha256_of "$_rb")" != "$_rs" ] && [ "$FORCE" != 1 ]; then
      die 9 "$_rb differs from what the installer put there (modified or replaced). Use --force to remove it anyway."
    fi
  fi
  if [ "$DRY_RUN" = 1 ]; then
    say "would remove $_rb and $RECEIPT. Nothing was changed."
    return 0
  fi
  if [ "$ASSUME_YES" != 1 ]; then
    if [ -t 0 ] && [ -t 1 ]; then
      printf 'Remove %s and its receipt? [y/N] ' "$_rb"
      read -r _ans
      case $_ans in y | Y | yes | YES) ;; *) die 2 "aborted" ;; esac
    else
      die 2 "uninstall needs confirmation: run it in a terminal or pass --yes"
    fi
  fi
  rm -f "$_rb" || die 8 "cannot remove $_rb"
  step "removed" "$_rb"
  if [ "$(receipt_get created_bindir || echo 0)" = 1 ]; then
    rmdir "$_bindir" 2>/dev/null && step "removed" "$_bindir (created by the installer, now empty)"
  fi
  _cd=$(receipt_get created_datadir || echo 0)
  rm -f "$RECEIPT" || die 8 "cannot remove $RECEIPT"
  step "removed" "$RECEIPT"
  if [ "$_cd" = 1 ]; then
    rmdir "$DATADIR" 2>/dev/null && step "removed" "$DATADIR (created by the installer, now empty)"
  fi
  say "  Your project files and any .sokrat.toml were not touched by this script."
}

# ----------------------------------------------------------------------- main

main() {
  set -u
  umask 077
  set_defaults
  parse_args "$@"
  setup_output
  setup_test_mode
  trap cleanup EXIT
  trap on_signal INT TERM HUP
  normalize_inputs
  case $ACTION in
    uninstall)
      detect_tools_for_uninstall
      do_uninstall
      ;;
    *) do_install ;;
  esac
}

detect_tools_for_uninstall() {
  for _t in sed grep rm dirname; do
    need "$_t" || die 4 "required tool not found: $_t"
  done
  if need sha256sum; then
    SHATOOL=sha256sum
  elif need shasum; then
    SHATOOL=shasum
  elif need openssl; then
    SHATOOL=openssl
  else
    die 4 "no SHA-256 tool found"
  fi
}

# The call is a brace group on purpose: any proper prefix of this line is a syntax
# error ("main" alone would run), so a cut inside it cannot start an install.
{ main "$@"; }
