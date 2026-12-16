#!/bin/sh
# M1: build, version, bad input.
# `go build -o qwenban .` succeeds; --version prints a version, exit 0;
# --level 0, --level 101 and an unknown flag each print ONE line of
# error, exit code 1, no panic. Judged by running the binary.
set -eu
cd "$(dirname "$0")/.."

BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .
echo "m1: go build ok"

ver=$("$BIN" --version)
case $ver in
*[0-9]*) ;;
*) echo "m1: --version printed no version: $ver"; exit 1 ;;
esac
echo "m1: --version -> $ver (exit 0)"

fail() { echo "m1: FAIL: $1"; exit 1; }
for arg in "--level 0" "--level 101" "--bogus" "--level abc"; do
	out=$($BIN $arg 2>&1) && code=0 || code=$?
	[ "$code" -eq 1 ] || fail "qwenban $arg exit $code, want 1"
	case $out in
	*panic*) fail "qwenban $arg panicked" ;;
	esac
	lines=$(printf '%s\n' "$out" | grep -c . || true)
	[ "$lines" -eq 1 ] || fail "qwenban $arg: $lines lines, want 1: $out"
	echo "m1: qwenban $arg -> exit 1, one line: $out"
done
echo "m1: OK"