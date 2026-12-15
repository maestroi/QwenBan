#!/bin/sh
# M1 — Builds, flags, errors: go build -o <tmp>/qb . at the repo root (never at the
# root); --version prints a version line; --level 0, --level 101 and --bogus each
# print one error line and exit 1, no panic. Fails until the milestone is met.
set -eu
cd "$(dirname "$0")/.."
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT

go build -o "$TMP/qb" . || { echo "M1 FAIL: go build"; exit 1; }

out="$("$TMP/qb" --version 2>&1)" && rc=0 || rc=$?
[ "$rc" -eq 0 ] || { echo "M1 FAIL: --version exit $rc, want 0"; exit 1; }
printf '%s\n' "$out" | grep -Eq '[0-9]+\.[0-9]+' || { echo "M1 FAIL: --version has no version line: $out"; exit 1; }

for args in "--level 0" "--level 101" "--bogus"; do
	set -- $args
	out="$("$TMP/qb" "$@" 2>&1)" && rc=0 || rc=$?
	[ "$rc" -eq 1 ] || { echo "M1 FAIL: $args exit $rc, want 1"; exit 1; }
	lines=$(printf '%s\n' "$out" | grep -c '[^ ]' || true)
	[ "$lines" -eq 1 ] || { echo "M1 FAIL: $args printed $lines non-empty lines, want 1: $out"; exit 1; }
	case "$out" in *panic*|*goroutine*) echo "M1 FAIL: $args panicked: $out"; exit 1 ;; esac
done
echo "M1 OK"
