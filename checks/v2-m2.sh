#!/bin/sh
# M2: `qwenban solve` on the Wiki trivial level prints exactly
# one line "R" and exits 0; the unsolvable closed level prints
# exactly "no solution" and exits 1.
set -u
cd "$(dirname "$0")/.."
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT INT TERM
go build -o "$tmp/qwenban" . || exit 1
printf '#####\n#@$.#\n#####\n' > "$tmp/trivial.xsb"
out=$("$tmp/qwenban" solve "$tmp/trivial.xsb") && code=0 || code=$?
[ "$code" = 0 ] || { echo "v2-m2: trivial exit $code, want 0"; exit 1; }
[ "$out" = "R" ] || { echo "v2-m2: trivial output [$out], want exactly R"; exit 1; }
printf '#####\n#@# #\n#$ .#\n#####\n' > "$tmp/unsolvable.xsb"
out=$("$tmp/qwenban" solve "$tmp/unsolvable.xsb") && code=0 || code=$?
[ "$code" = 1 ] || { echo "v2-m2: unsolvable exit $code, want 1"; exit 1; }
[ "$out" = "no solution" ] || { echo "v2-m2: unsolvable output [$out], want exactly no solution"; exit 1; }
echo "v2-m2: OK"
