#!/bin/sh
# M1: builds, prints a version, and bad input gives a one-line error with
# exit 1 — never a panic. No UI involved.
cd "$(dirname "$0")/.." || exit 1

go build -o qwenban . || { echo "m1: build failed"; exit 1; }

./qwenban --version > /tmp/opencode/m1.ver 2>&1 || { echo "m1: --version failed"; exit 1; }
grep -q qwenban /tmp/opencode/m1.ver || { echo "m1: --version output: $(cat /tmp/opencode/m1.ver)"; exit 1; }

for args in "--level 0" "--level 101" "--level -3" "--level x" "--bogus" "junk"; do
	err=$(./qwenban $args 2>&1)
	rc=$?
	if [ $rc -ne 1 ]; then
		echo "m1: qwenban $args exited $rc, want 1"
		exit 1
	fi
	case $err in
	*panic*)
		echo "m1: qwenban $args panicked"
		exit 1
		;;
	esac
	if [ -z "$err" ]; then
		echo "m1: qwenban $args printed no error"
		exit 1
	fi
	lines=$(printf '%s\n' "$err" | wc -l)
	if [ "$lines" -gt 1 ]; then
		echo "m1: qwenban $args printed $lines lines, want 1"
		exit 1
	fi
done

echo "m1: OK"