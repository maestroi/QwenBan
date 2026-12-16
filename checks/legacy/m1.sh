#!/bin/sh
# M1 — builds, --version prints a version, bad input is one error line + exit 1, never a panic.
set -e
cd "$(dirname "$0")/../.."

go build -o qwenban .
trap 'rm -f qwenban' EXIT

rc=0
out=$(./qwenban --version 2>&1) || rc=$?
[ "$rc" -eq 0 ] || { echo "FAIL: --version exited $rc, want 0"; exit 1; }
[ -n "$out" ] || { echo "FAIL: --version printed nothing"; exit 1; }

bad() {
  rc=0
  out=$(./qwenban "$@" 2>&1) || rc=$?
  [ "$rc" -eq 1 ] || { echo "FAIL: qwenban $* exited $rc, want 1"; exit 1; }
  lines=$(printf '%s\n' "$out" | grep -c '[^ ]' || true)
  [ "$lines" -eq 1 ] || { echo "FAIL: qwenban $* printed $lines lines, want 1:"; printf '%s\n' "$out"; exit 1; }
  case "$out" in
    *panic*) echo "FAIL: panic in output of qwenban $*"; exit 1 ;;
  esac
}

bad --level 0
bad --level 101
bad --level -3
bad --level abc
bad --nope

echo "m1: OK"