#!/bin/sh
# M2: version and errors — ./qwenban --version prints a version, exit 0;
# --level 0, --level 101, a bad level number and an unknown flag each
# print one line of error, exit code 1, never a panic.
set -eu
cd "$(dirname "$0")/.."

BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .

out=$("$BIN" --version) || { echo "m2: FAIL: --version exit $?"; exit 1; }
case $out in
qwenban\ *[0-9]*) ;;
*) echo "m2: FAIL: --version printed '$out'"; exit 1 ;;
esac
echo "m2: --version -> $out (exit 0)"

for arg in "--level 0" "--level 101" "--level abc" "--bogus"; do
	if out=$("$BIN" $arg 2>&1); then
		echo "m2: FAIL: $arg was accepted"
		exit 1
	fi
	rc=$?
	[ "$rc" = 1 ] || { echo "m2: FAIL: $arg exit $rc, want 1"; exit 1; }
	case $out in
	*panic*) echo "m2: FAIL: $arg panicked: $out"; exit 1 ;;
	esac
	lines=$(printf '%s\n' "$out" | wc -l)
	[ "$lines" = 1 ] || { echo "m2: FAIL: $arg printed $lines lines: $out"; exit 1; }
	echo "m2: $arg -> exit 1, one line: $out"
done
echo "m2: OK"