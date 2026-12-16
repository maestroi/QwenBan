#!/bin/sh
# M6 (0.2.0): bad files error cleanly — a file with no level, a level not
# closed by walls, and a level whose box and goal counts differ each give
# a one-line error naming the file and the level, exit 1, never a panic,
# on both solve and play (play parses before it needs a terminal).
set -eu
cd "$(dirname "$0")/.."
export PATH="/usr/local/go/bin:$PATH"

go build -o qwenban .

tmp=$(mktemp -d)
printf '' >"$tmp/empty.xsb"
printf '#####\n#@$. \n#####\n' >"$tmp/open.xsb"
printf '#######\n#@$. .#\n#######\n' >"$tmp/mismatch.xsb"

for f in empty open mismatch; do
	for cmd in solve play; do
		out=$(./qwenban $cmd "$tmp/$f.xsb" 2>&1) && rc=0 || rc=$?
		[ "$rc" -eq 1 ] || { echo "g2-m6: $cmd $f.xsb exited $rc, want 1"; exit 1; }
		lines=$(printf '%s\n' "$out" | wc -l)
		[ "$lines" -eq 1 ] || { echo "g2-m6: $cmd $f.xsb printed $lines lines, want 1: $out"; exit 1; }
		case "$out" in
		*panic*) echo "g2-m6: $cmd $f.xsb panicked: $out"; exit 1 ;;
		esac
		case "$out" in
		*"$f.xsb"*) ;;
		*) echo "g2-m6: $cmd $f.xsb error does not name the file: $out"; exit 1 ;;
		esac
		echo "  $cmd $f.xsb -> $out"
	done
done

# A missing file is the same clean error.
out=$(./qwenban solve "$tmp/gone.xsb" 2>&1) && rc=0 || rc=$?
[ "$rc" -eq 1 ] || { echo "g2-m6: missing file exited $rc, want 1"; exit 1; }
lines=$(printf '%s\n' "$out" | wc -l)
[ "$lines" -eq 1 ] || { echo "g2-m6: missing file printed $lines lines"; exit 1; }

rm -rf "$tmp"
echo "g2-m6: OK"