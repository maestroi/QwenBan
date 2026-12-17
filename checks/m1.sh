#!/bin/sh
# M1: Builds, prints version — go build -o qwenban . at the repo root
# succeeds; ./qwenban --version prints a version; --level 101 and an
# unknown flag each give a one-line error, exit code 1, no panic.
set -eu
cd "$(dirname "$0")/.."

go build -o qwenban . || { echo "m1: FAIL: go build -o qwenban ."; exit 1; }
out=$(./qwenban --version) || { echo "m1: FAIL: --version exit $?"; exit 1; }
case $out in
qwenban\ *[0-9]*) ;;
*) echo "m1: FAIL: --version printed '$out'"; exit 1 ;;
esac
echo "m1: go build -o qwenban . ok; --version -> $out (exit 0)"

for arg in "--level 101" "--level 0" "--level abc" "--bogus"; do
	rc=0
	out=$(./qwenban $arg 2>&1) || rc=$?
	[ "$rc" = 1 ] || { echo "m1: FAIL: $arg exit $rc, want 1"; exit 1; }
	case $out in
	*panic*) echo "m1: FAIL: $arg panicked: $out"; exit 1 ;;
	esac
	lines=$(printf '%s\n' "$out" | wc -l)
	[ "$lines" = 1 ] || { echo "m1: FAIL: $arg printed $lines lines: $out"; exit 1; }
	echo "m1: $arg -> exit 1, one line: $out"
done
echo "m1: OK"