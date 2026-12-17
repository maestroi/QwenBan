#!/bin/sh
# s7 (M7): bad files error clearly: no level, a level not closed by
# walls, differing box/goal counts — one line naming the file and the
# level, exit 1, never a panic; from both solve and play.
cd "$(dirname "$0")/.." || exit 1
status=0
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

go build -o qwenban . || exit 1

printf '\n' > "$tmp/empty.xsb"
printf '#####\n#@$.#\n' > "$tmp/open.xsb"
printf '######\n#@$.#.\n######\n' > "$tmp/mismatch.xsb"

check() { # $1 = file, $2 = expected level mention
	out=$(./qwenban solve "$1" 2>&1; echo "exit=$?")
	case "$out" in
	*"exit=1"*) ;;
	*) echo "s7: $1 did not exit 1: $out"; status=1 ;;
	esac
	echo "$out" | grep -q "$1" || { echo "s7: $1 error does not name the file: $out"; status=1; }
	echo "$out" | grep -q 'level' || { echo "s7: $1 error does not name a level: $out"; status=1; }
	echo "$out" | grep -qi 'panic' && { echo "s7: $1 panicked: $out"; status=1; }
	lines=$(./qwenban solve "$1" 2>&1 | wc -l)
	[ "$lines" -le 1 ] || { echo "s7: $1 printed $lines lines"; status=1; }
	# play reports the same error on one line
	out=$(./qwenban play "$1" 2>&1; echo "exit=$?")
	case "$out" in
	*"exit=1"*) ;;
	*) echo "s7: play $1 did not exit 1: $out"; status=1 ;;
	esac
}

check "$tmp/empty.xsb" 1
check "$tmp/open.xsb" 1
check "$tmp/mismatch.xsb" 1

rm -f qwenban
exit $status