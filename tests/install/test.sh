#!/usr/bin/env bash
# Behaviour tests for scripts/install.sh. Offline: the installer is pointed at a
# directory with a fake release (--from-dir), nothing is downloaded and nothing
# outside a throwaway directory is touched.
#
#   bash tests/install/test.sh            run everything
#   bash tests/install/test.sh uninstall  run only cases whose name contains "uninstall"
set -u
HERE=$(cd "$(dirname "$0")" && pwd)
INSTALLER=${INSTALLER:-$HERE/../../scripts/install.sh}
NAME=sokrat
VERSION=${TEST_VERSION:-0.1.0}
FILTER=${1:-}

W=$(mktemp -d "${TMPDIR:-/tmp}/sokrat-install-test.XXXXXX")
trap 'rm -rf "$W"' EXIT

PASS=0
FAIL=0
CASE=

# The installer derives the archive name from the platform, so the fixture does too.
case $(uname -s) in
  Linux) OS=linux ;;
  Darwin) OS=darwin ;;
  *) echo "unsupported test platform" >&2; exit 3 ;;
esac
case $(uname -m) in
  x86_64 | amd64) ARCH=amd64 ;;
  aarch64 | arm64) ARCH=arm64 ;;
  *) echo "unsupported test architecture" >&2; exit 3 ;;
esac
ARCHIVE=${NAME}_${VERSION}_${OS}_${ARCH}.tar.gz

sha256() {
  if command -v sha256sum >/dev/null 2>&1; then sha256sum "$1" | cut -d' ' -f1; else shasum -a 256 "$1" | cut -d' ' -f1; fi
}

# make_release <dir> <reported version>: a fake archive holding a stub binary, plus checksums.txt.
make_release() {
  local dir=$1 rep=$2 stage
  stage=$(mktemp -d "$W/stage.XXXXXX")
  mkdir -p "$dir"
  # shellcheck disable=SC2016 # The stub script must keep $1 literal.
  printf '#!/bin/sh\ncase "$1" in version) echo "%s %s (stub)" ;; *) echo "stub: $*" ;; esac\n' "$NAME" "$rep" >"$stage/$NAME"
  chmod 755 "$stage/$NAME"
  echo "stub license" >"$stage/LICENSE"
  COPYFILE_DISABLE=1 tar -C "$stage" -czf "$dir/$ARCHIVE" "$NAME" LICENSE
  printf '%s  %s\n' "$(sha256 "$dir/$ARCHIVE")" "$ARCHIVE" >"$dir/checksums.txt"
}

# fresh <name>: a clean HOME and install directory for one case.
fresh() {
  CASE=$1
  ENV_DIR=$W/case-$1
  rm -rf "$ENV_DIR"
  mkdir -p "$ENV_DIR/home"
  BIN=$ENV_DIR/bin
  export HOME=$ENV_DIR/home XDG_DATA_HOME=$ENV_DIR/data
  RECEIPT=$XDG_DATA_HOME/$NAME/install-receipt
}

run() { # run the installer, capture output and exit code in OUT and CODE
  OUT=$(NO_COLOR=1 sh "$INSTALLER" "$@" 2>&1)
  CODE=$?
}

ok() {
  PASS=$((PASS + 1))
  printf '  pass  %s\n' "$CASE"
}

bad() {
  FAIL=$((FAIL + 1))
  printf '  FAIL  %s: %s\n' "$CASE" "$1"
  printf '%s\n' "$OUT" | sed 's/^/        | /'
}

expect_code() { [ "$CODE" = "$1" ] || { bad "exit code $CODE, expected $1"; return 1; }; }
expect_out() { case $OUT in *"$1"*) ;; *) bad "output lacks: $1"; return 1 ;; esac; }
expect_file() { [ -e "$1" ] || { bad "missing: $1"; return 1; }; }
expect_none() { [ ! -e "$1" ] || { bad "unexpected: $1"; return 1; }; }

selected() { [ -z "$FILTER" ] || case $1 in *"$FILTER"*) return 0 ;; *) return 1 ;; esac; }

GOOD=$W/release-good
BADSUM=$W/release-badsum
WRONGVER=$W/release-wrongver
make_release "$GOOD" "$VERSION"
make_release "$BADSUM" "$VERSION"
printf 'tampered' >>"$BADSUM/$ARCHIVE"
make_release "$WRONGVER" "9.9.9"
# 10.1.00 contains 0.1.0 as a substring but is a different version.
SUBSTRVER=$W/release-substrver
make_release "$SUBSTRVER" "10.1.00"

COMMON=(--release "$VERSION" --skip-attestation)

t_install() {
  fresh install
  run "${COMMON[@]}" --from-dir "$GOOD" --install-dir "$BIN"
  expect_code 0 && expect_file "$BIN/$NAME" && expect_file "$RECEIPT" && expect_out "sha256 checksum" || return
  [ "$("$BIN/$NAME" version)" = "$NAME $VERSION (stub)" ] || { bad "installed binary does not run"; return; }
  ok
}

t_idempotent() {
  fresh idempotent
  run "${COMMON[@]}" --from-dir "$GOOD" --install-dir "$BIN"
  run "${COMMON[@]}" --from-dir "$GOOD" --install-dir "$BIN"
  expect_code 0 && expect_out "already installed" && ok
}

t_dry_run() {
  fresh dry-run
  run "${COMMON[@]}" --from-dir "$GOOD" --install-dir "$BIN" --dry-run
  expect_code 0 && expect_out "nothing was changed" && expect_none "$BIN" && expect_none "$RECEIPT" && ok
}

t_verify_only() {
  fresh verify-only
  run "${COMMON[@]}" --from-dir "$GOOD" --install-dir "$BIN" --verify-only
  expect_code 0 && expect_out "nothing was installed" && expect_none "$BIN/$NAME" && ok
}

t_checksum_mismatch() {
  fresh checksum-mismatch
  run "${COMMON[@]}" --from-dir "$BADSUM" --install-dir "$BIN"
  expect_code 6 && expect_out "SHA-256 mismatch" && expect_none "$BIN/$NAME" && expect_none "$RECEIPT" && ok
}

t_wrong_version() {
  fresh wrong-version
  run "${COMMON[@]}" --from-dir "$WRONGVER" --install-dir "$BIN"
  expect_code 6 && expect_none "$BIN/$NAME" && ok
}

t_version_must_match_exactly() {
  fresh version-exact
  run "${COMMON[@]}" --from-dir "$SUBSTRVER" --install-dir "$BIN"
  expect_code 6 && expect_out "expected version" && expect_none "$BIN/$NAME" && ok
}

t_creates_world_readable_dir() {
  fresh dir-mode
  run "${COMMON[@]}" --from-dir "$GOOD" --install-dir "$BIN/nested/bin"
  expect_code 0 || return
  # find -perm 755 matches the exact mode on GNU and BSD find, unlike parsing ls output.
  [ -n "$(find "$BIN/nested/bin" -maxdepth 0 -perm 755)" ] || { bad "created directory is not mode 0755"; return; }
  ok
}

t_force_refuses_a_directory() {
  fresh force-dir
  mkdir -p "$BIN/$NAME"
  run "${COMMON[@]}" --from-dir "$GOOD" --install-dir "$BIN" --force
  expect_code 9 && expect_out "is a directory" && expect_file "$BIN/$NAME" || return
  [ -d "$BIN/$NAME" ] && [ ! -e "$BIN/$NAME/$NAME" ] || { bad "binary was moved into the directory"; return; }
  ok
}

t_latest_note() {
  fresh latest-note
  run --skip-attestation --from-dir "$GOOD" --install-dir "$BIN"
  expect_code 0 && expect_out "is not authenticated by itself" && expect_out "provenance check below" && ok
}

t_missing_file() {
  fresh missing-file
  mkdir -p "$ENV_DIR/empty"
  run "${COMMON[@]}" --from-dir "$ENV_DIR/empty" --install-dir "$BIN"
  expect_code 5 && ok
}

t_bad_usage() {
  fresh bad-usage
  run --nonsense
  expect_code 2 && expect_out "unknown option" || return
  run --release "not a version"
  expect_code 2 && ok
}

t_test_vars_refused() {
  fresh test-vars-refused
  OUT=$(SOKRAT_TEST_BASE_URL=http://127.0.0.1:1 NO_COLOR=1 sh "$INSTALLER" "${COMMON[@]}" --from-dir "$GOOD" --install-dir "$BIN" 2>&1)
  CODE=$?
  expect_code 2 && expect_none "$BIN/$NAME" && ok
}

t_foreign_file() {
  fresh foreign-file
  mkdir -p "$BIN"
  echo "not ours" >"$BIN/$NAME"
  run "${COMMON[@]}" --from-dir "$GOOD" --install-dir "$BIN"
  expect_code 9 || return
  [ "$(cat "$BIN/$NAME")" = "not ours" ] || { bad "foreign file was overwritten"; return; }
  run "${COMMON[@]}" --from-dir "$GOOD" --install-dir "$BIN" --force
  expect_code 0 && ok
}

t_uninstall() {
  fresh uninstall
  run "${COMMON[@]}" --from-dir "$GOOD" --install-dir "$BIN"
  run --install-dir "$BIN" --uninstall --yes
  expect_code 0 && expect_none "$BIN/$NAME" && expect_none "$RECEIPT" || return
  run --install-dir "$BIN" --uninstall --yes
  expect_code 0 && expect_out "nothing to uninstall" && ok
}

t_uninstall_modified() {
  fresh uninstall-modified
  run "${COMMON[@]}" --from-dir "$GOOD" --install-dir "$BIN"
  echo "# edited" >>"$BIN/$NAME"
  run --install-dir "$BIN" --uninstall --yes
  expect_code 9 && expect_file "$BIN/$NAME" || return
  run --install-dir "$BIN" --uninstall --yes --force
  expect_code 0 && expect_none "$BIN/$NAME" && ok
}

t_uninstall_needs_confirmation() {
  fresh uninstall-needs-confirmation
  run "${COMMON[@]}" --from-dir "$GOOD" --install-dir "$BIN"
  run --install-dir "$BIN" --uninstall </dev/null
  expect_code 2 && expect_file "$BIN/$NAME" && ok
}

for t in install idempotent dry_run verify_only checksum_mismatch wrong_version version_must_match_exactly creates_world_readable_dir force_refuses_a_directory latest_note missing_file bad_usage test_vars_refused foreign_file uninstall uninstall_modified uninstall_needs_confirmation; do
  selected "$t" || continue
  "t_$t"
done

printf '\n%d passed, %d failed\n' "$PASS" "$FAIL"
[ "$FAIL" = 0 ]
