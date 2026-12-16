#!/bin/sh
# m6: bad inputs give small errors — --level 0, --level 101, unknown flag,
# non-move letter: one error line, exit 1, never a panic. A headless blocked
# move leaves the board unchanged.
set -e
cd "$(dirname "$0")/.."
export PATH=/usr/local/go/bin:$PATH
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/qwenban" .

fail=0
check_bad() {
	out=$("$tmp/qwenban" "$@" 2>&1) && rc=0 || rc=$?
	lines=$(printf '%s\n' "$out" | grep -c '' || true)
	if [ $rc -ne 1 ] || [ "$lines" -ne 1 ]; then
		echo "m6 FAIL: qwenban $*: rc=$rc lines=$lines: $out"
		fail=1
		return
	fi
	case $out in
	*panic* | *goroutine*)
		echo "m6 FAIL: qwenban $* panicked: $out"
		fail=1
		;;
	esac
}
check_bad --level 0
check_bad --level 101
check_bad --level -5
check_bad --bogus
check_bad --headless --level 1 --moves X
check_bad --headless --level 1 --moves "l1"
if [ $fail -ne 0 ]; then
	exit 1
fi

# A blocked move (player starts against a wall) leaves the board as it was.
rows=$("$tmp/qwenban" --headless --level 1 --moves "" 2>/dev/null | head -10)
blocked=$("$tmp/qwenban" --headless --level 1 --moves l 2>&1) && rc=0 || rc=$?
if [ $rc -ne 0 ]; then
	echo "m6 FAIL: blocked move run: rc=$rc"
	exit 1
fi
if [ "$blocked" != "$rows
not solved" ]; then
	echo "m6 FAIL: blocked move changed the board:"
	echo "$blocked"
	exit 1
fi
echo "m6 OK: every bad input -> one line, exit 1, no panic; blocked move changes nothing"