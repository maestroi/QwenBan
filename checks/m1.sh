#!/bin/sh
# M1: builds; --version prints a version; bad level/flag gives a
# one-line error and exit 1, never a panic.
cd "$(dirname "$0")/.." || exit 1

go build -o qwenban . || exit 1

ver=$(./qwenban --version) || exit 1
printf '%s\n' "$ver" | grep -Eq '^qwenban [0-9]+\.[0-9]+\.[0-9]+$' || {
	echo "m1: --version did not print a version: $ver"
	exit 1
}

status=0
for args in "--level 0" "--level 101" "--bogus"; do
	out=$(./qwenban $args 2>&1)
	code=$?
	if [ $code -ne 1 ]; then
		echo "m1: qwenban $args exited $code, want 1"
		status=1
		continue
	fi
	lines=$(printf '%s\n' "$out" | grep -c '')
	if [ "$lines" -gt 1 ]; then
		echo "m1: qwenban $args printed $lines lines, want one"
		status=1
	fi
	printf '%s\n' "$out" | grep -qi panic && {
		echo "m1: qwenban $args panicked"
		status=1
	}
	printf 'qwenban %s -> exit %d: %s\n' "$args" "$code" "$out"
done

rm -f qwenban
exit $status