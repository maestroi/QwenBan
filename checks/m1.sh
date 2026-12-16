#!/bin/sh
# M1: Build, version, bad input. go build succeeds; --version prints 0.1.0;
# --level 0, --level 101 and unknown flags each print a one-line error and
# exit 1, never a panic.
set -eu
cd "$(dirname "$0")/.."
export PATH="/usr/local/go/bin:$PATH"

go build -o qwenban .

out=$(./qwenban --version)
[ "$out" = "qwenban 0.1.0" ] || { echo "m1: --version printed: $out"; exit 1; }

for arg in "--level 0" "--level 101" "--level abc" "--level" "--bogus" "--moves x" "--headless"; do
	err=$(./qwenban $arg 2>&1) && rc=0 || rc=$?
	[ "$rc" -eq 1 ] || { echo "m1: ./qwenban $arg exited $rc, want 1"; exit 1; }
	lines=$(printf '%s\n' "$err" | wc -l)
	[ "$lines" -eq 1 ] || { echo "m1: ./qwenban $arg printed $lines lines, want 1: $err"; exit 1; }
	case "$err" in
	*panic*) echo "m1: ./qwenban $arg panicked: $err"; exit 1 ;;
	esac
done

echo "m1: OK"
