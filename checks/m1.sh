#!/bin/sh
# m1 — ACCEPTANCE.md M1: build, version, clean errors.
# `--version` prints a version; `--level 101` and an unknown flag each print
# one line of error and exit 1, never a panic. Judged from the built binary.
set -eu
cd "$(dirname "$0")/.."
BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .

v=$("$BIN" --version)
printf '%s\n' "$v" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+' || {
  echo "m1: no version line from --version: $v" >&2; exit 1; }

one_line_error() {
  rc=0
  out=$("$BIN" "$@" 2>&1) || rc=$?
  [ "$rc" -eq 1 ] || { echo "m1: $* exit $rc, want 1" >&2; exit 1; }
  [ "$(printf '%s\n' "$out" | wc -l)" -eq 1 ] || {
    echo "m1: $* not one line: $out" >&2; exit 1; }
  case "$out" in *panic*) echo "m1: $* panicked" >&2; exit 1;; esac
}
one_line_error --level 101
one_line_error --bogus
echo "m1: OK"
